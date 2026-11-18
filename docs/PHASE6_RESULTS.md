# Phase 6 results (18 Nov 2026)

The server still reads only Tally. The AI reads the files and sends rows through three new tools:
`draft_vouchers`, `bank_match` and `rules`. All three are in modules that are **off by default**
(`bulk`, `bank`), so the accountant profile only grows when they are switched on.

## Built

- **Rules memory** (`rules`): per client, in that client's database.
  - Narration words → ledger, with optional GST and TDS.
  - Saved only on the user's yes; the ledger must exist. A rule whose ledger is gone shows as
    broken and is not used.
  - Suggestion order: the client's rules, then past entries with the rarest shared narration word
    (≥ 2 entries and ≥ 60 % agreement), then a single clear ledger-name match. Each suggestion
    names its source.
- **Bulk import** (`draft_vouchers`): up to 50 entries per call, each checked like `draft_voucher`.
  - The answer is counts, totals per type, refused rows (by row number) and warnings, not 50
    previews.
  - Imports are grouped; `drafts` posts or discards a whole group with `ids: group:<name>`.
- **Bank statements** (`bank_match`):
  - **page:**
    - every running balance is checked;
    - opening + credits − debits must equal the closing;
    - each page must open where the last one closed.
    
    A failing page is refused, naming the first wrong line.
  - **match:**
    - same amount and side, dates within ±3 days;
    - one candidate → matched; several → the one sharing the cheque or reference number (matched),
      else the nearest date (probable, for the user to confirm).
  - **Reco statement** as on the last statement date:
    - balance per books;
    - ± cheques issued not cleared and deposits not credited;
    - ± statement lines not in the books;
    - older items from before the statement (opening gap);
    - equals the balance per bank, or shows an "UNEXPLAINED DIFFERENCE" line.
  - Excel: Reco, Statement and Books sheets.
  - **Suggested entries:** a Payment or Receipt draft is made for each unmatched statement line
    that has a suggestion. Bank charges and interest are always asked (author), unless the user's
    own rule covers them.
  - **Scan/photo token notice** is in the tool description, for the AI to show first.

## Trial on TEST MCP

| Test | Result |
|---|---|
| 1,000 journals via 20 `draft_vouchers` calls | 1,000 drafted, 0 refused; ~0.2–0.7 s per call of 50 |
| Post group "Bulk test 1000" | **1,000 of 1,000 posted in 64 s**, trial balance matches Tally, peak RAM 22.2 MB |
| Statement page with one wrong running balance | Refused: "page 1 line 2 (2026-07-16, NEFT-RAM TRADERS): running balance should be 4,02,360.00 but the page shows 4,03,360.00" |
| Two good pages, then match | Rent and Ram Traders matched. Shyam receipt drafted (name match). Bank charges held for the user. Reco ties at 4,13,570 |
| Post the suggested receipt, match again | 3 matched; the reco still ties |
| Rule "bank charges" → Office Expenses | Next run drafted the charges with "(rule 1)" |
| Excel | `Bank reco HDFC Bank 2026-07-31 ….xlsx` written (not yet opened by the author) |

Unit tests:
- page checks: good page, wrong running balance, wrong closing, gap between pages;
- matching: exact, cheque reference, 8 days apart → unmatched, same amount twice → probable;
- the reco tie;
- bank-charge words;
- rules before past entries, a rule to a missing ledger refused, no guess from nothing.

## Tool definitions (target < 1,500 per profile)

| Profile | Tokens |
|---|---|
| Accountant default (core, mapping, reports, accounting, masters) | ~1,499 |
| + changes | ~1,670 |
| + bulk + bank + rules | ~1,987 |
| Bookkeeper (core, accounting, bulk, bank, rules) | ~1,312 |

The 1,500 target holds for every default profile. With extra write modules switched on, the
accountant profile may go over. The author accepted this on 18 Nov 2026: optional modules may exceed
1,500 while on.

## Open

- The author is to open the bank reco Excel.
- Reading a real bank statement (PDF and scan) through the AI on a live client needs
  `ALLOW_LIVE_WRITES` only for posting. Matching alone writes nothing to Tally.
- Not done: cheque-number column matching against Tally's own instrument numbers (not synced),
  and bank reco of more than one statement month in one run.
