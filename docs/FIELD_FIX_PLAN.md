# Field-report fix plan (30 Nov 2026)

From the session report on Multifruit Services / TEST MCP. Numbers match the report.
Nothing is coded yet. This plan needs approval first (CLAUDE.md §10).

## What the code shows (root causes)

| # | Cause in code |
|---|---|
| 1 | `write.Load` (internal/write/store.go:70) rejects any status other than `draft`; `Pending` lists only `draft`. The post loop marks a draft `failed` on *any* error, including a refused connection. |
| 2 | Posting already tags `[TMG-<id>]` and `FindPosted` looks it up after the sync. But the result is decided only once at the end of the call: if the call is cut off, nothing is marked and there is no lookup tool. |
| 3 | There is no reachability check before posting. `e.Tally.Do` fails inside the batch loop. |
| 4 | Posting never asks Tally which company it is serving on the port. |
| 5 | `mask.Text` runs on every answer (cmd/tallyguru/serve.go:43). Rule 5 masks any run of 9–18 digits. The stored draft keeps the real text, but the echo comes back masked, so a draft re-created from that echo (as draft 4 was) writes `XXXXXX4531` into Tally. **This is the real data risk.** |
| 6 | `alterable[before.Base]` (internal/write/change.go:84) decides by voucher type alone. Sales, Purchase and the notes are always refused. |
| 7 | internal/tools/tax.go:23 needs separate input and output tags. `mapping_status` doesn't know the GST report's needs. |
| 9 | internal/tools/core.go:536 has a fixed limit of 50 with no notice. |
| 10–15 | Audit GST checks, sync progress, missing voucher lookup, export row width, timeouts, `dash()` turning an empty reply into "-". |

## Batch A: posting safety (items 1–5). Do first, one commit

1. **Retriable drafts.** Draft states become `draft`, `failed` (kept, with reason), `unknown`, `posted`, `discarded`.
   `Load` accepts `draft`, `failed` and `unknown`, and refuses only `posted` and `discarded`.
   `drafts list` shows every state that isn't closed, with its reason.
   An `unknown` draft is re-checked (step 2) before it is posted again.
2. **Idempotent posting and status.**
   - Before posting, look up `[TMG-<id>]` in Tally itself with a small dated voucher query, not only the local DB. If it's found, mark the draft `posted` and skip it.
   - Mark the draft `sending` before the request, then `posted` or `failed` after. A draft still at `sending` on the next call becomes `unknown`.
   - New `drafts status <ids>` action returns pending, posted (GUID, voucher no., date), failed (reason) or "unknown, check". It checks Tally live.
3. **Pre-flight check.** Before any post or change, send one light request (company list) with a 5 s timeout.
   If the connection is refused, return: "TallyPrime isn't listening on port 9000. Is it open, with the server enabled under F1 > Settings > Connectivity?" Leave drafts as they are, not `failed`.
4. **Company check.** Using the same request, read the companies loaded on the port.
   Refuse to post if the target company isn't loaded. If several are loaded, check the target company by name in the request (SVCURRENTCOMPANY), as today.
   Warn when Windows shows more than one `tally.exe` process (process list only, no Tally internals).
5. **No silent narration changes.**
   - Leave narration, reference and party text in draft echoes and previews unmasked. The user typed them, so masking them protects no one.
   - Narrow rule 5 everywhere: mask long numbers only when a word like a/c, account, acct, IFSC, card or bank comes right before them. Keep the PAN, Aadhaar and mobile rules.
   - Add a guard: refuse a draft whose narration contains `XXXX` followed by digits ("this looks like masked text; send the original").
   - Unit tests: a challan ref stays whole, "A/c 1234567890" is masked, and a masked echo is refused.

## Batch B: blocked or wrong work (items 6–9, 12)

