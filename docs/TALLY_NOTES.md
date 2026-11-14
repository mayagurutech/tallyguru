# TallyPrime XML behaviour observed on real responses

- Every export has a `<DESC><CMPINFO>` block with count tags named COMPANY, LEDGER, VOUCHER...
  Parsers must ignore it (fixed in parse.go, tested).
- No company open → empty `<COLLECTION>`, HTTP 200, no error.
- Vouchers dated before the company's "Books from" date are rejected → seed data uses FY 2026-27
  (TEST MCP books begin 1-Apr-2026).
- Ledger ClosingBalance of "Profit & Loss A/c" includes the current-period profit/loss (computed).
  Summing all ledger closings therefore double-counts P&L. TB check (step 7) must use its opening
  balance, or exclude it and compare against Tally's own TB report.
- Sign convention confirmed: negative = debit in both masters and voucher lines.

## TEST MCP seed data (cmd/seedtest)
- 17 ledgers, 38 vouchers, Apr-Jun 2026; non-P&L ledger closings sum to 0.00.
- Deliberate audit test cases: cash payment 12,000 (40A(3)), round-sum journal on Sunday 28-Jun-2026.
- Accidental but useful: Cash closes at 6,000 CREDIT (negative cash) → test case for the
  negative-cash hygiene check.
- Loader refuses to run if April 2026 already has vouchers (duplicate guard).
