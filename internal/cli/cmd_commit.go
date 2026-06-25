package cli

import (
	"fmt"
	"strings"

	"github.com/naya-ai/promptctl/internal/db"
	"github.com/naya-ai/promptctl/internal/prompt"
)

func cmdCommit(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl commit <name> [-m \"message\"] [--model <model>] [--tag <tag>] [--file <path>]")
		return nil
	}

	name, message, model, tags, fileName, err := parseCommitArgs(args)
	if err != nil {
		return err
	}

	content, err := readContent(fileName)
	if err != nil {
		return err
	}
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("cannot commit empty prompt content")
	}

	store, err := db.Load()
	if err != nil {
		return err
	}

	p := store.GetOrCreatePrompt(name)
	if latest := p.Latest(); latest != nil && latest.Content == content {
		return fmt.Errorf("no changes — content is identical to v%d", latest.ID)
	}

	if message == "" {
		message = fmt.Sprintf("add version %d", p.NextID+1)
	}

	v := p.AddVersion(content, message, model, tags)

	if err := store.Save(); err != nil {
		return err
	}

	fmt.Printf("✓ Committed prompt %q as v%d\n", name, v.ID)
	fmt.Printf("  Message: %s\n", message)
	fmt.Printf("  Stats:   %s\n", prompt.Summarize(content))
	if model != "" {
		fmt.Printf("  Model:   %s\n", model)
	}
	return nil
}

func parseCommitArgs(args []string) (name, message, model string, tags []string, fileName string, err error) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-m", "--message":
			message, i, err = requireFlagValue(args, i, arg)
			if err != nil {
				return
			}
		case "--model":
			model, i, err = requireFlagValue(args, i, arg)
			if err != nil {
				return
			}
		case "--tag":
			var tag string
			tag, i, err = requireFlagValue(args, i, arg)
			if err != nil {
				return
			}
			tags = append(tags, tag)
		case "--file", "-f":
			fileName, i, err = requireFlagValue(args, i, arg)
			if err != nil {
				return
			}
		default:
			if strings.HasPrefix(arg, "-") {
				err = fmt.Errorf("unknown flag: %s", arg)
				return
			}
			if name != "" {
				err = fmt.Errorf("unexpected argument: %s", arg)
				return
			}
			name = arg
		}
	}
	if name == "" {
		err = fmt.Errorf("usage: promptctl commit <name> [-m \"message\"] [--model <model>] [--tag <tag>] [--file <path>]")
	}
	return
}