6. **Change accounting-only vouchers.** Read the voucher's inventory lines from the DB. Allow the alter when there are none, whatever its type. Refuse only when stock lines exist, and name them.
7. **Combined GST tags.** Add `cgst`, `sgst`, `igst` and `cess` tags covering both input and output, and split them by the voucher side (sales or credit note = output; purchase or debit note = input; journal = by Dr/Cr).
   The GST report error names the missing tag and gives the `mapping_set` call to fix it.
   `mapping_status` gets a "Reports ready: gst yes/no (why)" line.
8. **GSTIN per company and per series.** Add a setting to set a company GSTIN, plus an optional map from voucher number prefix or voucher type to GSTIN (VKG/VKGN/VKGCN → 23AAEF…).
   Add a `gstin` filter to GST reports and checks. It uses the local config only; nothing is written to Tally.
9. **ledger_balance.** Add `from`, `to`, `type` and `limit` (up to 500). Always print "Showing N of M entries; ask for a date range or export for the rest."
12. **Voucher lookup.** New `voucher` tool (type + number, or date + number) that returns every line with ledger, group, Dr/Cr and any GST split. It's a small text table read from the local DB.

## Batch C: friction (items 10, 11, 13–15)

10. Skip the GST-rate and CGST=SGST checks when the voucher has no sales, purchase or expense line, or when the other side is bank, cash or a GST ledger only (tax payment).
11. `sync_status` shows the reason for a full re-read (new DB, schema version, reset) and "month 96 of 160, about 4 min left".
    Look into why a re-read happened at all. Check the DB path and version stamp, and whether the auto-update removed the data.
13. Excel writer: always write every column, with blank cells left empty.
14. Every Tally call gets a timeout and a "Tally busy / no response after N s" message. Look into the reconnects (likely a long synchronous drafts or post call). Move posting to the background job pattern used by sync_now if it runs longer than ~60 s.
15. Pass Tally's actual reply through, or "no response from Tally (reason)". Never "-". Explain the authorisation line in plain words, e.g. "You declared on <date> that you're authorised for FY 2026-27".

## Tests

- Unit tests for each item, especially the state machine, mask rules, the alterable-by-lines rule and GST side split.
- Live tests on **TEST MCP only**: post with Tally closed (draft stays retriable), kill the call mid-post and check `status`, open the wrong company, two Tally windows.
- Measure tool-definition tokens after adding `voucher` and the `drafts status` action. Report against the ~2,400 budget.

## Order

Batch A (one commit, beta release), then B, then C. Each batch ends with its test results in this file.

## Batch A results (30 Nov 2026)

Done in code, unit-tested (`go test ./...` passes). Not yet tested live on TEST MCP.

- Draft states: `draft`, `sending`, `unknown`, `failed`, `posted`, `discarded`. Failed and unknown drafts stay in `drafts list` with their reason and can be posted again.
  A connection error (no reply) gives `unknown`, a refusal from Tally gives `failed`, and batches never sent go back to `draft`.
- Re-posting an unknown draft refreshes the books first and looks for `[TMG-id]`. If it's found, the draft is marked posted and not sent again.
  An unknown draft can't be discarded until it has been checked.
- `drafts action status ids` refreshes the books and reports each draft: posted (type, number, date, Tally id), failed (reason) or "unknown, check".
  An unknown draft that isn't found in Tally becomes `failed` ("safe to post again").
- Pre-flight check before every post and change: Tally reachable (with the plain port/F1 message), target company loaded on the port (otherwise it names what is open), and a warning when more than one tally.exe is running.
- Masking: long numbers are masked only after a/c, account, card, bank and similar words. Numbers after ref, challan, UTR, cheque, txn, bill, inv or order stay whole. PAN, Aadhaar and mobile are unchanged.
  Drafts whose narration, reference or party holds masked text (XXXX1234) are refused.
- Tool tokens: accountant with entry ~1,499 (limit 1,500); all ~2,371.
- Trade-off: a long number with no label in front (e.g. a bare account number in a narration) is no longer masked.

### Live test on TEST MCP (30 Nov 2026, test build driven over stdio; installed copy untouched)

