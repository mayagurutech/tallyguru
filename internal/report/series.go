package report

import (
	"fmt"
	"strings"
)

// Series picks one GST firm's vouchers inside a company that keeps the books of several:
// each entry is a voucher type name or a voucher-number prefix (VKG matches VKG174 and
// VKG/174, not VKGN12). Empty means all vouchers.
type Series []string

// ParseSeries reads "VKG, VKGN, VKGCN".
func ParseSeries(s string) Series {
	var out Series
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// SQL returns a condition on the voucher alias v and its arguments ("1=1" when empty).
// Parameters are numbered from first (?first, ?first+1...), so the query may reuse ?1, ?2.
func (s Series) SQL(v string, first int) (string, []any) {
	if len(s) == 0 {
		return "1=1", nil
	}
	var parts []string
	var args []any
	for _, p := range s {
		n := first + len(args)
		parts = append(parts, fmt.Sprintf("lower(%[1]s.type)=lower(?%[2]d) OR (substr(%[1]s.number,1,?%[3]d)=?%[2]d AND substr(%[1]s.number,?%[4]d,1) NOT GLOB '[A-Za-z]')", v, n, n+1, n+2))
		args = append(args, p, len(p), len(p)+1)
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}
