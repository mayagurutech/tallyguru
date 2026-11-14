package tools

import (
	"fmt"
	"strings"

	"github.com/mayagurutech/tallyguru/internal/mapping"
	"github.com/mayagurutech/tallyguru/internal/mcp"
	"github.com/mayagurutech/tallyguru/internal/store"
)

// MapPage is how many ledgers one review page shows.
const MapPage = 15 // keeps a page under the 500-token answer target

// Mapping returns the Phase 2 ledger-mapping tools. Only ledger names and groups are
// shown; never vouchers or amounts.
func Mapping(e *Env) []mcp.Tool {
	fam := `"family":{"type":"string","enum":["flag","tds","gst","tax"]}`
	ts := []mcp.Tool{
		{Name: "mapping_status", Description: "Ledger tag mapping progress (TDS, GST, tax, audit flag) and allowed tags.",
			InputSchema: schema(), Handler: e.mappingStatus},
		{Name: "mapping_review", Description: "Next ledgers needing a tag decision, with suggestion and reason (15 per page).",
			InputSchema: schema(fam, `"page":{"type":"integer"}`), Handler: e.mappingReview},
		{Name: "mapping_set", Description: "Confirm tags: set one tag for listed ledgers, or accept all suggestions at a confidence level. Ask the user first.",
			InputSchema: schema(fam, `"ledgers":{"type":"array","items":{"type":"string"}}`, `"tag":{"type":"string"}`,
				`"accept":{"type":"string","enum":["high","medium","low"],"description":"Accept suggestions at this confidence or higher"}`),
			Handler: e.mappingSet},
	}
	for i := range ts {
		ts[i].Handler = e.withNote(ts[i].Handler)
	}
	return ts
}

func (e *Env) openMap(a map[string]any) (*store.DB, error) {
	db, err := e.open(a, false)
	if err != nil {
		return nil, err
	}
	if err := db.RefreshMapping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func (e *Env) mappingStatus(a map[string]any) (string, error) {
	db, err := e.openMap(a)
	if err != nil {
		return "", err
	}
	defer db.Close()
	rs, err := db.MapRows("", false)
	if err != nil {
		return "", err
	}
	type cnt struct{ done, high, med, low int }
	c := map[string]*cnt{}
	for _, f := range mapping.Families {
		c[f] = &cnt{}
	}
	for _, r := range rs {
		x := c[r.Family]
		switch {
		case r.Confirmed != "":
			x.done++
		case r.Conf == mapping.High:
			x.high++
		case r.Conf == mapping.Medium:
			x.med++
		default:
			x.low++
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Ledger mapping: %s\nFamily | Confirmed | Pending high | medium | low\n", db.Label.Company)
	pending := 0
	for _, f := range mapping.Families {
		x := c[f]
		pending += x.high + x.med + x.low
		fmt.Fprintf(&b, "%s | %d | %d | %d | %d\n", f, x.done, x.high, x.med, x.low)
	}
	if pending == 0 {
		b.WriteString("Fully mapped and confirmed.\n")
	} else {
		fmt.Fprintf(&b, "%d pending. Review low/medium with mapping_review; accept high in one go with mapping_set accept=high (ask the user first).\n", pending)
	}
	b.WriteString("Allowed tags:\n")
	for _, f := range mapping.Families {
		fmt.Fprintf(&b, "%s: %s\n", f, strings.Join(mapping.Tags[f], ", "))
	}
	return b.String(), nil
}

func (e *Env) mappingReview(a map[string]any) (string, error) {
	db, err := e.openMap(a)
	if err != nil {
		return "", err
	}
	defer db.Close()
	f := str(a, "family")
	rs, err := db.MapRows(f, true)
	if err != nil {
		return "", err
	}
	if len(rs) == 0 {
		return "Nothing pending" + map[bool]string{true: " in " + f, false: ""}[f != ""] + ".", nil
	}
	page := 1
	if p, ok := a["page"].(float64); ok && p >= 1 {
		page = int(p)
	}
	lo := (page - 1) * MapPage
	if lo >= len(rs) {
		return fmt.Sprintf("Only %d pages.", (len(rs)+MapPage-1)/MapPage), nil
	}
	hi := min(lo+MapPage, len(rs))
	var b strings.Builder
	fmt.Fprintf(&b, "Pending %d-%d of %d (lowest confidence first)\nLedger | Group | Family | Suggested | Conf | Why\n", lo+1, hi, len(rs))
	for _, r := range rs[lo:hi] {
		fmt.Fprintf(&b, "%s | %s | %s | %s | %s | %s\n", e.show(db, r.Name, r.Parent), r.Parent, r.Family, r.Tag, r.Conf, r.Reason)
	}
	return b.String(), nil
}

func (e *Env) mappingSet(a map[string]any) (string, error) {
	db, err := e.openMap(a)
	if err != nil {
		return "", err
	}
	defer db.Close()
	f := str(a, "family")
	if lvl := str(a, "accept"); lvl != "" {
		if lvl != mapping.High && lvl != mapping.Medium && lvl != mapping.Low {
			return "", fmt.Errorf("accept must be high, medium or low")
		}
		n, err := db.AcceptSuggestions(f, lvl, e.Now())
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Confirmed %d suggestions (%s confidence or higher%s).", n, lvl, map[bool]string{true: ", " + f, false: ""}[f != ""]), nil
	}
	if f == "" {
		return "", fmt.Errorf("give family and tag with ledgers, or accept")
	}
	tag, ok := mapping.Valid(f, str(a, "tag"))
	if !ok {
		return "", fmt.Errorf("tag for %s must be one of: %s", f, strings.Join(mapping.Tags[f], ", "))
	}
	var names []string
	if raw, ok := a["ledgers"].([]any); ok {
		for _, x := range raw {
			if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
				names = append(names, strings.TrimSpace(s))
			}
		}
	}
	if len(names) == 0 {
		return "", fmt.Errorf("list the ledgers")
	}
	var done int
	var miss []string
	for _, n := range names {
		real := n
		if e.Cfg.PrivacyMode {
			if p := db.PartyName(n); p != "" {
				real = p
			}
		}
		ok, err := db.SetTag(real, f, tag, "ai", e.Now())
		if err != nil {
			return "", err
		}
		if ok {
			done++
		} else {
			miss = append(miss, n)
		}
	}
	out := fmt.Sprintf("Set %s = %s for %d ledger(s).", f, tag, done)
	if len(miss) > 0 {
		out += " Not found or family not applicable: " + strings.Join(miss, ", ") + "."
	}
	return out, nil
}
