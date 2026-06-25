package cli

import (
	"fmt"
	"strconv"

	"github.com/naya-ai/promptctl/internal/db"
	"github.com/naya-ai/promptctl/internal/prompt"
)

func cmdDiff(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl diff <name> [v1 v2]")
		fmt.Println("  No versions:   diff latest vs. previous")
		fmt.Println("  One version:   diff <v> vs. latest")
		fmt.Println("  Two versions:  diff <v1> vs. <v2>")
		return nil
	}
	if len(args) == 0 {
		return fmt.Errorf("usage: promptctl diff <name> [v1 v2]")
	}

	store, err := db.Load()
	if err != nil {
		return err
	}

	p, err := store.GetPrompt(args[0])
	if err != nil {
		return err
	}

	parseVer := func(s string) (*db.Version, error) {
		id, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("invalid version: %s", s)
		}
		return p.GetVersion(id)
	}

	if len(p.Versions) == 0 {
		return fmt.Errorf("prompt %q has no versions", p.Name)
	}

	var v1, v2 *db.Version
	switch len(args) {
	case 1: // diff latest vs. previous
		if len(p.Versions) < 2 {
			return fmt.Errorf("prompt %q has only 1 version — nothing to diff", p.Name)
		}
		v1 = &p.Versions[len(p.Versions)-2]
		v2 = &p.Versions[len(p.Versions)-1]
	case 2: // diff <v> vs. latest
		v1, err = parseVer(args[1])
		if err != nil {
			return err
		}
		v2 = &p.Versions[len(p.Versions)-1]
		if v1.ID == v2.ID {
			return fmt.Errorf("v%d is already the latest version", v1.ID)
		}
	case 3: // diff <v1> vs. <v2>
		v1, err = parseVer(args[1])
		if err != nil {
			return err
		}
		v2, err = parseVer(args[2])
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("usage: promptctl diff <name> [v1 v2]")
	}

	labelA := fmt.Sprintf("%s v%d (%s)", p.Name, v1.ID, v1.CreatedAt.Format("2006-01-02 15:04"))
	labelB := fmt.Sprintf("%s v%d (%s)", p.Name, v2.ID, v2.CreatedAt.Format("2006-01-02 15:04"))
	fmt.Println(prompt.Diff(labelA, labelB, v1.Content, v2.Content))
	return nil
}
