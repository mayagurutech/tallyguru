package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/mayagurutech/tallyguru/internal/config"
)

// runSetup is the feature screen (command-line for now; GUI in Phase 8).
func runSetup(root string) error {
	in := bufio.NewReader(os.Stdin)
	ask := func(q, def string) string {
		fmt.Printf("%s [%s]: ", q, def)
		s, _ := in.ReadString('\n')
		if s = strings.TrimSpace(s); s == "" {
			return def
		}
		return s
	}
	old, err := config.Load(root)
	if err != nil {
		return err
	}
	fmt.Println("Tally MCP by Guru — feature setup")
	fmt.Println("Every feature is optional. Only what you switch on is loaded into your AI app.")
	fmt.Println()
	for i, p := range config.ProfileNames {
		fmt.Printf("  %d. %-10s %s\n", i+1, p, strings.Join(config.Profiles[p], ", "))
	}
	def := "2"
	for i, p := range config.ProfileNames {
		if p == old.Profile {
			def = strconv.Itoa(i + 1)
		}
	}
	n, _ := strconv.Atoi(ask("Choose a role profile (1-4)", def))
	if n < 1 || n > len(config.ProfileNames) {
		return fmt.Errorf("choose 1-%d", len(config.ProfileNames))
	}
	c, _ := config.FromProfile(config.ProfileNames[n-1])
	c.Host, c.Port, c.TopN = old.Host, old.Port, old.TopN

	for {
		fmt.Println("\nModules (number to switch on/off, Enter when done):")
		for i, m := range config.Modules {
			mark := "[ ]"
			if c.Modules[m.ID] {
				mark = "[x]"
			}
			note := ""
			if m.Phase > config.CurrentPhase {
				note = fmt.Sprintf("  (available from phase %d)", m.Phase)
			}
			fmt.Printf("  %2d. %s %s%s\n", i+1, mark, m.Name, note)
		}
		s := ask("Toggle", "")
		if s == "" {
			break
		}
		if k, err := strconv.Atoi(s); err == nil && k >= 1 && k <= len(config.Modules) {
			id := config.Modules[k-1].ID
			c.Modules[id] = !c.Modules[id]
			c.Profile = strings.TrimSuffix(c.Profile, "*") + "*" // "*" = adjusted from preset
		}
	}
	c.PrivacyMode = strings.ToLower(ask("Privacy mode: show party names to the AI as codes (P001...)? y/n",
		map[bool]string{true: "y", false: "n"}[old.PrivacyMode])) == "y"
	c.ReadOnly = strings.ToLower(ask("Read-only (hide all write tools)? y/n", map[bool]string{true: "y", false: "n"}[c.ReadOnly])) != "n"
	switch ask("Language: en or hi (Hindi messages come later in Phase 1)", old.Language) {
	case "hi":
		c.Language = "hi"
	default:
		c.Language = "en"
	}
	if err := c.Save(root); err != nil {
		return err
	}
	fmt.Printf("\nSaved %s. Modules loading now: %s\n", config.Path(root), strings.Join(c.EnabledList(), ", "))
	return nil
}
