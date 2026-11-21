# TallyPrime XML behaviour observed on real responses

- Every export has a `<DESC><CMPINFO>` block with count tags named COMPANY, LEDGER, VOUCHER...
  Parsers must ignore it (fixed in parse.go, tested).
- No company open → empty `<COLLECTION>`, HTTP 200, no error.
- Vouchers dated before the company's "Books from" date are rejected → seed data uses FY 2026-27
  (TEST MCP books begin 1-Apr-2026).
- Ledger ClosingBalance of "Profit & Loss A/c" includes the current-period profit/loss (computed).
  Summing all ledger closings therefore double-counts P&L. TB check (step 7) must use its opening
  balance, or exclude it and compare against Tally's own TB report.
- **Voucher collections IGNORE SVFROMDATE/SVTODATE** (and `##SVFromDate` in a filter): every
  "monthly" request returned all vouchers. Only a filter with date literals works:
  `$Date >= $$Date:"01-May-2026" AND $Date <= $$Date:"31-May-2026"` → 13 vouchers / 15 KB vs
  39 / 46 KB unfiltered. Now in every voucher request (request.go dateFilter, unit-tested).
  Open question: does Tally still scan all vouchers internally? Measure on the largest pilot.
- FETCH does not stop Tally adding ~20 default fields per voucher (~1.1 KB each). Fine for now;
  revisit with a custom report/field list if the largest pilot is slow.
- Voucher numbers sent on import are replaced when the voucher type uses automatic numbering.
- Sign convention confirmed: negative = debit in both masters and voucher lines.

## Field trial for Phase 4b (16 Nov 2026, TEST MCP, read-only)

Method: one collection per object type with `<NATIVEMETHOD>*</NATIVEMETHOD>` (all fields), then
the field names were listed. No TDL add-on. Field names are present; TEST MCP has no GST/PAN/
MSME details filled, so values were empty: **values must be confirmed on a real company.**

| Need | Field(s) over XML | Status |
|---|---|---|
| PAN (206AA check) | Ledger: `INCOMETAXNUMBER`, `PANSTATUS`, `NAMEONPAN`, `PANAPPLICABLEFROM` | name found, value to confirm |
| Party GSTIN | Ledger: `PARTYGSTIN`, `LEDGSTREGDETAILS.LIST`; voucher: `PARTYGSTIN` | name found |
| GST registration type | Ledger/voucher: `GSTREGISTRATIONTYPE` | name found |
| State (IGST vs CGST+SGST) | Ledger: `STATENAME` (older: `LEDSTATENAME`); voucher: `PLACEOFSUPPLY`, `STATENAME` | name found |
| Foreign party (pilot Q4) | Ledger: `COUNTRYOFRESIDENCE`, `CURRENCYNAME`; voucher: `EXCHGCURRENCYNAME`, `PLACEOFSUPPLYCOUNTRY` | name found |
| MSME (43B(h)) | Ledger: `MSMEREGISTRATIONDETAILS.LIST`, `MSMEREGNUMBER` | name found; inner fields (enterprise type, date) to see when filled |
| TDS on party | Ledger: `TDSDEDUCTEETYPE`, `TDSAPPLICABLE`, `ISTDSEXPENSE`; voucher: `TDSNATUREOFPAYMENT`, `TDSSECTIONNO`, `TDSDEDUCTED` | name found |
| Reverse charge | Voucher: `ISREVERSECHARGEAPPLICABLE` | name found |
| HSN / rate per line | Not on the voucher; masters carry `HSNDETAILS.LIST` (ledger, stock item) | open: needs a real GST company |
| Edit log | Voucher/ledger: `AUDITENTRIES.LIST`, `OLDAUDITENTRIES.LIST`, `ACCOUNTAUDITENTRIES.LIST`, `ALTEREDBY`, `ALTEREDON` | lists empty on TEST MCP (no edits); confirm on an edited voucher / Edit Log enabled company |
| GSTR-2B in Tally | not tried yet | open |

Size: one creditor ledger with all fields ~16 KB; fetch only the named fields in real requests.

### Values on the pilot (Advancetech, 16 Nov 2026, read-only, counts only; author approved)

| Field | Filled | Note |
|---|---|---|
| GSTIN | 139 of 451 ledgers | Inside `LEDGSTREGDETAILS.LIST` as `GSTIN`, with `APPLICABLEFROM`, `GSTREGISTRATIONTYPE`, `STATE`, `PLACEOFSUPPLY`, `ISTRANSPORTER`, `TRANSPORTERID` (dated history). Old `PARTYGSTIN`: 34. Read the list, not the old field. |
| Country | 319 (317 India, 2 other) | Enough to keep foreign parties out of 194C/GST checks (pilot Q4) |
| PAN `INCOMETAXNUMBER` | 2 | PAN mostly not kept in Tally: a missing-PAN (206AA) check would flag nearly all parties; needs a different source (26Q/TRACES file) |
| MSME details | 0 | Not filled in Tally: MSME comes from the mapping tag |
| Edit trail on Sep 2026 vouchers | 0 of 359 | `ALTEREDBY`/`AUDITENTRIES` empty: likely needs TallyPrime's Edit Log enabled. Open. |
| Voucher place of supply / GSTIN | 24 / 14 of 359 | On GST invoices |
| Reverse charge flag | 359 of 359 | Always present (Yes/No) |

Ledger request with these fields: 451 ledgers, ~350 KB. One month of vouchers with GST fields:
359 vouchers, ~685 KB.

## TEST MCP seed data (cmd/seedtest)
- 17 ledgers, 38 vouchers, Apr-Jun 2026; non-P&L ledger closings sum to 0.00.
- Deliberate audit test cases: cash payment 12,000 (40A(3)), round-sum journal on Sunday 28-Jun-2026.
- Accidental but useful: Cash closes at 6,000 CREDIT (negative cash) → test case for the
  negative-cash hygiene check.
- Loader refuses to run if April 2026 already has vouchers (duplicate guard).

## Renamed predefined groups (21 Nov 2026)

A client (AYUSH POLYPLAST) showed a trial-balance "mismatch" on ledger STOCK: Tally's balance
differed only in March of each year, with no vouchers behind it — closing-stock values entered
in the ledger, as Tally allows for Stock-in-Hand ledgers. The Stock-in-Hand skip did not catch
it; most likely the group was renamed. Groups now fetch `ReservedName` (element or
`RESERVEDNAME` attribute) and every check treats a renamed predefined group under its built-in
name too. **To verify on that client:** does the sync now match, and what does Tally return
for `ReservedName`? If it still differs, the mismatch line now prints the ledger's group.
