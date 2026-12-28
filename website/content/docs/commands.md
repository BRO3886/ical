---
title: "Commands"
description: "Complete reference for every ical command, flag, and option. Covers list, add, update, delete, search, export, import, and calendar management."
keywords: ["ical commands", "macOS Calendar CLI commands", "ical list events", "ical add event", "calendar CLI reference", "ical flags options", "Claude Code calendar skill", "Codex CLI calendar skill", "OpenClaw calendar"]
weight: 2
---

## Overview

ical provides commands for managing macOS Calendar events and calendars. Every command that displays data supports `--output` (`-o`) with `table`, `json`, or `plain` formats.

| Command                          | Description                                       |
|----------------------------------|---------------------------------------------------|
| `ical calendars`                  | List all calendars                                |
| `ical calendars create [title]`   | Create a new calendar                             |
| `ical calendars update [name]`    | Update a calendar (rename, recolor)               |
| `ical calendars delete [name]`    | Delete a calendar and all its events              |
| `ical list`                       | List events in a date range                       |
| `ical today`                      | Today's events                                    |
| `ical upcoming`                   | Events in next N days                             |
| `ical show [# or id]`            | Show event details                                |
| `ical add [title]`               | Create an event                                   |
| `ical update [# or id]`          | Update an event                                   |
| `ical delete [# or id]`          | Delete an event                                   |
| `ical search [query]`            | Search events                                     |
| `ical join [# or id]`            | Open the conference link of the current/next event |
| `ical rsvp [status] [# or id]`   | Respond to an invitation (accepted/declined/tentative) |
| `ical free [email...]`           | Free/busy availability lookup (Exchange/Workspace only) |
| `ical inbox`                      | List pending event invitations                    |
| `ical export`                     | Export events (JSON/CSV/ICS)                      |
| `ical import [file]`             | Import events (JSON/CSV/ICS)                      |
| `ical skills install`             | Install AI agent skill (Claude Code / Codex / OpenClaw / others) |
| `ical skills uninstall`           | Remove AI agent skill                             |
| `ical skills status`              | Show skill installation status                    |
| `ical version`                    | Show version info                                 |
| `ical completion`                 | Generate shell completions                        |

## Global Flags

These flags are available on all commands:

| Flag         | Short | Default | Description                                     |
|--------------|-------|---------|--------------------------------------------------|
| `--output`   | `-o`  | `table` | Output format: `table`, `json`, `plain`          |
| `--no-color` |       | `false` | Disable color output (also respects `NO_COLOR`)  |

---

## ical calendars

Manage calendars. Running without a subcommand lists all calendars.

```bash
ical calendars
ical cals
ical calendars -o json
```

Displays the calendar name, source (iCloud, Google, etc.), type, color, and read-only status. Useful for finding the exact calendar name to pass to `-c` and discovering available sources for creating new calendars.

---

### ical calendars create

Create a new calendar. Requires `--source` to specify the account.

```bash
# Create with flags
ical calendars create "Projects" --source iCloud --color "#FF6961"

# Interactive mode
ical calendars create -i
```

#### Flags

| Flag              | Short | Description                                      |
|-------------------|-------|--------------------------------------------------|
| `--title`         | `-T`  | Calendar title                                   |
| `--source`        | `-s`  | Account source — required (e.g., "iCloud")       |
| `--color`         |       | Calendar color (hex, e.g., "#FF6961")            |
| `--interactive`   | `-i`  | Interactive mode with guided prompts             |

Run `ical calendars` to see available sources from existing calendars.

---

### ical calendars update

Update an existing calendar (rename or recolor).

```bash
# Update by name
ical calendars update "Projects" --title "Archived" --color "#8295AF"

# Interactive mode (guided form)
ical calendars update "Projects" -i

# Interactive picker (no argument)
ical calendars update -i

# Exact calendar ID, when a name matches more than one calendar
ical calendars update --id "<calendar-id>" --title "Archived"
```

A calendar name must match exactly one calendar (case-insensitive). Titles can repeat across accounts, so when a name matches several calendars, `update` and `delete` refuse and list each match with its source and ID. Pass `--id <calendar-id>` (from `ical calendars -o json`) to choose one. Read-only calendars are refused before any change.

#### Flags

