# Documentation Sync Rule

Every code change that affects CLI commands, flags, defaults, output formats, requirements, build targets, install behavior, or architecture MUST update all relevant documentation surfaces in the same PR before committing or pushing.

## Documentation Surfaces

Check every surface that applies to your change:

- `README.md` — install, requirements, commands, event/calendar selection, import/export, agent skills
- `CLAUDE.md` — architecture, conventions, build/release notes, contracts
- `skills/ical-cli/SKILL.md` — agent intent table, gotchas, workflows, JSON schema
- `skills/ical-cli/references/commands.md` — full command & flag reference
- `skills/ical-cli/references/dates.md` — date parsing reference
- `website/content/docs/getting-started.md` — requirements, install methods, quick start, skills
- `website/content/docs/commands.md` — website command & flag reference
- `website/content/docs/date-parsing.md` — website date parsing docs
- `website/content/docs/architecture.md` — internals, dependencies, design decisions
- `website/themes/cal-docs/layouts/index.html` — landing page copy, FAQ, install tabs

## Enforcement & Opt-Out

This repo enforces doc updates via `scripts/check-docs.sh` in:
- `.githooks/pre-push` (enabled with `make setup-hooks`)
- `.github/workflows/docs-check.yml` (PR merge check)
- `.claude/settings.json` (`PreToolUse` guard on push / PR commands)

If a code change is strictly internal (e.g., pure refactor, test-only change, or Go patch bump with zero documented impact), explain why in the commit/PR and include `[skip-docs]` in the commit message or PR body (or add the `skip-docs-check` PR label).
