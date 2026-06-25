package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/naya-ai/promptctl/internal/db"
)

func cmdStats(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl stats")
		return nil
	}

	store, err := db.Load()
	if err != nil {
		return err
	}

	if len(store.Prompts) == 0 {
		fmt.Println("No prompts found.")
		return nil
	}

	var totalVersions, totalChars int
	var oldest, newest time.Time
	var mostIteratedName string
	mostIteratedCount := 0

	for name, p := range store.Prompts {
		totalVersions += len(p.Versions)
		for _, v := range p.Versions {
			totalChars += len(v.Content)
			if oldest.IsZero() || v.CreatedAt.Before(oldest) {
				oldest = v.CreatedAt
			}
			if v.CreatedAt.After(newest) {
				newest = v.CreatedAt
			}
		}
		if len(p.Versions) > mostIteratedCount {
			mostIteratedCount = len(p.Versions)
			mostIteratedName = name
		}
	}

	fmt.Println("Stats:")
	fmt.Println(strings.Repeat("─", 50))
	fmt.Printf("  Prompts:         %d\n", len(store.Prompts))
	fmt.Printf("  Total versions:  %d\n", totalVersions)
	fmt.Printf("  Total content:   %d chars\n", totalChars)
	if !oldest.IsZero() {
		fmt.Printf("  First commit:    %s\n", oldest.Format("2006-01-02 15:04:05"))
		fmt.Printf("  Last commit:     %s\n", newest.Format("2006-01-02 15:04:05"))
	}
	if mostIteratedName != "" && totalVersions > 0 {
		fmt.Printf("  Most iterated:   %s (%d versions)\n", mostIteratedName, mostIteratedCount)
	}
	return nil
}