| Flag              | Short | Description                                  |
|-------------------|-------|----------------------------------------------|
| `--id`            |       | Exact calendar ID (no name matching)         |
| `--title`         | `-T`  | New calendar title                           |
| `--color`         |       | New calendar color (hex, e.g., "#42D692")    |
| `--interactive`   | `-i`  | Interactive mode with guided prompts         |

Subscribed and birthday calendars cannot be updated (immutable).

---

### ical calendars delete

Permanently delete a calendar and all its events.

```bash
# Delete by name (with confirmation)
ical calendars delete "Projects"

# Skip confirmation
ical calendars delete "Projects" --force

# Interactive picker (no argument)
ical calendars delete

# Exact calendar ID
ical calendars delete --id "<calendar-id>" --force
```

The same name rules as `update` apply: an ambiguous name is refused, and `--id` picks one calendar exactly.

#### Flags

| Flag      | Short | Description                |
|-----------|-------|----------------------------|
| `--id`    |       | Exact calendar ID          |
| `--force` | `-f`  | Skip confirmation prompt   |

Subscribed and birthday calendars cannot be deleted (immutable).

---

## ical list

List events within a date range.

```bash
ical list -f "next monday" -t "next friday"
ical list -f today -t "in 7 days" -c Work
```

### Flags

| Flag                  | Short | Description                                    |
|-----------------------|-------|------------------------------------------------|
| `--from`              | `-f`  | Start date (natural language)                  |
| `--to`                | `-t`  | End date (natural language)                    |
| `--calendar`          | `-c`  | Filter by calendar name (repeatable)           |
| `--exclude-calendar`  |       | Exclude calendar (repeatable)                  |
| `--attendee`          | `-a`  | Filter by attendee or organizer name/email     |
| `--no-recurring`      |       | Hide recurring events                          |
| `--limit`             | `-n`  | Maximum number of results                      |
| `--sort`              |       | Sort by: `start`, `end`, `title`, `calendar`   |

Events are displayed with row numbers (`#1`, `#2`, ...) that can be used with `show`, `update`, and `delete`. The row mapping is cached per terminal session (see [Architecture](../architecture/)) so subsequent commands in the same session can reference events by number. When events span multiple years, the date column includes the year for disambiguation.

```bash
# List, then act on event #2
ical list -f today -t "next friday"
ical show 2

# Filter by multiple calendars
ical list -f today -t "in 7 days" -c Work -c Personal
```

---

## ical today

Show today's events. A convenience shortcut for `ical list -f today -t today`.

```bash
ical today
ical today -c Work
ical today -o json
```

### Flags

| Flag                  | Short | Description                                |
|-----------------------|-------|--------------------------------------------|
| `--calendar`          | `-c`  | Filter by calendar name (repeatable)       |
| `--exclude-calendar`  |       | Exclude calendar (repeatable)              |
| `--attendee`          | `-a`  | Filter by attendee or organizer name/email |
| `--no-recurring`      |       | Hide recurring events                      |

---

## ical upcoming

Show events for the next N days (default: 7).

```bash
ical upcoming
ical upcoming -d 30
ical upcoming -d 14 -c Work --exclude-calendar Birthdays
```

### Flags

| Flag                  | Short | Default | Description                                    |
|-----------------------|-------|---------|------------------------------------------------|
| `--days`              | `-d`  | `7`     | Number of days to look ahead                   |
| `--calendar`          | `-c`  |         | Filter by calendar name (repeatable)           |
| `--exclude-calendar`  |       |         | Exclude calendar (repeatable)                  |
| `--attendee`          | `-a`  |         | Filter by attendee or organizer name/email     |
| `--no-recurring`      |       |         | Hide recurring events                          |
| `--limit`             | `-n`  |         | Maximum number of results                      |
| `--sort`              |       |         | Sort by: `start`, `end`, `title`, `calendar`   |

---

## ical show

Display detailed information about a single event.

```bash
# Interactive picker (no argument)
ical show

# By row number from last listing
ical show 2

# By full or partial event ID
ical show 577B8983-DF44-4665-B0F9-ABCD1234

# By exact event ID (for scripts and agents)
ical show --id "577B8983-DF44-4665-B0F9-ABCD1234:abc"
```

### Flags

