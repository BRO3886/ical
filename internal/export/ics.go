package export

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/BRO3886/go-eventkit"
	"github.com/BRO3886/go-eventkit/calendar"
)

// ICS exports events in iCalendar format (RFC 5545).
func ICS(events []calendar.Event, w io.Writer) error {
	fmt.Fprintln(w, "BEGIN:VCALENDAR")
	fmt.Fprintln(w, "VERSION:2.0")
	fmt.Fprintln(w, "PRODID:-//ical CLI//EN")
	fmt.Fprintln(w, "CALSCALE:GREGORIAN")

	// A recurring series arrives as one event per occurrence. Emit one master
	// (with RRULE) per series and a RECURRENCE-ID VEVENT per detached occurrence.
	seenMaster := map[string]bool{}
	for _, e := range events {
		override := isOccurrenceOverride(e)
		if !override && isSeries(e) {
			if seenMaster[e.ID] {
				continue
			}
			seenMaster[e.ID] = true
		}

		fmt.Fprintln(w, "BEGIN:VEVENT")
		fmt.Fprintf(w, "UID:%s\n", icsSeriesID(e.ID))
		if override {
			if e.AllDay {
				fmt.Fprintf(w, "RECURRENCE-ID;VALUE=DATE:%s\n", icsLocal(e, *e.OccurrenceDate).Format("20060102"))
			} else {
				fmt.Fprintf(w, "RECURRENCE-ID:%s\n", e.OccurrenceDate.UTC().Format("20060102T150405Z"))
			}
		}

		if e.AllDay {
			fmt.Fprintf(w, "DTSTART;VALUE=DATE:%s\n", icsLocal(e, e.StartDate).Format("20060102"))
			fmt.Fprintf(w, "DTEND;VALUE=DATE:%s\n", icsAllDayEnd(e).Format("20060102"))
		} else {
			fmt.Fprintf(w, "DTSTART:%s\n", e.StartDate.UTC().Format("20060102T150405Z"))
			fmt.Fprintf(w, "DTEND:%s\n", e.EndDate.UTC().Format("20060102T150405Z"))
		}

		fmt.Fprintf(w, "SUMMARY:%s\n", escapeICS(e.Title))

		if e.Location != "" {
			fmt.Fprintf(w, "LOCATION:%s\n", escapeICS(e.Location))
		}
		if e.Notes != "" {
			fmt.Fprintf(w, "DESCRIPTION:%s\n", escapeICS(e.Notes))
		}
		if e.URL != "" {
			fmt.Fprintf(w, "URL:%s\n", e.URL)
		}

		if !override {
			for _, rule := range e.RecurrenceRules {
				fmt.Fprintf(w, "RRULE:%s\n", formatRRule(rule))
			}
		}

		for _, alert := range e.Alerts {
			fmt.Fprintln(w, "BEGIN:VALARM")
			fmt.Fprintln(w, "ACTION:DISPLAY")
			fmt.Fprintf(w, "DESCRIPTION:%s\n", escapeICS(e.Title))
			fmt.Fprintf(w, "TRIGGER:%s\n", formatTrigger(alert.RelativeOffset))
			fmt.Fprintln(w, "END:VALARM")
		}

		fmt.Fprintf(w, "CREATED:%s\n", e.CreatedAt.UTC().Format("20060102T150405Z"))
		fmt.Fprintf(w, "LAST-MODIFIED:%s\n", e.ModifiedAt.UTC().Format("20060102T150405Z"))

		fmt.Fprintln(w, "END:VEVENT")
	}

	fmt.Fprintln(w, "END:VCALENDAR")
	return nil
}

