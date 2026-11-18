# Phase 6 plan: bulk import and bank statements (draft, 18 Nov 2026)

Done when: 1,000 vouchers are posted in minutes on a 4 GB PC, and every statement page balances.

Rule (CLAUDE.md §8b): the AI app or a skill reads the files. The server never opens a document.
It receives the extracted rows through tools, does the matching and the sums, and posts only
through the Phase 5 draft path (preview, then post by ID).

## 1. Bulk import: `draft_vouchers`

- Takes up to 50 entries per call, each with the same shape as `draft_voucher`. The AI sends large
  files in parts.
- Every entry gets the full Phase 5 checks. The answer is short: "48 drafted (ids 101–148), 2
  refused: row 7 ledger not found (did you mean …), row 31 duplicate bill." Not 50 previews.
- A summary preview for the user covers count, total, date range, and per type and per ledger
  totals. `drafts` with action post sends them in batches of 50, as now.
- Optional `group` label (e.g. "Sales Oct 2026") so a whole import can be listed, discarded or
  posted at once.

## 2. Bank statements: `bank_match`

- **Input per page:** bank ledger, page number, opening and closing balance shown on the page, and
  the lines (date, narration, cheque/ref, debit, credit, balance).
- **Server checks each page before anything else:**
  - opening + credits − debits = closing;
  - every running balance;
  - this page's opening equals the last page's closing.
  - A page that fails is refused with the first wrong line, and the AI rereads that page.
- **Matching:** statement lines against the bank ledger's entries in the local books, by amount and
  side, date within ±3 days, then cheque/ref or narration words. Results come back as matched,
  probable (for the user to confirm), and unmatched on either side, as counts plus the top items.
  An Excel workbook holds the full list.
- **Suggested entries for unmatched statement lines:** the party or ledger is guessed from past
  entries with the same narration words (e.g. "NEFT-RAM TRADERS" → Ram Traders). Suggestions come
  back as drafts, so nothing posts without the preview and confirmation.
- **Reconciliation report** (bank reco statement as on a date): balance per books, uncleared
  cheques issued and deposited, balance per bank. This goes to Excel with `run_report`.
- **Scans and photos:** the token notice from the brief ("Reading scanned or photographed
  statements uses more AI tokens than PDF or Excel. Continue?") goes in the tool description and
  the Accountant skill. The AI shows it before reading. The server can't see the file type, so the
  AI states the source.

## 3. Build order

1. `draft_vouchers` (bulk) with groups, and a 1,000-voucher test on TEST MCP with timing and RAM.
2. `bank_match`: page balance checks with unit tests (good page, one wrong line, a gap between pages).
3. The matching engine with unit tests (exact, ±days, same amount twice, cheque no.).
4. Suggested entries from past narrations.
5. The bank reco report and Excel.
6. A test on TEST MCP with a made-up statement for HDFC Bank, including deliberate errors.

## 4. Tool budget

Two new tools in the `bulk` and `bank` modules. These are separate modules, so the accountant
profile only grows when they are switched on. Measured against 1,500 with each module on.

## 5. Questions for the author

1. Is the ±3 days date window for matching right, or should it be different?
2. Should bank charges and interest lines (small, repeating) be suggested as entries
   automatically, or always asked about?
