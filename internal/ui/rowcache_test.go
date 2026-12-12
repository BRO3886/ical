package ui

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/BRO3886/go-eventkit/calendar"
)

func TestRowCacheSessionKey(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"none", nil, ""},
		{"tmux pane", map[string]string{"TMUX_PANE": "%3"}, "TMUX_PANE=%3"},
		{"terminal session", map[string]string{"TERM_SESSION_ID": "w0t1p0:ABC"}, "TERM_SESSION_ID=w0t1p0:ABC"},
		{"claude session beats tmux pane", map[string]string{"TMUX_PANE": "%3", "CLAUDE_CODE_SESSION_ID": "s1"}, "CLAUDE_CODE_SESSION_ID=s1"},
		{"explicit override beats everything", map[string]string{"ICAL_SESSION": "mine", "CLAUDE_CODE_SESSION_ID": "s1"}, "ICAL_SESSION=mine"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rowCacheSessionKey(func(k string) string { return tt.env[k] })
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRowCachePath(t *testing.T) {
	home := "/home/u"
	if got, want := rowCachePath(home, ""), filepath.Join(home, ".ical-last-list"); got != want {
		t.Errorf("no session: got %q, want legacy %q", got, want)
	}
	a := rowCachePath(home, "TMUX_PANE=%1")
	b := rowCachePath(home, "TMUX_PANE=%2")
	if a == b {
		t.Errorf("different sessions share a cache file: %q", a)
	}
	if a != rowCachePath(home, "TMUX_PANE=%1") {
		t.Error("session cache path is not stable")
	}
	if filepath.Dir(a) != filepath.Join(home, ".cache", "ical", "rows") {
		t.Errorf("unexpected cache dir %q", filepath.Dir(a))
	}
}

// Two sessions listing different events must each resolve row 1 to their own.
func TestRowNumbersAreScopedPerSession(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, k := range rowCacheEnvKeys {
		t.Setenv(k, "")
	}

	t.Setenv("TMUX_PANE", "%1")
	if err := SaveLastList([]calendar.Event{{ID: "pane-one"}}); err != nil {
		t.Fatalf("SaveLastList: %v", err)
	}
	t.Setenv("TMUX_PANE", "%2")
	if err := SaveLastList([]calendar.Event{{ID: "pane-two"}}); err != nil {
		t.Fatalf("SaveLastList: %v", err)
	}

	if got := LookupRowNumber(1); got != "pane-two" {
		t.Errorf("pane 2 row 1 = %q, want pane-two", got)
	}
	t.Setenv("TMUX_PANE", "%1")
	if got := LookupRowNumber(1); got != "pane-one" {
		t.Errorf("pane 1 row 1 = %q, want pane-one", got)
	}
}

// A failed write must not leave an older listing behind for row numbers to
// resolve against.
func TestSaveRowsFailureRemovesStaleCache(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rows", "session")
	if err := saveRows(path, []string{"old-listing"}, writeRowCache); err != nil {
		t.Fatalf("saveRows: %v", err)
	}
	errDisk := errors.New("disk full")
	err := saveRows(path, []string{"new-listing"}, func(string, []byte) error { return errDisk })
	if !errors.Is(err, errDisk) {
		t.Fatalf("saveRows error = %v, want %v", err, errDisk)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("stale cache still present (stat err = %v)", err)
	}
}

func TestWriteRowCacheReplacesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rows", "session")
	for _, want := range []string{"first\n", "second\n"} {
		if err := writeRowCache(path, []byte(want)); err != nil {
			t.Fatalf("writeRowCache: %v", err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading cache: %v", err)
		}
		if string(got) != want {
			t.Errorf("cache = %q, want %q", got, want)
		}
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("reading dir: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("dir has %d entries, want only the cache file", len(entries))
	}
}
