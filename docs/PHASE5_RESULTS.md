# Phase 5 results (closed 18 Nov 2026 by the author)

## Steps 1–4: voucher entry, draft → preview → post (17 Nov 2026)

New package `internal/write` and three tools: `draft_voucher`, `list_drafts` (with discard) and
`post_drafts`.

- **Write guard:** writes refuse every company except TEST MCP unless `ALLOW_LIVE_WRITES=1`.
  This is separate from `ALLOW_LIVE`, so being allowed to read a live company never allows writing
  to it. Backups are refused (posting needs the live company).
- **Checks on every draft, run again at posting:**
  - Ledger and voucher-type names exist. If only the case differs, they are corrected to Tally's
    spelling. Close names are suggested, never picked automatically.
  - Dr = Cr to the paisa.
  - The date is not before the books begin, with a warning for future dates.
  - Payment, receipt and contra entries need a cash or bank ledger.
  - Duplicate party + reference in the same financial year (in Tally or in another draft).
    Overriding needs `override_duplicate`.
  - GST warnings: IGST vs CGST+SGST by party state (from a valid GSTIN, else the ledger), an unusual
    rate, CGST ≠ SGST.
  - A TDS-tagged expense with no TDS line, and a 17(5) tag.
- **Posting:**
  - Batches of 50.
  - Each voucher carries "Posted via Tally MCP by Guru [TMG-id]" in its narration.
  - After posting, an incremental sync runs. Each draft is matched to its Tally voucher by that
    marker, so the result is known per voucher even when a batch is partly rejected.
  - Each draft is logged to `writes.jsonl` with its GUID.
  - The trial-balance check runs after the post.
- **Item invoice:** the XML (Invoice Voucher View, inventory lines with accounting allocation) and
  the checks (stock item exists, sign follows the voucher type) are built and unit-tested. It is
  not yet posted on TEST MCP, which has no stock items.

### Trial on TEST MCP

- One each of payment, receipt, journal, contra and sales (CGST+SGST): drafted in 15–80 ms.
- Posted **5 of 5** in 9.6 s, mostly the sync afterwards. The trial balance matches Tally.
- The HDFC Bank entries appear in the books.
- A wrong ledger name ("Rent Expense") was refused with "did you mean: Rent?".
- Re-drafting the posted sale was refused as a duplicate (same party and reference, from Tally).
- Peak RAM: 17.3 MB.

### Tool definitions

The accountant profile with entry tools is **~1,429 tokens**, against the 1,500 target. The masters
and changes tools still have to fit, so the descriptions must be trimmed or tools merged before
they are added.

## Step 6: masters (17 Nov 2026)

`draft_master` creates or alters a ledger, group, stock item, unit or cost centre. On alter it
changes only the fields given and keeps the current values ("Now: ...") as the undo record. To fit
the token target, `list_drafts` and `post_drafts` were merged into one `drafts` tool (list, post
or discard). The `number` field was dropped because Tally numbers vouchers itself, and the item
unit is taken from the stock item.

- **Checks:**
  - The name doesn't already exist (or must exist, for an alter).
  - The parent group exists (with suggestions if not).
  - GSTIN format, state code and check digit; the state is taken from the GSTIN, and a different
    state given is refused.
  - A known state name.
  - A warning when a customer or supplier has no state.
- **Posting order:**
  1. Masters first, one request each, so each result is known.
  2. Sync.
  3. Vouchers in the same post are checked again against the new masters, then posted.
- **Fixed on the first trial:** the state sent in the old single field (`LEDSTATENAME`) was dropped
  by TallyPrime. State and GSTIN now go in the dated GST registration and mailing-address lists,
  with the old fields kept for older releases. An alter of the state keeps the existing GSTIN.
- **New warning:** "company state not set in Tally". TEST MCP has no state, so IGST vs CGST+SGST
  can't be judged there. Before, the check was skipped without saying so.

### Trial on TEST MCP

- **Masters posted 8 of 8:**
  - unit Kg;
  - stock item Steel Rod (HSN 7214);
  - ledger Indore Metals with an MP GSTIN (state filled from the GSTIN);
  - state alters for Shyam Enterprises and Indore Metals;
  - group Office Costs;
  - cost centre Indore Branch.
- Re-reading from Tally shows the states and registration types stored.
- Creating an existing "Rent" was refused ("use action alter").
- **Item invoice posted:** 10 Kg Steel Rod × 100 + CGST/SGST, allocated to Sales 18%. Stock shows
  −10 Kg, and the trial balance matches Tally.
- **Tool definitions:** the accountant profile with entry and masters is ~1,492 tokens (target 1,500).

### Next

1. Alter, cancel and delete (`draft_change`). There is no room left under 1,500 tokens, so it needs
   its own module (`changes` is already separate in the config) or fewer tools elsewhere in that profile.
2. Credit and debit notes and the stock journal on TEST MCP.
3. The full test run: a batch of 50, wrong inputs, and Tally rejecting part of a batch.

## Step 7: alter, cancel, delete (18 Nov 2026)