| Flag           | Short | Description                                                                                 |
|----------------|-------|---------------------------------------------------------------------------------------------|
| `--id`         |       | Full event ID — exact match, no prefix search                                               |
| `--occurrence` |       | With `--id`: pick a recurring occurrence by original date (add time if a day has several)   |
| `--from`       | `-f`  | Start date for event picker                                                                 |
| `--to`         | `-t`  | End date for event picker                                                                   |
| `--days`       | `-d`  | Days to show in picker (default: 7)                                                         |

### Event Selection

Events can be selected four ways:

1. **Interactive picker** — Run with no argument to get a searchable list
2. **Row number** — Use `#N` from the last `list`, `today`, or `upcoming` output
3. **Event ID** — Pass a full or partial `eventIdentifier` as a positional arg
4. **`--id` flag** — Full event ID, exact match only (preferred for scripts/agents)

> `--id` and a positional argument are mutually exclusive.

The show command displays title, calendar, start/end times, location, notes, alerts, recurrence rules, URL, and attendees.

---

## ical add

Create a new calendar event.

```bash
# With flags
ical add "Team Standup" -s "tomorrow 9am" -e "tomorrow 9:30am" -c Work

# Interactive guided form
ical add -i
```

### Flags

| Flag                | Short | Description                                |
|---------------------|-------|--------------------------------------------|
| `--title`           | `-T`  | Event title (alternative to positional arg) |
| `--start`           | `-s`  | Start time (natural language)              |
| `--end`             | `-e`  | End time (natural language). With `--all-day`, the last day (inclusive) |
| `--calendar`        | `-c`  | Calendar to add to                         |
| `--location`        | `-l`  | Event location                             |
| `--notes`           | `-n`  | Notes/description                          |
| `--url`             | `-u`  | URL to attach                              |
| `--all-day`         | `-a`  | Create an all-day event                    |
| `--alert`           |       | Add alert before event (repeatable)        |
| `--no-alert`        |       | Create with zero alerts (overrides calendar default alerts) |
| `--timezone`        |       | Timezone (e.g., `America/New_York`)        |
| `--invite`          |       | Invite an attendee (`email` or `"Name <email>"`) — repeatable; sends an invitation |
| `--travel`          |       | Travel time before the event (e.g., `30m`, `1h`, `1h10m`) |
| `--availability`    |       | Show as: `busy`, `free`, `tentative`, `unavailable` (the calendar must support it; iCloud supports busy/free) |
| `--repeat`          | `-r`  | Recurrence: `daily`, `weekly`, `monthly`, `yearly` |
| `--repeat-interval` |       | Recurrence interval (default: 1)           |
| `--repeat-days`     |       | Days for weekly recurrence (e.g., `mon,wed,fri`) |
| `--repeat-until`    |       | Recurrence end date (a bare date includes the whole day) |
| `--repeat-count`    |       | Number of occurrences                      |
| `--interactive`     | `-i`  | Use guided interactive form                |

`--invite`, `--travel` and `--availability` are not available in interactive (`-i`) mode. Inviting an attendee makes the calendar account send a real invitation email on save, and the organizer (you) is added automatically.

### Examples

```bash
# All-day event
ical add "Company Holiday" -s 2026-03-15 --all-day -c Work

# Multi-day all-day event: --end is the last day (Fri–Sun)
ical add "Show Weekend" -s 2026-12-11 -e 2026-12-13 --all-day

# With location and multiple alerts
# Passing any --alert gives the event exactly those alerts — the calendar's
# default alerts are not merged in. Omit --alert to inherit the default.
ical add "Dinner" -s "friday 7pm" -e "friday 9pm" \
  -l "The Restaurant, 123 Main St" --alert 1h --alert 15m

# Suppress the calendar's default alerts (e.g. for mirrored busy blocks)
ical add "Busy block" -s "tomorrow 9am" -e "tomorrow 10am" --no-alert

# Weekly recurring event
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

### Interactive Mode

The `-i` flag launches a guided form where you fill in each field step by step. The form uses the Catppuccin theme and supports calendar selection from a dropdown.


With `-o json`, `add` and `update` print the written event in the same shape as `show -o json`, including the full `id`. The invitation notice goes to stderr so stdout stays valid JSON.

---

## ical update

Update an existing event.

```bash
# Add guests to an existing event
ical update 2 --invite "Eva <eva@example.com>" --invite bob@example.com

# Interactive picker + guided form
ical update -i

# Update by row number
ical update 2 --title "New Title"

