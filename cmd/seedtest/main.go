// Command seedtest loads dummy masters and vouchers into the TallyPrime company "TEST MCP"
// for development. It is a test tool, not part of the MCP server, and refuses any other
// company with no override.
package main

import (
	"context"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mayagurutech/tallyguru/internal/tally"
)

const company = "TEST MCP"
const remark = "Posted via Tally MCP by Guru (test data)"

func main() {
	host := flag.String("host", "localhost", "TallyPrime host")
	port := flag.Int("port", 9000, "TallyPrime XML port")
	force := flag.Bool("force", false, "load vouchers even if April 2026 already has vouchers")
	dry := flag.Bool("dry", false, "print the XML instead of sending it")
	flag.Parse()

	led, vch := Ledgers(), Vouchers()
	if err := CheckBalanced(vch); err != nil {
		fail(err)
	}
	if *dry {
		fmt.Println(MastersXML(led))
		fmt.Println(VouchersXML(vch[:2]))
		return
	}
	c := tally.NewClient(*host, *port)
	ctx := context.Background()

	if err := requireTestCompanyOpen(ctx, c); err != nil {
		fail(err)
	}
	if n, err := countVouchers(ctx, c); err != nil {
		fail(err)
	} else if n > 0 && !*force {
		fail(fmt.Errorf("%q already has %d vouchers in April 2026; refusing to load duplicates (use -force)", company, n))
	}

	fmt.Printf("Creating %d ledgers in %q...\n", len(led), company)
	r, err := post(ctx, c, MastersXML(led))
	if err != nil {
		fail(err)
	}
	fmt.Println(" ", r)

	const batch = 25
	for i := 0; i < len(vch); i += batch {
		j := min(i+batch, len(vch))
		r, err := post(ctx, c, VouchersXML(vch[i:j]))
		if err != nil {
			fail(err)
		}
		fmt.Printf("Vouchers %d-%d: %s\n", i+1, j, r)
	}
}

func fail(err error) { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(1) }

func requireTestCompanyOpen(ctx context.Context, c *tally.Client) error {
	var names []string
	err := c.Do(ctx, tally.CompanyListRequest().Build(), func(r io.Reader) error {
		return tally.ParseCompanies(r, func(co tally.Company) error { names = append(names, co.Name); return nil })
	})
	if err != nil {
		return err
	}
	for _, n := range names {
		if n == company {
			return nil
		}
	}
	return fmt.Errorf("company %q is not open in TallyPrime (open: %v). This loader works only on %q", company, names, company)
}

func countVouchers(ctx context.Context, c *tally.Client) (int, error) {
	n := 0
	err := c.Do(ctx, tally.VoucherRequest(company, d(2026, 4, 1), d(2026, 4, 30), 0).Build(), func(r io.Reader) error {
		return tally.ParseVouchers(r, func(tally.Voucher) error { n++; return nil })
	})
	return n, err
}

// Result is Tally's import summary.
type Result struct {
	Created, Altered, Errors, Exceptions int
	LineErrors                           []string
}

func (r Result) String() string {
	s := fmt.Sprintf("created %d, altered %d, errors %d, exceptions %d", r.Created, r.Altered, r.Errors, r.Exceptions)
	if len(r.LineErrors) > 0 {
		s += "\n    " + strings.Join(r.LineErrors, "\n    ")
	}
	return s
}

// ParseResult reads Tally's <RESPONSE> import summary.
func ParseResult(r io.Reader) (Result, error) {
	var res Result
	dec := xml.NewDecoder(r)
	dec.Strict = false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return res, nil
		}
		if err != nil {
			return res, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		var v string
		switch se.Name.Local {
		case "CREATED", "ALTERED", "ERRORS", "EXCEPTIONS", "LINEERROR":
			dec.DecodeElement(&v, &se)
		default:
			continue
		}
		var n int
		fmt.Sscan(strings.TrimSpace(v), &n)
		switch se.Name.Local {
		case "CREATED":
			res.Created += n
		case "ALTERED":
			res.Altered += n
		case "ERRORS":
			res.Errors += n
		case "EXCEPTIONS":
			res.Exceptions += n
		case "LINEERROR":
			res.LineErrors = append(res.LineErrors, strings.TrimSpace(v))
		}
	}
}

func post(ctx context.Context, c *tally.Client, body string) (Result, error) {
	var res Result
	err := c.Do(ctx, body, func(r io.Reader) error {
		var e error
		res, e = ParseResult(r)
		return e
	})
	if err == nil && (res.Errors > 0 || res.Exceptions > 0) {
		return res, fmt.Errorf("tally rejected part of the import: %s", res)
	}
	return res, err
}
