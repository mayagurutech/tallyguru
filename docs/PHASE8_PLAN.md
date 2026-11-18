# Phase 8 plan: packaging (draft, 18 Nov 2026)

Done when: a non-technical user installs it alone, and the server works fully without the skills.

## What exists

- README (32 lines, marked "planned"), LICENSE (MIT), THIRD_PARTY_LICENSES, the authorisation
  letter template, and a Claude Desktop connection note.
- `tallyguru` commands: `setup` (feature screen), `authorise`, `sync`, `mapping`, `ui` (status
  page), `forget`, `serve`.
- No installer, no signing, no user guides, no skills.

## 0. Control panel: everything from one local page (added 18 Nov 2026, author)

`tallyguru ui` grows from the status page into the single place to run the tool. The installer
opens it at the end, and a Start-menu shortcut opens it later. The command line stays for support
and scripts.

**Same safety as today:**
- The page listens on 127.0.0.1 only and is opened with a one-time key in the address.
- Every action is a POST with that key; the page loads no outside scripts or fonts.
- It runs only while open.
- The AI never sees the page, and the page never sends data anywhere.

| Section | The user can |
|---|---|
| Welcome (first run) | Read the disclaimer and the DPDP notice and agree, choose English or Hindi, and choose a role profile |
| Connection | See whether Tally is reachable (host and port, TallyPrime version) and follow the steps to turn on the XML port. Run the checks that `doctor` runs |
| AI app | Connect Claude Desktop with one click (writes its config after showing the change), or copy the entry for any other MCP app |
| Features | Switch modules on or off (core, mapping, reports, audit, accounting, masters, changes, bulk, bank), read-only on or off, privacy mode, masking. Each switch shows its token cost. Changes apply when the AI app restarts, and the page says so |
| Companies | Add a live company or a restored backup; give the typed self-certification of authorisation (optional letter upload, kept locally); see the yearly re-confirm date; sync now or a full re-check, with progress; see the TB check; delete a client's data (typed confirmation) |
| Mapping | The existing review page: confirm tags, answer the open questions |
| Rules | List, edit and delete a client's remembered rules |
| Drafts and writes | See waiting drafts with their previews; post or discard them after confirming (the same checks and typed word for changes); see the write log; turn on live writes for one company (ALLOW_LIVE_WRITES) with a typed confirmation and a backup reminder |
| Exports | Recent Excel files, and open the folder |
| Updates | Current version, and the latest public release from GitHub (read only) |

Data stays in the local database; the page reads it on this PC. Live writes, client deletion and
changes still need a typed word, as in chat.

## 1. Installer (Windows first)

- **Recommendation: one setup .exe built with Inno Setup.** Inno Setup is free; the tool is only
  used to build the installer and is not shipped as a dependency. The installer:
  1. copies `tallyguru.exe` to `%LOCALAPPDATA%\TallyGuru\bin`, so no admin rights are needed;
  2. shows the disclaimer and the DPDP notice, and needs "I agree" to continue;
  3. creates a Start-menu shortcut to the control panel;
  4. opens the control panel (§0), where the role profile, features, Tally connection, AI app and
     first company are set up.
  5. Uninstall removes the program. It asks before deleting client data, and that data can also be
     removed per client with `forget`.
- **Alternative:** a zip with the .exe plus a `setup` command (no installer). This is simpler but
  harder for non-technical users.
- **Updates:** `tallyguru version` only reads the public GitHub releases page (allowed by §7a) and
  tells the user. There is no automatic download.

## 2. Code signing

- Apply to the SignPath Foundation (free for open-source projects; needs a public GitHub repo and
  a release build from CI). Until then, the README explains the Windows SmartScreen warning.
- Build the release on GitHub Actions: `go build` with fixed flags, a checksum file, and a
  THIRD_PARTY_LICENSES check.

## 3. README and guides

- **README:** what it does, what it never does (no cloud, no telemetry, reads only Tally), install
  in 5 steps, the role profiles, the safety rules for writes, the disclaimer, the non-affiliation
  and trademark line (§7a), and credit to Dhananjay Gokhale.