# Reschedule
ical update 3 -s "tomorrow 2pm" -e "tomorrow 3pm"

# Update future occurrences of recurring event
ical update 1 --span future --title "New Series Name"

# By exact event ID (for scripts and agents)
ical update --id "577B8983-DF44:abc" --title "New Title"
```

### Flags

| Flag                | Short | Description                                |
|---------------------|-------|--------------------------------------------|
| `--invite`          |       | Add an attendee; repeatable; sends an invitation |
| `--id`              |       | Full event ID — exact match, no prefix search |
| `--title`           | `-T`  | New title                                  |
| `--start`           | `-s`  | New start time (natural language)          |
| `--end`             | `-e`  | New end time (natural language). On an all-day event, the last day (inclusive) |
| `--calendar`        | `-c`  | Move to different calendar                 |
| `--location`        | `-l`  | New location (empty string to clear)       |
| `--notes`           | `-n`  | New notes (empty string to clear)          |
| `--url`             | `-u`  | New URL (empty string to clear)            |
| `--all-day`         | `-a`  | Set all-day status (`true` or `false`)     |
| `--alert`           |       | Replace alerts (repeatable; `none` to clear) |
| `--timezone`        |       | New timezone                               |
| `--travel`          |       | Travel time (e.g., `30m`, `1h10m`; `none` to clear) |
| `--availability`    |       | Show as: `busy`, `free`, `tentative`, `unavailable` |
| `--repeat`          | `-r`  | New recurrence pattern (`none` to remove)  |
| `--repeat-interval` |       | New recurrence interval                    |
| `--repeat-days`     |       | New recurrence days                        |
| `--repeat-until`    |       | New recurrence end date                    |
| `--repeat-count`    |       | New recurrence occurrence count            |
| `--span`            |       | Apply to: `this`, `future`, or `all` occurrences |
| `--occurrence`      |       | With `--id`: the occurrence to change, by original date (add a time if a day has several) |
| `--interactive`     | `-i`  | Use guided interactive form                |

> `update` applies changes immediately — there is no confirmation prompt and no `--force` flag.
> `--id` and a positional argument are mutually exclusive.

`--invite` adds guests and preserves existing attendees. The calendar account sends invitations on save. Unsupported macOS or calendar backends return an error. This flag cannot be combined with `-i`. Attendee removal is not supported.

---

## ical delete

Delete one or more events with a confirmation prompt.

```bash
# Interactive picker with confirmation
ical delete

# Delete by row number
ical delete 3

# Skip confirmation
ical delete 3 -f

# Batch delete multiple events at once
ical delete 1 2 3 --force

# Delete future occurrences of recurring event
ical delete 2 --span future

