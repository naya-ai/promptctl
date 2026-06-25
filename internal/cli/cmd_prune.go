package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/naya-ai/promptctl/internal/db"
)

func cmdPrune(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl prune <name> --keep <n>")
		return nil
	}

	var name string
	keep := 0

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--keep":
			val, next, err := requireFlagValue(args, i, "--keep")
			if err != nil {
				return err
			}
			i = next
			keep, err = strconv.Atoi(val)
			if err != nil || keep <= 0 {
				return fmt.Errorf("--keep must be a positive integer")
			}
		default:
			if strings.HasPrefix(args[i], "-") {
				return fmt.Errorf("unknown flag: %s", args[i])
			}
			if name == "" {
				name = args[i]
			} else {
				return fmt.Errorf("unexpected argument: %s", args[i])
			}
		}
	}

	if name == "" {
		return fmt.Errorf("usage: promptctl prune <name> --keep <n>")
	}
	if keep == 0 {
		return fmt.Errorf("--keep <n> is required")
	}

	store, err := db.Load()
	if err != nil {
		return err
	}

	p, err := store.GetPrompt(name)
	if err != nil {
		return err
	}

	if len(p.Versions) <= keep {
		fmt.Printf("%q has %d version(s) (≤ %d) — nothing to prune\n", name, len(p.Versions), keep)
		return nil
	}

	removed := len(p.Versions) - keep
	p.Versions = append([]db.Version{}, p.Versions[removed:]...)

	if err := store.Save(); err != nil {
		return err
	}

	fmt.Printf("✓ Pruned %q — removed %d version(s), kept %d\n", name, removed, keep)
	return nil
}
