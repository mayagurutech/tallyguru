# LedgerGuru – MCP for TallyPrime — Project Brief for Claude Code

Read this file fully before any work. It records every decision made during planning (14 Nov 2026).
Follow these rules in every session. If a request conflicts with them, stop and ask.

## 1. What we are building

A free, open-source (MIT) MCP server for TallyPrime that lets accountants, auditors, bankers and
business owners do accounting, reconciliation, audit and reporting through any MCP-capable AI app.

- Author: Mayank Agarwal (no "CA" on the tool). Released on GitHub under his account.
- Name: "LedgerGuru – MCP for TallyPrime" (short: LedgerGuru). Renamed 21 Nov 2026 by the author from "Tally MCP by Guru"
  after the TallyPrime licence check (own brand first; no trademark rights granted). Internal names
  stay: tallyguru.exe, data folder TallyGuru, installer file TallyMCP-Setup.exe (auto-update looks
  for it), DPAPI entropy text (existing keys).
- README must say: "Not affiliated with or endorsed by Tally Solutions Pvt. Ltd." No Tally logo/colours.
- LICENSE: MIT, "Copyright (c) 2026 Mayank Agarwal".
- Public welfare project: no monetisation, no telemetry, no cloud component.
- Inspiration: Dhananjay Gokhale's tally-mcp-server (MIT, Node.js, 19 tools, v7.5). We build fresh,
  not a fork. Credit him in README for ideas borrowed. If any of his code is reused, keep his licence notice.

## 2. Why — gaps in Dhananjay's server we must fill

1. No voucher entry (only ledger create/update and master delete).
2. No alter/cancel/delete of vouchers.
3. Masters limited to ledgers.
4. No GST detail per voucher (tax lines, GSTIN, HSN, place of supply).
5. Nothing for TDS.
6. No Day Book / voucher register; one ledger at a time.
7. No edit log / audit trail report.
8. No bank reconciliation.
9. In-memory (pglite) tables lost every session; Node.js runtime is heavy.
10. No chunking -> large queries make Tally build huge XML in RAM -> Tally hangs, PC freezes
    (observed by the user during a real audit).
11. Returns JSON rows into chat -> huge token use (user exhausted a 5-hour Claude limit on one big client).

## 3. Design principles and hard targets (measure all of these)

| Principle | How | Target |
|---|---|---|
| Light | Single Go .exe, SQLite on disk, streaming XML parse, no Node, no in-memory DB | Server RAM < 50 MB idle, < 150 MB during sync; works on 4 GB PCs |
| Safe for Tally | Monthly (weekly for large) chunks, one request at a time with pause + timeout, only needed fields via TDL collections in the XML request, incremental sync by AlterID, writes in batches of ~50 | Tally never freezes on the largest pilot client |
| Fast | Precomputed summary tables + indexes (date, party, ledger); sync can run while the AI app is closed | Common answers < 1 s after sync; 1,000 vouchers posted in a few minutes |
| Low-token | Server does all maths; compact text tables (not JSON); top 10 by default; full detail to Excel; only switched-on features load tools | Tool definitions < 1,500 tokens per profile; typical answer < 500 tokens; full audit run a few thousand tokens |
| Accurate | Checks run on ALL data, never samples; trial balance in DB matched with Tally after every sync | Zero mismatch, or a clear warning instead of an answer |
| User's choice | Feature screen at setup; every feature optional and changeable | Nothing loads that the user didn't switch on |
| Private | No telemetry/cloud, encrypted local DB, masking, privacy mode | Nothing leaves the PC because of the tool |
| Easy setup | Core needs NO TDL add-on in Tally; one-click installer | Non-technical users install unaided |

Core rule: scripts/server handle data, the AI handles judgment. Raw rows never go to the AI.

## 4. Architecture

1. Core: extractor, incremental sync, local SQLite, summary tables, trial-balance check.
   Supports BOTH live Tally on a client PC AND client backups restored on the CA's PC.
   Each company stored separately, labelled by company name, GSTIN and data source (never mixed).
2. Ledger mapping: auto-suggest a tag per ledger (rent -> 194I, professional fees -> 194J,
   contractor -> 194C, blocked credit 17(5), etc.), user confirms once per client, saved and reused.
   Send only ledger names + groups to the AI, never vouchers.
