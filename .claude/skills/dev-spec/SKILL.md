---
name: dev-spec
description: "Use when planning a module feature that takes more than one step, before building it: clarify requirements, check them against what SALE allows, read the code, and write a milestone/TODO spec plus a visual HTML overview (with screen mockups when the feature changes a screen). Phrases like \"plan this\", \"write a spec\", \"planéalo\". Part of the dev-* family (dev-feature implements the spec, dev-debug handles bugs)."
---

# dev-spec

Create an implementation spec. First read [../_shared/project-profile.md](../_shared/project-profile.md), [references/spec-format.md](references/spec-format.md) (file naming, milestones, TODO markers, commit format) and `CLAUDE.md`. Talk to the user in their language and without jargon: they may not be a programmer.

**Start from feasibility.** If [sale-viabilidad](../sale-viabilidad/SKILL.md) has not run for this idea, run it first; its table goes into the spec as is. Anything missing from [capabilities.md](../../../kit/contract/capabilities.md) does not exist: it never becomes a TODO.

## Critical: preserving user input

- **Every detail matters.** Requirements, edge cases, examples and reasoning go into the spec **verbatim**: never summarize or silently omit. What seems obvious while planning isn't during implementation.
- **Discover the status quo yourself.** Never ask the user how existing code or the contract works. Ask only about decisions for *new* behaviour.
- **Surface assumptions.** List what you are inferring (defaults, limits, who sees what) and let the user correct it before you write the spec. A silently wrong assumption is the costliest defect to unwind.
- **Never guess payloads.** What SALE sends and accepts is in `kit/contract/` (`openapi.yaml`, `schemas/`, `examples/`). For any other service the module will call, ask for BOTH a real sample and the official documentation.
- **Flag concerns, don't silently fix:** ⚠️ something incorrect or in conflict with the code or the contract (say why), 💡 a better alternative exists. The user decides; record the decision in the spec.

## Process

### 1. Clarify

Start with intent: if the request doesn't say what outcome it serves, for whom (payer, team, owner) or what success looks like, ask that first. Never re-ask what was already stated. Keep turns short. Clear choices → multiple choice with the recommended option first; independent multiple-choice questions may go together (up to 4 per AskUserQuestion call), open questions go one per message.

A request bundling independent features → propose separate specs. Reframe vague asks ("que sea rápido", "que no falle") into something checkable. Stop once the goal has checkable success criteria, and close with a short understanding note: outcome, limits, success criteria, with what the user said kept apart from your assumptions.

### 2. Analyze (read-only)

Read the code the feature touches. Delegate to parallel sub-agents only when there are several independent areas; each prompt carries the feature description and the understanding note **verbatim**, says read-only, and asks for text back: reference files, components to change, questions for the user.

Cover every row that could apply. "No changes here" is a cheap answer; a missed row is a half-built feature.

| Area | Where |
|---|---|
| Module logic and routes | `internal/<module>/`, wired in `cmd/server/main.go` |
| Screens (`customer`, `team`, `merchant`) | `internal/<module>/screens/`, rules in `kit/contract/screens.md` |
| Events (`payment.paid`, `payer.forgotten`) | handlers passed to `sale.Receiver`, rules in `kit/contract/events.md` |
| Tables | `migrations/` |
| Manifest | `sale.module.json`: `screens`, `events`, `payer_purpose`, `stores`, `external_services`; how merchants find it: `icon`, `website`, `keywords`, `business_types` |
| Ready-made pieces | `kit/sale/`, `kit/sale/ui/sale.js`, `kit/saletest/` |
| Browser tests | `e2e/`, helpers in `kit/e2e/sale.ts` (imported through `e2e/sale.ts`) |

### 3. Assemble

**Gate: no open questions survive into the spec.** Before writing the file, every question, ⚠️ and 💡 has a recorded answer. Only what the user *cannot* decide stays unresolved (a payload sample from a third party, something missing in SALE): mark it `⛔ _(blocked: …)_` and name what unblocks it.

A question you answered for the user is an assumption, not an answer. Naming and which existing pattern to copy are yours, recorded as Key Decisions; anything that changes *what gets built* or *how it behaves* goes back to the user. Explain the options briefly, 2–3 at most, recommendation first, one line of trade-off each. Add no scope the user didn't ask for.

- Write one spec per spec-format.md. Each milestone carries a checkable **Done when**.
- Cut milestones into **pieces that can be tested on their own**, in dependency order; better a thin slice that works from screen to table than a layer that does nothing yet. Inside one: manifest and migration, logic, routes and events, screens.
- Every complete flow has a TODO for its test in `e2e/`, in the milestone that completes it.
- Check that every user-provided detail is present and unaltered.
- If the feature changes a screen, add a `## Mockups` section: one ASCII wireframe per new or changed screen and per state a decision created (empty, error, saved). Draw it after the gate: a wireframe of an undecided state quietly decides it.
- If it stores something new or calls another service, say what changes in `stores` and `external_services`: SALE reviews both.
- Write to `scratch/specs/DRAFT-<slug>.md`.

### 4. Review with the user

Re-read the spec end to end first: fix contradictions and pin down anything that reads two ways. If a decidable question surfaces, go back to step 3's gate.

**One milestone** → review the `.md` directly; build the HTML only if the user wants to see a screen (header + Mockups only).
**Two or more** → build one self-contained HTML overview. Delegate it to a `general-purpose` sub-agent so the markup stays out of your context: give it the spec path, whether it touches screens, and [references/visualization.md](references/visualization.md) as its recipe.

Share the link or path and fold the feedback back into both files. The overview is the **reading copy**; the `.md` stays the source of truth that dev-feature edits. The spec stays `DRAFT` until dev-feature picks it up.

## Error handling

| Scenario | Action |
|---|---|
| The idea needs something SALE doesn't offer | Say so and propose the closest thing that is possible. Never simulate it |
| No sample or docs for an outside service | Spec everything else; mark the dependent TODOs `⛔` _(blocked: needs …)_. Never invent fields |
| A sub-agent returns nothing useful | Re-run once with a narrower prompt, then analyze that area yourself |
| The mockup shows something the spec doesn't say | An undecided detail surfaced: decide or ask, write it into the spec, then update the overview |