// ResolveSeriesMasters replaces the first listed occurrence of each recurring
// series with the series master returned by lookup. EventKit lists only the
// occurrences inside the queried range, so without this the exported DTSTART
// would be the first in-range occurrence and a COUNT rule would run past the
// real series end. Detached occurrences and one-off events pass through.
func ResolveSeriesMasters(events []calendar.Event, lookup func(id string) (*calendar.Event, error)) ([]calendar.Event, error) {
	out := make([]calendar.Event, 0, len(events))
	masters := map[string]bool{}
	for _, e := range events {
		if isOccurrenceOverride(e) || !isSeries(e) {
			out = append(out, e)
			continue
		}
		if masters[e.ID] {
			continue
		}
		master, err := lookup(e.ID)
		if err != nil {
			return nil, fmt.Errorf("looking up series %s: %w", e.ID, err)
		}
		if master.ID != e.ID {
			return nil, fmt.Errorf("looking up series %s: got event %s", e.ID, master.ID)
		}
		masters[e.ID] = true
		out = append(out, *master)
	}
	return out, nil
}

func isSeries(e calendar.Event) bool {
	return e.Recurring || len(e.RecurrenceRules) > 0
}

// isOccurrenceOverride reports whether e is a detached occurrence. EventKit
// reports those with Recurring=false and no rules, so IsDetached is the signal.
func isOccurrenceOverride(e calendar.Event) bool {
	return e.IsDetached && e.OccurrenceDate != nil
}

// icsSeriesID strips the "/RID=..." suffix EventKit adds to detached occurrence IDs.
func icsSeriesID(id string) string {
	base, _, _ := strings.Cut(id, "/RID=")
	return base
}

// icsLocal converts t to the event's own time zone (system zone if unset or
// unknown), so all-day dates use the local calendar date rather than the UTC one.
func icsLocal(e calendar.Event, t time.Time) time.Time {
	if e.TimeZone == "" {
		return t.In(time.Local)
	}
	loc, err := time.LoadLocation(e.TimeZone)
	if err != nil {
		return t.In(time.Local)
	}
	return t.In(loc)
}

// icsAllDayEnd returns the exclusive DTEND day. EventKit ends an all-day event
// at 23:59:59 on its last day, so the day after the last covered instant is used.
func icsAllDayEnd(e calendar.Event) time.Time {
	start := icsLocal(e, e.StartDate)
	last := icsLocal(e, e.EndDate.Add(-time.Nanosecond))
	end := time.Date(last.Year(), last.Month(), last.Day()+1, 0, 0, 0, 0, last.Location())
	if !end.After(start) {
		return time.Date(start.Year(), start.Month(), start.Day()+1, 0, 0, 0, 0, start.Location())
	}
	return end
}

// formatTrigger renders an alarm offset relative to the event start. Positive
// offsets are kept: all-day events use them for alarms on the day itself.
func formatTrigger(offset time.Duration) string {
	if offset < 0 {
		return fmt.Sprintf("-PT%dM", int((-offset).Minutes()))
	}
	return fmt.Sprintf("PT%dM", int(offset.Minutes()))
}

func escapeICS(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, ",", "\\,")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}

func formatRRule(rule eventkit.RecurrenceRule) string {
	var parts []string

	switch rule.Frequency {
	case eventkit.FrequencyDaily:
		parts = append(parts, "FREQ=DAILY")
	case eventkit.FrequencyWeekly:
		parts = append(parts, "FREQ=WEEKLY")
	case eventkit.FrequencyMonthly:
		parts = append(parts, "FREQ=MONTHLY")
	case eventkit.FrequencyYearly:
		parts = append(parts, "FREQ=YEARLY")
	}

	if rule.Interval > 1 {
		parts = append(parts, fmt.Sprintf("INTERVAL=%d", rule.Interval))
	}

	if len(rule.DaysOfTheWeek) > 0 {
		dayAbbrs := map[eventkit.Weekday]string{
			eventkit.Sunday:    "SU",
			eventkit.Monday:    "MO",
			eventkit.Tuesday:   "TU",
			eventkit.Wednesday: "WE",
			eventkit.Thursday:  "TH",
			eventkit.Friday:    "FR",
			eventkit.Saturday:  "SA",
		}
		days := make([]string, len(rule.DaysOfTheWeek))
		for i, d := range rule.DaysOfTheWeek {
			abbr := dayAbbrs[d.DayOfTheWeek]
			if d.WeekNumber != 0 {
				days[i] = fmt.Sprintf("%d%s", d.WeekNumber, abbr)
			} else {
				days[i] = abbr
			}
		}
		parts = append(parts, "BYDAY="+strings.Join(days, ","))
	}

	if len(rule.DaysOfTheMonth) > 0 {
		days := make([]string, len(rule.DaysOfTheMonth))
		for i, d := range rule.DaysOfTheMonth {
			days[i] = fmt.Sprintf("%d", d)
		}
		parts = append(parts, "BYMONTHDAY="+strings.Join(days, ","))
	}

	if rule.End != nil {
		if rule.End.EndDate != nil {
			parts = append(parts, "UNTIL="+rule.End.EndDate.UTC().Format("20060102T150405Z"))
		}
		if rule.End.OccurrenceCount > 0 {
			parts = append(parts, fmt.Sprintf("COUNT=%d", rule.End.OccurrenceCount))
		}
	}

	return strings.Join(parts, ";")
}