3. Feature modules (all optional): accounting, changes, masters, bulk import, bank, GST reco,
   TDS reco, audit, reports, banker snapshot.
4. Role profiles = presets of modules, adjustable. Changed 21 Nov 2026 by the author: the default
   for everyone is "all" (every built module, writes allowed; ~2,400 tokens of tool definitions,
   over the 1,500 target, accepted). Older preset configs move to "all"; hand-adjusted ones stay.
   Roles remain as optional presets in the panel:
   - Owner: plain-language MIS, read-only by default
   - Accountant: accounting + all write features
   - Auditor: audit checks + reports, read-only
   - Banker: CMA, ratios, drawing power, from a snapshot file (banker has no Tally access)
5. Write path: preview -> confirm -> batch post -> parse Tally response per voucher ->
   update local DB immediately -> audit log.
6. Settings options: English or Hindi; single PC or shared DB for firms; any MCP-capable AI app
   (test with Claude first); TallyPrime first (ERP 9 only if users ask).
7. Tool design: few high-level tools per profile (5–8) or a single `run_report(name, params)`
   with a short catalog. Raw SQL tool optional, off by default (avoid sending schema to the AI).

## 5. Features

| Module | Scope |
|---|---|
| Accounting | All voucher types: sales, purchase, payment, receipt, journal, contra, credit/debit notes, stock journals. Both accounting-invoice and item-invoice modes (user chooses). GST lines calculated and checked (CGST+SGST same state, IGST other state). |
| Changes | Alter, cancel, delete existing vouchers — STRONGER confirmation (before/after view + typed confirmation). |
| Masters | Create/alter ledgers, stock items, groups, cost centres, units. |
| Bulk import | Hundreds of entries from Excel, PDF, photos; posted in batches of ~50. |
| Bank | Statements as PDF, Excel, scanned copy, mobile photo. Match against books, suggest entries for unmatched, post after approval. Scans/photos: show token notice first ("Reading scanned or photographed statements uses more AI tokens than PDF or Excel. Continue?"), proceed only on confirmation, read page by page, validate each page's running balance and opening/closing before posting. |
| GST reco | Server: books-side checks only (17(5), RCM, rate, IGST vs state, invalid GSTIN). Matching with GSTR-1/3B/2B is done by a skill or Claude Code, not the server (see 8b). Checks: 17(5) blocked credit, RCM not booked, wrong rate, IGST/CGST vs state, invalid GSTIN. |
| TDS reco | Expense ledgers over thresholds without TDS (194C/J/I/H/Q), wrong section/rate, missing PAN (206AA), late deduction/deposit interest. Books vs 26Q/24Q, 26AS, AIS, TRACES: skill or Claude Code, not the server (see 8b). |
| Audit | 3CD: 40A(3) cash > 10,000, 269ST, 269SS/T, 43B(h) MSME > 45 days, 40(a)(ia), related parties. Hygiene: bank reco, negative cash/stock, suspense, duplicates, round sums, Sunday/holiday entries, ageing, edit log. One Excel report: Summary, Issues, Working. Tool finds issues; judgment and sign-off stay with the auditor. |
| Reports | Financial statements, GST/TDS reports, ageing, cash flow, ratios, MIS, CMA; Excel + PDF export. |
| Banker snapshot | Shareable file: financials, stock, ratios; NO personal data. |

Portal data is manual download/upload (direct portal login is out of scope).

## 6. Safety for writes

- Preview first; post only by draft ID (AI cannot skip preview).
- Alter/cancel/delete need stronger confirmation.
- Automatic Tally backup before each write session.
- Duplicate check: party + invoice no. + financial year.
- Every entry gets a remark "Posted via LedgerGuru" (traceable in Tally edit log; older entries say
  "Posted via Tally MCP by Guru").
