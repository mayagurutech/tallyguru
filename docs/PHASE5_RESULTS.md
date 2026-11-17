# Phase 5 results (in progress)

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

### Next

1. Sales and purchase with an item invoice on TEST MCP (create a stock item first, which needs masters).
2. Credit and debit notes, then the stock journal.
3. Masters (`draft_master`).
4. Alter, cancel and delete with a before/after view and typed confirmation, plus the undo snapshot.
5. The full test run: every voucher type, wrong inputs, a batch of 50, and a check that Tally
   rejecting part of a batch is reported per voucher.
