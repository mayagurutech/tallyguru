# SignPath Foundation application (free code signing)

**Submitted 19 Nov 2026. Rejected (reported 21 Nov 2026):** SignPath wants to see interest in the
project first. Plan: beta stays unsigned (users click More info > Run anyway); re-apply once the
beta shows real use (downloads, stars, outside users).

Form: https://signpath.org/apply. Answers used:

| Field | Answer |
|---|---|
| Project name | Tally MCP by Guru |
| Repository | https://github.com/mayagurutech/tallyguru |
| Home page | https://github.com/mayagurutech/tallyguru (README has the "Code signing policy" section) |
| Download page | https://github.com/mayagurutech/tallyguru/releases |
| Licence | MIT (OSI-approved); all dependencies MIT/BSD/Apache-2.0 (THIRD_PARTY_LICENSES) |
| Description | Free, open-source MCP server for TallyPrime (Indian accounting software). It reads the user's books from TallyPrime on the same PC into a local database and gives AI apps (Claude Desktop and other MCP clients) compact reports, audit checks and, only when switched on, voucher entry with a preview. No telemetry, no cloud part. |
| Build system | GitHub Actions on windows-latest, triggered by version tags: .github/workflows/release.yml (go test, go build, Inno Setup 7.1.1) |
| Files to sign | tallyguru.exe (Go program) and TallyMCP-Setup.exe (Inno Setup installer) |
| First release | v0.1.0-beta.1, 19 Nov 2026 |
| Team / roles | Mayank Agarwal: author, reviewer and approver (single maintainer) |
| Contact | Your own email (fill in) |

## Before you submit
- [x] Turn on two-factor authentication on your GitHub account (a SignPath condition for every team member).
- [x] Read https://signpath.org/terms once; the README already covers roles, privacy, system changes and uninstall.

## After approval (I'll do these)
- Add Windows version info (product name "Tally MCP by Guru", version) to tallyguru.exe; SignPath requires these on signed files. The installer already has them.
- Add the SignPath signing step to release.yml (needs the organisation ID and API token that SignPath gives you, stored as GitHub secrets).
- Replace "applied for" in the README with: "Free code signing provided by SignPath.io, certificate by SignPath Foundation".
