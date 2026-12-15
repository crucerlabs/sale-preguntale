# Failure patterns in module work

What breaks in a module even when every rule is known. Read the sections that match your change **while writing the code**, not after.

The basic rules (money, `install_id`, events, screens, secrets, tests) are in the [project profile](../../_shared/project-profile.md), §9, together with the failures found in this module. They are not repeated here. Found a new one? It goes in §9: `make kit` replaces this file.

## 1. Sibling paths

A rule applied to one path and forgotten in its twin. List every place that reads or writes the same data:

| Changed here | Often forgotten here |
|---|---|
| `customer` screen | `team` screen, which can propose too |
| Validation when the owner saves | Validation when the payer proposes, with what is saved today |
| What the screen offers (a price, a percent) | What `POST /proposals` accepts |
| The hint the browser calculates | The amount the server calculates, rounding included |
| A new value in `metadata` | The `payment.paid` handler that reads it back |
| A new table or column with `payer_ref` | The `payer.forgotten` handler |
| A new screen, event path or outside service | `sale.module.json` and the routes in `cmd/server/main.go` |
| A change of `id` | The `e2e/` tests that name the module |

## 2. Order and timing around a payment

- Validate everything before calling SALE, propose, then save. Saving before SALE has checked the pass lets anyone fill the database.
- Save before answering with `proposal_id`: once the browser has it, the payment can happen.
- A proposal lasts 10 minutes and may never be paid, with no event to tell you. Don't reserve stock or a table forever on a proposal: count only what is paid, or let the reservation expire.
- The same person can propose twice and pay both. Two people can propose the last item at once, and by the time `payment.paid` arrives the money has moved: decide what the merchant sees.
- Prices can change between opening the screen and proposing. The server decides with today's; saved orders keep the amount they were proposed with.
- `payment.paid` can arrive for something you don't have, with no `metadata` of yours (always, if you use `all_payments`). Ignore it without an error, or SALE keeps retrying.
- Events can arrive out of order. Use the date of the event (`PaidAt`), not the time it reached you.

## 3. Who can do what

- The payer's pass is checked by SALE only when you propose. A `customer` or `team` route that reads or writes without proposing is public: return only what anyone may see.
- Orders, totals and lists belong to the owner: `AsMerchant`, with the `install_id` it returns. One taken from the body is a hole even behind `AsMerchant`.
- An `id` in the URL or body is looked up together with its `install_id`. Not found and someone else's give the same answer.
- Narrowing or widening a query: test it with two merchants, one of them with nothing.

## 4. Input and limits

- Bound everything that comes from the browser: amounts, text length, list size, repeated items. `sale.ReadJSON` only caps the body size.
- Negative quantities, zero and overflow change the total. Check each line, not only the sum.
- SALE rejects a concept over 40 characters. One built from product names needs a limit that counts characters, not bytes: `ñ` is two bytes.
- `percents.split(",").map(Number)` and its kind turn empty text into `0` and letters into `null` once in JSON. The server validates again.
- The manifest has its own limits (`name` 30, `description` 200, `payer_purpose` 40, `keywords` up to 10 of 30 without repeats, `website` https, `icon` square PNG of 128 to 512 px and up to 256 KB): `kit/contract/schemas/manifest.schema.json`.

## 5. Outside services

- Decide and write down four things: time limit, what happens if it fails, whether repeating is safe, and what data is sent.
- A call caused by an event goes after answering it, so it has to survive a restart: save the pending work in the same transaction and process it apart.
- Never from the screen: the browser blocks it.
- Not knowing is not a "no": a failed lookup is neither stored nor treated as "doesn't exist".

## 6. Tables and migrations

- A migration already on `main` is never edited: goose doesn't run it again. Add the next number.
- `00001` stays: `sale.Receiver` uses that table.
- Migrations run before the new version starts, while the old one is still serving: adding a column must not break it. `NOT NULL` needs a default.
- Put the rule in the table too (`CHECK`, `UNIQUE (install_id, …)`), so a race can't break it. Uniqueness is per merchant.
- The index starts with `install_id`, like the queries.

## 7. Screens inside SALE

- `sale:ready` goes after the content is usable, within 8 seconds. An owner's screen that failed to load still sends it, with its error and its retry.
- The frame can't open windows or leave the page: no outside links, no native form submit. Listen to `submit` and call `preventDefault`.
- An expired pass is normal (15 minutes for the payer). Show the message from the server; don't retry alone.
- Show amounts with `pesos` and read them with `toCents`, both in `sale.js`.
- The inputs need a label, errors go in `#problem`, and everything works with a thumb at phone width.

## 8. Tests that look green and aren't

- `go test ./...` without `dev/env.sh` **skips** the database tests. Use `make test`, or look for `SKIP` with `-v`.
- `make conforme` and `make e2e` test the module already running on port 8782. Go, HTML, JS and migrations load at startup: restart `make run` first or you test the old code.
- `saletest.Core` accepts any pass and any amount. A test that only uses it doesn't prove SALE accepts the proposal.
- The browser tests share the data of earlier runs: compare with the value before paying, not with a fixed total.
- For each permission, one test without a pass and one with another merchant's. For each event, one repeated and one that isn't yours.
- Assert the exact cents, not that the call succeeded.

## 9. Before handing off

- A new variable goes in `dev/env.sh`, and the module says which one is missing when it starts.
- `stores` says what the tables really keep, and for how long.
- No leftovers of Propina: names, tables, texts, `sale.module.json`.
- Comments and docs whose facts you changed are up to date.
