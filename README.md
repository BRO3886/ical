# ical — CLI for Apple Calendar

`ical` is a fast, native macOS Calendar CLI built on [go-eventkit](https://github.com/BRO3886/go-eventkit).

Full CRUD for calendar events, natural language dates, recurrence support, invitations and free/busy, JSON/CSV/ICS import/export, and AI agent skills — all via EventKit (3000x faster than AppleScript).

**Docs:** [ical.sidv.dev](https://ical.sidv.dev) | **LLM docs:** [ical.sidv.dev/llms.txt](https://ical.sidv.dev/llms.txt)

## Install

### Homebrew (recommended)

```bash
brew tap BRO3886/tap
brew install ical
```

Update later with `brew upgrade ical`.

**Quick install script:**

```bash
curl -fsSL https://ical.sidv.dev/install | bash
```

Update Homebrew installations with `brew upgrade ical`. The update notice detects
the running binary through its resolved Cellar path. Other installations receive
the curl installer instruction.

**Via Go:**

```bash
go install github.com/BRO3886/ical/cmd/ical@latest
```

> Requires Go 1.24.5+ and Xcode Command Line Tools (`xcode-select --install`).

**Manual download:**

Apple Silicon:
```bash
curl -sSL https://github.com/BRO3886/ical/releases/latest/download/ical-darwin-arm64.tar.gz | tar xzf -
sudo mv ical /usr/local/bin/
```

Intel:
```bash
curl -sSL https://github.com/BRO3886/ical/releases/latest/download/ical-darwin-amd64.tar.gz | tar xzf -
sudo mv ical /usr/local/bin/
```

**Build from source:**

```bash
git clone https://github.com/BRO3886/ical.git
cd ical
make build
# Binary at ./bin/ical
```

> **Requires macOS 13 or later** (prebuilt v0.14.0 binaries need macOS 26; later releases target 13). Uses cgo + EventKit. On first run, macOS will prompt for Calendar access.

## Quick Start

```bash
# Today's agenda
ical today

# Next 7 days
ical upcoming

# Next 30 days, excluding noisy calendars
ical upcoming -d 30 --exclude-calendar Birthdays --exclude-calendar "US Holidays"

# List events in a date range
ical list -f "next monday" -t "next friday"

# Search events
ical search "standup" -c Work

# Show event details (interactive picker)
ical show

# Show by row number from last listing
ical show 2

# Create an event
ical add "Team Standup" -s "tomorrow 9am" -e "tomorrow 9:30am" -c Work

# Create interactively
ical add -i

# Delete an event (interactive picker)
ical delete
```

## Commands

| Command                          | Description                                       |
| -------------------------------- | ------------------------------------------------- |
| `ical calendars`                  | List all calendars                                |
| `ical calendars create [title]`   | Create a new calendar                             |
| `ical calendars update [name]`    | Update a calendar (rename, recolor)               |
| `ical calendars delete [name]`    | Delete a calendar and all its events              |
| `ical list`                       | List events in a date range                       |
| `ical today`                      | Today's events                                    |
| `ical upcoming`                   | Events in next N days                             |
| `ical show [# or id]`            | Show event details (interactive picker if no arg) |
| `ical add [title]`               | Create an event (`-i` for interactive)            |
| `ical update [# or id]`          | Update an event (`-i` for interactive)            |
| `ical delete [# or id...]`       | Delete one or more events (interactive picker if no arg) |
| `ical search [query]`            | Search events                                     |
| `ical join [# or id]`            | Open the conference link of the current/next event |
| `ical rsvp [status] [# or id]`   | Respond to an invitation (accepted/declined/tentative) |
| `ical free [email...]`           | Free/busy availability lookup (Exchange/Workspace only) |
| `ical inbox`                      | List pending event invitations                    |
| `ical export`                     | Export events (JSON/CSV/ICS)                      |
| `ical import [file]`             | Import events (JSON/CSV/ICS)                      |
| `ical skills install`             | Install AI agent skill (Claude Code / Codex / OpenClaw) |
| `ical skills uninstall`           | Remove AI agent skill                             |
| `ical skills status`              | Show skill installation status                    |
| `ical version`                    | Show version info                                 |
| `ical completion`                 | Generate shell completions                        |

## Global Flags

| Flag         | Short | Default | Description                                     |
| ------------ | ----- | ------- | ----------------------------------------------- |
| `--output`   | `-o`  | `table` | Output format: `table`, `json`, `plain`         |
| `--no-color` |       | `false` | Disable color output (also respects `NO_COLOR`) |

## Natural Language Dates

All date flags accept natural language:

| Input                            | Resolves to                          |
| -------------------------------- | ------------------------------------ |
| `today`, `tomorrow`, `yesterday` | Relative dates                       |
| `next monday`, `next friday`     | Next occurrence of weekday           |
| `next week`, `next month`        | Next week Monday / 1st of next month |
| `in 3 hours`, `in 30 minutes`    | Relative time                        |
| `in 5 days`, `in 2 weeks`        | Relative days                        |
| `3pm`, `15:00`, `3:30pm`         | Time today                           |
| `friday 2pm`                     | Next Friday at 2pm                   |
| `mar 15`, `march 15`             | Month + day this year                |
| `2026-03-15 14:00`               | ISO 8601 datetime                    |
| `eod`                            | Today 5:00 PM                        |
| `eow`                            | Friday 5:00 PM                       |
| `this week`                      | Sunday 11:59 PM                      |
| `2 hours ago`, `5 days ago`      | Past relative                        |

## Managing Calendars

```bash
# List all calendars (see sources, types, colors)
ical calendars

# Create a new calendar
ical calendars create "Projects" --source iCloud --color "#FF6961"

# Create interactively (pick source from dropdown)
ical calendars create -i

# Rename a calendar
ical calendars update "Projects" --title "Archived"

# Change calendar color
ical calendars update "Projects" --color "#42D692"

# Update interactively
ical calendars update -i

# Delete a calendar (with confirmation)
ical calendars delete "Projects"

# Delete without confirmation
ical calendars delete "Projects" -f

# Target an exact calendar when several share a name
ical calendars delete --id "<calendar-id>" -f
```

A calendar name must match exactly one calendar. When several calendars share the name (for example, in different accounts), `update` and `delete` refuse, list each match with its source and ID, and ask for `--id`.

## Event Listing

```bash
# Filter by calendar
ical list -c Work -f today -t "in 7 days"

# Filter by multiple calendars
ical list -c Work -c Personal -f today -t "in 7 days"

# Exclude calendars
ical upcoming --exclude-calendar Birthdays --exclude-calendar "Holidays in India"

# Filter by attendee or organizer (case-insensitive substring match)
ical list -f today -t "in 14 days" --attendee alice

# Hide recurring events — focus on one-off meetings
ical upcoming -d 7 --no-recurring

# Search with date range
ical search "meeting" -f "1 month ago" -t "in 1 month"

# Sort by title
ical list -f today -t "next friday" --sort title

# Limit results
ical upcoming -d 30 -n 10

# JSON output for scripting
ical today -o json | jq '.[].title'

# Plain output for grep
ical today -o plain | grep "standup"
```

## Creating Events

```bash
# Quick event
ical add "Team Standup" -s "tomorrow 9am" -e "tomorrow 9:30am" -c Work

# All-day event
ical add "Company Holiday" -s 2026-03-15 --all-day -c Work

# Multi-day all-day event: --end is the last day (Fri–Sun)
ical add "Show Weekend" -s 2026-12-11 -e 2026-12-13 --all-day

# With location and alerts
# Passing any --alert gives the event exactly those alerts — the calendar's
# default alerts are not merged in. Omit --alert to inherit the default,
# or pass --no-alert for zero alerts.
ical add "Dinner" -s "friday 7pm" -e "friday 9pm" \
  -l "The Restaurant, 123 Main St" --alert 1h --alert 15m

# Suppress the calendar's default alerts (e.g. for mirrored busy blocks)
ical add "Busy block" -s "tomorrow 9am" -e "tomorrow 10am" --no-alert

# Recurring event
ical add "Weekly Sync" -s "next monday 10am" -e "next monday 11am" \
  --repeat weekly --repeat-days mon -c Work

# Recurring with end date
ical add "Daily Standup" -s "tomorrow 9am" -e "tomorrow 9:15am" \
  --repeat daily --repeat-until "2026-12-31" -c Work

# With timezone
ical add "NYC Meeting" -s "tomorrow 2pm" -e "tomorrow 3pm" \
  --timezone "America/New_York" -c Work
```

> **Behavior change:** `ical add --all-day --end` is now the **last day** of the event, inclusive, the same as `ical update --end` and `list --to`. `--start 2026-12-11 --end 2026-12-13` covers Fri–Sun. Before, `add` treated `--end` as exclusive, so scripts that passed the day after the last day now get one extra day. Without `--end`, an all-day event covers its start day.

## Updating Events

```bash
# Interactive picker + guided form
ical update -i

# Update by row number from last listing
ical update 2 --title "New Title"

# Reschedule
ical update 3 -s "tomorrow 2pm" -e "tomorrow 3pm"

# Update future occurrences of recurring event
ical update 1 --span future --title "New Series Name"

# Update a specific recurring occurrence by exact ID
ical update --id "<event-id>" --occurrence 2026-06-15 --title "Moved 1:1"

# Output the created/updated event as JSON (for scripts)
ical add "Sync" -s "tomorrow 10am" -o json
ical update 2 --title "New Title" -o json

# Add guests to an existing event
ical update 2 --invite "Eva <eva@example.com>" --invite bob@example.com
```

`update --invite` adds guests without replacing existing attendees. The calendar account sends invitations on save. It uses the same macOS support check as `add --invite` and cannot be combined with `-i`. Attendee removal is not supported.

## Deleting Events

```bash
# Interactive picker with confirmation
ical delete

# Delete by row number
ical delete 3

# Skip confirmation
ical delete 3 -f

# Batch delete multiple events
ical delete 1 2 3 --force

# Delete this and future occurrences
ical delete 2 --span future

# Delete the entire recurring series
ical delete 2 --span all
```

## Invitations & Availability

Invite people to events, respond to invitations, look up free/busy, and join meetings — all from the terminal.

```bash
# Invite attendees when creating an event (sends invitations on save)
ical add "Design review" --start "tomorrow 3pm" --calendar Work \
  --invite alice@example.com --invite "Bob <bob@example.com>"

# Add travel time before an event
ical add "Client visit" --start "friday 2pm" --travel 45m

# Set how an event shows on free/busy ("Show As")
ical add "Anniversary" --start "oct 15" --all-day --availability free
ical update 2 --availability busy

# Respond to an invitation
ical rsvp accepted 3          # accept the event at row 3
ical rsvp declined <id>       # decline by event ID
ical rsvp tentative           # no event arg → interactive picker

# Look up when people are free or busy
ical free alice@example.com bob@example.com --from "monday 9am" --to "monday 6pm"

# List invitations awaiting your response
ical inbox

# Open the conference link of the current or next meeting
ical join                     # opens it in the browser
ical join --print             # just the URL (pipe-friendly)
```

> **Note:** Inviting attendees makes the calendar account send a real invitation email on save — there is no dry-run. The organizer (you) is added automatically. Free/busy lookup (`ical free`) requires an Exchange or Google Workspace account; **iCloud does not support availability lookups**.

## Export & Import

```bash
# Export to JSON
ical export -f 2026-01-01 -t 2026-12-31 --format json > events.json

# Export to CSV
ical export -c Work --format csv --output-file work-events.csv

# Export to ICS (RFC 5545)
ical export --format ics --output-file calendar.ics

# Import from JSON
ical import events.json

# Import to specific calendar
ical import events.csv -c Personal

# Import ICS without alerts or calendar default alarms
ical import calendar.ics -c Personal --no-alert

# Dry run (preview without creating)
ical import events.json --dry-run
```

ICS export writes all-day events as local calendar dates with an exclusive
`DTEND`. Each recurring series is written once, as the series master with its
`RRULE` and its real first date, even when that date falls before `--from`.
An occurrence edited on its own becomes a separate `VEVENT` with a
`RECURRENCE-ID`. `ical import` does not apply `RECURRENCE-ID`, so importing
such a file adds the edited occurrence as a standalone event beside the series.

ICS import resolves `TZID` values such as `America/New_York` with the system
time zone database. It preserves the event time zone and applies daylight saving
time for the event date. Times with a `Z` suffix remain UTC. Times without a
`TZID` or `Z` suffix use the local system time zone. All-day `DATE` values are read as local calendar days.
Custom `VTIMEZONE` definitions are not interpreted; unknown zone identifiers
return an error before any events are created. An embedded definition does not
override the system rules for a known identifier.

By default, import retains file alarms and permits calendar default alarms.
`--no-alert` suppresses both types of alarm for JSON, CSV, and ICS imports.

## Event Selection

Events can be selected in three ways:

1. **Interactive picker** (no argument): `ical show`, `ical delete`, `ical update` — presents a searchable list
2. **Row number** from the last listing: `ical show 2` picks event #2 from the last `ical ls`/`ical today` output
3. **Full or partial event ID**: `ical show 577B8983-DF44-4665-...` — for scripting and automation

```bash
# List events (shows row numbers)
ical ls
#  #  TIME             TITLE          CALENDAR
#  1  10:00 - 11:00    Standup        Work
#  2  14:00 - 15:00    1:1 with Bob   Work

# Then reference by number
ical show 2
ical update 2 -i
ical delete 1
```

- **Event IDs:** Create and update summaries print the full ID (and `-o json` prints the full event JSON). Use `--id "<full ID>"` for exact lookup in scripts, plus `--occurrence <date>` on `show`/`update`/`delete` when targeting a specific occurrence of a recurring series. Positional prefixes must match only one event. Stale cached row numbers return an error.
- **JSON output** (`-o json`): List, show, add, and update outputs include the full event ID for scripting

## Interactive Mode

The `-i` flag on `add` and `update` launches a guided form for step-by-step event creation or editing:

```bash
# Create event interactively (guided form)
ical add -i

# Update event interactively (pick event, then edit fields)
ical update -i

# Pick an event interactively (no argument triggers a searchable picker)
ical show
ical delete
```

Interactive mode uses [charmbracelet/huh](https://github.com/charmbracelet/huh) forms with the Catppuccin theme. The event picker provides a searchable list of upcoming events for quick selection.

## AI Agent Skills

ical ships with an embedded [agent skill](https://agentskills.io) that teaches AI coding agents (Claude Code, Codex CLI, OpenClaw, GitHub Copilot, Cursor, Windsurf, Augment) how to use it effectively. The skill files contain the same documentation published at [ical.sidv.dev/docs](https://ical.sidv.dev/docs).

```bash
# Preview what would be installed (no files written)
ical skills install --dry-run

# Install the skill (interactive — pick which agents, then confirm)
ical skills install

# Install for a specific agent
ical skills install --agent claude    # → ~/.claude/skills/ical-cli/
ical skills install --agent codex     # → ~/.agents/skills/ical-cli/
ical skills install --agent openclaw  # → ~/.openclaw/skills/ical-cli/
ical skills install --agent others    # → ~/.agents/skills/ical-cli/
ical skills install --agent all       # All agents

# Check installation status
ical skills status

# Remove the skill
ical skills uninstall
```

`--agent codex` and `--agent others` share one copy of the skill. Reinstalling replaces it for everyone. Uninstalling removes it for everyone. `--agent codex` asks before either change. In scripts, use `--agent others` to replace or remove an existing shared copy.

If `~/.agents/skills/ical-cli/` links to `~/.codex/skills/ical-cli/` or both paths name the same directory, leave both paths intact. Otherwise, if you have an old Codex copy:

1. Back up any local edits. Reinstalling replaces the entire shared directory.
2. If the shared copy is missing, run `ical skills install --agent codex`.
3. Check that Codex loads the skill from `~/.agents/skills/ical-cli/`.
4. Move the old copy outside all skill directories only if it is a separate directory, not a link.

After updating ical, run `ical skills install` to update the skill files. ical will show a notice if installed skills are outdated.

## Shell Completions

```bash
# Bash
ical completion bash > /usr/local/etc/bash_completion.d/ical

# Zsh
ical completion zsh > "${fpath[1]}/_ical"

# Fish
ical completion fish > ~/.config/fish/completions/ical.fish
```

## Architecture

Built on [go-eventkit](https://github.com/BRO3886/go-eventkit) — native EventKit bindings via cgo. No AppleScript, no subprocesses. Single binary.

```
ical/
├── cmd/ical/
│   ├── main.go              # Entry point
│   └── commands/             # Cobra commands (one per file)
├── internal/
│   ├── ui/                   # Output formatting (table/json/plain)
│   ├── export/               # JSON/CSV/ICS import/export
│   ├── skills/               # Agent skill install/uninstall logic
│   └── update/               # Background update check
├── skills/ical-cli/          # Embedded agent skill (baked into binary)
├── Makefile
└── go.mod
```

## FAQ

**What is ical?** ical is an open-source command-line interface for macOS Calendar, written in Go. It creates, lists, updates, deletes, searches, and exports events directly from the terminal through Apple's EventKit framework.

**How do I install ical?** Run `brew tap BRO3886/tap && brew install ical`, or `curl -fsSL https://ical.sidv.dev/install | bash`, or `go install github.com/BRO3886/ical/cmd/ical@latest`.

**Does ical work with iCloud calendars?** Yes. ical accesses everything synced to your local macOS Calendar store, including iCloud, local, Exchange, and Google accounts configured in Calendar.app.

**Why is ical faster than AppleScript?** ical calls EventKit in process through go-eventkit, avoiding Apple Event IPC. That makes reads and writes roughly 3000x faster than AppleScript for large calendars.

**Can I use ical in scripts and with AI agents?** Yes. Every command supports `-o json` and `-o plain`, export supports JSON, CSV, and ICS, and `ical skills install` adds the embedded skill for Claude Code, Codex CLI, and OpenClaw.

**What macOS versions are supported?** macOS 13 or later. Prebuilt v0.14.0 binaries need macOS 26; later releases target macOS 13.

## Documentation

Full documentation is available at [ical.sidv.dev](https://ical.sidv.dev). For machine-readable docs, see [llms.txt](https://ical.sidv.dev/llms.txt) and [llms-full.txt](https://ical.sidv.dev/llms-full.txt).

## License

[MIT](LICENSE)
