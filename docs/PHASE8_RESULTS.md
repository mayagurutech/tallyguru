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

## Beta.7 tested (21 Nov 2026)

The author updated the Tally PC to beta.7: install, Claude flow (no prompts for reading tools,
yearly I AGREE, company detected) and the closing-stock fix worked. Code signing: SignPath
rejected (wants to see interest); beta ships unsigned, re-apply after the beta.

## Install test by a new user (21 Nov 2026)

A new person installed with the setup file; Claude Code did not see the tool. Likely: Claude Code
not yet used on that PC (setup skipped it silently) or Claude open during setup. Fixed for the
next beta: `connect` always prepares Claude Code's settings; setup asks to quit Claude first;
`doctor` has a Claude Code line. The author: a new user will not run a command, so setup also
installs `tallyguru-agent.exe` (no window, starts at sign-in, ~5.8 MB idle) that runs
`connect -quiet` every 2 minutes; nothing is written when the tool is already there.

## Install test passed (21 Nov 2026, beta.10)

The new user's PC, updated to beta.10: connected Multifruit Services from Claude with the
Windows Yes box, no command typed. Step 3 (non-technical install) cleared by the author.
Release pages now carry only the installer and SHA256SUMS (bare tallyguru.exe dropped).

## TallyPrime licence check (21 Nov 2026, read by Claude for the author; not legal advice)

Read: https://tallysolutions.com/terms-of-use/ (covers TallyPrime itself: "Software" includes
TallyPrime) and Tally's XML integration help pages (help.tallysolutions.com/xml-integration/,
/pre-requisites-for-integrations/, /getting-started-with-tally-integrations/).

- Licence: limited licence for personal, internal business or professional use. The tool runs
  inside the user's own licensed use: fine.
- Restrictions: no reverse engineering, decompiling, modifying, derivative works, tampering with
  licensing, or use that could "harm, impair, or disrupt" the Software. The tool does none of
  these: documented XML requests only, small chunks so Tally does not freeze.
- "Extension" is allowed only through APIs Tally publishes. The tool does not modify Tally; it
  uses the XML interface Tally documents for third-party read and write (vouchers, masters).
- Data: stays in the user's control; Tally disclaims responsibility for third-party tools
  (it expects them).
- Open 1, name: the terms grant no rights in Tally's trademarks. The name starts with "Tally",
  against CLAUDE.md §7a "own brand first". Option: "LedgerGuru – MCP for TallyPrime".
- Open 2, confidentiality: "keep all information obtained through our services confidential and
  not disclose it to third parties". Likely meant for Tally's own information, but broad; the
  tool's DPDP notice already tells users their data goes to their AI provider.

## Still to do

1. GitHub repository and an Actions release build, then the SignPath application (the Windows
   "unknown publisher" warning appears until the program is signed).
2. ~~Guides 1–9 (English)~~: done 19 Nov 2026 in docs/guide (screenshots after the unaided test).
3. Skills: Owner, Accountant, Auditor.
4. The install-unaided test by a non-technical person: who does it is still open.
5. ~~A check on a PC with the Microsoft Store version of Claude Desktop~~: skipped by the author (21 Nov 2026).
6. The author's legal items before public release: the TallyPrime licence, ICAI. (Lawyer review dropped 21 Nov 2026 by the author.)
