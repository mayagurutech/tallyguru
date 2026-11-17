# Phase 4 results (closed 17 Nov 2026)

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
| Cash payments > 10,000 a day, s. 36(4) (40A(3)) | 2 | 2,24,000 | Q1: 26 × 8,000 "to employees for meeting" on 08-08: payee not visible in Tally; stays listed for the auditor |
| Cash receipts ≥ 2 lakh, s. 186 (269ST) | 0 | 0 | not checked |
| Loans taken in cash, s. 185(1) (269SS) | 0 | 0 | not checked |
| Loans repaid in cash, 269T | 0 | 0 | not checked |
| MSME > 45 days, s. 37 (43B(h)) | 0 | 0 | No creditor tagged MSME yet |
| TDS not deducted, s. 35 (40(a)(ia)) | 4 (was 29) | 6,19,232 | Q2 Rent (paid from bank, several landlords each < 50,000/mo): no TDS due, listed as "check each payee". Q3 Professional Fees: TDS was in the entries but not against the party; flag right. Q4 JWM: foreign party paid in USD, so no 194C/GST (tool can't see this yet, see 4b). Q5 Yitong: TDS missed, right |
| Related parties | 2 | 1,00,96,787 | Q6: more related parties exist; author to tag them in the mapping |
| Negative cash | 0 | 0 | not checked |
| Suspense | 0 | 0 | not checked |
| Possible duplicates | 19 | 90,88,237 | Q7: largest pair (FD receipts 25,04,931 on 03-08) are two genuine receipts |
| Round sums | 27 | 2,33,60,000 | not checked |
| Sunday entries | 344 | 21,00,640 | not checked |
| Receivables > 180 days | 0 (was 1) | 0 | Q8: Banaskantha balance is recent; old bills only look open because receipts were not set against them. Ageing now uses FIFO for such parties |
| Edit log | not available | | open item |

Author's verification, 16 Nov 2026 (8 questions, Q1–Q8 above). Fixed from the answers and
from errors found while preparing them:
- **TDS thresholds were compared in paise against rupees** (every limit 100× too low):
  29 → 4 cases. Test added for amounts just under the limits.
- **TDS party**: an expense counts for a party only when that party is credited in the entry
  (Tally's party field put rent paid from bank on a tea stall).
- TDS wording for expenses paid directly from bank/cash: "check each payee", and says when TDS
  was found in the entries but not against a party.
- Ageing: when open bills exceed the balance, bills are not used for the age (FIFO instead).

For part 4b: fetch ledger country/currency so foreign parties are kept out of 194C/GST checks
and shown under the foreign-payment TDS rules.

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

## Part 4b: checks from party details (16 Nov 2026)

Sync now reads each ledger's GSTIN, state, registration type and transporter flag (latest entry
of Tally's dated registration list; older fields as fallback), country and currency, plus the
company's state. Full sync on the pilot: 1 min 5 s, 53 requests, peak RAM 37.6 MB, TB matches.

| New / changed check | Pilot result (Apr–Sep 2026) |
|---|---|
| Invalid GSTIN (format, state code, check digit; GSTIN state vs ledger state) | 10 of 136: all "GSTIN state differs from ledger state (Madhya Pradesh)", likely the ledger state left at the company default in Tally |
| IGST on same-state / CGST+SGST on other-state parties (company: Madhya Pradesh) | 24 cases, 4,57,143; e.g. Maruti Inv Steel Cast (Gujarat GSTIN) charged CGST+SGST. Staff reimbursement journals also appear (vendor's GST, employee as party): judge each. 17 entries without a customer/supplier ledger not judged |
| Foreign parties (country not India), cited under 195 of 1961 (2025 section: verify) | 1: JWM Hi-Tech (China), 82,72,456 over 9 entries; now kept out of the TDS check (author's Q4) |
| TDS not deducted | 3 (JWM removed as foreign) |
| Cash payments: transporters (Tally flag) at 35,000, s. 36(6) | no transporter cases on the pilot |

Fixed during the run: the GST state check first took expense/asset ledgers paid from bank as the
party (they carry the company's state by default); it now uses only customer/supplier ledgers.

Author's verification, 17 Nov 2026 (4 questions, all flags confirmed, no code change):
- Q1 Maruti Inv Steel Cast, Journal 2371 (24-08-2026): CGST+SGST charged, should be IGST. Flag right.
- Q2 Staff reimbursement journals with IGST: keep them listed for the auditor to judge.
- Q3 Axespoint Technologies: party is in Haryana; ledger state left at MP. Flag right.
- Q4 Foreign parties: JWM is the only one; total matches Tally.

Not done (from the field trial): PAN check (PAN on 2 of 451 ledgers: needs 26Q/TRACES files,
part 4c); MSME from Tally (not filled: uses the mapping tag); edit log (empty: Edit Log likely off).

## Part 4c: dropped from the server (17 Nov 2026)

Author's decision: the server reads only Tally (CLAUDE.md §8b). Portal reconciliation is done with
a skill or Claude Code using `run_report gst/tds` and the downloaded portal files.

## End-of-phase measurements (17 Nov 2026, pilot Advancetech, Apr–Sep 2026, all entries)

| Target | Measured | Result |
|---|---|---|
| Answers < 1 s per check | Full audit (17 checks) 0.52 s; Excel workbook (432 issues + entries) 0.16 s | Met |
| Full audit run: a few thousand tokens | ~460 tokens (1,831 characters); Excel returns only a path (~50) | Met |
| Tool definitions < 1,500 per profile | Owner ~754; Accountant ~996; Auditor with run_audit ~1,208 (now in the unit test) | Met |
| Server RAM < 50 MB idle | 15.7 MB working set | Met |
| RAM during the largest job | 79.3 MB peak (full audit + workbook) | Met (< 150) |
| Results match the manual check | Author's Q1–Q8 (4a) and Q1–Q4 (4b): flags confirmed; errors found were fixed | Met |

Carried forward: edit log (Tally's Edit Log off on the pilot); the author to confirm the 2025
section table and tag more related parties/MSME; the Auditor skill playbook (Phase 8); the
installed server in the Claude app needs the new build for run_report and run_audit.
