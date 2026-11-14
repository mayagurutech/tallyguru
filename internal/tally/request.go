// Package tally talks to TallyPrime over its documented XML-over-HTTP interface.
// All TDL here is our own inline collection definitions; nothing is installed in Tally.
package tally

import (
	"fmt"
	"strings"
	"time"
)

// xmlEscape escapes text for element content and attribute values.
func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return r.Replace(s)
}

// TallyDate formats a date the way TallyPrime accepts in static variables (YYYYMMDD).
func TallyDate(t time.Time) string { return t.Format("20060102") }

// CollectionRequest describes one inline-TDL collection export.
type CollectionRequest struct {
	ID       string    // collection name used in the request
	Type     string    // Tally object type: Company, Group, Ledger, Voucher, StockItem ...
	Fetch    []string  // only the fields we need
	Company  string    // SVCURRENTCOMPANY; empty for company list
	From, To time.Time // optional period (vouchers); zero = not sent
	Filters  []string  // TDL formulae, all must be true, e.g. "$AlterID > 120"
}

// Build returns the XML envelope for the request.
func (c CollectionRequest) Build() string {
	var b strings.Builder
	b.WriteString("<ENVELOPE><HEADER><VERSION>1</VERSION><TALLYREQUEST>Export</TALLYREQUEST>")
	b.WriteString("<TYPE>Collection</TYPE><ID>" + xmlEscape(c.ID) + "</ID></HEADER>")
	b.WriteString("<BODY><DESC><STATICVARIABLES><SVEXPORTFORMAT>$$SysName:XML</SVEXPORTFORMAT>")
	if c.Company != "" {
		b.WriteString("<SVCURRENTCOMPANY>" + xmlEscape(c.Company) + "</SVCURRENTCOMPANY>")
	}
	if !c.From.IsZero() {
		b.WriteString("<SVFROMDATE>" + TallyDate(c.From) + "</SVFROMDATE>")
		b.WriteString("<SVTODATE>" + TallyDate(c.To) + "</SVTODATE>")
	}
	b.WriteString("</STATICVARIABLES><TDL><TDLMESSAGE>")
	b.WriteString(`<COLLECTION NAME="` + xmlEscape(c.ID) + `" ISMODIFY="No">`)
	b.WriteString("<TYPE>" + xmlEscape(c.Type) + "</TYPE>")
	if len(c.Fetch) > 0 {
		b.WriteString("<FETCH>" + xmlEscape(strings.Join(c.Fetch, ",")) + "</FETCH>")
	}
	for i := range c.Filters {
		b.WriteString(fmt.Sprintf("<FILTER>GuruF%d</FILTER>", i))
	}
	b.WriteString("</COLLECTION>")
	for i, f := range c.Filters {
		b.WriteString(fmt.Sprintf(`<SYSTEM TYPE="Formulae" NAME="GuruF%d">%s</SYSTEM>`, i, xmlEscape(f)))
	}
	b.WriteString("</TDLMESSAGE></TDL></DESC></BODY></ENVELOPE>")
	return b.String()
}

// CompanyListRequest lists companies open in Tally.
func CompanyListRequest() CollectionRequest {
	return CollectionRequest{ID: "GuruCompanies", Type: "Company",
		Fetch: []string{"Name", "GUID", "StartingFrom", "BooksFrom", "GSTRegistrationNumber", "AlterID"}}
}

// LedgerRequest lists ledgers changed after sinceAlterID (0 = all).
func LedgerRequest(company string, sinceAlterID int64) CollectionRequest {
	r := CollectionRequest{ID: "GuruLedgers", Type: "Ledger", Company: company,
		Fetch: []string{"Name", "GUID", "Parent", "OpeningBalance", "ClosingBalance", "AlterID", "MasterID"}}
	if sinceAlterID > 0 {
		r.Filters = []string{fmt.Sprintf("$AlterID > %d", sinceAlterID)}
	}
	return r
}

// VoucherIDsRequest lists only GUID + AlterID for a period: a light request used to
// detect new, altered and deleted vouchers before fetching full detail.
func VoucherIDsRequest(company string, from, to time.Time) CollectionRequest {
	return CollectionRequest{ID: "GuruVchIDs", Type: "Voucher", Company: company, From: from, To: to,
		Fetch: []string{"GUID", "AlterID", "Date"}, Filters: []string{dateFilter(from, to)}}
}

// dateFilter limits a Voucher collection to [from,to]. Observed on TallyPrime: a Voucher
// collection IGNORES SVFROMDATE/SVTODATE and ##SVFromDate, returning every voucher; only
// date literals in a filter formula limit it. Without this, every "monthly" request is a
// full-year request (the freeze we must avoid). See docs/TALLY_NOTES.md.
func dateFilter(from, to time.Time) string {
	return fmt.Sprintf(`$Date >= $$Date:"%s" AND $Date <= $$Date:"%s"`, from.Format("02-Jan-2006"), to.Format("02-Jan-2006"))
}

// VoucherRequest lists vouchers in one chunk (never a full year — caller enforces).
func VoucherRequest(company string, from, to time.Time, sinceAlterID int64) CollectionRequest {
	r := CollectionRequest{ID: "GuruVouchers", Type: "Voucher", Company: company, From: from, To: to,
		Fetch: []string{"Date", "GUID", "AlterID", "MasterID", "VoucherTypeName", "VoucherNumber",
			"PartyLedgerName", "Reference", "IsCancelled", "IsOptional", "Narration",
			"AllLedgerEntries.LedgerName", "AllLedgerEntries.Amount"},
		Filters: []string{dateFilter(from, to)}}
	if sinceAlterID > 0 {
		r.Filters = append(r.Filters, fmt.Sprintf("$AlterID > %d", sinceAlterID))
	}
	return r
}

// GroupRequest lists account groups (small; always full).
func GroupRequest(company string) CollectionRequest {
	return CollectionRequest{ID: "GuruGroups", Type: "Group", Company: company,
		Fetch: []string{"Name", "Parent", "IsRevenue", "AffectsGrossProfit"}}
}

// VoucherTypeRequest lists voucher types with their base type.
func VoucherTypeRequest(company string) CollectionRequest {
	return CollectionRequest{ID: "GuruVchTypes", Type: "VoucherType", Company: company,
		Fetch: []string{"Name", "Parent"}}
}

// StockItemRequest lists stock items with closing quantity and value.
func StockItemRequest(company string) CollectionRequest {
	return CollectionRequest{ID: "GuruStock", Type: "StockItem", Company: company,
		Fetch: []string{"Name", "Parent", "BaseUnits", "ClosingBalance", "ClosingValue"}}
}