- **Guides in `docs/guide/`, short, English first, Hindi later:**
  1. Install and connect to Tally (with screenshots).
  2. First company: authorisation, sync, trial-balance check.
  3. Ledger mapping (review page).
  4. Reports and Excel.
  5. Audit checks: how to read Summary, Issues and Working; judgment stays with the auditor.
  6. Entering vouchers safely: draft, preview, post, change with the typed word, backups.
  7. Bulk import and bank statements (with the scan token notice).
  8. Privacy: masking, privacy mode, deleting a client.
  9. Problems: Tally not reachable, TB mismatch, slow sync.
- **Measured numbers** from the phase results go in a short "How light is it" section, worded as
  measured results, not guarantees.

## 4. Optional skills (one per role, Claude apps only)

- **Owner:** MIS questions in plain language; read-only.
- **Accountant:** voucher, bulk and bank workflow; always preview, never post without a yes; when
  to ask to remember a rule.
- **Auditor:** order of checks; "flag, don't conclude"; sign-off stays with the auditor; how to
  read each check; portal reco with downloaded files (§8b).
- **Banker:** not needed. The author's CMA project already covers it.
- Each skill is short and follows §7 and §7a wording. Long guidance moves out of tool
  descriptions into skills where it saves tokens. The server is tested without the skills.

## 5. Before public release (author's items, §9)

- Lawyer review (IT/IP law) of the authorisation letter, notice, disclaimer and naming.
- Read the TallyPrime licence agreement for any limits on third-party integrations.
- ICAI view on a practising CA releasing free software.
- THIRD_PARTY_LICENSES checked against go.sum (automated in CI).

## 6. Build order

1. README and the disclaimer/notice text (needed by the installer and the panel).
1a. Control panel (§0), one section at a time: Welcome, Connection, AI app, Features, Companies,
    then Rules, Drafts and writes, Exports, Updates. Mapping already exists.
2. `tallyguru version` and a `doctor` command (checks Tally, the config and the Claude Desktop
   entry: one command for support).
3. Installer, tried on a clean Windows PC or VM with a 4 GB user account.
4. GitHub Actions release build and the SignPath application.
5. Guides 1–9.
6. Skills: Owner, Accountant, Auditor.
7. The test: someone non-technical installs it alone while the author watches; fix what they get
   stuck on.

## 7. Questions for the author

1. Inno Setup installer (recommended), or a zip with a setup command?
2. Is Hindi needed in the guides for the first release, or English only?
3. Who will do the "install unaided" test (a staff member, a client)?
4. Posting drafts from the control panel: allowed (with the same checks and confirmation), or
   view only, with posting kept in the AI chat?
5. Should the panel start with Windows and keep running, or open only when the user opens it
   (today's rule; recommended)?

## 8. Decisions (18 Nov 2026, author)

1. Drafts can be posted or discarded from the control panel, with the same checks and the typed
   word for changes.
2. The panel runs only when opened (Start-menu shortcut) and stops when closed. Nothing runs in the
   background.
3. Installer: Inno Setup (one setup file, no admin rights).
4. English only for the first release; Hindi after the beta.
5. Still open: who does the "install unaided" test.

## 9. Found while building (18 Nov 2026)

- **Microsoft Store Claude redirects files.** Claude Desktop from the Microsoft Store runs in a
  package that redirects `%LOCALAPPDATA%` and `%APPDATA%` into
  `%LOCALAPPDATA%\Packages\Claude_…\LocalCache\`. A server started by that app, and anything run
  from inside it (such as this Claude Code session), uses
  `…\LocalCache\Local\TallyGuru`, while the same tool started from the Start menu would use the
  real `%LOCALAPPDATA%\TallyGuru`. These are two different data folders.
  
  The installer and panel must use one fixed data folder, for example by passing `-data` in the
  AI app's server entry and in the shortcut, or by detecting the package folder. Test this on a PC
  with the Store version.
- The panel's `doctor` checks look for Claude Desktop's config in both the normal and the Store
  locations. On the author's PC the tool is connected through Claude Code (`.mcp.json`), so the
  check reports "not found" for Desktop, which is correct.
