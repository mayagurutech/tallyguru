# Phase 4 results (in progress)

## Status page (16 Nov 2026)

`tallyguru ui`: connection, companies, sync and TB check, mapping progress, authorisation,
recent Excel files, features. Opened on the pilot PC: all sections correct (Tally connected,
Advancetech 12,517 vouchers / TB matches / 3 mapping questions; TEST MCP). Tests: key required,
POST for actions, no amounts or party names in the status data.

## Part 4a: books-only audit checks (16 Nov 2026)

`run_audit`, Advancetech Solution, Apr–Sep 2026 (all entries), ~1 s including server start.
Sections print as Income-tax Act 2025 with 1961 in brackets, "(verify)" until the author checks
the table.

| Check | Cases | Amount | Author's manual check |
|---|---|---|---|
| Cash payments > 10,000 a day, s. 36(4) (40A(3)) | 2 | 2,24,000 | **pending** |
| Cash receipts ≥ 2 lakh, s. 186 (269ST) | 0 | 0 | **pending** |
| Loans taken in cash, s. 185(1) (269SS) | 0 | 0 | **pending** |
| Loans repaid in cash, 269T | 0 | 0 | **pending** |
| MSME > 45 days, s. 37 (43B(h)) | 0 | 0 | No creditor tagged MSME yet |
| TDS not deducted, s. 35 (40(a)(ia)) | 29 | 4,40,655 | **pending** |
| Related parties | 2 | 1,00,96,787 | **pending** |
| Negative cash | 0 | 0 | **pending** |
| Suspense | 0 | 0 | **pending** |
| Possible duplicates | 19 | 90,88,237 | **pending** |
| Round sums | 27 | 2,33,60,000 | **pending** |
| Sunday entries | 344 | 21,00,640 | **pending** |
| Receivables > 180 days | 1 | 8,26,544 | **pending** |
| Edit log | not available | | open item |

Workbook: `Documents\Tally MCP by Guru\Advancetech Solution\Audit checks Apr 2026 to Sep 2026
2026-11-16 1315.xlsx` (Summary, Issues with a remark column, Working with every entry behind
each issue).

Fixed during the pilot run:
- Tally's party field on payments/receipts is the bank ledger; checks now use the real party
  (largest other ledger). "Bank of India" had shown as the party on hundreds of entries.
- Duplicates: 1,189 → 19. Small repeating staff-expense journals (936 under 1,000) and generic
  narrations made noise. Rule now: same type, party and amount within 7 days, and either
  ≥ 10,000 or the same bill reference.
- Cash loans no longer also counted as 269ST cash receipts.

Unit tests: every check at its limit and just past it (10,000 / 2 lakh / 20,000, monthly rent
threshold, 7 vs 8 days, round-sum minimum and multiple, MSME 45 days at the period end).
