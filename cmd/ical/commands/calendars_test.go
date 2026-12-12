package commands

import (
	"errors"
	"strings"
	"testing"

	"github.com/BRO3886/go-eventkit/calendar"
)

func TestResolveCalendar(t *testing.T) {
	cals := []calendar.Calendar{
		{ID: "A-1", Title: "Fixture calendar", Source: "iCloud"},
		{ID: "B-2", Title: "FIXTURE CALENDAR", Source: "Google"},
		{ID: "C-3", Title: "Twin", Source: "iCloud"},
		{ID: "D-4", Title: "Twin", Source: "iCloud"},
		{ID: "E-5", Title: "Unique", Source: "iCloud"},
		{ID: "F-6", Title: "Holidays", Source: "Google", ReadOnly: true},
	}

	tests := []struct {
		name     string
		title    string
		id       string
		wantID   string
		wantErr  error
		wantText []string
	}{
		{name: "unique title", title: "Unique", wantID: "E-5"},
		{name: "unique title, other case", title: "uNiQuE", wantID: "E-5"},
		{name: "case-only difference across sources", title: "Fixture calendar", wantErr: errAmbiguousCalendar, wantText: []string{"A-1", "B-2", "iCloud", "Google", "--id"}},
		{name: "identical titles in one source", title: "Twin", wantErr: errAmbiguousCalendar, wantText: []string{"C-3", "D-4"}},
		{name: "exact ID", id: "B-2", wantID: "B-2"},
		{name: "exact ID is case-sensitive", id: "b-2", wantErr: calendar.ErrNotFound},
		{name: "exact ID of an ambiguous title", id: "D-4", wantID: "D-4"},
		{name: "missing title", title: "Nope", wantErr: calendar.ErrNotFound},
		{name: "missing ID", id: "Z-9", wantErr: calendar.ErrNotFound},
		{name: "read-only by title", title: "Holidays", wantErr: calendar.ErrImmutable},
		{name: "read-only by ID", id: "F-6", wantErr: calendar.ErrImmutable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveCalendar(cals, tt.title, tt.id)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("resolveCalendar error = %v, want %v", err, tt.wantErr)
				}
				if got != nil {
					t.Errorf("resolveCalendar returned %s alongside an error", got.ID)
				}
				for _, s := range tt.wantText {
					if !strings.Contains(err.Error(), s) {
						t.Errorf("error %q does not mention %q", err, s)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveCalendar: %v", err)
			}
			if got.ID != tt.wantID {
				t.Errorf("resolveCalendar = %s, want %s", got.ID, tt.wantID)
			}
		})
	}
}

func TestCheckCalendarID(t *testing.T) {
	if err := checkCalendarID("A-1", &calendar.Calendar{ID: "A-1"}); err != nil {
		t.Errorf("matching ID: %v", err)
	}
	if err := checkCalendarID("A-1", &calendar.Calendar{ID: "B-2"}); err == nil {
		t.Error("mismatched ID: want error")
	}
	if err := checkCalendarID("A-1", nil); err == nil {
		t.Error("nil calendar: want error")
	}
}
