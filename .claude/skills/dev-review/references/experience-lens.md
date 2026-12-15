# Experience lens (UX · DX · AX)

**Suggest only changes that make nothing worse.** No axis gets worse and at least one gets clearly better. Anything that trades one for another goes to the user as a trade-off, never as a recommendation.

| Axis | Who | Asks |
|---|---|---|
| **UX** | whoever pays, the team that charges, the owner | Is it faster, clearer, less stuck? |
| **DX** | the next developer of this module | Can they understand, change and test it without reading three other files? |
| **AX** | the next agent that works here | Can it find things, trust what it reads, and check its work with a command? |

## Checks

Walk every changed screen and file. Mark each `ok: <why>`, `n/a`, or a candidate.

**UX**

| Check | Candidate when |
|---|---|
| States | a screen lacks its loading, empty or error state, or the error has no way forward |
| Feedback | saving or proposing shows nothing, or succeeds silently (Propina says "Guardado.") |
| Amount | the total isn't visible before going on, or what the screen shows differs from what SALE will charge |
| Steps | the payer types or chooses something the module already knows |
| Touch and phone | a target under ~44px, something that needs hover, the wrong keyboard for a number |
| Frame size | from 320 to 1440px wide, or in a short frame (rotated phone), something is cut or scrolls sideways, fields stretch, or the main button is out of reach |
| Accessibility | an input without a label, an error without `role="alert"`, meaning given only by colour |
| Words | not Mexican Spanish de tú, long, technical, or a different name for the same thing |
| Look | own styles where `sale.css` already has the piece |

**DX**

| Check | Candidate when |
|---|---|
| Names and signatures | a function does something its name doesn't say |
| Testing | a new rule can only be tested through the browser |
| Setup | a new variable missing from `dev/env.sh`, a new step missing from `README.md` |
| Errors | a log that doesn't say what failed, or a start that doesn't say which variable is missing |

**AX**

| Check | Candidate when |
|---|---|
| Finding things | a generic name (`data`, `helper`, `utils`), or one that collides |
| One source of truth | a limit, price or list lives in two places that must change together |
| Self-check | nothing runnable proves the change works |
| Lying signals | a check that can be green with broken code, like skipped database tests |
| Recorded traps | the code works around something odd without a one-line reason |

Duplication and unneeded layers belong to **Cleanup**, placement and responsibilities to **Architecture**. Don't report them twice.

## Harm gate

A candidate becomes a suggestion only if its fix:

1. makes **no axis worse**: mark each `+`, `0` or `−` with `file:line` evidence; no evidence means `0`;
2. changes no behaviour beyond what the change intended, and adds no risk to money, privacy or the contract;
3. is small: a few lines, no new abstraction, dependency or design.

A `−` on any axis makes it a **TRADE-OFF**, with both sides. Never taste, formatting, or something that is already a defect.

## Output

```
UX+ DX0 AX+ | file:line | what the person hits today | smallest fix | why it is safe
TRADE-OFF | UX+ DX− | file:line | what each side wins and loses
```
