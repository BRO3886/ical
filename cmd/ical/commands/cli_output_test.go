package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BRO3886/go-eventkit/calendar"
)

// resetRootAfterError undoes what a failed Execute leaves behind. PersistentPostRun
// does not run when RunE fails, so the update-check result PersistentPreRun sent
// stays in the buffered channel and the next Execute in this process would block
// sending another.
func resetRootAfterError() {
	rootCmd.SetOut(nil)
	rootCmd.SetErr(nil)
	rootCmd.SetArgs(nil)
	rootCmd.SilenceUsage = false
	importCmd.SilenceUsage = false
	select {
	case <-updateResultCh:
	default:
	}
}

func TestRunErrorOmitsUsage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "events.txt")
	if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	t.Cleanup(resetRootAfterError)

	rootCmd.SetArgs([]string{"import", path})
	if err := rootCmd.Execute(); err == nil {
		t.Fatal("import of a .txt file succeeded, want an unsupported-format error")
	}
	if !strings.Contains(out.String(), "unsupported file format") {
		t.Errorf("output %q does not contain the error", out.String())
	}
	if strings.Contains(out.String(), "Usage:") {
		t.Errorf("a runtime error printed usage:\n%s", out.String())
	}
}

func TestArgErrorKeepsUsage(t *testing.T) {
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	t.Cleanup(resetRootAfterError)

	rootCmd.SetArgs([]string{"import"})
	if err := rootCmd.Execute(); err == nil {
		t.Fatal("import with no file succeeded, want an argument error")
	}
	if !strings.Contains(out.String(), "Usage:") {
		t.Errorf("an argument error did not print usage:\n%s", out.String())
	}
}

func TestDryRunLineUsesLocalTime(t *testing.T) {
	orig := time.Local
	time.Local = time.FixedZone("IST", 5*3600+1800)
	t.Cleanup(func() { time.Local = orig })

	in := calendar.CreateEventInput{
		Title:     "Standup",
		StartDate: time.Date(2030, 1, 14, 3, 30, 0, 0, time.UTC),
		EndDate:   time.Date(2030, 1, 14, 4, 30, 0, 0, time.UTC),
		Calendar:  "Work",
	}
	got := dryRunLine(in)
	want := "  - Standup (Jan 14 09:00 - Jan 14 10:00) [Work]"
	if got != want {
		t.Errorf("dryRunLine = %q, want %q", got, want)
	}
}

func TestIsInteractiveFile(t *testing.T) {
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()
	if isInteractiveFile(devNull) {
		t.Errorf("isInteractiveFile(%s) = true, want false: it is a character device but not a terminal", os.DevNull)
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if isInteractiveFile(r) {
		t.Error("isInteractiveFile(pipe) = true, want false")
	}
}