// ParseICS reads an ICS (iCalendar RFC 5545) file and returns CreateEventInput slice.
func ParseICS(r io.Reader) ([]calendar.CreateEventInput, error) {
	lines := unfoldICS(r)

	var inputs []calendar.CreateEventInput
	var cur *icsEvent
	inAlarm := false

	for _, line := range lines {
		switch {
		case line == "BEGIN:VEVENT":
			cur = &icsEvent{}
			inAlarm = false
		case line == "END:VEVENT":
			if cur == nil {
				continue
			}
			input, err := cur.toInput()
			if err != nil {
				return nil, err
			}
			inputs = append(inputs, input)
			cur = nil
		case line == "BEGIN:VALARM":
			inAlarm = true
		case line == "END:VALARM":
			inAlarm = false
		default:
			if cur == nil {
				continue
			}
			if inAlarm {
				if key, val, ok := splitICSLine(line); ok && key == "TRIGGER" {
					if d, err := parseTrigger(val); err == nil {
						cur.alerts = append(cur.alerts, d)
					}
				}
				continue
			}
			key, val, ok := splitICSLine(line)
			if !ok {
				continue
			}
			switch {
			case key == "SUMMARY":
				cur.title = unescapeICS(val)
			case key == "LOCATION":
				cur.location = unescapeICS(val)
			case key == "DESCRIPTION":
				cur.notes = unescapeICS(val)
			case key == "URL":
				cur.url = val
			case key == "RRULE":
				if rule, err := parseRRule(val); err == nil {
					cur.rrules = append(cur.rrules, rule)
				}
			case key == "DTSTART" || strings.HasPrefix(key, "DTSTART;"):
				cur.dtstart = val
				cur.dtstartTZID = icsParameter(key, "TZID")
				cur.dtstartAllDay = strings.Contains(key, "VALUE=DATE")
			case key == "DTEND" || strings.HasPrefix(key, "DTEND;"):
				cur.dtend = val
				cur.dtendTZID = icsParameter(key, "TZID")
				cur.dtendAllDay = strings.Contains(key, "VALUE=DATE")
			}
		}
	}

	return inputs, nil
}

// icsEvent holds parsed VEVENT properties before conversion.
type icsEvent struct {
	title         string
	dtstart       string
	dtend         string
	dtstartTZID   string
	dtendTZID     string
	dtstartAllDay bool
	dtendAllDay   bool
	location      string
	notes         string
	url           string
	rrules        []eventkit.RecurrenceRule
	alerts        []time.Duration
}

