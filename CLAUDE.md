# ical — CLI for macOS Calendar

## Non-Negotiables
- **Conventional Commits**: ALL commits MUST follow [Conventional Commits](https://www.conventionalcommits.org/). Format: `type(scope): description`. Types: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`, `build`, `ci`, `perf`. No exceptions.
- **Docs Stay in Sync**: Any non-test code change must update the relevant docs in the same PR (see `.claude/rules/docs-sync.md`). Enforced by `scripts/check-docs.sh` via `.githooks/pre-push` (`make setup-hooks`), `.github/workflows/docs-check.yml`, and `.claude/settings.json`. For strictly internal changes that need no doc update, include `[skip-docs]` in the commit message or PR body (or apply the `skip-docs-check` label).

## What is this?
Go CLI wrapping macOS Calendar via `go-eventkit`. Native EventKit bindings for 3000x faster reads than AppleScript. Single binary. Provides CRUD for events/calendars, natural language dates, recurrence rules, import/export, and multiple output formats.

**Repository**: `github.com/BRO3886/ical`

## Architecture
```
ical/
├── cmd/ical/
│   ├── main.go                  # Entry point (macOS check, version)
│   └── commands/                # Cobra CLI commands (one file per command)
│       ├── root.go              # Root cmd + global flags (--output, --no-color)
│       ├── calendars.go         # Calendar CRUD (list/create/update/delete subcommands)
│       ├── list.go              # List events (date range, filters)
│       ├── show.go              # Show single event detail
│       ├── add.go               # Create event (flags + interactive -i)
│       ├── update.go            # Update event (flags + interactive -i)
│       ├── delete.go            # Delete event (confirmation + pickEvent helper)
│       ├── today.go             # Shortcut: today's events
│       ├── upcoming.go          # Shortcut: next N days
│       ├── search.go            # Search events
│       ├── join.go              # Open conference link of current/next event
│       ├── rsvp.go              # Respond to an invitation (accept/decline/tentative)
│       ├── free.go              # Free/busy availability lookup
│       ├── inbox.go             # List pending invitations
│       ├── export.go            # Export events (JSON/CSV/ICS)
│       ├── import.go            # Import events (JSON/CSV/ICS)
│       ├── availability.go      # Free/busy availability parsing
│       ├── eventflags.go        # Shared all-day end/duration flag helpers
│       ├── occurrence.go        # Recurring occurrence resolution & writes
│       └── skills.go            # AI agent skill management (install/uninstall/status)
├── internal/
│   ├── ui/                      # Output formatting (table/json/plain)
│   │   ├── output.go
│   │   ├── notices.go
│   │   └── rowcache.go          # Per-session row number cache
│   ├── export/                  # JSON/CSV/ICS import/export
│   │   ├── json.go
│   │   ├── csv.go
│   │   └── ics.go
│   ├── skills/                  # Agent skill install/uninstall logic
│   │   └── skills.go
│   └── update/                  # Background update check (cache + GitHub API)
│       └── check.go
├── skills/ical-cli/             # Embedded agent skill (go:embed into binary)
│   ├── SKILL.md
│   └── references/
├── skills.go                    # go:embed for skills directory
├── journals/                    # Engineering journals
├── docs/
│   └── prd/                     # Product requirements
├── Makefile
├── go.mod
└── README.md
```

## Key Dependencies
- `github.com/BRO3886/go-eventkit` — calendar bindings + shared dateparser (the whole point)
- `github.com/spf13/cobra` — CLI framework
- `github.com/olekukonko/tablewriter` v1.x — table output (new API: `NewTable()`, `.Header()`, `.Append()`, `.Render()`)
- `github.com/fatih/color` — terminal colors
- `github.com/charmbracelet/huh` — interactive forms (add -i, update -i, event picker)

## Critical: Architecture Rules
- **All reads/writes go through `go-eventkit/calendar`** — no direct EventKit or AppleScript
- **Date parsing uses `go-eventkit/dateparser`** — shared package, no internal parser
- **Single binary** — go-eventkit compiles EventKit via cgo into the binary
- **macOS only** — exit gracefully with error on other platforms
- Events require date ranges for queries — no unbounded fetches
- `eventIdentifier` is the stable ID (not `calendarItemIdentifier`)
- Attendees can be invited via `add --invite` / `update --invite` (no attendee removal); organizer is read-only
- Subscribed/birthday calendars are read-only
- `--output json|table|plain` on all list/show commands
- `NO_COLOR` env var respected

## Libraries
- `spf13/cobra` — CLI framework
- `olekukonko/tablewriter` v1.x — **new API**: `NewTable()`, `.Header()`, `.Append()`, `.Render()` (NOT the old `SetHeader`/`SetBorder` API)
- `fatih/color` — terminal colors
- `olekukonko/tablewriter/tw` — alignment constants (`tw.AlignLeft`)
- `charmbracelet/huh` — interactive forms and select menus (ThemeCatppuccin)

## Conventions
- Row numbers (`#1`, `#2`...) in event tables; cached per session (`internal/ui/rowcache.go`, keyed by `ICAL_SESSION`/`CLAUDE_CODE_SESSION_ID`/`TMUX_PANE`/terminal session vars, falling back to `~/.ical-last-list`) for `show 2`/`update 3`/`delete 1`. The cache is replaced atomically; if a write fails the session's old cache is removed and a warning goes to stderr, so a row number never resolves against an older listing
- Event tables show a leading `Date` column with vertical merge — the date prints only on day transitions. Label built from already-localized time so grouping follows the viewer's local day
- List-command filters live as pure helpers in `cmd/ical/commands/list.go` (`filterExcludedCalendars`, `filterRecurring`, `attendeeMatches`, `normalizeCalendarName`). Add new filters there and unit-test them in `list_test.go` — keep them slice-in / slice-out so they compose
- `ical add --alert X` implicitly sets `CreateEventInput.SuppressDefaultAlarms` so the saved event has exactly the user's alerts, not the calendar's default merged in. `--no-alert` alone forces zero alerts. Applies in both CLI and interactive (`-i`) paths
- Event IDs: entire UUID prefix before `:` is shared per calendar — short IDs don't disambiguate. Use row numbers or interactive picker instead
- show/update/delete accept 0 args (interactive huh picker), row number, or full/partial event ID
- **Recurring writes must target the occurrence** (`cmd/ical/commands/occurrence.go`): every occurrence shares the series ID (detached ones append `/RID=…`; `seriesID()` strips it), and an ID lookup always yields the first occurrence. Rows cache `ID<TAB>occurrenceDate`; update/delete go through `updateEvent`/`deleteEvent`, which call go-eventkit's `UpdateEventOccurrence`/`DeleteEventOccurrence` unless `--span all`. `--occurrence <date>` picks one with `--id`
- All-day `--end` is inclusive on `add`, `add -i`, `update` and `update -i` (`allDayEnd`/`normalizeUpdateEnd` in `eventflags.go` store 23:59:59 of the named day). This changed `add`, which used to be exclusive
- `--to` dates: `endOfDayIfMidnight()` bumps midnight to 23:59:59 (in list, search, export, pickEvent)
- All list/show commands support `-o json|table|plain`. `add`/`update` (and their `-i` forms) honour `-o json` via `ui.printWrittenEvent` (same `toEventJSON` shape as `show`); the invitation notice moves to stderr
- `--availability busy|free|tentative|unavailable` on `add`/`update` sets "Show As" through go-eventkit v0.18.0 `Availability` inputs. The calendar must support the value (iCloud: busy/free only) or the write fails; not available with `-i`
- `calendars update`/`delete` resolve targets through `resolveCalendar` (`calendars.go`): `--id` is exact; a name must match exactly one calendar case-insensitively, otherwise `errAmbiguousCalendar` lists each candidate's source and ID. Read-only targets fail with `ErrImmutable` before any write, and `checkCalendarID` verifies the updated calendar's ID. Only the no-argument picker is interactive (#71)
- Date display: human-readable by default, ISO 8601 in JSON
- Confirmation prompt for delete, `--force` to skip; batch delete with multiple args
- Recurrence rules validated via `RecurrenceRule.Validate()` before EventKit call
- Natural language dates: "today", "tomorrow", "next friday", "in 3 hours", "this week", etc.
- Recurrence display: human-readable ("Every 2 weeks on Mon, Wed")
- Color coding: calendar colors shown, all-day events highlighted
- Interactive mode (`-i`): add and update support guided huh forms
- `ical skills install` writes embedded skill files to `~/.claude/skills/ical-cli/`, `~/.openclaw/skills/ical-cli/`, or `~/.agents/skills/ical-cli/`
- `--agent codex` and `--agent others` share one copy in `~/.agents/skills/ical-cli/`. Reinstalling replaces the entire directory. Uninstalling removes it for both. Status and update checks use only the shared copy for these agents.
- `--agent codex` requires confirmation before replacing or removing an existing shared copy. Scripts can use `--agent others` for these operations. Uninstall reports any remaining copy at `~/.codex/skills/ical-cli/`, even with `--agent all`. Move only a separate old directory, never a link.
- **SKILL.md examples must be permission-allowlist compatible** (#43): Claude Code matches each `;`/`&&`-separated segment against `allowed-tools`, but `{ }` brace groups and `$(...)` substitutions are opaque and always prompt. Chain with plain `;`; every binary used in an example must be pre-approved in frontmatter (`Bash(ical *) Bash(echo *) Bash(jq *) Bash(xargs ical *)`). Bulk recipes pass all IDs to one `ical delete` (xargs without `-I`), never one process per event
- **Scheduling commands rely on private EventKit bridges in go-eventkit (v0.15.0+)**: `join` (conference URL), `rsvp`/`add --invite`/`update --invite` (attendee writes + RSVP), `free` (availability), `inbox` (invitations). All gate on `client.<Feature>Supported()` and surface `ErrUnsupportedFeature` if the private selectors are gone. Free/busy needs an Exchange/Google Workspace account — **iCloud sources don't support availability** (`constraintSupportsAvailabilityRequests == NO`), so test `free` against a Workspace address, not the Work (iCloud) calendar. `add --invite` auto-adds the organizer and **sends real invitation email on save** — only smoke-test with own/consented addresses
- **`show -o json` and `list -o json` both route through `internal/ui.eventJSON`** (snake_case keys, formatted durations). When adding an `Event` field, add it to `eventJSON` + `toEventJSON` or it silently vanishes from `show -o json` (regression caught in #48: `isDetached`/`occurrenceDate` were dropped)
- Background update check: goroutine in PersistentPreRun, 2s timeout, 24h cache at `~/.cache/ical/update-check`
- **One predicate gates both post-run notices** (update availability + skills staleness): `shouldShowNotices(currentNoticeConditions(cmd))` in `root.go`, called from PersistentPreRun (to start the check) and PersistentPostRun (to print). Never add a second gate — the original bug in #50 was `printSkillsStalenessNotice` printing with no gate at all while the update check was already gated
- Notices are suppressed for: `ICAL_NO_UPDATE_CHECK` set (any value), dev builds, `-o json`, and the `version`/`completion`/`skills` command groups. They print only when **stderr** is a TTY — stderr is where notices go, so stdout's file type is irrelevant. `ical list > out.json` still shows them; `ical list 2> log` does not
- Meta-command matching walks the whole `cmd.CommandPath()`, not `cmd.Name()`. Cobra hands the executed leaf to PersistentPostRun, so `cmd.Name()` on `ical skills status` is `"status"` and a leaf-name check silently never fires

## Documentation Website
- **Location**: `website/` — Hugo static site with `cal-docs` custom theme
- **Theme**: Apple Calendar-inspired red accent (`#E03E3E` light, `#ff6b6b` dark)
- **Deploy**: Cloudflare Pages via `.github/workflows/deploy.yml`
- **Project**: `cal` on Cloudflare Pages (URL: ical.sidv.dev)
- **Secrets**: `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID` in GitHub repo secrets
- **MD support**: Pages accessible as raw markdown at `/docs/page/index.md`
- **Content**: `website/content/docs/` — getting-started, commands, date-parsing, architecture
- **Copy buttons**: Auto-injected on code blocks in docs pages + manual on install section
- **Install section**: Tabbed UI (Homebrew/Script/Go Install/Download) with copy buttons
- **Hugo config**: `website/config.yaml` with markdown output format enabled

## IndexNow

Run `make indexnow` after any deploy whose content changed to fast-notify Bing/Microsoft, Yandex, Naver, Seznam, and Yep. The key lives in two places that must stay in sync: `website/static/9243cdd67ce6db495ec7acddec1dec27.txt` (file name stem == file contents) and the `KEY` variable in `scripts/indexnow.sh`. Live submission will return HTTP 403 until the key file is deployed to `ical.sidv.dev` — merge the PR first, then run the script.

## Build & Release
```bash
go build -o bin/ical ./cmd/ical    # Build (compiles EventKit via cgo)
go test ./...                    # Unit tests
make build                       # Via Makefile
make release                     # Build arm64+amd64 tarballs for GitHub upload
make completions                 # bash/zsh/fish
```

- **Deployment target is macOS 13.0**: `CGO_ENV` in the Makefile sets `MACOSX_DEPLOYMENT_TARGET` and `-mmacosx-version-min` for build, install and release (both arches). Without it, clang targets the build host's macOS (v0.14.0 shipped with minos 26.0). `-Werror=unguarded-availability-new` fails the build on an unguarded call to an API newer than 13. A plain `go build` / `go install` outside make still targets the host. Check a release with `otool -l bin/ical | grep -A4 LC_BUILD_VERSION` (minos 13.0)
- Runtime errors don't print usage: root's PersistentPreRun sets `cmd.SilenceUsage`, which runs after flag/arg validation, so those errors still show usage
- Interactive checks (`isInteractiveFile` in `skills.go`) ask the terminal driver (`charmbracelet/x/term`), not `ModeCharDevice` — `/dev/null` is a character device. `isTerminal` in `root.go` deliberately still uses `ModeCharDevice` for notices (output to `/dev/null` is discarded anyway)

### Release Process (manual, no CI)
1. `git push` — push all commits to main **before** tagging. Never tag unpushed commits.
2. `git tag vX.Y.Z` — tag after push so the tag points to a commit already on remote main
3. `git push origin vX.Y.Z` — push the tag explicitly
4. `make release` — produces `bin/ical-darwin-{arm64,amd64}.tar.gz`
5. `gh release create vX.Y.Z bin/ical-darwin-arm64.tar.gz bin/ical-darwin-amd64.tar.gz`

> **Why**: tagging an unpushed commit and running `gh release create` pushes the tag + that commit to GitHub, but leaves `main` behind. The release binary is built from code not on `main` — a silent inconsistency that's hard to notice and painful to explain.

### Install Script
- `scripts/install.sh` — curl-pipe-bash installer
- `website/static/install` — served at `ical.sidv.dev/install`
- Usage: `curl -fsSL https://ical.sidv.dev/install | bash`

## Import, Selection, and Notice Contracts

- Import supports JSON, CSV, and ICS. ICS uses system TZID rules; floating times use the local zone; `DATE` values are local civil days. Custom VTIMEZONE definitions are ignored; unknown zones fail before writes. `import --no-alert` clears imported alarms and suppresses calendar defaults.
- ICS export: all-day dates come from the local day (EventKit ends all-day events at 23:59:59, so `DTEND` is the next day). `export.ResolveSeriesMasters` swaps each series' first listed occurrence for `client.Event(id)` (the real series start) before `export.ICS` writes one master per series; detached occurrences (reported with `Recurring=false`, `IsDetached=true`, `/RID=` IDs) become `RECURRENCE-ID` VEVENTs. Import does not apply `RECURRENCE-ID`.
- Exact lookup checks the returned full ID for explicit `--id`, cached rows, and picker selections. Stale cached rows fail without fallback. Create/update summaries print full IDs. Positional prefixes must resolve uniquely in the one-year-before/after search window.
- The command layer collects `ui.Notices` and detects Homebrew from the symlink-resolved executable (`Cellar/ical/<version>/bin/ical`). `ui.PrintNotices` renders them. Homebrew installs get `brew upgrade ical`; other paths retain the curl instruction.

## Journal
Engineering journals live in `journals/` dir. See `.claude/commands/journal.md` for the journaling command.
