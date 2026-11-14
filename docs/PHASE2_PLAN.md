# Phase 2 plan — Ledger mapping

Done when (brief §8): the pilot (Advancetech Solution) is fully mapped and confirmed.

## What a mapping is
One tag per ledger, saved per company, reused by later phases (GST, TDS, audit, reports).

| Tag family | Examples |
|---|---|
| TDS section | 194C contractor, 194J professional/technical, 194I(a) plant rent, 194I(b) building rent, 194H commission, 194Q purchase of goods, 194A interest, none |
| GST input | eligible ITC, blocked 17(5) (motor car, food, club, gifts, personal), RCM, exempt/nil, non-GST |
| GST tax ledger | CGST / SGST / IGST / cess, input or output, rate if fixed |
| Audit flags | cash, bank, related party, MSME supplier, suspense, capital, loan (269SS/T), salary |
| Party | debtor, creditor, both; GSTIN state (for IGST vs CGST+SGST checks) |

## How it works
1. **Auto-suggest in Go (no AI):** rules on group + ledger name keywords (English + common
   Hindi/Hinglish spellings, e.g. "kiraya" = rent) + Tally's own fields where present
   (GST applicability, TDS nature of payment, type of duty). Each suggestion gets a confidence
   (high/medium/low) and a reason.
2. **Unclear ledgers only to the AI:** a tool returns just ledger names + groups for the
   low-confidence ones (never vouchers or amounts), ~20 per page, compact table.
3. **Confirm once:** tools to accept all high-confidence suggestions in one go, change a tag,
   or mark "none". Nothing counts as mapped until confirmed.
4. **Saved and reused:** `ledger_map` table in the company DB (tag, source = rule/AI/user,
   confirmed date). New ledgers found by sync show as "unmapped"; existing ones keep their tags.
   Renamed ledgers follow by GUID.
5. **Export/import:** Excel file of the mapping so the user can review offline and load it back;
   optional reuse of one client's confirmed mapping as a starting point for another.

## Tools (added to the Accountant and Auditor profiles; switched on in setup)
| Tool | Purpose |
|---|---|
| `mapping_status` | counts: confirmed / suggested / unmapped, by tag family |
| `mapping_review` | next page of ledgers needing a decision, with suggestion + reason |
| `mapping_set` | confirm or change tags (one ledger, a list, or "all high-confidence") |

Target: these 3 tool definitions < 400 tokens; each page < 500 tokens.

## Tests
- Unit tests for every suggestion rule (rent → 194I, professional fees → 194J, contractor → 194C,
  motor car expenses → 17(5), etc.) and the TDS threshold table (brief §10).
- Mapping survives re-sync, ledger rename and ledger delete.
- Privacy mode: party ledgers shown as codes in review pages.

## Measure at the end
Share auto-suggested at high confidence, time to map Advancetech fully, tokens used for the
whole mapping session, RAM.

## Out of scope here
Using the tags for actual TDS/GST/audit checks (Phases 3–4). Writing anything to Tally.
