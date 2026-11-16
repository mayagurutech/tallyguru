# Phase 3 results (in progress)

## Step 1–2: P&L and Balance Sheet (16 Nov 2026)

Advancetech Solution, period Apr–Sep 2026 (books from Apr 2023, last entry Sep 2026).

| Check | Result |
|---|---|
| Net profit (ours) vs Tally's own closing of "Profit & Loss A/c" | 1,59,65,156.76 both — match |
| Balance Sheet, Tally groups | Balanced, total 3,76,13,493.44 |
| Balance Sheet, Schedule III | Balanced, total 5,24,45,766.20 (larger: debit and credit balances within a group are shown on their own sides, e.g. advances) |
| P&L by group vs Tally's P&L report | Match (author checked on screen, 16 Nov 2026) |
| Balance Sheet by group vs Tally's Balance Sheet | Match (author checked on screen, 16 Nov 2026) |
| Answer time | ~0.5 s per report (server running; Tally not reachable, so no refresh) — target < 1 s met |
| Unit tests | 7 report tests (period maths, P&L, stock warnings, BS balance, Schedule III heads, drill-down) |

Fixed on the way: reports failed when ledger mapping had never been run (the mapping table is now
created whenever a company is opened).

Known limit: Tally gives only the current closing stock. A period ending before the latest month
leaves out closing stock and says so (never guessed). Advancetech has no stock.
