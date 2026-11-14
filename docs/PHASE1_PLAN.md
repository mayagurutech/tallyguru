# Phase 1 Plan — Core (draft for approval, 14 Nov 2026)

## 0. Blockers found on this PC
- Go is not installed → need Go 1.23+ (go.dev/dl, BSD licence). 
- git is not installed → optional, but recommended before GitHub release.
- TallyPrime not reachable on localhost:9000 → needed for live testing (enable XML server: F1 > Settings > Connectivity > "TallyPrime acts as Server", port 9000) with company "TEST MCP" open.

## 1. Tech choices (all MIT-compatible)
| Need | Library | Licence | Why |
|---|---|---|---|
| MCP stdio server | ~~modelcontextprotocol/go-sdk~~ → in-house (internal/mcp, ~150 lines) | — | Changed 14 Nov 2026: only initialize/ping/tools/list/tools/call are needed; no extra dependency, exact control of tool-definition size |
| SQLite | modernc.org/sqlite | BSD-3 | Pure Go, no CGO → single .exe |
| XML | Go stdlib encoding/xml (Decoder.Token streaming) | BSD | No full-document load |
| Encryption | stdlib crypto/aes (AES-256-GCM) + Windows DPAPI for the key (golang.org/x/sys, BSD) | BSD | Key never stored in plain text |
| Config | stdlib JSON | BSD | No YAML dependency |

**Decision needed – DB encryption:** SQLCipher needs CGO (breaks single-exe goal). Proposal: encrypt sensitive columns (PAN, GSTIN of parties, phone, bank a/c, addresses) + all authorisation files with AES-GCM; amounts/ledger names in clear for speed. Alternative: whole-file encryption when the server is closed (slower start).

## 2. Folder structure
```
cmd/tallyguru/main.go        entry: `serve` (MCP stdio), `setup`, `sync`, `authorise`, `delete-client`
internal/config/             config.json, modules, role profiles, ALLOW_LIVE / READ_ONLY
internal/tally/              HTTP client (1 request at a time, timeout, pause), XML request builders, streaming parsers
internal/tally/tdl/          our own inline TDL collection templates (only needed fields)
internal/store/              SQLite schema, migrations, one DB file per company
internal/sync/               month/week chunking, AlterID incremental, progress, resume
internal/summary/            monthly sales/purchase, ledger balances, outstanding, GST totals, stock
internal/tbcheck/            DB trial balance vs Tally trial balance; sets "blocked" flag on mismatch
internal/auth/               DPDP notice, letter/email/owner-declaration, fingerprint (SHA-256), FY re-confirm
internal/crypto/             AES-GCM + DPAPI key
internal/mask/               PAN/phone/bank masking, privacy-mode codes
internal/mcp/                tool registry (only enabled modules), compact text table formatter
internal/tools/core/         company_list, sync_status, trial_balance, ledger_balance, outstanding_summary
templates/                   authorisation letter, owner declaration (provider name left blank)
testdata/                    sample Tally XML responses for unit tests
docs/                        plans, measurements
LICENSE  README.md  THIRD_PARTY_LICENSES  CLAUDE.md
```
Data lives in `%LOCALAPPDATA%\TallyGuru\<company-slug>__<gstin>__<live|backup>\` (db, auth files, logs).

## 3. Build order (each step with unit tests)
1. Skeleton, LICENSE, README stub (non-affiliation, trademark, disclaimer, credit to Dhananjay), THIRD_PARTY_LICENSES.
2. Tally client: request queue (size 1), 60 s timeout, 1 s pause between calls, cancel on timeout, health check.
3. XML builders + streaming parsers: company list, groups, ledgers (opening bal), stock items, voucher types, vouchers by date range (header + ledger entries + inventory entries + GST fields available without add-on), trial balance. Tests on testdata XML.
4. SQLite schema: companies, groups, ledgers, stock_items, vouchers, voucher_ledger_lines, inventory_lines, sync_log; indexes on date, party, ledger.
5. Sync engine: masters first; vouchers month by month (weekly if a month returns > N vouchers or takes > T sec); incremental by AlterID (master + voucher AlterID high-water marks); deleted-voucher detection by per-month count/checksum compare; resumable.
6. Summary tables rebuilt per changed month only.
7. TB check after every sync: compare closing balance per ledger with Tally's TB; mismatch → company marked blocked, tools answer only with a warning listing top mismatches.
8. Authorisation gate: CLI `authorise` shows DPDP notice, takes letter/email file or owner declaration, stores encrypted + date + company + SHA-256; sync refuses without valid FY authorisation.
9. Feature screen: `setup` CLI wizard (English first; Hindi strings file later in phase) → config.json; MCP registers tools only for enabled modules. Phase 1 = core tools only; all write tools absent.
10. Five read tools, compact text tables, top 10 default.
11. Safety: no write code path at all in Phase 1; company name must be "TEST MCP" unless ALLOW_LIVE=1.
12. Measurement harness: RAM (idle / sync peak), sync time per month, tool-definition tokens, answer tokens → docs/PHASE1_RESULTS.md.

## 4. Tally safety specifics
- Never a full-year request; max one month per request (one week for large).
- Only needed fields via `<FETCH>` lists in inline TDL collections.
- Backups: user restores client backup into Tally, we sync it and label source = backup.

## 5. Not in Phase 1
Writes, ledger mapping, reports, audit, GST/TDS reco, bank, installer, GUI feature screen (CLI wizard now; GUI in Phase 8).

## 5a. Easy install (requirement from user, 14 Nov 2026; build in Phase 8, design for it now)
Lesson from dev: hand-editing an AI app's config is too hard (Claude Desktop Store version hides
the file; its Settings had no "Developer" page). Target: no JSON editing by the user.
- `tallyguru install`: copies the exe to %LOCALAPPDATA%\TallyGuru\bin and registers it with every
  AI app it finds (Claude Desktop normal + Microsoft Store config paths, Claude Code via
  user-level MCP config), backing up any config it changes and showing what it changed.
- Claude Desktop one-click extension bundle (.mcpb) as the preferred route where supported.
- Windows installer (Phase 8) runs `install` + `setup` + first `authorise`, then a test question.
- Updating while an AI app is running: Windows locks a running exe, but allows renaming it.
  `install` must rename the old exe to *.old.exe, copy the new one, and clean up *.old.exe on
  the next run. Never tell users to type paths with %VARIABLES% (PowerShell ignores them).
- `tallyguru uninstall` removes the registration; data deletion stays a separate, confirmed step.

## 6. Questions for you
1. OK with column-level encryption (above), or whole-file?
2. Feature screen as CLI wizard for now — OK?
3. Will you install Go (and git) and start TallyPrime with "TEST MCP" on port 9000?