| Test | Result |
|---|---|
| Draft with masked narration `ref XXXXXX4531` | Refused with "looks like masked text" |
| Draft with `challan ref 2072164531` | Echo and Tally narration keep the number whole |
| Post with Tally unreachable (copy of data folder, port 9099) | Plain port/F1 message; draft stays `draft` |
| Normal post (draft 3) | Posted, Contra no. 5; TB matches Tally |
| Post cut off 3.5 s in (draft 4) | List shows "unknown, check"; `status` finds it in Tally (Contra no. 6); re-post refused. One voucher in the books, no duplicate |
| Wrong company open on the port | Not run live: it would need a post aimed at a company other than TEST MCP |

Found during the test and fixed: draft ids restart when a company's local data is rebuilt. TEST MCP's drafts table was empty, but Tally already held a July voucher tagged `[TMG-2]`, so a re-check would have taken that old voucher for the new draft 2.
The marker is now `[TMG-<id>-<6 random hex>]`. Older drafts without the random part are matched on marker plus date.
The empty drafts table also points to item 11: local data was rebuilt at some point, and the cause is still to find.

## Batch B and C results (3 Dec 2026)

Unit tests pass (`go test ./...`). Tool tokens: accountant with entry ~1,498 (limit 1,500), all ~2,370.

| # | Done | Live check |
|---|---|---|
| A+ | Change drafts use the unique `[TMG-<id>-<random>]` tag too | Alter of TEST MCP Sales 1 confirmed by its tag |
| 6 | Sales, purchase and note vouchers: Tally is asked for that voucher's stock-item lines (one-day, one-voucher request). An alter is allowed when there are none, refused when there are some, and refused when Tally can't be asked | Sales 1 on TEST MCP altered; TB matches |
| 7 | Combined tags `cgst`, `sgst`, `igst`, `cess`; one-ledger books get these as the suggestion. The GST report error says which tag to set; `mapping_status` shows "GST report: ready/not ready" | Multifruit's GST report runs. The field failure was probably from before mapping or from the local data reset (see 11) |
| 8 | `run_report gst` with `gstin` + `series` (number prefixes or voucher types). The pairing is saved in that company's local data, so `gstin` alone works next time. VKG matches VKG174 and VKG/175, not VKGN12 | Multifruit 23AAEFV6617J1Z1 = VKG, VKGN, VKGCN: output ₹1,20,733.94 for FY 2026-27 to date. Its tax payments aren't in those series, so set-off/paid shows 0 |
| 9 | `ledger_balance`: `from`, `to` (date or month), `type`, `entries` up to 500. It always says "Showing N of M" or "All M" | Sep 2026 HDFC: "All 2 matching entries" |
| 12 | `run_report name=voucher` (type + number, date in `from`): every line with group and Dr/Cr | VKG174 and TEST MCP Sales 1 |
| 10 | GST rate and CGST=SGST checks are skipped when a voucher has no sales, purchase, income, expense, asset or stock line (tax payments and set-offs) | Unit test |
| 11 | Sync says why it does a full read (first sync or reset data, TB mismatch, counter went back, too many changes). Progress shows "Jul 2021 (96 of 160, about 2m10s left)", and `sync_status` keeps the reason beside the month line | Not run live: needs a full sync |
| 13 | Excel: empty cells are written, so every row has every column | Unit tests |
| 14 | `drafts` post and status answer within 45 s. Longer runs carry on in the background, the result shows on the next `drafts` call, and a second post meanwhile is refused | Unit test |
| 15 | `sync_status` authorisation line in plain words; post replies give Tally's answer or "no reply from Tally (reason)" | TEST MCP |

Cause of the reset (item 11): only the panel's "forget company", `tallyguru forget`, or a change of the company's GSTIN (the data folder name holds it) start a new local database.
Which of these happened to TEST MCP is unknown. The unique tag makes a reset harmless for posting.

Still open: the wrong-company check isn't tested live (it would need a post to a company other than TEST MCP); the GSTIN filter covers the GST report only (not run_audit or company_list); and a release so the installed copy gets these changes.
