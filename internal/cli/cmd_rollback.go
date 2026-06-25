package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/naya-ai/promptctl/internal/db"
)

func cmdRollback(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl rollback <name> <version> [-m \"message\"]")
		return nil
	}

	var name, versionStr, message string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-m", "--message":
			var err error
			message, i, err = requireFlagValue(args, i, args[i])
			if err != nil {
				return err
			}
		default:
			if strings.HasPrefix(args[i], "-") {
				return fmt.Errorf("unknown flag: %s", args[i])
			}
			if name == "" {
				name = args[i]
			} else if versionStr == "" {
				versionStr = args[i]
			} else {
				return fmt.Errorf("unexpected argument: %s", args[i])
			}
		}
	}

	if name == "" || versionStr == "" {
		return fmt.Errorf("usage: promptctl rollback <name> <version> [-m \"message\"]")
	}

	id, err := strconv.Atoi(versionStr)
	if err != nil {
		return fmt.Errorf("invalid version: %s", versionStr)
	}

	store, err := db.Load()
	if err != nil {
		return err
	}

	p, err := store.GetPrompt(name)
	if err != nil {
		return err
	}

	target, err := p.GetVersion(id)
	if err != nil {
		return err
	}

	if latest := p.Latest(); latest != nil && latest.Content == target.Content {
		return fmt.Errorf("no changes — v%d content is identical to current latest (v%d)", id, latest.ID)
	}

	if message == "" {
		message = fmt.Sprintf("rollback to v%d", id)
	}

	newV := p.AddVersion(target.Content, message, target.Model, target.Tags)

	if err := store.Save(); err != nil {
		return err
	}

	fmt.Printf("✓ Rolled back %q to v%d → saved as v%d\n", p.Name, id, newV.ID)
	fmt.Printf("  Message: %s\n", message)
	return nil
}
