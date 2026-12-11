package tools

import (
	"fmt"
	"strings"

	"github.com/mayagurutech/tallyguru/internal/config"
)

// allowPost is the only gate before anything is sent to Tally for a company other than TEST
// MCP. The first time, the user types ALLOW WRITES in the AI app's chat and the AI passes it as
// "allow" (author's choice, 11 Dec 2026: everything from the AI app, no dialog, form or panel).
// The answer is saved for that company.
func (e *Env) allowPost(company, typed string) error {
	if c, err := config.Load(e.Root); err == nil { // the panel may have switched it on since start
		config.SetLiveWrites(c.LiveWrites)
	}
	if config.CheckWrite(company) == nil {
		return nil
	}
	if !strings.EqualFold(strings.TrimSpace(typed), config.LiveWord) {
		return fmt.Errorf("posting to %q is not allowed yet (only the test company %q is). Ask the user: "+
			"every entry is still previewed and posted only on their confirmation; take a Tally backup (Alt+Y) first. "+
			"If they agree, they type %s; call again with allow set to exactly what they typed", company, config.TestCompany, config.LiveWord)
	}
	return config.AllowWritesFor(e.Root, company)
}
