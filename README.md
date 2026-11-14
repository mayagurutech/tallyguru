# Tally MCP by Guru

A free, open-source MCP server that assists accountants, auditors, bankers and business owners
with accounting, reconciliation, audit checks and reporting on TallyPrime data, through any
MCP-capable AI app.

> **Status:** Phase 1 (core) under development. Not ready for use.

**Not affiliated with or endorsed by Tally Solutions Pvt. Ltd. Tally and TallyPrime are
trademarks of Tally Solutions Pvt. Ltd.** "TallyPrime" is used only to describe compatibility.

## How it works (planned)
- Single Windows `.exe`; no Node.js or other runtime needed.
- Talks to TallyPrime only through Tally's documented XML interface (localhost, port 9000 by default).
  No TDL add-on needs to be installed in Tally.
- Syncs data month by month into a local SQLite file per company; the server does the maths and
  sends only compact answers to the AI.
- No telemetry, no cloud component. Nothing is sent to the author.

## Disclaimer
This software is provided "as is" under the MIT licence, without warranty of any kind.
It is not professional, tax or legal advice. Back up your Tally data before any write.
Verify all output yourself. Audit findings need the auditor's own judgment and sign-off.
You are responsible for your clients' data and for obtaining their authorisation.

## Credits
Ideas inspired by Dhananjay Gokhale's
[tally-mcp-server](https://github.com/dhananjay1405/tally-mcp-server) (MIT). This project is a
fresh implementation, not a fork.

## Licence
MIT — see [LICENSE](LICENSE). Third-party licences: [THIRD_PARTY_LICENSES](THIRD_PARTY_LICENSES).
