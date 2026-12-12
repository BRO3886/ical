package export

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/BRO3886/go-eventkit"
	"github.com/BRO3886/go-eventkit/calendar"
)

func setLocal(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("loading %s: %v", name, err)
	}
	old := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = old })
	return loc
}

func exportICS(t *testing.T, events []calendar.Event) string {
	t.Helper()
	var b bytes.Buffer
	if err := ICS(events, &b); err != nil {
		t.Fatalf("ICS: %v", err)
	}
	return b.String()
}

func TestICSExportAllDayUsesLocalDate(t *testing.T) {
	madrid, _ := time.LoadLocation("Europe/Madrid")
	start := time.Date(2030, 1, 16, 0, 0, 0, 0, madrid).UTC()
	e := calendar.Event{ID: "a", Title: "x", AllDay: true, TimeZone: "Europe/Madrid", StartDate: start, EndDate: start.AddDate(0, 0, 1)}
	out := exportICS(t, []calendar.Event{e})
	if !strings.Contains(out, "DTSTART;VALUE=DATE:20300116\n") || !strings.Contains(out, "DTEND;VALUE=DATE:20300117\n") {
		t.Errorf("wrong all-day dates:\n%s", out)
	}
}

// EventKit reports an all-day event as local midnight to 23:59:59 on its last
// day, with no time zone. Captured from a real event created with
// "ical add -a -s 2030-01-16" on an Asia/Kolkata host.
func TestICSExportAllDayEventKitEnd(t *testing.T) {
	tests := []struct {
		name      string
		zone      string
		days      int
		wantStart string
		wantEnd   string
	}{
		{"one day east of UTC", "Asia/Kolkata", 1, "20300116", "20300117"},
		{"one day west of UTC", "America/Los_Angeles", 1, "20300116", "20300117"},
		{"three days", "Europe/Madrid", 3, "20300116", "20300119"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			loc := setLocal(t, tt.zone)
			start := time.Date(2030, 1, 16, 0, 0, 0, 0, loc)
			end := time.Date(2030, 1, 16+tt.days-1, 23, 59, 59, 0, loc)
			e := calendar.Event{ID: "a", Title: "x", AllDay: true, StartDate: start.UTC(), EndDate: end.UTC()}
			out := exportICS(t, []calendar.Event{e})
			if !strings.Contains(out, "DTSTART;VALUE=DATE:"+tt.wantStart+"\n") {
				t.Errorf("DTSTART want %s:\n%s", tt.wantStart, out)
			}
			if !strings.Contains(out, "DTEND;VALUE=DATE:"+tt.wantEnd+"\n") {
				t.Errorf("DTEND want %s:\n%s", tt.wantEnd, out)
			}
		})
	}
}

func TestICSExportAllDayRoundTrip(t *testing.T) {
	for _, zone := range []string{"America/Los_Angeles", "UTC", "Asia/Kolkata"} {
		t.Run(zone, func(t *testing.T) {
			loc := setLocal(t, zone)
			start := time.Date(2030, 1, 16, 0, 0, 0, 0, loc)
			end := time.Date(2030, 1, 16, 23, 59, 59, 0, loc)
			e := calendar.Event{ID: "a", Title: "x", AllDay: true, StartDate: start, EndDate: end}
			inputs, err := ParseICS(strings.NewReader(exportICS(t, []calendar.Event{e})))
			if err != nil {
				t.Fatalf("ParseICS: %v", err)
			}
			if len(inputs) != 1 {
				t.Fatalf("got %d inputs, want 1", len(inputs))
			}
			if !inputs[0].StartDate.Equal(start) {
				t.Errorf("start = %v, want %v", inputs[0].StartDate, start)
			}
			if want := time.Date(2030, 1, 17, 0, 0, 0, 0, loc); !inputs[0].EndDate.Equal(want) {
				t.Errorf("end = %v, want %v", inputs[0].EndDate, want)
			}
		})
	}
}

func TestICSExportRecurringOncePerSeries(t *testing.T) {
	rule := eventkit.RecurrenceRule{Frequency: eventkit.FrequencyWeekly, Interval: 1, End: &eventkit.RecurrenceEnd{OccurrenceCount: 3}}
	d := time.Date(2030, 1, 14, 9, 0, 0, 0, time.UTC)
	var evs []calendar.Event
	for i := 0; i < 3; i++ {
		s := d.AddDate(0, 0, 7*i)
		evs = append(evs, calendar.Event{ID: "s", Title: "w", Recurring: true, RecurrenceRules: []eventkit.RecurrenceRule{rule}, StartDate: s, EndDate: s.Add(time.Hour), OccurrenceDate: &s})
	}
	// EventKit reports a detached occurrence with Recurring=false, no rules,
	// and an ID carrying /RID=.
	moved := evs[1].StartDate.Add(2 * time.Hour)
	occ := evs[1].StartDate
	evs[1] = calendar.Event{ID: "s/RID=1", Title: "moved", IsDetached: true, StartDate: moved, EndDate: moved.Add(time.Hour), OccurrenceDate: &occ}

	out := exportICS(t, evs)
	if n := strings.Count(out, "BEGIN:VEVENT"); n != 2 {
		t.Errorf("VEVENT count = %d, want 2\n%s", n, out)
	}
	if n := strings.Count(out, "RRULE:"); n != 1 {
		t.Errorf("RRULE count = %d, want 1", n)
	}
	if strings.Contains(out, "/RID=") || strings.Count(out, "UID:s\n") != 2 {
		t.Errorf("UID not normalized:\n%s", out)
	}
	if n := strings.Count(out, "RECURRENCE-ID:20300121T090000Z\n"); n != 1 {
		t.Errorf("RECURRENCE-ID count = %d, want 1:\n%s", n, out)
	}
}

