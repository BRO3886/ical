---
title: "Architecture"
description: "How ical works under the hood — native EventKit bindings via cgo, Go project structure, and key design decisions."
keywords: ["ical architecture", "EventKit Go bindings", "go-eventkit cgo", "macOS Calendar Go library", "EventKit CLI internals"]
weight: 4
---

## Overview

ical is a native macOS CLI that manages Calendar events through [go-eventkit](https://github.com/BRO3886/go-eventkit), a Go library providing direct EventKit bindings via cgo. This gives ical near-native performance — roughly 3000x faster than AppleScript-based alternatives.

The entire application compiles to a single binary with no runtime dependencies beyond macOS itself.

## How It Works

```
User → ical CLI (Cobra) → go-eventkit → EventKit (Objective-C via cgo) → Calendar.app store
```

1. The user invokes a command via the Cobra CLI framework
2. Commands call functions in the `go-eventkit/calendar` package
3. go-eventkit uses cgo to call EventKit's Objective-C APIs directly
4. EventKit reads from and writes to the same store that Calendar.app uses

There is no IPC, no subprocess spawning, and no Apple Events bridge. The Go binary links against EventKit at compile time.

## Project Structure

```
ical/
├── cmd/ical/
│   ├── main.go                  # Entry point (macOS check, version injection)
│   └── commands/                # One file per Cobra command
│       ├── root.go              # Root command + global flags (--output, --no-color)
│       ├── calendars.go         # Calendar CRUD (list/create/update/delete)
│       ├── list.go              # List events (date range, filters)
│       ├── show.go              # Show single event detail
│       ├── add.go               # Create event (flags + interactive -i)
│       ├── update.go            # Update event (flags + interactive -i)
│       ├── delete.go            # Delete event + pickEvent() helper
│       ├── helpers.go           # Shared helpers
│       ├── availability.go      # Free/busy availability parsing
│       ├── eventflags.go        # Shared all-day end/duration flag helpers
│       ├── occurrence.go        # Recurring occurrence resolution & writes
│       ├── today.go             # Shortcut: today's events
│       ├── upcoming.go          # Next N days
│       ├── search.go            # Search events
│       ├── join.go              # Open conference link of current/next event
│       ├── rsvp.go              # Respond to event invitations
│       ├── free.go              # Free/busy availability lookup
│       ├── inbox.go             # List pending event invitations
│       ├── export.go            # Export events (JSON/CSV/ICS)
│       ├── import.go            # Import events (JSON/CSV/ICS)
│       └── skills.go            # AI agent skill management
├── internal/
│   ├── ui/                      # Output formatting (table/json/plain)
│   │   ├── output.go
│   │   ├── notices.go
│   │   └── rowcache.go          # Per-session row number cache
│   ├── export/                  # Import/export logic
│   │   ├── json.go
│   │   ├── csv.go
│   │   └── ics.go
│   ├── skills/                  # Agent skill install/uninstall logic
│   │   └── skills.go
│   └── update/                  # Background update check
│       └── check.go
├── skills/ical-cli/             # Embedded agent skill (baked into binary)
│   ├── SKILL.md
│   └── references/
├── skills.go                    # go:embed for skills directory
├── Makefile
└── go.mod
```

## Key Dependencies

| Package                        | Purpose                              |
|--------------------------------|--------------------------------------|
| `github.com/BRO3886/go-eventkit` | Native EventKit bindings (cgo) + shared dateparser |
| `github.com/spf13/cobra`      | CLI framework                        |
| `github.com/olekukonko/tablewriter` | Table output formatting         |
| `github.com/fatih/color`       | Terminal colors                     |
| `github.com/charmbracelet/huh` | Interactive forms and select menus  |

## Design Decisions

### Row Numbers Instead of Short IDs

Calendar event identifiers in EventKit share a common prefix per calendar — the UUID before the `:` separator is the calendar ID, not the event ID. This makes short ID prefixes useless for disambiguation when events belong to the same calendar.

Instead, ical uses sequential row numbers (`#1`, `#2`, ...) displayed in table output. These numbers are cached per session under `~/.cache/ical/rows/` so subsequent commands like `ical show 2` or `ical delete 1` can reference events from the last listing in the same terminal. A session is identified by the first of `ICAL_SESSION`, `CLAUDE_CODE_SESSION_ID`, `TMUX_PANE`, `WEZTERM_PANE`, `KITTY_WINDOW_ID`, `ITERM_SESSION_ID` or `TERM_SESSION_ID` that is set, so parallel terminals or agents never act on each other's rows. With none set, ical falls back to the shared `~/.ical-last-list`.

### Three Event Selection Methods

1. **Interactive picker** — No arguments triggers a searchable list powered by `charmbracelet/huh`
2. **Row number** — Numeric argument maps to cached row from last listing
3. **Event ID** — `--id` requires an exact full identifier. Positional prefixes must match one event within the one-year-before/after search window.

Create/update summaries print full IDs. Cached rows and picker selections use checked exact lookup; a stale cached row returns an error without selecting another event. go-eventkit v0.16.0+ also requires exact IDs for lookup and mutation.

### End-of-Day Bumping

When `--to` resolves to midnight (00:00:00), ical bumps it to 23:59:59 so that `--to "feb 12"` includes all events on February 12. Without this, midnight would exclude the entire day.

### Embedded Agent Skills

ical embeds its own [agent skill](https://agentskills.io) files into the binary via `go:embed`. `ical skills install` writes the embedded files to `~/.claude/skills/ical-cli/`, `~/.openclaw/skills/ical-cli/`, or `~/.agents/skills/ical-cli/`. This ensures the skill documentation always matches the binary version — no separate download or version mismatch possible.

`--agent codex` and `--agent others` share one copy in `~/.agents/skills/ical-cli/`. Reinstalling replaces the entire directory. Uninstalling removes it for both. Status and update checks use only the shared copy for these agents.

`--agent codex` requires confirmation before replacing or removing an existing shared copy. Scripts can use `--agent others` for these operations. Uninstall reports any remaining copy at `~/.codex/skills/ical-cli/`, even with `--agent all`. Move only a separate old directory, never a link.

A `.ical-version` file is written alongside the skill files to track which binary version installed them. When the binary is updated, `ical skills status` reports the mismatch, and any ordinary command prints a staleness notice.

### Post-Run Notices

Two notices can follow a command: a newer release exists, or the installed agent skills are older than the binary. Both go to **stderr**, never stdout.

One predicate gates both notices and the update check itself, so they cannot drift apart. Notices are skipped when:

- `ICAL_NO_UPDATE_CHECK` is set
- the binary is a dev build
- `--output json` is used
- the command is in the `version`, `completion`, or `skills` group
- stderr is not a terminal

The terminal test is on stderr because that is where notices go. `ical list > events.json` keeps its notices; `ical list 2> run.log` does not.

The check runs in a background goroutine: non-blocking, 2-second timeout, cached to `~/.cache/ical/update-check` for 24 hours.

The command layer collects notice data and resolves executable symlinks. A path ending
in `Cellar/ical/<version>/bin/ical` selects `brew upgrade ical`, including custom
Homebrew prefixes. Other paths retain the curl installer instruction. Detection does
not run Homebrew or search PATH. `internal/ui.PrintNotices` only renders the data.

### ICS Import

ICS import resolves `TZID` values with the system time zone database. UTC values
with a `Z` suffix remain UTC; floating date-times use the local system zone.
All-day `DATE` values are read as local calendar days. During a daylight saving overlap, the first occurrence
is used; during a gap, the offset before the gap is used, as RFC 5545 requires.
Custom `VTIMEZONE` definitions are not interpreted and do not override system zones.
Unknown zone identifiers fail parsing before any events are created.

Without `--no-alert`, imported alarms and calendar defaults can apply.
`--no-alert` removes imported alarms and suppresses calendar defaults for JSON,
CSV, and ICS imports.

### UTC to Local Conversion

EventKit returns all times in UTC. ical converts them to local time using the event's timezone (or the system timezone) for display. JSON output preserves ISO 8601 timestamps.

## Limitations

These constraints come from EventKit, account capabilities, or the CLI:

- **Attendees can be invited but not removed** — `ical add --invite` and `ical update --invite` add attendees (and send invitations); there is no way to remove an attendee or change the organizer through the CLI
- **Free/busy needs Exchange or Google Workspace** — iCloud accounts do not support availability lookups, so `ical free` cannot resolve iCloud addresses
- **Subscribed calendars are read-only** — Cannot create or modify events in subscribed calendars
- **Birthday calendars are read-only** — The Birthdays calendar is auto-generated
- **macOS only** — EventKit is an Apple framework; ical exits gracefully on other platforms
- **Date ranges required** — EventKit requires bounded queries; ical does not support unbounded event fetches