func (e *icsEvent) toInput() (calendar.CreateEventInput, error) {
	if e.title == "" {
		return calendar.CreateEventInput{}, fmt.Errorf("VEVENT missing SUMMARY")
	}

	allDay := e.dtstartAllDay
	start, err := parseICSDateTimeInZone(e.dtstart, allDay, e.dtstartTZID)
	if err != nil {
		return calendar.CreateEventInput{}, fmt.Errorf("invalid DTSTART %q: %w", e.dtstart, err)
	}

	// DTEND is optional in ICS; default to start + 1 hour (or +1 day for all-day)
	var end time.Time
	if e.dtend != "" {
		end, err = parseICSDateTimeInZone(e.dtend, e.dtendAllDay, e.dtendTZID)
		if err != nil {
			return calendar.CreateEventInput{}, fmt.Errorf("invalid DTEND %q: %w", e.dtend, err)
		}
	} else if allDay {
		end = start.AddDate(0, 0, 1)
	} else {
		end = start.Add(time.Hour)
	}

	var alerts []calendar.Alert
	for _, d := range e.alerts {
		alerts = append(alerts, calendar.Alert{RelativeOffset: d})
	}

	return calendar.CreateEventInput{
		Title:           e.title,
		StartDate:       start,
		EndDate:         end,
		TimeZone:        e.dtstartTZID,
		AllDay:          allDay,
		Location:        e.location,
		Notes:           e.notes,
		URL:             e.url,
		Alerts:          alerts,
		RecurrenceRules: e.rrules,
	}, nil
}

// unfoldICS reads an ICS stream and unfolds continuation lines (RFC 5545 §3.1).
// Lines starting with a space or tab are appended to the previous line.
func unfoldICS(r io.Reader) []string {
	var lines []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimRight(line, "\r")
		if len(line) > 0 && (line[0] == ' ' || line[0] == '\t') {
			if len(lines) > 0 {
				lines[len(lines)-1] += line[1:]
			}
		} else {
			lines = append(lines, line)
		}
	}
	return lines
}

// splitICSLine splits "KEY:VALUE" or "KEY;PARAMS:VALUE" returning the full key
// (including params) and the value. Returns false if the line has no colon.
func splitICSLine(line string) (string, string, bool) {
	idx := strings.Index(line, ":")
	if idx < 0 {
		return "", "", false
	}
	return line[:idx], line[idx+1:], true
}

func unescapeICS(s string) string {
	s = strings.ReplaceAll(s, "\\n", "\n")
	s = strings.ReplaceAll(s, "\\N", "\n")
	s = strings.ReplaceAll(s, "\\;", ";")
	s = strings.ReplaceAll(s, "\\,", ",")
	s = strings.ReplaceAll(s, "\\\\", "\\")
	return s
}

// parseICSDateTime parses an ICS date or datetime string.
// For all-day events (VALUE=DATE), format is "20060102".
// For timed events, format is "20060102T150405Z" (UTC) or "20060102T150405".
func parseICSDateTime(s string, dateOnly bool) (time.Time, error) {
	return parseICSDateTimeInZone(s, dateOnly, "")
}

func icsParameter(key, name string) string {
	for _, param := range strings.Split(key, ";")[1:] {
		k, v, ok := strings.Cut(param, "=")
		if ok && strings.EqualFold(k, name) {
			return strings.Trim(v, "\"")
		}
	}
	return ""
}

func parseICSDateTimeInZone(s string, dateOnly bool, tzid string) (time.Time, error) {
	if dateOnly {
		// A DATE value is a civil day, not an instant. EventKit derives an
		// all-day event's days from local time, so read it as local midnight;
		// UTC midnight lands on the previous day west of UTC.
		return time.ParseInLocation("20060102", s, time.Local)
	}
	if strings.HasSuffix(s, "Z") {
		return time.Parse("20060102T150405Z", s)
	}
	if tzid != "" {
		loc, err := time.LoadLocation(tzid)
		if err != nil {
			return time.Time{}, fmt.Errorf("unsupported TZID %q: %w", tzid, err)
		}
		return parseICSLocalTime(s, loc)
	}
	return parseICSLocalTime(s, time.Local)
}

