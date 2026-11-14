# TallyPrime XML behaviour observed on real responses

- Every export has a `<DESC><CMPINFO>` block with count tags named COMPANY, LEDGER, VOUCHER...
  Parsers must ignore it (fixed in parse.go, tested).
- No company open → empty `<COLLECTION>`, HTTP 200, no error.
- Vouchers dated before the company's "Books from" date are rejected → seed data uses FY 2026-27
  (TEST MCP books begin 1-Apr-2026).
- Ledger ClosingBalance of "Profit & Loss A/c" includes the current-period profit/loss (computed).
  Summing all ledger closings therefore double-counts P&L. TB check (step 7) must use its opening
  balance, or exclude it and compare against Tally's own TB report.
- **Voucher collections IGNORE SVFROMDATE/SVTODATE** (and `##SVFromDate` in a filter): every
  "monthly" request returned all vouchers. Only a filter with date literals works:
  `$Date >= $$Date:"01-May-2026" AND $Date <= $$Date:"31-May-2026"` → 13 vouchers / 15 KB vs
  39 / 46 KB unfiltered. Now in every voucher request (request.go dateFilter, unit-tested).
  Open question: does Tally still scan all vouchers internally? Measure on the largest pilot.
- FETCH does not stop Tally adding ~20 default fields per voucher (~1.1 KB each). Fine for now;
  revisit with a custom report/field list if the largest pilot is slow.
- Voucher numbers sent on import are replaced when the voucher type uses automatic numbering.
- Sign convention confirmed: negative = debit in both masters and voucher lines.

## TEST MCP seed data (cmd/seedtest)
- 17 ledgers, 38 vouchers, Apr-Jun 2026; non-P&L ledger closings sum to 0.00.
- Deliberate audit test cases: cash payment 12,000 (40A(3)), round-sum journal on Sunday 28-Jun-2026.
- Accidental but useful: Cash closes at 6,000 CREDIT (negative cash) → test case for the
  negative-cash hygiene check.
- Loader refuses to run if April 2026 already has vouchers (duplicate guard).