# By exact event ID (for scripts and agents)
ical delete --id "577B8983-DF44:abc" --force
```

### Flags

| Flag       | Short | Description                                   |
|------------|-------|-----------------------------------------------|
| `--id`     |       | Full event ID — exact match, no prefix search |
| `--force`  | `-f`  | Skip confirmation prompt                      |
| `--span`   |       | For recurring: `this`, `future`, or `all` (whole series) |
| `--occurrence` |   | With `--id`: the occurrence to delete, by original date (add a time if a day has several) |

A row number or picker choice on a recurring event targets the occurrence that row showed, not the first occurrence of the series. A delete that leaves the occurrence in place fails instead of reporting success.

### Batch Delete

Multiple row numbers or event IDs can be passed as positional arguments to delete several events in a single operation:

```bash
ical list --from today --to "next friday"   # Shows #1, #2, #3...
ical delete 1 3 5 --force                   # Delete events #1, #3, #5
```

Batch delete uses go-eventkit's `DeleteEvents` API for efficient single-call deletion. Each event is resolved individually, and per-event errors are reported without aborting the entire batch.

> Always pass `--force` when running non-interactively (scripts, agents). There is no `--confirm` flag.
> `--id` and a positional argument are mutually exclusive. `--id` only works for single event deletion.

---

## ical search

Search events by title and description.

```bash
ical search "standup"
ical search "meeting" -c Work -f "1 month ago" -t "in 1 month"
```

### Flags

| Flag             | Short | Description                                |
|------------------|-------|--------------------------------------------|
| `--from`         | `-f`  | Start date (natural language)              |
| `--to`           | `-t`  | End date (natural language)                |
| `--calendar`     | `-c`  | Filter by calendar name (repeatable)       |
| `--attendee`     | `-a`  | Filter by attendee or organizer name/email |
| `--no-recurring` |       | Hide recurring events                      |
| `--limit`        | `-n`  | Maximum number of results                  |

---

## ical join

Open the video-conference link of the current or next meeting. With no argument, ical picks the event you most likely want to join: one happening now (most recently started wins), otherwise the soonest upcoming event with a link. With an argument, it resolves a row number or event ID like `show`.

```bash
ical join              # open the current/next meeting link in the browser
ical join --print      # print just the URL (pipe-friendly)
ical join 3            # join the event at row 3 of the last listing
```

### Flags

| Flag      | Short | Description                                      |
|-----------|-------|--------------------------------------------------|
| `--print` | `-p`  | Print the conference link instead of opening it  |
| `--days`  | `-d`  | How many days ahead to look for the next meeting |

Links are detected for Zoom, Google Meet, Teams, FaceTime, Webex, Jitsi, Whereby, Chime, and GoToMeeting, whether in the event's URL field, location, or notes.

---

## ical rsvp

Respond to an event invitation. The first argument is your response; the second optionally selects the event by row number or ID. With no event argument, an interactive picker is shown. On a server-backed calendar this sends the reply to the organizer.

```bash
ical rsvp accepted 3       # accept the event at row 3
ical rsvp declined <id>    # decline by event ID
ical rsvp tentative        # pick interactively
```

Response words: `accepted`, `declined`, `tentative` (aliases `yes`/`no`/`maybe`).

---

## ical free

Look up free/busy availability for one or more people over a time range. **Requires an Exchange or Google Workspace account — iCloud does not support availability lookups.**

```bash
ical free alice@example.com
ical free alice@example.com bob@example.com --from "monday 9am" --to "monday 6pm"
```

### Flags

| Flag     | Short | Description         |
|----------|-------|---------------------|
| `--from` | `-f`  | Start of the window (default: now) |
| `--to`   | `-t`  | End of the window (default: +24h)  |

Each person's busy blocks are printed; an address with no busy periods shows "free for the whole window".

---

## ical inbox

List event invitations awaiting your response (the Calendar notification inbox).

```bash
ical inbox
ical inbox -o json
```

Invitations carry no stable ID — respond with `ical rsvp <status>` (interactive picker) or find the event with `ical list` and use its row number.

---

## ical export

Export events to a file or stdout.

```bash
# Export to JSON
ical export -f 2026-01-01 -t 2026-12-31 --format json > events.json

# Export to CSV
ical export -c Work --format csv --output-file work-events.csv

# Export to ICS (RFC 5545)
ical export --format ics --output-file calendar.ics
```

### Flags

| Flag             | Short | Default | Description                    |
|------------------|-------|---------|--------------------------------|
| `--format`       |       | `json`  | Export format: `json`, `csv`, `ics` |
| `--from`         | `-f`  |         | Start date filter              |
| `--to`           | `-t`  |         | End date filter                |
| `--calendar`     | `-c`  |         | Filter by calendar (repeatable) |
| `--output-file`  |       |         | Save to file (default: stdout) |

### Formats

- **JSON**: Full event data including IDs, timestamps, recurrence rules
- **CSV**: Tabular format suitable for spreadsheets
- **ICS**: RFC 5545 iCalendar format, compatible with any calendar app

ICS export writes all-day events as local calendar dates with an exclusive
`DTEND`. Each recurring series is written once, as the series master with its
`RRULE` and its real first date, even when that date falls before `--from`.
An occurrence edited on its own becomes a separate `VEVENT` with a
`RECURRENCE-ID`. `ical import` does not apply `RECURRENCE-ID`, so importing
such a file adds the edited occurrence as a standalone event beside the series.

---

## ical import

Import events from a JSON, CSV, or ICS file.

```bash
ical import events.json
ical import calendar.ics --calendar Personal --no-alert
ical import events.csv -c Personal
ical import events.json --dry-run
```

### Flags

| Flag          | Short | Description                            |
|---------------|-------|----------------------------------------|
| `--calendar`  | `-c`  | Target calendar for imported events    |
| `--dry-run`   |       | Preview import without creating events |
| `--no-alert` | — | Suppress imported alarms and calendar defaults |
| `--force` | `-f` | Skip confirmation prompt |

The format is auto-detected from the file extension (`.json`, `.csv`, or `.ics`).

ICS import resolves `TZID` values with the system time zone database. UTC values
with a `Z` suffix remain UTC; floating date-times use the local system zone.
All-day `DATE` values are read as local calendar days. During a daylight saving overlap, the first occurrence
is used; during a gap, the offset before the gap is used, as RFC 5545 requires.
Custom `VTIMEZONE` definitions are not interpreted and do not override system zones.
Unknown zone identifiers fail parsing before any events are created.

Without `--no-alert`, imported alarms and calendar defaults can apply.
`--no-alert` removes imported alarms and suppresses calendar defaults for JSON,
CSV, and ICS imports.

---

## ical skills

Manage the embedded AI agent skill. ical ships with an [agent skill](https://agentskills.io) baked into the binary that teaches AI coding agents (Claude Code, Codex CLI, OpenClaw, GitHub Copilot, Cursor, Windsurf, Augment) how to use it.

### ical skills install

Install the skill to the selected agent's skill directory. Without `--agent`, shows an interactive picker. In interactive mode, a confirmation prompt shows exactly which paths will be created before writing anything. The skill files are the same documentation published at [ical.sidv.dev/docs](https://ical.sidv.dev/docs).

```bash
# Preview what would be installed (no files written)
ical skills install --dry-run

