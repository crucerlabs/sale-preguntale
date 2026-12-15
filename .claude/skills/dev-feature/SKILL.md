---
name: dev-feature
description: "Use when building or changing something in the module: executing a spec from dev-spec milestone by milestone, or a small feature without one. Tests first, real checks, review rounds until one is clean, and the user's approval before each commit. Phrases like \"build it\", \"implement the spec\", \"agrégale…\", \"constrúyelo\". Part of the dev-* family (dev-spec plans, dev-debug handles bugs)."
---

# dev-feature

Implement a feature, with a spec (Mode A) or without one (Mode B). First read `CLAUDE.md`, [../_shared/project-profile.md](../_shared/project-profile.md) and [../dev-spec/references/spec-format.md](../dev-spec/references/spec-format.md). Talk to the user in their language and without jargon: they may not be a programmer.

No spec and more than one step → suggest dev-spec first. New idea not yet checked against the contract → [sale-viabilidad](../sale-viabilidad/SKILL.md) first.

> **This skill never pushes or opens a PR**, and never commits unprompted. It **stops at each milestone for the user to review** and commits only on their explicit approval: see [Milestone review gate](#milestone-review-gate). The PR is opened with [dev-pr](../dev-pr/SKILL.md).

## Non-negotiable rules

- **Test first.** Every change in behaviour starts with a test that fails, then the minimum that passes it, then tidying up with the tests green. Pure markup, styles and docs need none.
- **Every complete flow has its test in `e2e/`**: what the person does on the screen, up to the paid result the owner sees.
- **Your own double never proves the contract.** `kit/saletest` is a fake SALE: good for logic, worthless as proof that SALE accepts what you send. That proof is `make conforme` and `make e2e`.
- **Ask, don't guess.** Whatever changes what the module does or how it looks belongs to whoever asked for it, and so do a new dependency, an outside service, a new item in `stores` and anything destructive. Ask with `AskUserQuestion`: short options, your recommendation first. A sub-agent that meets one returns `NEEDS_DECISION` and you ask.
- **`kit/` is never edited.** If it lacks something, solve it in the module and say so.
- **Build it review-proof.** Before coding, read the parts that match the change in the profile's §9 and in [references/failure-patterns.md](references/failure-patterns.md). The ones every change needs:
  1. **Merchant scope:** every query carries `install_id`, and anything private takes it from `AsMerchant`, never from the URL or the body.
  2. **Money:** the browser says what was chosen; the server computes cents from its own prices.
  3. **Events:** all the work happens inside the handler's transaction, and arriving twice or late changes nothing.
  4. **Sibling paths:** `customer` and `team`, read and save, proposing and `payment.paid`. Change all the ones that share the data.
  5. **Tests that can fail:** undo the change and watch the test go red, above all for permissions and amounts.

## Milestone review gate

**Stop after every milestone. Do not start the next one until the user approves.** Implement → verify → review rounds → **stop and report** → approval → **commit that milestone** → next. A wrong assumption in milestone 2 must not get 3, 4 and 5 built on top of it.

**Verify.** Run all four and the milestone's `Done when`: `make check`, `make test`, `make conforme`, `make e2e`. `make conforme` needs `make dev` running, and both it and `make e2e` test the module that is already running: restart `make run` first.

**Review in rounds, until one leaves nothing to change.** Each round:

1. Run [dev-review](../dev-review/SKILL.md) on the local changes (uncommitted and untracked files): `low` for a small milestone, its default for the rest. Every level covers correctness and security, cleanup, and architecture. Its reviewers are sub-agents with a fresh context: give them the diff and the spec, never your reasoning or claims about what is correct.
2. Check each finding against the code yourself. Discard what isn't real, with its reason, so the next round doesn't raise it again.
3. Fix the real ones, simplifications first. A bug gets a failing test before its fix.
4. Anything changed → verify again and start another round. Nothing to change → the milestone is ready.

A product decision or a trade-off doesn't keep the loop going: take it to the user at the gate. The same spot failing in a third round means the design is the problem: propose a simpler one instead of another patch.

At each stop, report:

- **What changed**, in words the user can follow, with links to the files. For a screen, how to see it: `make dev`, then http://localhost:8780.
- **Review**: how many rounds, one line per finding and how it was fixed, what was discarded and why. Open decisions as questions, with your recommendation.
- **Verification**: each command and its actual result, never "looks right".
- **Deviations from the spec** and why. These are the most valuable lines; don't bury them.

On approval, commit that milestone alone, in spec-format.md's [commit format](../dev-spec/references/spec-format.md#commit-format). If the user asks for changes, apply them and report the same milestone again. If they waive the gate ("no te detengas"), follow that for the rest of the run and say so once.

**Never commit without that approval**, not even to checkpoint.

## Mode A: implement a spec

### 1. Branch

`feat/<slug>`, off a freshly pulled `main` (the daily `actualizar` workflow commits there).

- **New branch:** the working tree must be clean. If it is dirty, tell the user and stop; never stash or discard.
- **Existing branch:** check it out. Uncommitted changes there are normally a milestone reported but not approved: continue from the spec's progress and report it again. Merge `main` in only if the tree is clean; on conflicts, stop and ask.

### 2. Load the spec

From the argument, or look in `scratch/specs/` for `DRAFT-*.md` and `IN-PROGRESS-*.md`; several candidates → ask. Rename `DRAFT` → `IN-PROGRESS` (receiving the spec implies approval). Report progress: milestones done, in progress and left.

### 3. Execute one milestone at a time

Take the first incomplete milestone that isn't ⛔. For each TODO:

- Read the files it names. Look in `kit/sale`, `kit/sale/ui/sale.js` and the standard library before writing a helper.
- Write the failing test, then the minimum that passes it, then tidy up. Server tests live next to the code in `internal/<module>/` and use `saletest.DB`, `saletest.NewCore` and `saletest.SendEvent`; browser tests live in `e2e/` and use `e2e/sale.ts`.
- Stay in scope: larger than expected → a `🆕` TODO; unrelated problems you spot get noted, not fixed.
- Run the nearest tests as you go:
  - Go: `. dev/env.sh && go test -run <TestName> ./internal/...` (without `dev/env.sh` the database tests are skipped and still look green; PostgreSQL and the module's database must be up: `make test` creates both).
  - Browser: `cd e2e && pnpm exec playwright test <file>`, with `make dev` running the current code.
- Mark it `- [x]` in the spec with a short note.

Delegating a TODO to a sub-agent? Its prompt carries the non-negotiable rules above **verbatim**: it cannot see this file.

When all the TODOs are done, go through the [gate](#milestone-review-gate), mark `### ✅` once `Done when` holds, and wait for approval. When all milestones are done, rename the spec to `DONE`.

### 4. Final check

Run everything once more: `make check`, `make test`, `make conforme`, `make e2e`, and `make audit`, which CI also runs. With several milestones, finish with a dev-review of the whole branch, in rounds as above: some defects only show between milestones. Fix root causes; never weaken or delete a correct test to get green. If one can't be satisfied, ask.

### 5. Hand off

Don't push or open a PR. Report:

- The branch, and how to review it all: `git log main..` and `git diff main...`.
- What changed and the result of each command in step 4.
- Anything uncommitted, and why.
- What SALE will have to review: new `stores`, `external_services`, `payer_purpose` or `all_payments`. SALE keeps the manifest it approved: a change applies only after SALE approves it. Tell the user to ask SALE, to keep old routes working until then, and that each merchant must accept new `all_payments` or `payer_purpose`. The `id` never changes.
- If commands, screens, tables or services changed, or you learned something worth remembering, suggest [dev-sync-skills](../dev-sync-skills/SKILL.md).

## Mode B: small feature without a spec

1. **Scope:** read the code it touches and the sibling paths that share its data. Ask what is missing in one round.
2. **Plan:** the files to change, the tests, and the check that proves it. **Wait for approval.**
3. **Branch** as in Mode A step 1.
4. **Implement** with Mode A step 3's discipline. Each phase of the plan is a milestone and goes through the [gate](#milestone-review-gate).
5. **Final check and hand-off** as in Mode A steps 4 and 5.

## Error handling

| Scenario | Action |
|---|---|
| TODO blocked | Mark `⛔` with the reason, continue with the next that doesn't depend on it, and list it at the end |
| Tests still fail after fixes | Report the output verbatim and ask |
| `Done when` fails | Treat it as a failing test. Never mark the milestone ✅ |
| `Done when` needs a person looking | Do the automatable part, give exact steps for the rest, and mark ✅ after they confirm |
| Docker isn't running or its ports are taken | Say so; `make test`, `make conforme` and `make e2e` need it. Never report them as passed |
| Tests fail after a kit update (`make kit` or the daily `actualizar` workflow) | Read `kit/CAMBIOS.md`: it says what to copy into the module's own files |

## Red flags

Logic written before its failing test · a milestone marked ✅ before its `Done when` passes · starting the next milestone without approval · committing without approval, or before a clean review round · a finding fixed without checking it is real · skipped tests reported as green · a correct test weakened to pass · a change in `kit/` · a comment that restates the code · a report that hides how the code diverged from the spec.
