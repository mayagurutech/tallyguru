# Phase 1 results (as of 14 Nov 2026)

## Built
| Item | Status |
|---|---|
| Skeleton, LICENSE, README, THIRD_PARTY_LICENSES (all MIT/BSD) | Done |
| Tally connector: 1 request at a time, 60 s timeout, 1 s pause, streaming parse, inline TDL | Done |
| Sync: monthly/weekly chunks with explicit date filter, AlterID-based incremental, deletes mirrored | Done |
| Groups, voucher types, stock items; summary tables rebuilt per sync | Done |
| Trial-balance check after every sync; answers blocked on mismatch | Done |
| DPDP authorisation gate, encrypted evidence, yearly re-confirmation | Done |
| Feature setup (CLI), role profiles, read-only; no write tools in Phase 1 | Done |
| MCP server (in-house, stdio) with 6 read tools | Done |
| Masking (PAN/Aadhaar/mobile/bank a/c) on every answer; privacy mode (party codes) | Done |
| One-command client delete (`forget`) | Done |
| English/Hindi messages; AI told to reply in Hindi when chosen | Done (Hindi = draft, needs review) |

## Measured on TEST MCP (dummy company, 19 ledgers, 37 vouchers, 3 months)
| Target | Result | Verdict |
|---|---|---|
| Server RAM idle < 50 MB | 11–12.5 MB | Met |
| Server RAM during sync < 150 MB | 13–17.6 MB peak | Met (tiny data; must re-measure on largest pilot) |
| Tool definitions < 1,500 tokens | ~405 tokens (6 tools) | Met |
| Typical answer < 500 tokens | 23–124 tokens | Met |
| Re-sync with no change | 0 vouchers fetched; only light ID lists | Works |
| TB matches Tally | 19/19 ledgers, books total 0.00, incl. after a real alter + delete | Met on TEST MCP |
| Common answers < 1 s | Answers read local DB only (milliseconds on TEST MCP) | Re-measure on pilots |

Sync time on TEST MCP (12 requests) is ~13–23 s, almost all of it the deliberate 1 s pause
between requests.

## Pilot (the only one; one of the author's LARGEST clients): Advancetech Solution (live, 14 Nov 2026, user's PC)
451 ledgers, 50 groups, 24 stock items, 5,265 vouchers (Apr 2025 – Mar 2026; books from Apr 2023).
| Measure | Result | Target |
|---|---|---|
| First sync | 2 min 54 s, 60 Tally requests, 44 monthly chunks | — |
| Busiest month | 646 vouchers (Nov 2025) in one request | — |
| Re-sync, no change | 2 min 58 s, 48 requests, 0 vouchers fetched (time is mostly the 1 s pause) | — |
| Server RAM | idle 12.7–13.1 MB, peak 22.2 MB | < 50 / < 150 MB |
| TallyPrime RAM during syncs | max 145 MB (sampled every 1 s); no hang observed | Tally never freezes |
| Summaries rebuild | 89–280 ms | — |
| TB vs Tally | 1st sync: 8 of 451 ledgers differed → answers blocked (gate worked). Cause: 14 Delivery Notes counted as book entries. Fixed (acct_vouchers view). 2nd sync: **451/451 match, total 0.00** | Zero mismatch |

**Correction (same day):** the run above covered only FY 2025-26 (5,265 vouchers). Tally limits
requests to the company's current period unless the request states one, and our period dates
were in a format Tally misread. Fixed (every request now states the full period). Re-run:
| Measure | Result |
|---|---|
| Vouchers | **12,517** (Apr 2023 – Sep 2026), 451 ledgers, 5 open bills |
| Full sync | ~1 min, 53–54 requests; server peak 38–40 MB; TallyPrime peak 195 MB; no hang |
| Smart re-sync, nothing changed | **1 request, 177 ms** |
| TB vs Tally | **451/451 match, total 0.00** |
Also fixed on this pilot: invalid UTF-8 bytes in Tally's XML (now repaired, not fatal).

Lesson: non-accounting voucher types (Delivery/Receipt Note, orders, rejections, memorandum,
reversing journal, physical stock) must be excluded everywhere; now one view enforces it.

## Still required before Phase 1 is "done" (needs the user)
1. ~~Three pilots~~ — changed by the author: Advancetech Solution is the only pilot. TB: done (451/451).
2. ~~4 GB PC run~~ — done: the user's PC has 3.9 GB RAM. Full sync 14 Nov 2026: 66 s, 53 requests,
   server peak 36.7 MB, TallyPrime peak 116 MB, no hang, TB 451/451 match, total 0.00.
   **Phase 1 done-criterion met.**
3. ~~Phase 1b benchmark~~ — done (PHASE1B_RESULTS.md).

## Known limits / follow-ups
- GST columns use ledgers under Duties & Taxes named *GST* until Phase 2 ledger mapping.
- Stock positions stored but untested (TEST MCP has no stock items).
- Summaries are rebuilt fully after each sync; check cost on the largest pilot.
- Tally adds ~20 default fields per voucher despite FETCH (~1.1 KB each); revisit if slow.
- Hindi legal texts are drafts; include in the lawyer review.