`change_voucher` is in its own `changes` module, off by default in the accountant profile (author's
decision, 18 Nov 2026). With it switched on, the tool definitions are ~1,663 tokens, over the
1,500 target only while it is on. The size test reports this case without failing.

- **Step 1:** find the voucher by type and number (and date if the number repeats). The preview
  shows Now and After and a one-time word (e.g. `DELETE-4754`) that the user must type. There is no
  default between cancel and delete (author's decision).
- **Step 2:** `draft_id` plus the typed word.
  - A wrong word is refused.
  - The voucher must still match the preview, else nothing is posted.
  - Tally finds the voucher by date, type and number (see the trial below).
  - The result is confirmed from the refreshed books: the GUID is gone, cancelled is set, or the
    new narration marker appears.
- **Undo:** the full before-voucher goes to `writes.jsonl`.
- **Not allowed here:** altering sales, purchase and notes, because they may hold stock lines the
  local books don't keep. Cancel and delete work for those types.
- **Kept apart:** change drafts can't be posted through the `drafts` tool.

### Trial on TEST MCP

- Prepared an alter of Payment 14 (25,000 → 26,000), a cancel of Contra 4 and a delete of Journal 5.
- A wrong word was refused.
- `drafts` refused to post a change draft.
- **First post (18 Nov 2026) failed safely but left one wrong entry:**
  - Identifying the voucher by GUID (`TAGNAME="GUID"`) is not recognised by Tally.
  - The alter created a new voucher instead (Payment 15, 26,000). The check after posting reported
    "Not done", and the extra voucher was deleted at once.
  - The cancel ("empty object") and the delete ("Voucher does not exist") changed nothing.
- **Fix:**
  - Vouchers are now named by date (`1-Jul-2026`), type and number.
  - A failed alter now looks for a voucher carrying its marker and reports
    "Tally created a NEW voucher… delete it".
- **Second post: all three done, and the trial balance matches Tally.**
  - Payment 14 now shows 26,000.
  - Contra 4 is cancelled.
  - Journal 5 is gone (Professional Fees: 3 entries, 45,000).
  - HDFC Bank 4,02,360 = 3,98,360 − 1,000 + 5,000.
  - Each change took 8–26 s, mostly the sync afterwards.
- **Note for Tally edits:** voucher numbers can repeat when a type has manual numbering.
  `change_voucher` asks for the date when the number is not unique.

## Step 8: notes, stock journal, full test run (18 Nov 2026)

- **Credit note** (sales return, Ram Traders) and **debit note** (purchase return, Gupta Suppliers)
  posted as accounting vouchers.
- **Stock journal**: items only, qty < 0 going out. The XML uses `INVENTORYENTRIESOUT.LIST` and
  `INVENTORYENTRIESIN.LIST` (Consumption Voucher View). A journal with nothing going out, or with
  ledger lines, is refused.
  - Posted: Steel Rod −2 Kg → Steel Scrap +2 Kg.
  - Stock after: Rod −12 Kg, Scrap +2 Kg (value −80), as expected.
- **Batch of 51 journals** (two batches: 50 + 1):
  - One of them used a ledger that was renamed in Tally behind the server's back (local books kept
    stale on purpose).
  - Result: **"Vouchers posted 50 of 51. Not posted: 53. Tally said: Ledger 'Temp Reject Ledger'
    does not exist!"**, so the rejected voucher is named one by one even inside a partly rejected
    batch.
  - The trial balance matches Tally. Time 9.9 s including the sync afterwards, which works out to
    about 3 minutes per 1,000 vouchers (target: a few minutes).
- **Wrong inputs refused at draft:**
  - unknown ledger (with "did you mean");
  - Dr ≠ Cr;
  - date before the books begin;
  - payment without cash or bank;
  - unknown voucher type;
  - duplicate party + bill no.;
  - existing master on create;
  - bad GSTIN or GSTIN/state mismatch;
  - one-sided stock journal;
  - wrong confirmation word;
  - a change draft sent to `drafts`.

## Phase 5 against its targets

| Target | Result |
|---|---|
| All voucher types | Payment, receipt, journal, contra, sales and purchase (accounting and item invoice), credit and debit notes, stock journal: all posted on TEST MCP |
| Masters | Ledger, group, stock item, unit, cost centre: create and alter posted |
| Changes | Alter, cancel and delete with before/after and a typed word: all three done |
| Zero wrong postings | One wrong entry happened: the first alter (by GUID) created a new voucher. The post-check flagged it at once and it was deleted. The method is fixed, and a failed alter now reports any voucher it created. No wrong entry remains |
| Trial balance after every post | Matched Tally every time |
| 1,000 vouchers in a few minutes | ~3 min per 1,000, extrapolated from 51 in 9.9 s |
| RAM | 14–19 MB peak in all write runs |
| Tool definitions < 1,500 | Accountant with entry and masters ~1,499. With the optional changes module on, ~1,663 (author's choice) |

Open for later phases:
- altering sales, purchase and notes (stock lines aren't in the local books);
- cost-centre allocation on voucher lines;
- bill-wise references on party lines;
- writes on a live client still need `ALLOW_LIVE_WRITES=1` and the author's go-ahead.
