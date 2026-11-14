# Phase 2 results — Ledger mapping (as of 14 Nov 2026)

## Built
| Item | Status |
|---|---|
| Rules engine (`internal/mapping`): flag / TDS / GST / tax families, keyword + group-chain rules, common misspellings and Hindi words, confidence + reason | Done |
| Matching on the user's own sub-groups (e.g. ledgers named after people under "Salary") | Done |
| TDS threshold table (FY 2025-26) + `Due()` with unit tests | Done |
| `ledger_map` table keyed by ledger GUID: confirmed tags survive re-sync and renames; deleted ledgers and moved groups cleaned up | Done |
| MCP tools `mapping_status`, `mapping_review`, `mapping_set` (module "mapping", in Accountant and Auditor profiles) | Done |
| CLI `tallyguru mapping status/export/import` — CSV that opens in Excel, real names kept on this PC | Done |
| Privacy mode: party ledgers shown as codes in review pages; can be set by code | Done |

## Measured on Advancetech Solution (451 ledgers)
| Measure | Result | Target |
|---|---|---|
| Tags suggested | 739 (every ledger gets a flag; expense/purchase/tax ledgers more) | — |
| Pending by confidence | high 334, medium 356, low 49 (first rules: low 145) | — |
| Mapping tool definitions | ~280 tokens (3 tools) | < 400 |
| `mapping_status` answer | 217 tokens, 77 ms | < 500, < 1 s |
| `mapping_review` page | ~435 tokens (15 ledgers), 65 ms | < 500, < 1 s |
| Data sent to AI | ledger names, groups, tags only (no vouchers, no amounts) | — |

The 49 low items are real decisions: 194Q on purchase ledgers (depends on turnover),
tax ledgers named only "CGST @ 9%" (input or output?), a few fixed assets.

## Changed from the plan
- Excel review uses CSV (opens in Excel) to avoid a new dependency; a native .xlsx can come with Phase 3 reports.
- Tally's own GST/TDS fields on ledgers are not read yet (names and groups only); add when Phase 4 needs them.
- Party state (for IGST vs CGST+SGST) moves to Phase 4 GST checks, which need GSTINs anyway.
- TDS amounts: Income-tax Act 2025 renumbers sections from 1 Apr 2026; re-check thresholds before Phase 4.

## Still required (needs the user)
Confirm Advancetech's mapping: `tallyguru mapping export "Advancetech Solution"`, review in Excel,
put `yes` in *confirm*, then `mapping import`. Or in the AI app (after enabling "mapping" in
`tallyguru setup`): accept high-confidence in one go, then review the rest page by page.
Phase 2 is done when `mapping status` shows 0 pending.