func TestICSExportAllDayOverrideRecurrenceID(t *testing.T) {
	loc := setLocal(t, "America/Los_Angeles")
	occ := time.Date(2030, 1, 21, 0, 0, 0, 0, loc)
	moved := occ.AddDate(0, 0, 1)
	e := calendar.Event{ID: "s/RID=1", Title: "moved", AllDay: true, IsDetached: true, StartDate: moved, EndDate: moved.Add(24*time.Hour - time.Second), OccurrenceDate: &occ}
	out := exportICS(t, []calendar.Event{e})
	if !strings.Contains(out, "RECURRENCE-ID;VALUE=DATE:20300121\n") {
		t.Errorf("missing local all-day RECURRENCE-ID:\n%s", out)
	}
	if !strings.Contains(out, "DTSTART;VALUE=DATE:20300122\n") {
		t.Errorf("wrong DTSTART:\n%s", out)
	}
}

func TestICSExportAlarmTriggerSign(t *testing.T) {
	start := time.Date(2030, 1, 16, 0, 0, 0, 0, time.UTC)
	e := calendar.Event{ID: "a", Title: "x", StartDate: start, EndDate: start.Add(time.Hour), Alerts: []calendar.Alert{
		{RelativeOffset: -15 * time.Minute},
		{RelativeOffset: 9 * time.Hour},
	}}
	out := exportICS(t, []calendar.Event{e})
	if !strings.Contains(out, "TRIGGER:-PT15M\n") {
		t.Errorf("missing -PT15M:\n%s", out)
	}
	if !strings.Contains(out, "TRIGGER:PT540M\n") {
		t.Errorf("missing PT540M:\n%s", out)
	}
	inputs, err := ParseICS(strings.NewReader(out))
	if err != nil {
		t.Fatalf("ParseICS: %v", err)
	}
	if got := inputs[0].Alerts; len(got) != 2 || got[0].RelativeOffset != -15*time.Minute || got[1].RelativeOffset != 9*time.Hour {
		t.Errorf("alerts round trip = %v", got)
	}
}

func TestResolveSeriesMasters(t *testing.T) {
	rule := eventkit.RecurrenceRule{Frequency: eventkit.FrequencyWeekly, Interval: 1, End: &eventkit.RecurrenceEnd{OccurrenceCount: 3}}
	first := time.Date(2030, 1, 14, 9, 0, 0, 0, time.UTC)
	second := first.AddDate(0, 0, 7)
	third := first.AddDate(0, 0, 14)
	occ := func(s time.Time) calendar.Event {
		return calendar.Event{ID: "s", Title: "w", Recurring: true, RecurrenceRules: []eventkit.RecurrenceRule{rule}, StartDate: s, EndDate: s.Add(time.Hour), OccurrenceDate: &s}
	}
	master := occ(first)
	detached := calendar.Event{ID: "s/RID=1", Title: "moved", IsDetached: true, StartDate: third, EndDate: third.Add(time.Hour), OccurrenceDate: &third}
	single := calendar.Event{ID: "one", Title: "single", StartDate: first, EndDate: first.Add(time.Hour)}

	var looked []string
	lookup := func(id string) (*calendar.Event, error) {
		looked = append(looked, id)
		if id != "s" {
			return nil, errors.New("not found")
		}
		m := master
		return &m, nil
	}

	got, err := ResolveSeriesMasters([]calendar.Event{occ(second), single, detached, occ(third)}, lookup)
	if err != nil {
		t.Fatalf("ResolveSeriesMasters: %v", err)
	}
	if len(looked) != 1 || looked[0] != "s" {
		t.Errorf("lookups = %v, want [s]", looked)
	}
	if len(got) != 3 {
		t.Fatalf("got %d events, want 3: %+v", len(got), got)
	}
	if !got[0].StartDate.Equal(first) {
		t.Errorf("series start = %v, want master start %v", got[0].StartDate, first)
	}
	if got[1].ID != "one" || got[2].ID != "s/RID=1" {
		t.Errorf("order = %s, %s; want one, s/RID=1", got[1].ID, got[2].ID)
	}

	out := exportICS(t, got)
	if !strings.Contains(out, "DTSTART:20300114T090000Z\n") {
		t.Errorf("master DTSTART not the series start:\n%s", out)
	}
}

func TestResolveSeriesMastersErrors(t *testing.T) {
	s := time.Date(2030, 1, 14, 9, 0, 0, 0, time.UTC)
	e := calendar.Event{ID: "s", Title: "w", Recurring: true, StartDate: s, EndDate: s.Add(time.Hour)}
	errLookup := errors.New("boom")
	tests := []struct {
		name   string
		lookup func(string) (*calendar.Event, error)
		is     error
	}{
		{"lookup fails", func(string) (*calendar.Event, error) { return nil, errLookup }, errLookup},
		{"different event", func(string) (*calendar.Event, error) { return &calendar.Event{ID: "other"}, nil }, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolveSeriesMasters([]calendar.Event{e}, tt.lookup)
			if err == nil {
				t.Fatalf("ResolveSeriesMasters = %+v, want error", got)
			}
			if tt.is != nil && !errors.Is(err, tt.is) {
				t.Errorf("error = %v, want wrapping %v", err, tt.is)
			}
		})
	}
}
