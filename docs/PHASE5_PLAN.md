# Phase 5 plan: accounting writes (draft, 17 Nov 2026)

Done when: tested on TEST MCP only, with zero wrong postings.
Writes refuse every company except "TEST MCP" unless ALLOW_LIVE=1 (CLAUDE.md §6).

## 1. Write path (same for every write)

1. **`draft_*` tool:** the AI sends the entry. The server validates it, saves it as a draft with
   an ID and returns a short preview: ledgers, Dr/Cr, totals, GST lines, warnings. Nothing goes
   to Tally.
2. **`post_drafts(ids)`:** posts only drafts that were previewed. Batches of about 50, one request
   at a time. Tally's reply is read voucher by voucher (CREATED / ERRORS / LINEERROR).
3. The local database is updated at once. Each post adds a line to the audit log
   (`writes.jsonl`: draft, Tally reply, GUID, time).
4. **Reversal by ID:** the server cancels or deletes what it posted, after the same confirmation.

Every voucher gets the narration suffix "Posted via Tally MCP by Guru".

## 2. Checks before a draft is accepted

| Check | Rule |
|---|---|
| Balanced | Dr = Cr to the paisa |
| Ledgers exist | Exact name in the synced masters; close names are suggested, never auto-picked |
| Date | Inside the books period and not before "Books from" |
| Duplicate | Party + invoice no. + FY already in books or in another draft → refused unless overridden |
| GST | Party state vs company state: CGST+SGST same state, IGST other state; tax = taxable × rate (±1 rupee); rate from the ledger/HSN where Tally has it |
| TDS | Expense with a TDS tag and no TDS line → warning only (from the Phase 2 mapping) |
| Blocked credit | ITC on a ledger tagged 17(5) → warning |

## 3. Tools (accountant profile)

| Tool | Does |
|---|---|
| `draft_voucher` | One tool for all types: sales, purchase, payment, receipt, journal, contra, credit/debit note, stock journal. Mode: accounting invoice or item invoice |
| `draft_master` | Ledger, stock item, group, cost centre, unit: create or alter |
| `draft_change` | Alter, cancel or delete an existing voucher. Shows before/after; posting needs the typed word given in the preview (stronger confirmation, §6) |
| `post_drafts` | Posts previewed drafts by ID |
| `list_drafts` | Pending drafts; discard by ID |

Target: still under 1,500 tokens for the accountant profile. A read-only switch hides all of
these tools.

## 4. Build order

1. XML builders for vouchers and masters, with unit tests (golden XML files).
2. Draft store, validation and preview.
3. Posting plus reading Tally's reply, tried on TEST MCP: payment, receipt, journal, contra first.
4. Sales and purchase with GST, accounting and item invoice together, then credit/debit notes.
5. Stock journal.
6. Masters.
7. Alter, cancel and delete; reversal.
8. A test run on TEST MCP: every type, wrong inputs, duplicates, a batch of 50, then the TB check
   against Tally after each post.

## 5. Decisions needed from the author

Answered by the author on 17 Nov 2026:

1. **Backup:** take a snapshot and remind. Before posting, the server saves the current XML of every
   voucher and master it will change to a local undo file. The preview reminds the user to take a
   Tally backup (Alt+Y) first.
2. **Invoice mode:** build accounting invoice and item invoice together (build order step 4 now
   covers both; step 5 is the stock journal only).
3. **Removing a voucher:** ask each time. The preview for a removal asks the user to choose cancel
   or delete. There is no default.
