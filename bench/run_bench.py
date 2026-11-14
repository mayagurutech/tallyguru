"""Phase 1b benchmark harness: drives an MCP stdio server with fixed questions and
measures time, response size (tokens ~ chars/4) and peak RAM of the server and TallyPrime.
Runs locally; nothing is sent anywhere. Usage: python -I run_bench.py ours|his
"""
import ctypes, ctypes.wintypes as wt, json, os, sqlite3, subprocess, sys, threading, time

COMPANY = "Advancetech Solution"
FROM, TO = "2025-04-01", "2026-03-31"
TALLY_LIMIT_MB = 1500
CALL_TIMEOUT = 180

# ---------- RAM sampling (Windows working set via psapi) ----------
class PMC(ctypes.Structure):
    _fields_ = [("cb", wt.DWORD), ("PageFaultCount", wt.DWORD)] + [
        (n, ctypes.c_size_t) for n in ("Peak", "WS", "a", "b", "c", "d", "e", "f")]

def ws_mb(pid):
    h = ctypes.windll.kernel32.OpenProcess(0x1000 | 0x0010, False, pid)
    if not h:
        return 0.0
    c = PMC(); c.cb = ctypes.sizeof(c)
    ok = ctypes.windll.psapi.GetProcessMemoryInfo(h, ctypes.byref(c), c.cb)
    ctypes.windll.kernel32.CloseHandle(h)
    return c.WS / 1048576 if ok else 0.0

def pids(image):
    out = subprocess.run(["tasklist", "/fo", "csv", "/nh", "/fi", f"IMAGENAME eq {image}"],
                         capture_output=True, text=True).stdout
    return [int(l.split('","')[1]) for l in out.splitlines() if l.startswith('"')]

def tree_pids(root):
    """root plus its children (npm/node may spawn)."""
    out = subprocess.run(["wmic", "process", "get", "ProcessId,ParentProcessId", "/format:csv"],
                         capture_output=True, text=True).stdout
    kids = {}
    for l in out.splitlines()[1:]:
        p = l.strip().split(",")
        if len(p) == 3 and p[1].isdigit():
            kids.setdefault(int(p[1]), []).append(int(p[2]))
    res, todo = [], [root]
    while todo:
        x = todo.pop(); res.append(x); todo += kids.get(x, [])
    return res

class Sampler(threading.Thread):
    def __init__(self, server_pid):
        super().__init__(daemon=True)
        self.server_pid, self.stop = server_pid, False
        self.peak_server = self.peak_tally = 0.0
        self.tally = pids("tally.exe")
        self.over = False
    def run(self):
        while not self.stop:
            s = sum(ws_mb(p) for p in tree_pids(self.server_pid))
            t = sum(ws_mb(p) for p in self.tally)
            self.peak_server, self.peak_tally = max(self.peak_server, s), max(self.peak_tally, t)
            if t > TALLY_LIMIT_MB:
                self.over = True
            time.sleep(0.5)

# ---------- MCP client ----------
class Client:
    def __init__(self, cmd, env):
        self.p = subprocess.Popen(cmd, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                  stderr=subprocess.DEVNULL, env=env)
        self.n = 0
    def call(self, method, params=None, timeout=CALL_TIMEOUT):
        self.n += 1
        msg = {"jsonrpc": "2.0", "id": self.n, "method": method}
        if params is not None:
            msg["params"] = params
        self.p.stdin.write((json.dumps(msg) + "\n").encode()); self.p.stdin.flush()
        box = {}
        def rd():
            while True:
                line = self.p.stdout.readline()
                if not line:
                    return
                try:
                    r = json.loads(line)
                except ValueError:
                    continue
                if r.get("id") == self.n:
                    box["r"] = r; return
        th = threading.Thread(target=rd, daemon=True); th.start(); th.join(timeout)
        return box.get("r")
    def notify(self, method):
        self.p.stdin.write((json.dumps({"jsonrpc": "2.0", "method": method}) + "\n").encode()); self.p.stdin.flush()
    def close(self):
        try:
            self.p.kill()
        except Exception:
            pass

