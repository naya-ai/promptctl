package cli

import (
	"fmt"

	"github.com/naya-ai/promptctl/internal/db"
)

func cmdCopy(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl copy <src> <dst>")
		fmt.Println("  Duplicates a prompt and its full version history under a new name.")
		return nil
	}
	if len(args) < 2 {
		return fmt.Errorf("usage: promptctl copy <src> <dst>")
	}

	src, dst := args[0], args[1]
	if src == dst {
		return fmt.Errorf("source and destination names are the same")
	}

	store, err := db.Load()
	if err != nil {
		return err
	}

	srcPrompt, err := store.GetPrompt(src)
	if err != nil {
		return err
	}

	if _, exists := store.Prompts[dst]; exists {
		return fmt.Errorf("prompt %q already exists — use 'rename' or choose a different name", dst)
	}

	dstVersions := make([]db.Version, len(srcPrompt.Versions))
	copy(dstVersions, srcPrompt.Versions)

	store.Prompts[dst] = &db.Prompt{
		Name:     dst,
		NextID:   srcPrompt.NextID,
		Versions: dstVersions,
	}

	if err := store.Save(); err != nil {
		return err
	}

	fmt.Printf("✓ Copied %q → %q (%d version(s))\n", src, dst, len(dstVersions))
	return nil
}
