# Phase 8 results (in progress)

## Done (18–19 Nov 2026)

- **Control panel** (`tallyguru ui`, all sections from the plan §0):
  - Welcome: disclaimer, DPDP notice, language, role.
  - Connection: checks with fixes, host and port.
  - AI app: connect Claude Desktop with a preview and a backup of the old file, or the command for
    Claude Code.
  - Features: switches with the token cost of each.
  - Companies: authorise, sync with live progress, delete local data.
  - Mapping.
  - Drafts and writes: post or discard, groups, changes with the typed word, a per-company
    live-write switch.
  - Rules, write log, Excel files, and the update check.
  
  Every section was tried in the browser on a temporary data folder. Unit tests cover the key
  checks, the typed words, the Claude config merge and the switches.
- **`tallyguru doctor`:** the same checks from the command line.
- **README** for the pre-release.
- **Installer** (Inno Setup 7.1.1): `dist\TallyMCP-Setup-0.1.0.exe`, 6.4 MB, no warnings.
  - Per-user install with no admin rights.
  - Shows the licence and the disclaimer page.
  - Adds a Start-menu shortcut.
  - The data folder is `%USERPROFILE%\TallyGuru` (set in `TALLYGURU_DATA`).
  - On uninstall it asks before deleting client data.
  
  **The author installed it on his PC: fine (19 Nov 2026).**

## Still to do

1. GitHub repository and an Actions release build, then the SignPath application (the Windows
   "unknown publisher" warning appears until the program is signed).
2. ~~Guides 1–9 (English)~~: done 19 Nov 2026 in docs/guide (screenshots after the unaided test).
3. Skills: Owner, Accountant, Auditor.
4. The install-unaided test by a non-technical person: who does it is still open.
5. A check on a PC with the Microsoft Store version of Claude Desktop (data folder redirection).
6. The author's legal items before public release: lawyer review, the TallyPrime licence, ICAI.
