# Simple start — plan and status (21 Nov 2026)

## Before: 7 steps, 3 programs

Installer → panel (console window that had to stay open + browser) → disclaimer/role → Tally
connectivity → connect AI app → quit and reopen AI app → back to panel: add company, I AGREE,
Sync now → only then chat.

## Now: install → restart AI app → chat

| Step | Who | How |
|---|---|---|
| 1. Run installer | user | Task **Connect my AI app** (on by default) runs `tallyguru connect`: adds the server to Claude Desktop and to Claude Code (user scope, `~/.claude.json`), old files kept as `.before-tallyguru`. Panel no longer opens by default. Finish page lists the next steps. |
| 2. Restart AI app | user | Unavoidable: AI apps load MCP servers only at start. |
| 3. "Connect my Tally company" | chat | `sync_now` (no new tool; tool definitions stay under 1,500 tokens) for a company not set up here: checks Tally (exact Connectivity steps if off), lists open companies, asks the user for the DPDP authorisation via **MCP elicitation** (a form the AI app shows the user; the AI cannot fill it; disclaimer included on first use), records it, starts the first sync in the background. `sync_status` shows progress. Same path every new financial year. |
| Fallback | server | AI app without elicitation: the control panel opens (no console window) at Add a company. |

Control panel: optional, for settings. Starts with no console window, page pings every minute,
stops after 30 minutes with no page open. Desktop shortcut kept (author's choice, 5e43a83).

## Safety kept

- Authorisation is still the user's typed self-certification / owner's declaration, stored
  encrypted as before; typed words never come from a tool argument (test covers it).
- A sync in the background never runs in parallel with another sync in the same process;
  answers during it use the last finished sync, with a note.
- AI-app config is written only with the installer task ticked (or `tallyguru connect`).

## Also fixed: new-company TB "errors"

Renamed predefined groups (e.g. Stock-in-Hand) broke every group-name check; seen as a STOCK
mismatch on AYUSH POLYPLAST. Groups now carry Tally's `ReservedName`. Mismatch lines show the
ledger's group; the sync's last line is a plain sentence instead of "Error: trial balance mismatch".

## To verify on a real PC (not possible here: TallyPrime is on another computer)

- [ ] AYUSH POLYPLAST: Full re-check now matches (`ReservedName` returned by TallyPrime).
- [ ] Claude Desktop and Claude Code show the elicitation form; which apps fall back to the panel.
- [ ] Installer built by CI (Inno Setup not installed here): task page, finish text, connect run.
- [ ] Claude Code: entry survives if Claude Code was open during install (it rewrites
      `~/.claude.json`); if lost, `tallyguru connect` again.
- [ ] RAM during background first sync stays under 150 MB.
