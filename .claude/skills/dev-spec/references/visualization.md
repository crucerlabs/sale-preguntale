# Spec visualization: the HTML overview

**Audience: you, the visualization sub-agent** spawned by dev-spec step 4. You receive a spec path; read it, build ONE self-contained HTML page that makes the spec reviewable at a glance, and return where it is. Do not spawn further sub-agents.

**A five-minute read whose top works as a visual skim.** Diagrams are the payload, prose is the fallback, and detail grows down the page. Never replay decisions the user already made. The reader may not be a programmer: write the header, flows and mockups in plain words, in the spec's language.

Copy the CSS and the diagram, card and table markup from [change-overview-template.html](../../dev-pr/references/change-overview-template.html), and follow the drawing rules in [change-overview.md](../../dev-pr/references/change-overview.md#drawing-rules). Ignore the template's chips and stat strip.

## Sections, in order (omit one with nothing to show)

1. **Header**: an `<h1>` and **one sentence** (problem → outcome). No chips, no stats.
2. **Mockups**, if a screen changes. Rules [below](#mockups). They go first because they are what the user can judge best.
3. **Component map**: what gets built and where it plugs in. Every part the spec adds or edits plus its direct neighbours, ≤ 10 boxes. For a module that is usually: screen → route → service → table, with SALE as the dashed neighbour (`proposal` out, `payment.paid` in). Real names (`propina.Service`, `tips`), arrows labelled with ≤ 3 words, and a legend: new · changed · outside this module.
4. **Main flow**: a sequence diagram of the one end-to-end path the feature exists for, e.g. payer → screen → module → SALE → bank → `payment.paid`. Shade the part that runs only under a condition; early exits are red dashed returns.
5. **Flows**: one **scenario → result** table (≤ 8 rows, a few words per cell) covering the happy path and the failures the spec decides: expired pass, SALE rejects the amount, nothing to offer.
6. **Decisions**: two columns, ≤ 5 one-liners each. **Ours** (reversible) vs **Forced** (by the contract or the code). Only the non-obvious ones, then ≤ 4 accepted risks. Something nobody can settle yet is marked `blocked` with what unblocks it.
7. **Contracts**: one card per route, event or outgoing call the spec adds or changes, with a realistic example and one row per decided outcome.
8. **Data**: one card per new or changed table, new columns tagged among the existing ones.
9. **Changes by component**: terse `file · ≤ 6 words · new/edit/no change` rows, including `sale.module.json`.
10. **Milestones**: one row each in dependency order: number, name, one-line **Done when**, status.

## Clutter rules

- No text block between the header and the first picture.
- Diagram labels are 1–4 words; sentences go in captions.
- A fact appears once. Cut what the reader would assume.
- An undecided item goes in your return note. Never invent an answer.

## Mockups

A wrong screen is caught in seconds, a wrong paragraph never. Render the screens the spec decided in real HTML/CSS.

- **Decided behaviour only.** One view per new or changed screen **plus one per state a decision created**: nothing to offer, error, saved, expired session.
- **Look like the module, not like the page.** Use the rules and variables of `kit/sale/ui/sale.css`, scoped to the mockup's container, and the markup of the existing screens in `internal/*/screens/`.
- **Phone frame + switcher.** About 390px wide, one view at a time behind a segmented switcher. Label which app opens it: SALE (`customer`), SALE Cobros (`team`) or SALE Negocio (`merchant`).
- **Copy** in Mexican Spanish, de tú, short, with the spec's wording. Amounts as `$118.00`.
- **List every invented value** in your return note so nobody reads it as a decision.

## Fixed rules

- Self-contained: no outside scripts, styles or fonts.
- Light and dark both readable for the page. The mockups keep the light look of `sale.css`.
- No sideways scroll of the page on a phone: wide diagrams scroll inside their own box.
- After a spec change, re-read the spec first, then edit the same file.

## Deliver

Write it to `scratch/specs/<slug>-overview.html`. If the session has the Artifact tool, publish that file, following the tool's own page guide, and reuse the same link on updates. Return the link or the path, the invented values and any undecided item you found.

Before returning, check that every milestone, changed contract and changed table in the spec appears once, that every changed screen has a mockup, and that both themes are readable.
