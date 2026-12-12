package commands

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BRO3886/go-eventkit/calendar"
	"github.com/BRO3886/go-eventkit/dateparser"
)

// allDayEnd turns an all-day --end date into the stored end: the last second
// of that day. The date is inclusive — "--start Fri --end Sun" covers Sunday —
// for both add and update. Any time of day on end is ignored.
func allDayEnd(start, end time.Time) (time.Time, error) {
	last := time.Date(end.Year(), end.Month(), end.Day(), 23, 59, 59, 0, end.Location())
	firstDay := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())
	if last.Before(firstDay) {
		return time.Time{}, fmt.Errorf("--end %s is before --start %s", end.Format("2006-01-02"), start.Format("2006-01-02"))
	}
	return last, nil
}

// normalizeUpdateEnd applies allDayEnd to an update's new end when the event
// is (or is becoming) all-day, so `update --end` and `update -i` match `add`.
func normalizeUpdateEnd(event *calendar.Event, input *calendar.UpdateEventInput) error {
	if input.EndDate == nil {
		return nil
	}
	allDay := event.AllDay
	if input.AllDay != nil {
		allDay = *input.AllDay
	}
	if !allDay {
		return nil
	}
	start := event.StartDate.In(time.Local)
	if input.StartDate != nil {
		start = *input.StartDate
	}
	end, err := allDayEnd(start, *input.EndDate)
	if err != nil {
		return err
	}
	input.EndDate = &end
	return nil
}

var compoundDurationPart = regexp.MustCompile(`(\d+)([dhm])`)

var durationUnits = map[string]time.Duration{"d": 24 * time.Hour, "h": time.Hour, "m": time.Minute}

const maxDuration = time.Duration(1<<63 - 1)

var leadingCount = regexp.MustCompile(`^\s*(\d+)`)

// singleUnitIntact reports whether d is the count in s times one whole unit.
// dateparser.ParseAlertDuration does not check for overflow, so a huge count
// can wrap into a small or negative duration.
func singleUnitIntact(s string, d time.Duration) bool {
	m := leadingCount.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	n, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return false
	}
	if n == 0 {
		return d == 0
	}
	if d <= 0 || int64(d)%n != 0 {
		return false
	}
	unit := d / time.Duration(n)
	return unit == time.Minute || unit == time.Hour || unit == 24*time.Hour
}

// parseDuration parses an alert or travel duration. It accepts everything
// dateparser.ParseAlertDuration does ("15m", "1h", "2days") plus compound
// forms such as "1h10m", "2h 15m" and "1d2h".
func parseDuration(s string) (time.Duration, error) {
	if d, err := dateparser.ParseAlertDuration(s); err == nil {
		if !singleUnitIntact(s, d) {
			return 0, fmt.Errorf("duration %q is too large", s)
		}
		return d, nil
	}
	compact := strings.ToLower(strings.Join(strings.Fields(s), ""))
	parts := compoundDurationPart.FindAllStringSubmatch(compact, -1)
	matched := 0
	var total time.Duration
	for _, p := range parts {
		matched += len(p[0])
	}
	if len(parts) == 0 || matched != len(compact) {
		return 0, fmt.Errorf("invalid duration %q (use e.g. 15m, 1h, 1h10m, 1d)", s)
	}
	for _, p := range parts {
		n, err := strconv.ParseInt(p[1], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid duration %q: %w", s, err)
		}
		unit := durationUnits[p[2]]
		if n > int64(maxDuration/unit) {
			return 0, fmt.Errorf("duration %q is too large", s)
		}
		part := time.Duration(n) * unit
		if total > maxDuration-part {
			return 0, fmt.Errorf("duration %q is too large", s)
		}
		total += part
	}
	return total, nil
}

// searchEmptyNotice explains an empty search result, including the range
// searched, so a default ±30-day window is never mistaken for "no such event".
func searchEmptyNotice(query string, from, to time.Time, explicitRange bool) string {
	msg := fmt.Sprintf("No events matching %q between %s and %s.", query, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if !explicitRange {
		msg += " Search defaults to 30 days either side of today; pass --from/--to to widen it."
	}
	return msg
}
