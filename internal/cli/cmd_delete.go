package cli

import (
	"fmt"

	"github.com/naya-ai/promptctl/internal/db"
)

func cmdDelete(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl delete <name>")
		return nil
	}
	if len(args) == 0 {
		return fmt.Errorf("usage: promptctl delete <name>")
	}

	store, err := db.Load()
	if err != nil {
		return err
	}

	name := args[0]
	if _, err := store.GetPrompt(name); err != nil {
		return err
	}

	delete(store.Prompts, name)
	if err := store.Save(); err != nil {
		return err
	}

	fmt.Printf("✓ Deleted prompt %q\n", name)
	return nil
}
