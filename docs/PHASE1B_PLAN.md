# Phase 1b plan — benchmark vs Dhananjay Gokhale's tally-mcp-server

Goal (brief §8): same PC, same client, 10 questions; measure peak RAM (server + Tally),
freezes, time per answer, tokens per question. Pass = clearly better on RAM and tokens.

## Setup
- Download his repo (MIT) from github.com/dhananjay1405/tally-mcp-server into
  `C:\Users\ACS\Desktop\Claude code\bench\tally-mcp-server` (outside our repo; no code copied
  into ours). Install with `npm install`, read its README/config before running anything.
- Company: Advancetech Solution (medium pilot, already authorised).
- Both servers are driven by the same local test harness over MCP stdio, so no AI is involved
  and nothing leaves the PC. Tokens are estimated from response size (chars / 4).

## The 10 questions (mapped to each server's own tools)
1. Trial balance  2. Bank ledger balance  3. Cash balance  4. Top debtors
5. Top creditors  6. Month-wise sales  7. GST totals for the year  8. Expenses for the year
9. One party's ledger movement  10. Profit for the year

## Measured per server
- Tool definitions size (tokens) — what every chat pays up front
- Per question: response tokens, time, success
- Peak RAM: server process and TallyPrime (sampled every 1 s)
- Tally responsiveness: any request > 60 s or Tally "Not Responding" = freeze

## Safety
- His server may make Tally build large responses (the freeze we observed before). Save any
  open work in Tally first. The harness stops his server if Tally exceeds 1.5 GB RAM or stops
  answering for 60 s.
- Read-only questions only; no writes on either server.

## Output
docs/PHASE1B_RESULTS.md: side-by-side table and verdict.