func parseICSLocalTime(s string, loc *time.Location) (time.Time, error) {
	const layout = "20060102T150405"
	wall, err := time.Parse(layout, s)
	if err != nil {
		return time.Time{}, err
	}
	parsed, err := time.ParseInLocation(layout, s, loc)
	if err != nil {
		return time.Time{}, err
	}
	_, before := parsed.Add(-24 * time.Hour).Zone()
	_, after := parsed.Add(24 * time.Hour).Zone()
	// RFC 5545 uses the first occurrence in an overlap and the pre-gap offset.
	if parsed.Format(layout) != s {
		return wall.Add(-time.Duration(before) * time.Second).In(loc), nil
	}
	for _, offset := range []int{before, after} {
		candidate := wall.Add(-time.Duration(offset) * time.Second).In(loc)
		if candidate.Format(layout) == s && candidate.Before(parsed) {
			parsed = candidate
		}
	}
	return parsed, nil
}

// parseRRule parses an RRULE value like "FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,WE".
func parseRRule(val string) (eventkit.RecurrenceRule, error) {
	rule := eventkit.RecurrenceRule{Interval: 1}
	hasFreq := false

	for _, part := range strings.Split(val, ";") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		key, value := kv[0], kv[1]

		switch key {
		case "FREQ":
			hasFreq = true
			switch value {
			case "DAILY":
				rule.Frequency = eventkit.FrequencyDaily
			case "WEEKLY":
				rule.Frequency = eventkit.FrequencyWeekly
			case "MONTHLY":
				rule.Frequency = eventkit.FrequencyMonthly
			case "YEARLY":
				rule.Frequency = eventkit.FrequencyYearly
			default:
				return rule, fmt.Errorf("unknown FREQ %q", value)
			}
		case "INTERVAL":
			n, err := strconv.Atoi(value)
			if err != nil {
				return rule, fmt.Errorf("invalid INTERVAL %q: %w", value, err)
			}
			rule.Interval = n
		case "BYDAY":
			for _, dayStr := range strings.Split(value, ",") {
				dow, err := parseBYDAY(dayStr)
				if err != nil {
					return rule, err
				}
				rule.DaysOfTheWeek = append(rule.DaysOfTheWeek, dow)
			}
		case "BYMONTHDAY":
			for _, ds := range strings.Split(value, ",") {
				n, err := strconv.Atoi(ds)
				if err != nil {
					return rule, fmt.Errorf("invalid BYMONTHDAY %q: %w", ds, err)
				}
				rule.DaysOfTheMonth = append(rule.DaysOfTheMonth, n)
			}
		case "UNTIL":
			t, err := parseICSDateTime(value, len(value) == 8)
			if err != nil {
				return rule, fmt.Errorf("invalid UNTIL %q: %w", value, err)
			}
			rule.End = &eventkit.RecurrenceEnd{EndDate: &t}
		case "COUNT":
			n, err := strconv.Atoi(value)
			if err != nil {
				return rule, fmt.Errorf("invalid COUNT %q: %w", value, err)
			}
			rule.End = &eventkit.RecurrenceEnd{OccurrenceCount: n}
		}
	}

	if !hasFreq {
		return rule, fmt.Errorf("RRULE missing FREQ")
	}
	return rule, nil
}

// parseBYDAY parses a BYDAY value like "MO", "2TU", "-1FR".
func parseBYDAY(s string) (eventkit.RecurrenceDayOfWeek, error) {
	dayAbbrs := map[string]eventkit.Weekday{
		"SU": eventkit.Sunday,
		"MO": eventkit.Monday,
		"TU": eventkit.Tuesday,
		"WE": eventkit.Wednesday,
		"TH": eventkit.Thursday,
		"FR": eventkit.Friday,
		"SA": eventkit.Saturday,
	}

	s = strings.TrimSpace(s)
	if len(s) < 2 {
		return eventkit.RecurrenceDayOfWeek{}, fmt.Errorf("invalid BYDAY %q", s)
	}

	abbr := s[len(s)-2:]
	day, ok := dayAbbrs[abbr]
	if !ok {
		return eventkit.RecurrenceDayOfWeek{}, fmt.Errorf("unknown day %q in BYDAY", abbr)
	}

	var weekNum int
	if len(s) > 2 {
		n, err := strconv.Atoi(s[:len(s)-2])
		if err != nil {
			return eventkit.RecurrenceDayOfWeek{}, fmt.Errorf("invalid week number in BYDAY %q: %w", s, err)
		}
		weekNum = n
	}

	return eventkit.RecurrenceDayOfWeek{
		DayOfTheWeek: day,
		WeekNumber:   weekNum,
	}, nil
}

