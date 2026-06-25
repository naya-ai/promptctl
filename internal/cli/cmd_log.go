package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/naya-ai/promptctl/internal/db"
	"github.com/naya-ai/promptctl/internal/prompt"
)

const (
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
	ansiDim   = "\033[2m"
	ansiCyan  = "\033[36m"
)

func cmdLog(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl log [name] [--tag <tag>] [--preview] [--json]")
		return nil
	}

	var nameArg, tagFilter string
	preview := false
	jsonOut := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--tag":
			var err error
			tagFilter, i, err = requireFlagValue(args, i, "--tag")
			if err != nil {
				return err
			}
		case "--preview":
			preview = true
		case "--json":
			jsonOut = true
		default:
			if strings.HasPrefix(args[i], "-") {
				return fmt.Errorf("unknown flag: %s", args[i])
			}
			nameArg = args[i]
		}
	}

	store, err := db.Load()
	if err != nil {
		return err
	}

	if jsonOut {
		return printLogJSON(store, nameArg, tagFilter)
	}

	if nameArg == "" {
		if len(store.Prompts) == 0 {
			fmt.Println("No prompts found. Use 'promptctl commit <name>' to save your first prompt.")
			return nil
		}
		for _, name := range sortedPromptNames(store) {
			printPromptLog(os.Stdout, store.Prompts[name], tagFilter, preview)
		}
		return nil
	}

	p, err := store.GetPrompt(nameArg)
	if err != nil {
		return err
	}
	printPromptLog(os.Stdout, p, tagFilter, preview)
	return nil
}

func printLogJSON(store *db.Store, nameArg, tagFilter string) error {
	type jsonOutput struct {
		Name     string       `json:"name"`
		Versions []db.Version `json:"versions"`
	}

	if nameArg != "" {
		p, err := store.GetPrompt(nameArg)
		if err != nil {
			return err
		}
		versions := filterVersionsByTag(p.Versions, tagFilter)
		data, err := json.MarshalIndent(jsonOutput{Name: p.Name, Versions: versions}, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	var out []jsonOutput
	for _, name := range sortedPromptNames(store) {
		p := store.Prompts[name]
		out = append(out, jsonOutput{
			Name:     p.Name,
			Versions: filterVersionsByTag(p.Versions, tagFilter),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func filterVersionsByTag(versions []db.Version, tag string) []db.Version {
	if tag == "" {
		return versions
	}
	var out []db.Version
	for _, v := range versions {
		if hasTag(v.Tags, tag) {
			out = append(out, v)
		}
	}
	return out
}

func printPromptLog(w io.Writer, p *db.Prompt, tagFilter string, preview bool) {
	color := prompt.IsColorEnabled()

	if color {
		fmt.Fprintf(w, "%s%sprompt: %s%s\n", ansiBold, ansiCyan, p.Name, ansiReset)
	} else {
		fmt.Fprintf(w, "prompt: %s\n", p.Name)
	}
	fmt.Fprintln(w, strings.Repeat("─", 50))

	printed := 0
	for i := len(p.Versions) - 1; i >= 0; i-- {
		v := p.Versions[i]

		if tagFilter != "" && !hasTag(v.Tags, tagFilter) {
			continue
		}

		printed++
		if color {
			fmt.Fprintf(w, "  %sv%-3d%s  %s%s%s\n",
				ansiBold, v.ID, ansiReset,
				ansiDim, v.CreatedAt.Format("2006-01-02 15:04:05"), ansiReset)
		} else {
			fmt.Fprintf(w, "  v%-3d  %s\n", v.ID, v.CreatedAt.Format("2006-01-02 15:04:05"))
		}
		if v.Message != "" {
			fmt.Fprintf(w, "        %s\n", v.Message)
		}
		if color {
			fmt.Fprintf(w, "        %s%s%s\n", ansiDim, prompt.Summarize(v.Content), ansiReset)
		} else {
			fmt.Fprintf(w, "        %s\n", prompt.Summarize(v.Content))
		}
		if v.Model != "" {
			fmt.Fprintf(w, "        model: %s\n", v.Model)
		}
		if len(v.Tags) > 0 {
			fmt.Fprintf(w, "        tags: %s\n", strings.Join(v.Tags, ", "))
		}
		if preview {
			if color {
				fmt.Fprintf(w, "        %s%q%s\n", ansiDim, truncatePreview(v.Content, 70), ansiReset)
			} else {
				fmt.Fprintf(w, "        %q\n", truncatePreview(v.Content, 70))
			}
		}
		fmt.Fprintln(w)
	}

	if printed == 0 {
		if tagFilter != "" {
			fmt.Fprintf(w, "  (no versions with tag %q)\n\n", tagFilter)
		} else {
			fmt.Fprintf(w, "  (no versions)\n\n")
		}
	}
}

func hasTag(tags []string, tag string) bool {
	for _, t := range tags {
		if t == tag {
			return true
		}
	}
	return false
}

func truncatePreview(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
