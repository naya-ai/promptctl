package cli

import (
	"fmt"
	"strings"

	"github.com/naya-ai/promptctl/internal/db"
	"github.com/naya-ai/promptctl/internal/prompt"
)

func cmdSearch(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl search <query>")
		return nil
	}
	if len(args) == 0 {
		return fmt.Errorf("usage: promptctl search <query>")
	}

	query := strings.Join(args, " ")
	lower := strings.ToLower(query)

	store, err := db.Load()
	if err != nil {
		return err
	}

	found := 0
	for _, name := range sortedPromptNames(store) {
		p := store.Prompts[name]
		for _, v := range p.Versions {
			tagMatch := false
			for _, tag := range v.Tags {
				if strings.Contains(strings.ToLower(tag), lower) {
					tagMatch = true
					break
				}
			}
			if !strings.Contains(strings.ToLower(v.Content), lower) &&
				!strings.Contains(strings.ToLower(v.Message), lower) &&
				!tagMatch {
				continue
			}
			if found == 0 {
				fmt.Printf("Results for %q\n", query)
				fmt.Println(strings.Repeat("─", 50))
			}
			found++
			fmt.Printf("  %s v%d  %s\n", name, v.ID, v.CreatedAt.Format("2006-01-02 15:04"))
			if v.Message != "" {
				fmt.Printf("           %s\n", v.Message)
			}
			fmt.Printf("           %s\n", prompt.Summarize(v.Content))
			if snip := searchSnippet(v.Content, lower, 60); snip != "" {
				fmt.Printf("           …%s…\n", snip)
			}
			fmt.Println()
		}
	}

	if found == 0 {
		fmt.Printf("No results for %q\n", query)
	} else {
		fmt.Printf("%d result(s)\n", found)
	}
	return nil
}

func searchSnippet(content, query string, window int) string {
	lower := strings.ToLower(content)
	idx := strings.Index(lower, query)
	if idx < 0 {
		return ""
	}
	start := idx - window/2
	if start < 0 {
		start = 0
	}
	end := idx + len(query) + window/2
	if end > len(content) {
		end = len(content)
	}
	return strings.ReplaceAll(content[start:end], "\n", " ")
}