// parseTrigger parses an ICS TRIGGER value like "-PT15M", "-PT1H", "-P1D", "-P1W".
func parseTrigger(val string) (time.Duration, error) {
	s := val
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}

	if !strings.HasPrefix(s, "P") {
		return 0, fmt.Errorf("invalid trigger %q: missing P", val)
	}
	s = s[1:]

	var total time.Duration

	// Handle week duration: P1W
	if strings.HasSuffix(s, "W") {
		n, err := strconv.Atoi(s[:len(s)-1])
		if err != nil {
			return 0, fmt.Errorf("invalid trigger weeks %q: %w", val, err)
		}
		total = time.Duration(n) * 7 * 24 * time.Hour
		if neg {
			total = -total
		}
		return total, nil
	}

	// Handle day portion: P1D, P1DT2H30M, etc.
	if idx := strings.Index(s, "D"); idx >= 0 {
		n, err := strconv.Atoi(s[:idx])
		if err != nil {
			return 0, fmt.Errorf("invalid trigger days %q: %w", val, err)
		}
		total += time.Duration(n) * 24 * time.Hour
		s = s[idx+1:]
	}

	// Handle time portion after "T"
	s = strings.TrimPrefix(s, "T")

	// Parse hours
	if idx := strings.Index(s, "H"); idx >= 0 {
		n, err := strconv.Atoi(s[:idx])
		if err != nil {
			return 0, fmt.Errorf("invalid trigger hours %q: %w", val, err)
		}
		total += time.Duration(n) * time.Hour
		s = s[idx+1:]
	}

	// Parse minutes
	if idx := strings.Index(s, "M"); idx >= 0 {
		n, err := strconv.Atoi(s[:idx])
		if err != nil {
			return 0, fmt.Errorf("invalid trigger minutes %q: %w", val, err)
		}
		total += time.Duration(n) * time.Minute
		s = s[idx+1:]
	}

	// Parse seconds
	if idx := strings.Index(s, "S"); idx >= 0 {
		n, err := strconv.Atoi(s[:idx])
		if err != nil {
			return 0, fmt.Errorf("invalid trigger seconds %q: %w", val, err)
		}
		total += time.Duration(n) * time.Second
	}

	if neg {
		total = -total
	}
	return total, nil
}

// FormatRRuleToHuman converts a recurrence rule to human-readable text.
func FormatRRuleToHuman(rule eventkit.RecurrenceRule) string {
	var b strings.Builder

	switch rule.Frequency {
	case eventkit.FrequencyDaily:
		if rule.Interval == 1 {
			b.WriteString("Every day")
		} else {
			fmt.Fprintf(&b, "Every %d days", rule.Interval)
		}
	case eventkit.FrequencyWeekly:
		if rule.Interval == 1 {
			b.WriteString("Every week")
		} else {
			fmt.Fprintf(&b, "Every %d weeks", rule.Interval)
		}
	case eventkit.FrequencyMonthly:
		if rule.Interval == 1 {
			b.WriteString("Every month")
		} else {
			fmt.Fprintf(&b, "Every %d months", rule.Interval)
		}
	case eventkit.FrequencyYearly:
		if rule.Interval == 1 {
			b.WriteString("Every year")
		} else {
			fmt.Fprintf(&b, "Every %d years", rule.Interval)
		}
	}

	if rule.End != nil {
		if rule.End.EndDate != nil {
			fmt.Fprintf(&b, " until %s", rule.End.EndDate.Format(time.DateOnly))
		}
		if rule.End.OccurrenceCount > 0 {
			fmt.Fprintf(&b, " for %d occurrences", rule.End.OccurrenceCount)
		}
	}

	return b.String()
}
