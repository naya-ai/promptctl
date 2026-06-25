package cli

import (
	"fmt"

	"github.com/naya-ai/promptctl/internal/db"
)

func cmdRename(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl rename <old> <new>")
		return nil
	}
	if len(args) < 2 {
		return fmt.Errorf("usage: promptctl rename <old> <new>")
	}

	oldName, newName := args[0], args[1]
	if oldName == newName {
		return fmt.Errorf("old and new names are the same")
	}

	store, err := db.Load()
	if err != nil {
		return err
	}

	p, err := store.GetPrompt(oldName)
	if err != nil {
		return err
	}

	if _, exists := store.Prompts[newName]; exists {
		return fmt.Errorf("prompt %q already exists", newName)
	}

	p.Name = newName
	store.Prompts[newName] = p
	delete(store.Prompts, oldName)

	if err := store.Save(); err != nil {
		return err
	}

	fmt.Printf("✓ Renamed %q → %q\n", oldName, newName)
	return nil
}
