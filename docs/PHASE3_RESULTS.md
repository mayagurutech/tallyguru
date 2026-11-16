# Phase 3 results

## Summary against the targets (16 Nov 2026, pilot: Advancetech Solution, 3.9 GB PC)

Done-criterion: answers < 1 s; numbers match Tally. **Met.**

| Target | Result | Status |
|---|---|---|
| Common answers < 1 s after sync | 0.1–0.5 s per report in the running server (MIS 109 ms; GST, the slowest part, 248 ms) | Met |
| Numbers match Tally | P&L and Balance Sheet by group: match (author checked on Tally's screens). Net profit = Tally's own P&L A/c closing. Ageing totals = Tally-matched trial balance | Met |
| Self-checks on derived reports | Both Balance Sheet layouts balance; cash flow ties to the cash movement; party ageing totals = ledger balances | Met |
| Typical answer < 500 tokens | MIS ~300; other reports ~150–450; Excel exports return only a path | Met |
| Tool definitions < 1,500 tokens per profile | Owner ~754; Accountant/Auditor ~996 (`run_report` alone ~260); now a unit test | Met |
| Server RAM < 50 MB idle | 20.1 MB working set (55 MB private: reserved by Go, not in use) | Met |
| RAM on the largest job | 32.2 MB peak while writing the full-year Day Book (3,107 vouchers, 6,855 lines) to Excel | Met |
| New dependencies | None (own .xlsx writer on the standard library) | — |

Not compared with Tally (no matching Tally screen, or later phase): the age split within buckets
(only 1 of 22 parties is bill-wise), ratios and cash flow (derived from the matched P&L/BS),
GST and TDS summaries (portal reconciliation is Phase 4).

Found on the pilot and fixed in this phase: masking hid section numbers; reports failed without
mapping; ageing with bills beyond the balance; past balance sheets with stock; three mapping-rule
gaps (GST output tagged input, TDS under Provisions missed, interest on late TDS tagged 194A);
reports 10x faster.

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

## Step 3: Ageing (16 Nov 2026)

`run_report name=ageing kind=receivable|payable`, as on today. Parties Tally tracks bill-wise use
Tally's open bills (newest bills make up the balance); all others use FIFO on ledger entries.

| Check | Result |
|---|---|
| Party totals = ledger balances | Yes: receivables 9,18,841.39 (14 parties), payables 19,50,754.98 (8 parties) |
| Advances shown separately | Receivables 7,041.80 (4 parties); payables 45,99,106.10 (15 parties) |
| Bills not adjusted in Tally | 2,92,11,351.31 on one customer (open bills far exceed its balance); reported, not aged |
| MSME > 45 days | None tagged MSME in mapping, so none flagged (tag MSME creditors to use it) |
| Answer time | ~0.5–0.9 s including server start |
| vs Tally's ageing screen | Not possible: Tally ages only bill-wise parties (1 of 22 here) |
| Totals vs trial balance (matched with Tally) | Match: debtors 9,18,841.39 Dr / 7,041.80 Cr; creditors 19,50,754.98 Cr / 45,99,106.10 Dr |
| Age split | Not checked against Tally; FIFO logic covered by unit tests. Spot-check a party's ledger if wanted |
| Unit tests | 3 ageing tests (FIFO + advances, bill-wise + MSME 45 days, bills exceeding balance) |

Fixed during the run: bills beyond the balance were pushed into 0-30 days as a negative amount
(nonsense percentages). Now the newest bills make up the balance and the excess is reported.

## Step 4: Ratios and cash flow (16 Nov 2026)

`run_report name=ratios` and `name=cashflow`, Apr–Sep 2026, built from the Schedule III heads.

| Check | Result |
|---|---|
| Cash flow ties to cash movement | Yes: net change (15,30,008.74) = 41,22,908.97 opening → 25,92,900.23 closing |
| Ratios | Current 1.26, debt-equity 0.48, GP 84.6%, NP 31.2%, debtor days 3, creditor days 189 (period figures, not annualised) |
| Answer time | ~0.8–1.3 s including server start |
| Unit tests | Ratios, cash flow ties (full and part period), past balance sheets balance |

Fixed during the build: when closing stock is unknown (a period ending before the latest month),
profit to date took off opening stock while the balance sheet kept the stock, so past balance
sheets did not balance. Now stock moves neither. Caught by the cash flow's self-check.

## Step 5: GST and TDS summaries from the books (16 Nov 2026)

`run_report name=gst` and `name=tds`, Apr–Sep 2026.

| Check | Result |
|---|---|
| GST output / input / net | 91,98,837.98 / 18,88,335.50 / 73,10,502.48 (output ~18–19 lakh a month from May) |
| TDS deducted / deposited | 8,49,083 / 24,77,673; each month's deposit = previous month's deduction; payable at end 4,39,658 |
| Answer time | under 1 s including server start |
| vs GSTR-3B / 26Q | Phase 4 (portal reco); figures here are books only |

Found on the pilot and fixed:
- One GST ledger ("Igst @ 18%") carries both output (92 lakh this year) and input; the tag said
  input from three years of use. The GST summary now decides output/input per voucher (sale or
  purchase side); the tag only marks GST ledgers.
- Mapping (Phase 2 rules): a tax ledger whose name says input/output keeps that tag ("CGST Output"
  had been tagged input after one purchase entry); TDS/TCS payable under Provisions or Current
  Liabilities now gets a tax tag ("TDS Payble" was missed); interest on late TDS/GST/tax is
  "no TDS" (was 194A). Tax ledgers mapped: 36 → 38.

## Step 6: Owner MIS (16 Nov 2026)

`run_report name=mis`: one page, year to date, latest month vs previous, cash, receivables,
payables, loans, GST and TDS payable, top 3 customers and suppliers, and alerts (facts only).
Labels in English or Hindi (Hindi draft) from the language setting.

| Check | Result |
|---|---|
| Answer size | ~1,030 characters, about 300 tokens (target < 500) |
| Answer time (in process) | 109 ms (was 1.9 s before the speed fixes below) |
| Figures | Same as the P&L, BS, ageing, GST and TDS reports |
| Alerts on the pilot | 90% of receivables over 180 days; 2.92 crore of receipts not set against bills |

Speed fixes (figures unchanged, checked on the pilot): month totals read in one pass instead of
once per ledger (load 721 → 48 ms); ageing balances from month totals (955 → 87 ms); GST
classifies each ledger once and reads only vouchers in the period (511 → 248 ms).

## Step 7: Day Book and Excel export (16 Nov 2026)

`run_report name=daybook` (default: latest month; `type` filters by voucher type) shows counts and
values by type plus the 10 largest vouchers. `excel: true` (Day Book, ageing) writes the full detail
to `Documents\Tally MCP by Guru\<company>\` on this PC; the AI gets only the file path.

| Check | Result |
|---|---|
| Day Book Sep 2026 | 355 vouchers by type + largest 10; ~0.5 s |
| Day Book Apr–Sep to Excel | 3,107 vouchers, 6,855 ledger lines, 366 KB, ~0.5 s; rows streamed (not held in RAM) |
| Payables ageing to Excel | 8 parties, all buckets, method, MSME, unadjusted bills |
| Opens in Excel | Yes, both files (author checked, 16 Nov 2026) |
| Dependency | None added: own .xlsx writer on the Go standard library (no new licence) |
| Unit tests | xlsx writer (well-formed parts, escaping, column letters), Day Book, Excel through the tool |
