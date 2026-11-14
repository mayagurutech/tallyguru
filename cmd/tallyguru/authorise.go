package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mayagurutech/tallyguru/internal/auth"
	"github.com/mayagurutech/tallyguru/internal/config"
	"github.com/mayagurutech/tallyguru/internal/crypt"
	"github.com/mayagurutech/tallyguru/internal/i18n"
	"github.com/mayagurutech/tallyguru/internal/store"
	"github.com/mayagurutech/tallyguru/internal/tally"
)

func runAuthorise(ctx context.Context, c *tally.Client, args []string, src store.Source, root string) error {
	if len(args) < 1 || strings.HasPrefix(args[0], "-") {
		return fmt.Errorf(`usage: tallyguru authorise "<company>" -letter <file> | -email <file> | -owner`)
	}
	name := strings.TrimSpace(args[0])
	fs := flag.NewFlagSet("authorise", flag.ContinueOnError)
	letter := fs.String("letter", "", "signed authorisation letter (PDF, JPG or PNG)")
	email := fs.String("email", "", "saved authorisation email (.eml or .msg)")
	owner := fs.Bool("owner", false, "owner's declaration (owners using their own books)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	n := 0
	for _, set := range []bool{*letter != "", *email != "", *owner} {
		if set {
			n++
		}
	}
	if n != 1 {
		return fmt.Errorf("choose exactly one of -letter, -email or -owner")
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

	r := auth.Record{Company: co.Name, GSTIN: co.GSTIN, Source: string(src), FY: auth.FY(time.Now())}
	var data []byte
	switch {
	case *letter != "":
		r.Kind, r.FileName = auth.Letter, filepath.Base(*letter)
		data, err = os.ReadFile(*letter)
	case *email != "":
		r.Kind, r.FileName = auth.Email, filepath.Base(*email)
		data, err = os.ReadFile(*email)
	default:
		r.Kind = auth.Owner
	}
	if err != nil {
		return err
	}
	if r.Kind != auth.Owner {
		if err := auth.CheckEvidence(r.Kind, r.FileName, data); err != nil {
			return err
		}
	}

	L := lang(root)
	notice := i18n.T(L, "notice")
	fmt.Printf("\n%s\n\n", i18n.T(L, "company_line", co.Name, dash(co.GSTIN), src, r.FY))
	fmt.Println(notice)
	fmt.Println()
	fmt.Println(i18n.T(L, "disclaimer"))
	if r.Kind == auth.Owner {
		fmt.Println("\n" + i18n.T(L, "owner_heading"))
		fmt.Println(i18n.T(L, "owner_declaration"))
	} else {
		fmt.Println("\n" + i18n.T(L, "auth_file", r.FileName, len(data)))
	}
	words := i18n.ConfirmWords[L]
	fmt.Print("\n" + i18n.T(L, "type_agree", words[0]))
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	ok := false
	for _, w := range words {
		ok = ok || strings.TrimSpace(line) == w
	}
	if !ok {
		return fmt.Errorf("%s", i18n.T(L, "not_accepted"))
	}
	r.NoticeLang, r.NoticeSHA256 = string(L), auth.Sum([]byte(notice))

	box, err := crypt.LoadOrCreate(root)
	if err != nil {
		return err
	}
	r.AcceptedAt = time.Now()
	dir := store.Label{Company: co.Name, GSTIN: co.GSTIN, Source: src}.Dir(root)
	if err := (auth.Store{Dir: dir, Box: box}).Add(r, data); err != nil {
		return err
	}
	fmt.Println("\n" + i18n.T(L, "recorded", dir, r.FY))
	return nil
}

// lang reads the chosen language from config (English if unset or unreadable).
func lang(root string) i18n.Lang {
	c, err := config.Load(root)
	if err != nil {
		return i18n.EN
	}
	return i18n.Of(c.Language)
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
