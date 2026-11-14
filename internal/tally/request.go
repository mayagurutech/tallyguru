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

// VoucherRequest lists vouchers in one chunk (never a full year — caller enforces).
func VoucherRequest(company string, from, to time.Time, sinceAlterID int64) CollectionRequest {
	r := CollectionRequest{ID: "GuruVouchers", Type: "Voucher", Company: company, From: from, To: to,
		Fetch: []string{"Date", "GUID", "AlterID", "MasterID", "VoucherTypeName", "VoucherNumber",
			"PartyLedgerName", "Reference", "IsCancelled", "IsOptional", "Narration",
			"AllLedgerEntries.LedgerName", "AllLedgerEntries.Amount"}}
	if sinceAlterID > 0 {
		r.Filters = []string{fmt.Sprintf("$AlterID > %d", sinceAlterID)}
	}
	return r
}