def text_of(r):
    if r is None:
        return None, "TIMEOUT"
    if "error" in r:
        return json.dumps(r["error"]), "ERROR"
    res = r.get("result", {})
    t = "".join(c.get("text", "") for c in res.get("content", []) if isinstance(c, dict))
    if not t and "structuredContent" in res:
        t = json.dumps(res["structuredContent"])
    return t, ("TOOL ERROR" if res.get("isError") else "ok")

# ---------- names from our local DB (never printed) ----------
def pick_names():
    # Store-Python cannot see AppData\Local; names.json is written by a Go helper.
    p = os.path.join(os.path.dirname(os.path.abspath(__file__)), "names.json")
    if os.path.exists(p):
        return json.load(open(p, encoding="utf-8"))
    return pick_names_db()

def pick_names_db():
    db = sqlite3.connect(os.path.join(os.environ["LOCALAPPDATA"], "TallyGuru",
                         "advancetech-solution__nogstin__live", "books.db"))
    def one(sql):
        r = db.execute(sql).fetchone()
        return r[0] if r else None
    bal = """SELECT l.name FROM ledgers l JOIN group_anc a ON a.name=l.parent
             WHERE a.ancestor='%s' ORDER BY (SELECT COUNT(*) FROM vlines WHERE ledger=l.name) DESC LIMIT 1"""
    return {"bank": one(bal % "Bank Accounts"), "cash": one(bal % "Cash-in-Hand"),
            "party": one(bal % "Sundry Debtors")}

def questions(which, n):
    ours = {
        1: ("trial_balance", {}), 2: ("ledger_balance", {"ledger": n["bank"]}),
        3: ("ledger_balance", {"ledger": n["cash"]}), 4: ("outstanding_summary", {"kind": "receivable"}),
        5: ("outstanding_summary", {"kind": "payable"}), 6: ("month_summary", {}),
        7: ("trial_balance", {"group": "Duties & Taxes"}), 8: ("month_summary", {}),
        9: ("ledger_balance", {"ledger": n["party"], "entries": 10}), 10: ("month_summary", {}),
    }
    c = {"targetCompany": COMPANY}
    his = {
        1: ("trial-balance", {**c, "fromDate": FROM, "toDate": TO}),
        2: ("ledger-balance", {**c, "ledgerName": n["bank"], "toDate": TO}),
        3: ("ledger-balance", {**c, "ledgerName": n["cash"], "toDate": TO}),
        4: ("bills-outstanding", {**c, "nature": "receivable", "toDate": TO}),
        5: ("bills-outstanding", {**c, "nature": "payable", "toDate": TO}),
        6: ("profit-loss", {**c, "fromDate": FROM, "toDate": TO}),  # no month-wise tool
        7: ("trial-balance", {**c, "fromDate": FROM, "toDate": TO, "group_name": "Duties & Taxes"}),
        8: ("profit-loss", {**c, "fromDate": FROM, "toDate": TO}),
        9: ("ledger-account", {**c, "ledgerName": n["party"], "fromDate": FROM, "toDate": TO}),
        10: ("profit-loss", {**c, "fromDate": FROM, "toDate": TO}),
    }
    for k, (tool, args) in ours.items():
        ours[k] = (tool, {**args, "company": COMPANY})
    q = ours if which == "ours" else his
    for k, (tool, args) in q.items():
        if tool in ("ledger_balance", "ledger-balance", "ledger-account") and None in args.values():
            q[k] = (tool, None)
    return q

LABELS = {1: "Trial balance", 2: "Bank balance", 3: "Cash balance", 4: "Top debtors",
          5: "Top creditors", 6: "Month-wise sales", 7: "GST totals", 8: "Expenses",
          9: "One party's ledger", 10: "Profit for the year"}

