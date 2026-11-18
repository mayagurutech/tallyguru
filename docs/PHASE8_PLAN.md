# Phase 8 plan: packaging (draft, 18 Nov 2026)

Done when: a non-technical user installs it alone, and the server works fully without the skills.

## What exists

- README (32 lines, marked "planned"), LICENSE (MIT), THIRD_PARTY_LICENSES, the authorisation
  letter template, and a Claude Desktop connection note.
- `tallyguru` commands: `setup` (feature screen), `authorise`, `sync`, `mapping`, `ui` (status
  page), `forget`, `serve`.
- No installer, no signing, no user guides, no skills.

## 1. Installer (Windows first)

- **Recommendation: one setup .exe built with Inno Setup.** Inno Setup is free; the tool is only
  used to build the installer and is not shipped as a dependency. The installer:
  1. copies `tallyguru.exe` to `%LOCALAPPDATA%\TallyGuru\bin`, so no admin rights are needed;
  2. shows the disclaimer and the DPDP notice, and needs "I agree" to continue;
  3. runs `tallyguru setup` (role profile and features, English or Hindi);
  4. checks Tally: finds TallyPrime on port 9000 and, if it isn't reachable, shows the steps to turn
     on Tally's XML port (F1 > Settings > Connectivity);
  5. adds the server to Claude Desktop's config, after asking. For other AI apps it shows the
     command to paste.
  6. Uninstall removes the program. It asks before deleting client data, and that data can also be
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

1. README and the disclaimer/notice text (needed by the installer).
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
