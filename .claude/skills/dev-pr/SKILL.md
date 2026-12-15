---
name: dev-pr
description: "Create or update a GitHub Pull Request and its description. Use when asked to \"create a PR\", \"open a pull request\", \"write the PR description\", \"update the PR\", \"abre un PR\", or casual phrasings like \"can you PR this?\". Optionally adds screenshots or a visual change overview. Part of the dev-* family (dev-feature and dev-debug leave the branch ready)."
---

# dev-pr

Create or update the PR of the current branch, or of a PR URL. Infer what you can from the branch, the commits and the diff; ask only for what you can't. If the profile's [§6](../_shared/project-profile.md#6-pull-requests) sets a format, it wins over this one.

## 1. Check the branch is ready

1. `git rev-parse --abbrev-ref HEAD`: on `main` → stop; a PR needs a branch (`feat/<slug>` or `fix/<slug>`).
2. `git status --porcelain`: uncommitted changes → stop and tell the user. It is usually a milestone still in review or waiting for approval. Commit only after a clean [dev-review](../dev-review/SKILL.md) round and their approval.
3. `git fetch origin`. If `main` moved, offer to bring it in. The daily `actualizar` workflow commits there.
4. `make check`, `make test`, `make audit` and `make e2e` (which includes `make conforme`) must have passed on this code: CI runs the same. Not run since the last change → run them. Never write in a PR that something passes without having seen it.
5. Nothing secret or personal goes out: look through the diff for real secrets, passes, `payer_ref`, phones, and `.env` files. The repository may be public.
6. Commits not pushed → ask, then `git push -u origin <branch>`.

Does a PR already exist? `gh pr list --head <branch> --state open --json number,title,body,baseRefName`. If so, this is an update. With a URL: `gh pr view <url> --json number,title,body,headRefName,baseRefName`.

## 2. Read the change

`git log origin/main..HEAD --oneline` and `git diff origin/main...HEAD`. Always read the actual diff. A `kit/` update is one line in the description, not a summary of the kit.

## 3. Title

Conventional Commits in English, saying what it does for someone, not how:

```
feat: let the merchant offer a fixed tip
fix: count a tip once when its event arrives twice
```

Show the title and the body to the user before creating the PR.

## 4. Body

In the language of the repository's earlier PRs; with none, the user's.

```markdown
<1–2 sentences: what changes and why, in terms of what people see.>

## What changes
- **<Capability or fix>**: what it does now.

## SALE reviews this
- <Only if sale.module.json or icon.png changed: what changed. SALE approves it before it applies; `id` never changes.>

## How to try it
- <what the person does> → <what should happen>

## Checks
- `make check`, `make test`, `make audit`, `make e2e`: pass
```

Rules:

- **Scale it to the change.** Under ~50 lines: the sentences, the checks and at most two bullets. The template is a ceiling, not a quota: drop every section with nothing to say.
- **One sentence per bullet**, about something a person or SALE can notice. Tests, refactors and helpers are already in the diff.
- Say what the reader can't see in the diff: what was left out on purpose, a migration that needs care, a new variable to configure before publishing.
- **How to try it** starts from `make dev` and http://localhost:8780. Include it when a screen or a payment changes, with the failure that matters too.
- Re-read it once and delete. If a small change runs past ~20 lines, cut.

## 5. Create or update

```bash
gh pr create --base main --title "<title>" --body-file <file> --assignee @me
gh pr edit <n> --body-file <file>
```

- **Labels:** only those that exist (`gh label list`): `enhancement` for `feat`, `bug` for `fix`, `documentation` for `docs`.
- **Updating:** keep verbatim what a person added (images, notes, checked boxes). If the current body differs a lot from this format, show the new one and ask first.
- Breaking something for merchants already using the module (a removed screen, data that changes meaning) goes in the first sentence.

Then give the URL and look at CI: `gh pr checks <n>`. If it fails, [dev-debug](../dev-debug/SKILL.md).

## 6. Screenshots (when a screen changes)

Offer them; a picture beats a paragraph. With `make dev` running the new code:

```bash
cd e2e && pnpm exec playwright screenshot --device="Pixel 7" \
  "http://localhost:8782/?install_id=00000000-0000-0000-0000-000000000001" ../scratch/customer.png
```

That works for screens that open without a pass (`/` and `/team` in Propina). The owner's screen needs a session: in a test, use `openMerchantScreen` from `e2e/sale.ts` and `page.screenshot`.

Look at each image before handing it over; it must show only sample data. `gh` can't attach images: give the user the paths so they can drag them into the PR.

## 7. Change overview (only if asked)

A visual page with the architecture, the main flow, the contracts, the data and the files. Build it only when the user asks ("with overview", "show me the changes").

1. Spawn one `general-purpose` agent with the refs, the PR number and [references/change-overview.md](references/change-overview.md) as its recipe.
2. If it published a link, add it as the last line of the PR body, and tell the user the page is private until they share it.
3. It never holds up the PR: if it fails, say so in one line.

## Error handling

| Scenario | Action |
|---|---|
| `gh` isn't signed in | Ask the user to run `gh auth login`; meanwhile give them the title and body |
| The branch has nothing new against `main` | Say so and stop |
| Conflicts with `main` | List the files and ask; never resolve blindly |
| A check fails | Don't open it as ready: say which one fails and ask whether to open a draft |