def main(which):
    env = dict(os.environ)
    if which == "ours":
        exe = r"C:\Users\ACS\Desktop\Claude code\Tally MCP\dist\tallyguru.exe"
        cmd, env["ALLOW_LIVE"] = [exe, "serve"], "1"
    else:
        cmd = ["node", r"C:\Users\ACS\Desktop\Claude code\bench\tally-mcp-server\dist\index.mjs"]
        env["BLOCK_WRITE"] = "1"
    names = pick_names()
    cl = Client(cmd, env)
    time.sleep(1.0)
    idle = ws_mb(cl.p.pid)
    s = Sampler(cl.p.pid); s.start()
    t0 = time.time()
    cl.call("initialize", {"protocolVersion": "2025-06-18", "capabilities": {},
                           "clientInfo": {"name": "bench", "version": "1"}})
    cl.notify("notifications/initialized")
    tl = cl.call("tools/list")
    tools_json = json.dumps(tl["result"]["tools"]) if tl and "result" in tl else ""
    res = {"server": which, "idle_mb": round(idle, 1), "tools": len(json.loads(tools_json or "[]")),
           "tool_def_tokens": len(tools_json) // 4, "questions": []}
    for k, (tool, args) in questions(which, names).items():
        if s.over:
            res["questions"].append({"q": k, "label": LABELS[k], "status": "SKIPPED (Tally over limit)"}); continue
        if args is None:
            res["questions"].append({"q": k, "label": LABELS[k], "status": "no ledger"}); continue
        t1 = time.time()
        r = cl.call("tools/call", {"name": tool, "arguments": args})
        dt = time.time() - t1
        txt, st = text_of(r)
        calls, md_tokens, rows = 1, None, None
        # His reporting tools return only a tableID; the AI must then read the rows with
        # query-database. Count that follow-up call (default JSON format) as part of the answer.
        try:
            tid = json.loads(txt or "{}").get("tableID") if txt and txt.startswith("{") else None
        except ValueError:
            tid = None
        if tid:
            t2 = time.time()
            r2 = cl.call("tools/call", {"name": "query-database", "arguments": {"sql": f"SELECT * FROM {tid}"}})
            txt2, st = text_of(r2)
            r3 = cl.call("tools/call", {"name": "query-database",
                         "arguments": {"sql": f"SELECT * FROM {tid}", "outputFormat": "Markdown Table"}})
            md, _ = text_of(r3)
            dt += time.time() - t2
            md_tokens = len(md or "") // 4
            try:
                rows = len(json.loads(txt2))
            except Exception:
                rows = None
            txt = (txt or "") + (txt2 or "")
            calls = 2
        elif tid == "":
            st = "ok (empty)"
        res["questions"].append({"q": k, "label": LABELS[k], "tool": tool, "status": st, "calls": calls,
                                 "seconds": round(dt, 2), "tokens": len(txt or "") // 4,
                                 "markdown_tokens": md_tokens, "rows": rows,
                                 "preview": (txt or "")[:120].replace("\n", " ")})
        print(f"Q{k:2} {LABELS[k]:<20} {tool:<20} {st:<10} {dt:6.2f}s {len(txt or '')//4:7} tok"
              + (f"  (markdown {md_tokens}, rows {rows})" if md_tokens is not None else ""), flush=True)
    s.stop = True; time.sleep(0.6)
    res.update(peak_server_mb=round(s.peak_server, 1), peak_tally_mb=round(s.peak_tally, 1),
               total_seconds=round(time.time() - t0, 1), tally_over_limit=s.over)
    cl.close()
    out = os.path.join(os.path.dirname(os.path.abspath(__file__)), f"result_{which}.json")
    json.dump(res, open(out, "w", encoding="utf-8"), indent=1)
    print(json.dumps({k: v for k, v in res.items() if k != "questions"}))

if __name__ == "__main__":
    main(sys.argv[1])
