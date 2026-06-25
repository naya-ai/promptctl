package cli

import (
	"fmt"

	"github.com/naya-ai/promptctl/internal/db"
)

func cmdInit() error {
	if db.IsInitialized() {
		fmt.Println("✓ Already initialized (.promptctl/ exists)")
		return nil
	}
	if _, err := db.Init(); err != nil {
		return err
	}
	fmt.Println("✓ Initialized promptctl in .promptctl/")
	fmt.Println("  Store: .promptctl/store.json")
	fmt.Println("\nNext: promptctl commit <name> -m \"initial version\"")
	return nil
}
