# Phase 4 plan: Audit checks, then GST/TDS portal reconciliation (+ local status page)

Draft, 16 Nov 2026. Waiting for the author's approval before any code.

**Done when:** results match a manual check on the pilot (Advancetech Solution), check by check.

**Rule for every check:** runs on ALL data, never samples; reports facts ("12 cash payments over
10,000 to 3 parties"), never conclusions ("disallowed"). Judgment and sign-off stay with the auditor.
Wording: the tool "assists" with audit checks; never "audit certified" or "compliant".

## 0. Section references (decided 16 Nov 2026)

Every check, report and workbook cites the **Income-tax Act, 2025 section first, with the 1961
section in brackets**, e.g. "s. 36(4) (40A(3) of 1961)". The pairs live in ONE table,
`templates/sections_2025.csv` (columns: 2025 section, 1961 section, subject, threshold, source,
verified), never hard-coded. Each row stays marked unverified until the author checks it against
the Act / CBDT mapping; unverified rows print with "(verify)". Draft rows from public mapping
tables (secondary sources, which disagree in places):

| Subject | 1961 | 2025 (draft) | Note |
|---|---|---|---|
| Cash payment > 10,000 a day | 40A(3) | 36(4) | 35,000 goods carriage: 36(6) |
| Amounts not deductible (TDS not deducted) | 40(a)(ia) | 35 | one source says "35 also 66" |
| Payment-basis deductions incl. MSME | 43B(h) | 37 | |
| Loans/deposits taken in cash | 269SS | 185(1) | |
| Cash receipt ≥ 2 lakh | 269ST | 186 | |
| Repayment of loans/deposits in cash | 269T | to find | |
| Higher TDS without PAN | 206AA | 397(2)(b)(i) | |
| TDS sections 192, 194A/C/H/I/J/Q | 192–194Q | to find (consolidated) | |

## 1. Split into three parts

| Part | What | Needs from Tally |
|---|---|---|
| 4a | Books-only checks (most of 3CD and hygiene) | Nothing new: data already synced |
| 4b | Checks needing party details | Ledger PAN, GSTIN, MSME details; voucher GST detail (verify first, see §4) |
| 4c | Dropped from the server (17 Nov 2026): portal reco done with a skill or Claude Code (CLAUDE.md 8b) | |

## 2. Part 4a: books-only checks

| # | Check | Rule (all data in the period) |
|---|---|---|
| 1 | 40A(3) cash payments | Cash payments for expenses > 10,000 to one party in a day (35,000 for transporters); split payments on one day added together |
| 2 | 269ST cash receipts | Cash received ≥ 2 lakh from one party in a day / per transaction |
| 3 | 269SS / 269T loans in cash | Loans or deposits taken / repaid in cash ≥ 20,000 (ledgers tagged loan taken / loan given) |
| 4 | 43B(h) MSME | Creditors tagged MSME unpaid beyond 45 days at year end (uses the ageing built in Phase 3) |
| 5 | 40(a)(ia) / TDS not deducted | Expense ledgers with a TDS section whose party-wise total crosses the threshold without TDS lines |
| 6 | Related parties | Entries with ledgers tagged related party: totals by party and nature |
| 7 | Negative cash / bank | Days on which cash in hand went negative (running balance, all entries) |
| 8 | Suspense | Suspense balances and entries |
| 9 | Duplicates | Same party + same amount + same reference within N days; same voucher number twice |
| 10 | Round sums | Journal/payment amounts that are round (e.g. multiples of 10,000) above a threshold |
| 11 | Sunday entries | Entries dated Sundays (no holiday list, author's decision) |
| 12 | Ageing | Debtors > 180 days, advances to suppliers (from Phase 3) |
| 13 | Edit log | Only if TallyPrime exposes it over XML (open item); else a note in the report |

Output: `run_audit(check, params)` (one tool, short catalog, like `run_report`). In chat: one line
per check (count and amount). `excel: true` writes **one workbook: Summary, Issues, Working**
(Working = every row behind each issue, so the auditor can tick it).

## 3. Part 4c: portal reconciliation. DROPPED from the server 17 Nov 2026 (CLAUDE.md 8b); kept for reference

| Reco | Books side | Portal side |
|---|---|---|
| Sales vs GSTR-1 | Sales vouchers by party GSTIN / invoice | GSTR-1 JSON/Excel from the portal |
| GST vs GSTR-3B | Phase 3 GST summary by month | GSTR-3B PDF/JSON |
| ITC vs GSTR-2B | Purchase GST by supplier GSTIN / invoice | GSTR-2B JSON/Excel; also Tally's own 2B if readable (open item) |
| TDS vs 26Q / 26AS | TDS ledgers by party and section | 26Q (FVU/text), 26AS/AIS (text/PDF) |

**Server, not skill, does the matching.** A 2B or GSTR-1 file holds hundreds or thousands of
invoices. If a skill did the matching, every row would be sent to the AI: large token use, and the
AI would be doing sums (against the core rule, and less reliable). The server reads the file on this
PC, matches every invoice and returns only differences. The Auditor skill (Phase 8) adds the
workflow: which files to download from the portal, the order of recos, how to read the differences.

Files are read locally; only match results go to the AI. Checks from the brief: 17(5) blocked
credit claimed, RCM not booked, wrong rate, IGST vs CGST+SGST by state, invalid GSTIN, missing PAN
(206AA), late deduction/deposit interest.

## 4. Verify first (open items from §9 of the brief)

Before 4b/4c code, one short trial on TEST MCP:
- Ledger fields over XML without a TDL add-on: PAN (IncomeTaxNumber), party GSTIN, state, MSME
  registration details.
- Voucher GST detail: HSN, rate, taxable value, place of supply.
- Edit log over XML (which TallyPrime versions).
- GSTR-2B already fetched in TallyPrime: readable over XML?
Findings go in TALLY_NOTES.md. Anything not readable: the check says so instead of guessing.

## 5. Local status page (added 16 Nov 2026)

`tallyguru ui` opens one local page (same server as the mapping review page: 127.0.0.1 only,
one-time key in the address, no external scripts, starts only when opened, stops when closed).

| Section | Shows |
|---|---|
| Connection | Tally reachable on host:port, TallyPrime version, ALLOW_LIVE / read-only state |
| Companies | Source (live/backup), last sync, trial-balance check, vouchers and period |
| Mapping | Progress per family, items needing the user → link to the existing review page |
| Authorisation | Record for this FY (kind, date), re-confirm due date |
| Exports | Recent Excel files with an "open folder" link |
| Modules | Which features are on (read-only view; changing them stays in setup until Phase 8) |

No writes, no posting, no data to the AI. Phase 8 grows it into the first-run screen.

## 6. Build order

1. Status page (small, reuses the review server).
2. 4a checks 1–12 with unit tests per rule (thresholds in one table, tested at the limits).
3. Audit workbook (Summary, Issues, Working).
4. Run on the pilot; author checks each result manually → PHASE4_RESULTS.md.
5. Verify-first trial (§4) on TEST MCP.
6. 4b checks with the fields found.
7. 4c recos, one at a time (GSTR-3B, then 2B, then GSTR-1, then 26AS/26Q).
8. Draft the Auditor skill playbook (decided in §8a of the brief).

## 7. Measure at the end

Answers < 1 s per check on the pilot; full audit run (all checks) a few thousand tokens; tool
definitions still < 1,500 per profile; server RAM within targets; results match the manual check.

## 8. Decisions (16 Nov 2026)

1. 40A(3) / s. 36(4): 10,000 for all ledgers (no transporter list).
2. Round sums: default kept (entries in exact multiples of 10,000 and at least 50,000); changeable.
3. Holidays: none. Check 11 covers Sundays only.
4. Duplicates: default kept (same party, same amount, within 7 days); changeable.
5. 4c: both GSTR-3B and 2B. Matching is done by the server (MCP); a skill only guides the
   workflow (which files to download, what to look at). See §3.
6. Section references: 2025 section first, 1961 in brackets, from the editable table (§0).
