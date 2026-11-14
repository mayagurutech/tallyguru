// Command tallyguru is the Tally MCP by Guru server and admin CLI.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/mayagurutech/tallyguru/internal/auth"
	"github.com/mayagurutech/tallyguru/internal/config"
	"github.com/mayagurutech/tallyguru/internal/crypt"
	"github.com/mayagurutech/tallyguru/internal/metrics"
	"github.com/mayagurutech/tallyguru/internal/store"
	"github.com/mayagurutech/tallyguru/internal/sync"
	"github.com/mayagurutech/tallyguru/internal/tally"
	"github.com/mayagurutech/tallyguru/internal/tbcheck"
)

const version = "0.1.0-dev"

func usage() {
	fmt.Fprintf(os.Stderr, `Tally MCP by Guru %s
Not affiliated with or endorsed by Tally Solutions Pvt. Ltd.

Usage: tallyguru [flags] <command>

Commands:
  serve                run as an MCP server on stdio (what your AI app starts)
  setup                choose role profile and features
  ping                check TallyPrime answers on host:port
  companies            list companies open in TallyPrime
  authorise ["<company>"] [-owner | -letter <file> | -email <file>]
                       confirm you hold the business's authorisation (required before
                       sync, yearly). No company: pick from a list. Letter/email optional.
  sync "<company>"     copy books into the local database (month by month, incremental)
  forget "<company>"   permanently delete all local data for a company (asks to confirm)

Flags:
`, version)
	flag.PrintDefaults()
}

func main() {
	host := flag.String("host", "localhost", "TallyPrime host")
	port := flag.Int("port", 9000, "TallyPrime XML port")
	source := flag.String("source", "live", "data source: live or backup")
	weekly := flag.Bool("weekly", false, "sync in weekly chunks (large companies)")
	root := flag.String("data", store.DefaultRoot(), "local data folder")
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
		var cs []tally.Company
		if cs, err = companies(ctx, c); err == nil {
			for _, co := range cs {
				fmt.Printf("%-40s GSTIN %-15s books from %s\n", co.Name, co.GSTIN, co.BooksFrom.Format("02-01-2006"))
			}
			if len(cs) == 0 {
				fmt.Println("No company is open in TallyPrime. Open \"TEST MCP\" and try again.")
			}
		}
	case "serve":
		err = runServe(*root)
	case "setup":
		err = runSetup(*root)
	case "forget":
		err = runForget(*root, strings.TrimSpace(flag.Arg(1)), store.Source(*source), os.Stdin)
	case "authorise", "authorize":
		err = runAuthorise(ctx, c, flag.Args()[1:], store.Source(*source), *root)
	case "sync":
		err = runSync(ctx, c, strings.TrimSpace(flag.Arg(1)), store.Source(*source), *weekly, *root)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func companies(ctx context.Context, c *tally.Client) ([]tally.Company, error) {
	var cs []tally.Company
	err := c.Do(ctx, tally.CompanyListRequest().Build(), func(r io.Reader) error {
		return tally.ParseCompanies(r, func(co tally.Company) error { cs = append(cs, co); return nil })
	})
	return cs, err
}

func runSync(ctx context.Context, c *tally.Client, name string, src store.Source, weekly bool, root string) error {
	if name == "" {
		return fmt.Errorf(`give the company name, e.g. sync "TEST MCP"`)
	}
	if src != store.Live && src != store.Backup {
		return fmt.Errorf("source must be live or backup")
	}
	if err := config.CheckCompany(name); err != nil {
		return err
	}
	cs, err := companies(ctx, c)
	if err != nil {
		return err
	}
	var co *tally.Company
	for i := range cs {
		if cs[i].Name == name {
			co = &cs[i]
		}
	}
	if co == nil {
		return fmt.Errorf("company %q is not open in TallyPrime", name)
	}
	label := store.Label{Company: co.Name, GSTIN: co.GSTIN, Source: src}
	box, err := crypt.LoadOrCreate(root)
	if err != nil {
		return err
	}
	rec, err := (auth.Store{Dir: label.Dir(root), Box: box}).Valid(co.Name, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("Authorisation: %s, FY %s, recorded %s\n", rec.Kind, rec.FY, rec.AcceptedAt.Format("02-01-2006"))
	db, err := store.Open(root, label)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := sync.SetBooksFrom(db, co.BooksFrom); err != nil {
		return err
	}
	_, idlePeak := metrics.RSS()
	fmt.Printf("Syncing %q (%s) into %s\n", co.Name, src, db.Path)
	e := &sync.Engine{C: c, DB: db}
	st, err := e.Run(ctx, sync.Options{Weekly: weekly, Progress: func(s string) { fmt.Println("  " + s) }})
	if err != nil {
		return err
	}
	fmt.Printf("Done: %s (RAM before sync %.1f MB)\n", st, idlePeak)
	r, err := tbcheck.Run(db)
	if err != nil {
		return fmt.Errorf("trial-balance check: %w", err)
	}
	fmt.Println(r)
	if !r.OK() {
		return fmt.Errorf("trial balance mismatch")
	}
	return nil
}
