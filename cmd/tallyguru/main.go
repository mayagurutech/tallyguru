// Command tallyguru is the Tally MCP by Guru server and admin CLI.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/mayagurutech/tallyguru/internal/tally"
)

const version = "0.1.0-dev"

func usage() {
	fmt.Fprintf(os.Stderr, `Tally MCP by Guru %s
Not affiliated with or endorsed by Tally Solutions Pvt. Ltd.

Usage: tallyguru [-host localhost] [-port 9000] <command>

Commands:
  ping        check TallyPrime answers on host:port
  companies   list companies open in TallyPrime
`, version)
}

func main() {
	host := flag.String("host", "localhost", "TallyPrime host")
	port := flag.Int("port", 9000, "TallyPrime XML port")
	flag.Usage = usage
	flag.Parse()
	if flag.NArg() < 1 {
		usage()
		os.Exit(2)
	}
	c := tally.NewClient(*host, *port)
	ctx := context.Background()
	var err error
	switch flag.Arg(0) {
	case "ping":
		if err = c.Ping(ctx); err == nil {
			fmt.Println("TallyPrime is reachable at", c.URL)
		}
	case "companies":
		n := 0
		err = c.Do(ctx, tally.CompanyListRequest().Build(), func(r io.Reader) error {
			return tally.ParseCompanies(r, func(co tally.Company) error {
				n++
				fmt.Printf("%-40s GSTIN %-15s books from %s\n", co.Name, co.GSTIN, co.BooksFrom.Format("02-01-2006"))
				return nil
			})
		})
		if err == nil && n == 0 {
			fmt.Println("No company is open in TallyPrime. Open \"TEST MCP\" and try again.")
		}
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
