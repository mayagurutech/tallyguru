# Trial-balance robustness plan (19 Nov 2026)

Goal (author): "Make sure these kind of errors are plugged in, no matter which computer or client."
A trial balance (TB) mismatch must either fix itself or say exactly which vouchers differ. It must
never leave a vague warning. Answers stay blocked until the TB ties; numbers are never adjusted to
force a match.

## A. Known causes: fix them (deterministic)

| # | Cause | Status |
|---|---|---|
| 1 | Voucher ledger name written differently from the master (case, spaces, dots); Tally treats them as one | Done (beta.3 candidate) |
| 2 | Stock-in-Hand ledger: Tally shows the inventory valuation, not opening + entries | Done (skipped per ledger, like P&L) |
| 3 | Post-dated vouchers: Tally keeps them out of balances until their date | Done: IsPostDated stored; left out until the date |
| 4 | Foreign-currency amounts ("-$100 @ ₹83/$ = -₹8,300"): take the rupee figure after "=" | Done, with tests |
| 5 | A ledger in vouchers that matches no master even by Tally's rule | Done: the warning names how many vouchers and the first one (the full ledger list already comes from Tally, so a second lookup adds nothing) |
| 6 | Vouchers dated outside the period used for closing balances | Checked: closings and vouchers already use the same period (books-from to FY end) |

## B. Self-heal for causes nobody has seen yet

Runs only when the check fails, and only for the ledgers that differ (at most 50):
1. Ask Tally each differing ledger's balance at each month end: one small request per month.
2. Compare with the local month totals and find the months that differ.
3. Re-fetch only those months, then check again. Changes made in Tally during the sync are healed here.
4. If a ledger still differs, compare that ledger's vouchers for that month with Tally's, voucher by
   voucher. List each voucher that is missing, extra or has a different amount (date, type, number),
   and say which known cause it looks like.
5. The panel shows the short result. The full list goes to an Excel file "TB difference" on this PC;
   nothing is sent anywhere.

Tally load stays within the rules: month-sized requests, one at a time, and only for the ledgers
that differ.

## C. Proof on real data (read-only)

- `tallyguru doctor -tb`: a read-only check of every company open in Tally on this PC. It prints
  counts only, never names or amounts, so you can paste the output to me from any PC.
- Run it on several of your clients' books (live and restored backups, with and without inventory,
  GST, forex) before beta.3 goes to other CAs.

## Status (19 Nov 2026)

A and B are built with unit tests (a fake Tally: a month read wrong is re-read and ties; a voucher
Tally leaves out is named with its month and an Excel file). C is built (`tallyguru doctor -tb`).
Not yet run on real books: Tally was not open on the author's PC.

## Done when

The TB ties, or the exact vouchers are named, on Muscle Nectar plus at least 5 more of your clients
of different kinds. All of A and B have unit tests with sample Tally XML.
