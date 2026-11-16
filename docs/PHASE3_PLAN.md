# Phase 3 plan: Reports + owner MIS

Draft, 15 Nov 2026. Waiting for the author's approval before any code.

**Done when:** common answers come back in under 1 s after sync, and the numbers match Tally
on Advancetech Solution (P&L, Balance Sheet and ageing compared against Tally's own reports).

## 1. Scope

| # | Report | Built from | Notes |
|---|---|---|---|
| 1 | Profit & Loss | `month_ledger` + group tree (`group_anc`, `group_primary`) | Any period (month/quarter/FY), previous-period column |
| 2 | Balance Sheet | Same, closing balances | Two layouts: Tally's own grouping, and Schedule III (heads mapped from groups + `flag` tags, server does the totals), as on a date |
| 3 | Ageing (receivables/payables) | `bills` (bill-wise) with fallback to FIFO on ledger | Buckets 0–30/31–60/61–90/91–180/>180; MSME creditors flagged > 45 days (feeds 43B(h) in Phase 4) |
| 4 | Cash flow | P&L + BS movement (indirect method) | Classification from the `flag` mapping (Phase 2) |
| 5 | Ratios | P&L + BS | Current, quick, D/E, debtor/creditor days, GP/NP %, interest cover |
| 6 | GST summary | `month_summary` + `tax` mapping | Output vs input by month; books only (portal reco is Phase 4) |
| 7 | TDS summary | Tax ledgers + `tds` mapping | Deducted vs paid by month; no section-level reco yet (Phase 4) |
| 8 | Owner MIS | All the above | One plain-language page: sales, expenses, profit, cash, top debtors/creditors, alerts; English/Hindi |
| 9 | Day Book / voucher register | `vouchers`, `vlines` | Top 10 by default with a count; full list to Excel only |


Not in Phase 3 (decided 15 Nov 2026): CMA (a skill will lay it out from the P&L, BS and ratios
reports; the server still does every figure); PDF export (Excel only); cost-centre reports (only
when a user asks for them).

## 2. Tool design (token targets)

- One tool, `run_report(name, params)`, with a short catalog in its description. This replaces
  adding 10 new tools. Existing `trial_balance`, `month_summary` and `outstanding_summary` stay
  as they are for now; we decide in Phase 8 whether to fold them in.
- Answers: compact text tables, top 10, totals line, under 500 tokens. Each report has an
  `excel: true` option that writes the full report to a local .xlsx and returns only the path.
- Privacy mode and PAN/phone/bank masking apply to every report, as they do now.
- Owner profile: read-only, MIS + reports only.

## 3. Build order

1. Report engine: period handling (FY, month, date range), group-tree roll-up, P&L and BS.
2. Check P&L and BS against Tally's reports on Advancetech Solution. Stop if anything differs.
3. Ageing from `bills`. Check against Tally's Bills Receivable/Payable.
4. Ratios and cash flow.
5. GST and TDS summaries.
6. Owner MIS page (English first, then Hindi).
7. Day Book / register + Excel export (pure-Go library with an MIT/BSD licence; record it in
   THIRD_PARTY_LICENSES). No PDF export.
8. `run_report` tool + catalog; measure tool-definition tokens.

## 4. Tests

- Unit tests: period maths (FY boundaries, leap year), group roll-up, ageing buckets, ratio
  formulas, cash-flow classification.
- Golden tests on the TEST MCP data: each report's text output is fixed.
- Comparison on Advancetech: P&L, BS, ageing totals vs Tally, by hand, recorded in PHASE3_RESULTS.md.

## 5. Measure at the end (PHASE3_RESULTS.md)

| Target | How |
|---|---|
| Answer < 1 s | Time each report on Advancetech, cold and warm |
| Answer < 500 tokens | Count the tokens in each default answer |
| Tool definitions < 1,500 tokens per profile | Count after adding `run_report` |
| Numbers match Tally | Report-by-report comparison table |
| RAM | Peak server RAM while building the largest report and the Excel export |

## 6. Decisions (15 Nov 2026)

1. CMA: not in Phase 3; a skill lays it out later, using figures from the server's reports.
2. Excel only, no PDF.
3. Balance Sheet: both layouts, Tally grouping and Schedule III. The server builds both, because
   reclassifying every ledger is maths on all data (core rule: the AI never does the sums).
4. Cost-centre reports: only when a user asks.
