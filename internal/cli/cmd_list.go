package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/naya-ai/promptctl/internal/db"
)

func cmdList(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl list [--json] [--names]")
		return nil
	}

	jsonOut := false
	namesOnly := false
	for _, a := range args {
		switch a {
		case "--json":
			jsonOut = true
		case "--names":
			namesOnly = true
		default:
			if strings.HasPrefix(a, "-") {
				return fmt.Errorf("unknown flag: %s", a)
			}
		}
	}

	store, err := db.Load()
	if err != nil {
		return err
	}

	names := sortedPromptNames(store)

	if len(names) == 0 {
		if jsonOut {
			fmt.Println("[]")
		} else {
			fmt.Println("No prompts found. Use 'promptctl commit <name>' to save your first prompt.")
		}
		return nil
	}

	if namesOnly {
		for _, name := range names {
			fmt.Println(name)
		}
		return nil
	}

	if jsonOut {
		type summary struct {
			Name      string `json:"name"`
			Versions  int    `json:"versions"`
			LatestID  int    `json:"latest_id"`
			UpdatedAt string `json:"updated_at"`
		}
		var out []summary
		for _, name := range names {
			p := store.Prompts[name]
			if latest := p.Latest(); latest != nil {
				out = append(out, summary{
					Name:      name,
					Versions:  len(p.Versions),
					LatestID:  latest.ID,
					UpdatedAt: latest.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
				})
			}
		}
		data, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	fmt.Println("Prompts:")
	fmt.Println(strings.Repeat("─", 50))
	for _, name := range names {
		p := store.Prompts[name]
		if latest := p.Latest(); latest != nil {
			fmt.Printf("  %-20s  %d versions  (latest: v%d, %s)\n",
				name,
				len(p.Versions),
				latest.ID,
				latest.CreatedAt.Format("2006-01-02"),
			)
		}
	}
	return nil
}
