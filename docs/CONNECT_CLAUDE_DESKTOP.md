# Connect Tally MCP by Guru to Claude Desktop (development)

1. In Claude Desktop: **Settings → Developer → Edit Config**. This opens (or creates)
   `claude_desktop_config.json` in the right place, also for the Microsoft Store version.
2. Paste this (if the file already has `mcpServers`, add only the `"tally-guru"` entry):

```json
{
  "mcpServers": {
    "tally-guru": {
      "command": "C:\\Users\\ACS\\AppData\\Local\\TallyGuru\\bin\\tallyguru.exe",
      "args": ["serve"]
    }
  }
}
```

3. Save, then **fully quit** Claude Desktop (system tray → Quit) and start it again.
4. In a new chat, check the tools icon shows `tally-guru` with 5 tools, then ask for example:
   - "Show the trial balance of TEST MCP"
   - "What is the HDFC Bank balance?"
   - "Who owes us money?"

Notes
- The server reads only the local database; it never contacts Tally. Run
  `tallyguru sync "TEST MCP"` to refresh data.
- The installed copy lives in `%LOCALAPPDATA%\TallyGuru\bin` so rebuilding in `dist\` does not
  clash with a running Claude Desktop. After a rebuild, quit Claude Desktop and copy the new exe.
- Logs: Settings → Developer shows the server's status; our log line goes to stderr only.