- Audit log (JSON lines) of every write; reversal by ID.
- Read-only switch hides all write tools (like Dhananjay's BLOCK_WRITE).
- Write tests ONLY on dummy company "TEST MCP"; posting to any other company stays off until the user allows it for that company. Reading any company is allowed (read lock removed by the author, 19 Nov 2026).
  Changed 21 Nov 2026 by the author: the guard sits only at posting to Tally (drafts, previews, bank statement pages/matching, rules work for any company). The user allows a company by typing ALLOW WRITES in a form the AI app shows them (MCP elicitation; the AI cannot fill it), remembered per company; the control panel switch stays as the fallback and to switch it off.

## 7. Privacy and authorisation (DPDP Act, 2023)

- Pull only needed fields; mask PAN, phone, bank numbers by default.
- Encrypted local DB; one-command delete per client.
- Optional privacy mode: party names replaced with codes in AI answers; Excel keeps real names locally.
- No telemetry, no cloud.
- Mandatory authorisation gate on first connection to each company (live or backup):
  notice text: "The Digital Personal Data Protection Act, 2023 applies to personal data in these books.
  Data the AI reads is sent to your AI service provider for processing. You must have written
  authorisation from the business before continuing."
  Before sync the user must accept a typed SELF-CERTIFICATION that they hold written authorisation
  from the business (changed 14 Nov 2026 by the author: upload was too hard for users).
  Uploading the signed letter (PDF/image) or saved email is OPTIONAL, for the user's own record.
  Store the record locally, encrypted, with date, company name, notice fingerprint and (if uploaded)
  file fingerprint. Business owners using their own books accept an owner's declaration instead.
  Re-confirm every financial year.
  Changed 21 Nov 2026 by the author: in the AI app the user makes ONE yearly declaration (form shown
  to the user via MCP elicitation, typed I AGREE) covering every business whose books they connect
  that financial year; each company gets its own encrypted record from it ("annual declaration of
  <date>") at its first sync. Per-company declarations and letter/email uploads stay in the panel.
  Changed again 21 Nov 2026 by the author: Claude Code's desktop app closed the MCP form without
  showing it, so on Windows the server shows its own Yes/No dialog (MessageBox, topmost, No by
  default) for the yearly declaration (one text: own businesses or written authorisation) and for
  allowing posting per company. A click on Yes replaces the typed words there; the AI cannot answer it.
- The tool cannot verify a letter is genuine; disclaimer must say legal responsibility stays with the user.
- Provider-neutral wording everywhere (no "Anthropic"/"Claude" in user-facing legal text; a blank for
  the provider's name). Templates in /templates.
- Never claim data is "never used" or "100% safe".

## 7a. Legal safety rules (follow always)

- Use ONLY Tally's documented XML/ODBC interface. Never decompile, crack, patch or bypass Tally licensing.
- Never ship Tally files, Tally's TDLs or code copied from Tally. Our inline TDL requests are our own.
- Trademark: own brand first; "Tally"/"TallyPrime" only to describe compatibility; no Tally logo/colours;
  README line: "Not affiliated with or endorsed by Tally Solutions Pvt. Ltd. Tally and TallyPrime are
  trademarks of Tally Solutions Pvt. Ltd."
- Wording: the tool "assists" with accounting, reconciliation and audit checks. Never claim it is
  "GST compliant", "audit certified", "error-free" or guarantees any result.
- Disclaimer (README, installer, first-run screen): provided "as is" under MIT without warranty; not
  professional, tax or legal advice; back up before any write; users verify all output; audit findings
  need the auditor's judgment and sign-off; users are responsible for their clients' data and authorisations.
- The tool collects, hosts and transmits nothing to the author. Keep it that way (no telemetry, no
  update server that receives data; version check may only download public release info from GitHub).
  Auto-update (author, 21 Nov 2026): the background helper runs `tallyguru update -quiet` 10 min after
  sign-in and every 6 h; it downloads the newest release from GitHub, checks SHA256SUMS, and installs
  quietly only while Claude/the panel are not using the tool. Nothing is sent.
- Dependencies: only libraries with MIT-compatible licences (MIT, BSD, Apache-2.0, ISC). Keep a
  THIRD_PARTY_LICENSES file listing each one. No GPL/AGPL dependencies.
- If Dhananjay's code is ever reused, keep his copyright and MIT notice in that file.

## 8. Phases (ship each only when done-criterion is met)

| # | Phase | Done when |
|---|---|---|
| 1 | Core: extraction, sync, DB, authorisation gate, feature screen | TB matches Tally on the pilot client (Advancetech Solution, one of the author's largest; changed 14 Nov 2026 by the author from 3 pilots); RAM + freeze targets met on 4 GB PC |
| 1b | Benchmark vs Dhananjay's server: same PC, client, 10 questions; measure peak RAM (server + Tally), freezes, time/answer, tokens/question (tokens measured with AND without the skill layer) | Clearly better on RAM and tokens, else rethink |
| 2 | Ledger mapping | Pilots fully mapped and confirmed |
| 3 | Reports + owner MIS | Answers < 1 s; numbers match Tally |
| 4 | Audit: books-only checks from Tally (portal reco moved to skills, see 8b) | Results match manual check on pilots |
| 5 | Accounting: all vouchers, masters, changes | Tested on dummy company; zero wrong postings |
| 6 | Bulk import + bank statements | 1,000 vouchers in minutes on 4 GB PC; every statement page balances |
| 7 | Banker snapshot: dropped 18 Nov 2026 (the author's CMA data skill builds it from `run_report` pl/bs/ratios/cashflow/ageing data) | - |
| 8 | Packaging: installer, code signing (e.g. SignPath free OSS), README, guides; optional skill layer (one short skill per role profile) | Non-technical user installs unaided; server works fully without the skills |
| 9 | Public beta with outside CAs, then GitHub release | Beta issues fixed |

## 8a. Skill layer (decided 15 Nov 2026)

- Keep our own MCP server; do not switch to Dhananjay's server + skill (a skill cannot fix
  chunking, RAM, writes, persistence or raw-row token use).
- Skills are an optional add-on for Claude apps only. The MCP server must be complete without them
  (any MCP-capable AI app).
- One short skill per role profile (Owner, Accountant, Auditor, Banker): workflow order, when to
  stop and ask, judgment rules ("flag, don't conclude", auditor signs off, no compliance claims).
  Move long guidance out of tool descriptions into skills to keep tool definitions small.
- Draft skill playbooks from Phase 4 onward, alongside each audit/reco workflow; ship in Phase 8.
- Skill text follows the same legal wording rules (§7, §7a).

## 8b. Tally-only server (decided 17 Nov 2026)

- The MCP server reads only Tally (live or backup). It never reads portal files, statements or
  other documents. Keep it simple: no per-client file setup.
- Portal reconciliation (GSTR-1/3B/2B, 26Q, 26AS/AIS) is done by the author with a skill or
  Claude Code, using the server's books-side reports (run_report gst/tds) plus the portal files.
- Phase 6 (decided 18 Nov 2026): the AI app or a skill reads Excel/PDF/photo files and bank
  statements; the server only receives the extracted entries or statement lines through its tools
  (bulk drafts, bank matching, balance checks) and still reads nothing but Tally.

## 9. Open items to verify in Phase 1

- [ ] How to read GSTR-2B already fetched inside TallyPrime over XML
- [ ] Which TallyPrime versions expose the edit log over XML
- [ ] TDS and GST detail field coverage without a TDL add-on
- [ ] Free code signing for open source (SignPath rejected 21 Nov 2026: re-apply after the beta shows use)
- Lawyer review: dropped 21 Nov 2026 by the author (not a release step).
- [x] Read the TallyPrime licence agreement for any restriction on third-party integrations (read 21 Nov
  2026, tallysolutions.com/terms-of-use + help.tallysolutions.com XML integration pages; summary in
  docs/PHASE8_RESULTS.md). No clause forbids documented XML access; Tally documents XML read/write
  for third-party apps. Open: product name starts with "Tally" (terms grant no trademark rights);
  confidentiality clause wording is broad.
- [ ] Confirm with ICAI rules that releasing free software is fine for a practising CA
- [x] Licence check of every Go dependency (THIRD_PARTY_LICENSES; re-checked 3 Dec 2026, all BSD/MIT)

## 10. Working rules for Claude Code

- Show a plan before writing code for any phase.
- Keep each response short; put details in files.
- Never test writes on any company except "TEST MCP".
- Never pull a full year in one XML request.
- Write unit tests for XML builders, GST logic, and TDS thresholds.
- Measure and report RAM, time and tokens against the targets at the end of each phase.
