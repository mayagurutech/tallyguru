# Phase 1b results — vs Dhananjay Gokhale's tally-mcp-server v7.12

Run 14 Nov 2026 on the user's PC, company **Advancetech Solution** (medium pilot: 451 ledgers,
5,265 vouchers), same 10 questions, same harness (`bench/run_bench.py`, local MCP stdio, no AI).
His server ran with `BLOCK_WRITE=1`. Tokens ≈ characters / 4.

## Headline
| Measure | Tally MCP by Guru | tally-mcp-server | Ratio |
|---|---|---|---|
| Tool definitions (paid by every chat) | **419 tokens** (6 tools) | 5,027 tokens (18 tools) | 12× smaller |
| Tokens for all 10 answers | **2,703** | 48,914 (JSON, his default) / 25,181 (Markdown) | 18× / 9× smaller |
| Biggest single answer | 526 (month-wise table) | 22,526 (one party's ledger, 416 rows) | 43× smaller |
| Server RAM idle | **8 MB** | 46–103 MB | ~6–12× |
| Server RAM peak | **16 MB** (22 MB during sync) | 527 MB | ~33× |
| TallyPrime RAM peak while answering | **not contacted** (answers from local DB) | 171–173 MB | — |
| Time, all 10 questions | 4.8 s, each < 1 s | 9–19 s, slowest 2.9 s | ~2–4× |
| Tool calls the AI must make | 10 | 17 (reports return a tableID, then `query-database`) | — |
| Tally freeze | none | none (medium client) | — |
| Correctness spot check | bank 37,13,662.06 Dr, cash 1,55,926.00 Dr | identical | match |

## Per question (tokens)
| # | Question | Ours | His (JSON / Markdown) | Notes |
|---|---|---|---|---|
| 1 | Trial balance | 393 | 16,565 / 7,565 | his returns all 451 rows |
| 2 | Bank balance | 181 | 5 | his is a bare number; ours adds month-wise movement |
| 3 | Cash balance | 151 | 4 | same as above |
| 4 | Top debtors | 97 | 218 / 139 | his is bill-wise (5 bills) |
| 5 | Top creditors | 137 | 3 (empty) | his bill-wise list empty: bills not tracked for creditors |
| 6 | Month-wise sales | 526 | 2,773 / 1,476 | his has no month-wise tool; P&L used |
| 7 | GST totals | 68 | 1,274 / 574 | |
| 8 | Expenses | 526 | 2,773 / 1,476 | |
| 9 | One party's ledger | 98 | 22,526 / 12,463 | his returns every entry (416 rows) |
| 10 | Profit for the year | 526 | 2,773 / 1,476 | |

## Verdict
Brief §8 pass criterion for 1b: "clearly better on RAM and tokens". **Met on the medium pilot**
(RAM ~33× lower peak, tokens 9–18× lower, tool definitions 12× lower).

## Gaps closed (same day, re-run of our side)
| His advantage | What we built | Result |
|---|---|---|
| Live data, no sync | Smart sync on Tally's change counters (AltVchId/AltMstId) + automatic quick check before answering (≤ every 60 s) + `sync_now` tool | Unchanged books: 1 request, **177 ms**; all 10 answers incl. the check: **1.3 s** |
| Tiny single balances | `ledger_balance` concise by default; month-wise and last N entries on request | Bank 181 → **38**, cash 151 → **33** tokens |
| Bill-wise outstanding | Sync Tally's own open-bills list; ageing buckets + largest bills; privacy codes apply | Debtors **239** tokens incl. ageing (his: 218 JSON, no ageing) |
| Ledger statement | `entries: N` option (newest first, with opposite ledger) | Last 10 entries **196** tokens (his full statement 22,526) |
| Write tools | Not built: brief schedules writes for Phase 5, tested only on TEST MCP | — |

After fixes: tool definitions 524 tokens (7 tools), all 10 answers **2,719 tokens**, server peak
23 MB. A bug found while doing this (the period issue below) was also fixed.

**Correction:** the first run of this benchmark used our data for FY 2025-26 only (5,265 of
12,517 vouchers) because Tally limits requests to its current period unless the period is stated.
Fixed the same day; all figures in "Gaps closed" are on the full 12,517 vouchers.

## Fair notes (where his server is better or the comparison is limited)
- His single-value tools are still tinier (4–5 tokens vs our 33–38, which include opening,
  totals and period).
- His server has write tools (off here); ours has none until Phase 5.
- After a large change in Tally, our first answer waits for the sync (up to ~1 min on this
  client); his answers always query Tally directly.
- Advancetech is the only pilot (one of the author's largest clients); no freeze seen on either server. Still to check on a 4 GB PC.
- Our month_summary answer (526 tokens) is slightly over the 500 target; trim in Phase 3.
