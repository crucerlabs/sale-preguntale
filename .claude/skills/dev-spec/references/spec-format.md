# Spec format: shared by dev-spec and dev-feature

## File naming and lifecycle

Specs live in `scratch/specs/`, which Git ignores. Create the directory if it is missing.

```
DRAFT-<slug>.md        # awaiting approval
IN-PROGRESS-<slug>.md  # being implemented (the rename signals approval)
DONE-<slug>.md         # all milestones complete
```

`<slug>` is a short feature name. The **branch** is `feat/<slug>`: `DRAFT-propina-fija.md` → `feat/propina-fija`.

## Document structure

```markdown
# <Feature name>

## Overview
What and why, in the user's words.

## Feasibility
The table from sale-viabilidad.

## Key Decisions
Decisions made while planning, with the reason.

## Concerns & Decisions
⚠️/💡 raised and how the user resolved them. Omit if none.

## Implementation Details
Routes, screens, events, tables, manifest changes, and what is read from or
sent to SALE. Amounts in cents, every table with its install_id.

## Mockups
Only if a screen changes. ASCII wireframes, one per screen and per state a
decision created. Decided behaviour only; sample data is illustrative.

## Milestones

### Milestone 1: <name>
- [ ] TODO description
- [ ] TODO description
**Done when:** <observable outcome>, verified by <command, test or manual check>.

### Milestone 2: <name>
...
```

Milestones go in dependency order, each one a piece that can be tested on its own, small enough to review in one sitting and worth its own commit. **Done when** is an observable result plus the check that proves it, never just "compiles". A good one:

> **Done when:** the owner saves a fixed tip and the payer sees it, verified by `make test` (another merchant's settings don't change) and `make e2e` (paying with it raises the owner's total).

## TODO markers

| State | Syntax |
|---|---|
| Open | `- [ ] Task` |
| Done | `- [x] Task _(optional note)_` |
| Blocked | `- [ ] ⛔ Task _(blocked: reason)_` |
| Added during implementation | `- [ ] 🆕 Task` |
| Descoped | `- [ ] ~~Task~~ _(descoped: reason)_` |
| Milestone complete | `### ✅ Milestone N: name` |

## Code conventions

`CLAUDE.md` rules. The one specs break most: **comments explain why, never what, max 2 lines.** A spec must not prescribe comments, and milestone numbers never appear in code or test names.

## Commit format

**One commit per milestone**, only after a clean review round and the user's approval (see dev-feature's [review gate](../../dev-feature/SKILL.md#milestone-review-gate)). Conventional Commits in English, describing the result, not the milestone number:

```
feat: let the merchant offer a fixed tip
```
