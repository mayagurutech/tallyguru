# Phase 7: banker snapshot (18 Nov 2026)

The author decided there would be no separate banker module or profile. Instead,
`run_report name=snapshot` writes one Excel file, and an optional banker skill (Phase 8) builds the
bank's own format and drawing-power working from it.

**Sheets:** Balance Sheet and P&L (Schedule III), Ratios, Cash Flow, Working Capital, and Note.
- Working Capital holds receivable and payable ageing by bucket, totals only with a party count,
  plus opening and closing stock.
- The Note says the figures are as recorded in the books.

**No personal data:**
- Every ledger name in any cell (a party, a lender, a director) is replaced by its group in
  [brackets]. Only whole words are replaced, so "Rent" never changes "Current".
- PAN, phone and bank numbers are masked.
- Privacy mode is switched off inside the snapshot, so names are not swapped for codes first.

**Checks:**
- Unit test: a debtor ("Ram Traders") and a personal lender ("Loan from Mayank Agarwal") don't
  appear, and headings are unchanged.
- Pilot (Advancetech, Apr–Sep 2026): the 0.36 s run is a measured figure. A scan of the whole
  workbook against all **219** party, loan and capital ledger names found **0**, and 0 PAN-like
  strings.

**Tool definitions:** the `run_report` wording was trimmed so the snapshot adds nothing overall. Owner ~753 tokens; accountant default ~1,498.
