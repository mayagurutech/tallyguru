# Phase 1 Build Prompt — paste into Claude Code

Read CLAUDE.md in this folder fully first. Then build Phase 1 of Tally MCP by Guru.

Phase 1 scope:
1. Go project skeleton: single .exe MCP server (stdio), MIT LICENSE ("Copyright (c) 2026 Mayank Agarwal"),
   README stub with the "not affiliated with Tally Solutions" line, trademark notice, the disclaimer from
   CLAUDE.md section 7a, and credit to Dhananjay Gokhale. Add THIRD_PARTY_LICENSES listing every dependency
   (MIT-compatible only). Use only Tally's documented XML interface.
2. Tally connector: XML over HTTP to localhost:9000 (configurable host/port), one request at a time,
   timeout + short pause, streaming XML parse, request only needed fields via inline TDL collections
   (no TDL add-on installed in Tally).
3. Sync engine: masters + vouchers into SQLite on disk, month-by-month (weekly option), incremental by AlterID.
   Each company stored separately, labelled by name, GSTIN, source (live / backup).
4. Summary tables: monthly sales/purchase, ledger balances, outstanding, GST totals, stock positions.
5. Trial-balance check after every sync: DB vs Tally; on mismatch, warn and refuse to answer.
6. Authorisation gate: before first sync of any company, show the DPDP notice from CLAUDE.md section 7,
   require upload of a letter (PDF/image) or email file, store encrypted with date + fingerprint;
   owner's declaration path for owners; yearly re-confirmation.
7. Feature screen / config: modules and role profiles switchable; only enabled modules register tools.
8. First read tools (compact text output, top 10 default): company list, sync status, trial balance,
   ledger balance, outstanding summary.
9. Safety: refuse writes entirely in Phase 1; all testing on company "TEST MCP".

Measure and report at the end:
- Peak server RAM (idle and during sync), Tally behaviour on the largest pilot client
- Sync time per month of data
- Tokens: tool-definition size and a typical answer size
- TB match result on 3 pilot clients

Start by showing me the plan and the folder structure before writing any code.