# Interactive — pick which agents, then confirm
ical skills install

# Direct
ical skills install --agent claude    # → ~/.claude/skills/ical-cli/
ical skills install --agent codex     # → ~/.agents/skills/ical-cli/
ical skills install --agent openclaw  # → ~/.openclaw/skills/ical-cli/
ical skills install --agent others    # → ~/.agents/skills/ical-cli/
ical skills install --agent all       # All agents
```

#### Flags

| Flag        | Description                                                      |
|-------------|------------------------------------------------------------------|
| `--agent`   | Target agent: `claude`, `codex`, `openclaw`, `others`, or `all`  |
| `--dry-run` | Preview what would be installed without writing                   |

Supported targets:
- **claude** → `~/.claude/skills/ical-cli/` — works with Claude Code, GitHub Copilot, Cursor, OpenCode, Augment
- **codex** → `~/.agents/skills/ical-cli/` — works with Codex CLI
- **openclaw** → `~/.openclaw/skills/ical-cli/` — works with OpenClaw
- **others** → `~/.agents/skills/ical-cli/` — works with Copilot, Windsurf, OpenCode, Augment

Back up local edits before reinstalling. ical replaces the entire shared directory.

If the shared path links to `~/.codex/skills/ical-cli/` or both paths name the same directory, leave both paths intact. If only the old Codex copy exists, run `ical skills install --agent codex` to create the shared copy.

`--agent codex` asks before replacing an existing shared copy. In scripts, use `--agent others` to replace it. Neither command changes a separate old copy.

Check that Codex loads the skill from `~/.agents/skills/ical-cli/`. Move the old copy outside all skill directories only if it is a separate directory, not a link.

---

### ical skills uninstall

Remove the skill from the selected agent's skill directory.

Back up local edits first. Uninstalling removes the shared copy for both `codex` and `others`. If the shared path links to the old Codex copy, leave it intact.

`--agent codex` asks before removing the shared copy. In scripts, use `--agent others` to remove it. Even `--agent all` leaves a separate old copy in place and reports its path. Codex may still load it.

```bash
ical skills uninstall
ical skills uninstall --agent claude
```

#### Flags

| Flag      | Description                          |
|-----------|--------------------------------------|
| `--agent` | Target agent: `claude`, `codex`, `openclaw`, `others`, or `all` |

---

### ical skills status

Show where skills are installed and whether they match the current binary version.

```bash
ical skills status
```

If installed skills are outdated (from a previous version), ical will show a warning and prompt you to run `ical skills install` to update them.

---

## ical version

Display the installed version of ical.

```bash
ical version
```

---

## ical completion

Generate shell completion scripts.

```bash
# Bash
ical completion bash > /usr/local/etc/bash_completion.d/ical

# Zsh
ical completion zsh > "${fpath[1]}/_ical"

# Fish
ical completion fish > ~/.config/fish/completions/ical.fish
```

After generating, restart your shell or source the completion file to activate.
