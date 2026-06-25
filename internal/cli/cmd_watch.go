package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/naya-ai/promptctl/internal/db"
)

func cmdWatch(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl watch <file> --as <name> [--model <model>] [--interval <seconds>]")
		return nil
	}

	var filePath, promptName, model string
	interval := 1 * time.Second

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--as":
			var err error
			promptName, i, err = requireFlagValue(args, i, "--as")
			if err != nil {
				return err
			}
		case "--model":
			var err error
			model, i, err = requireFlagValue(args, i, "--model")
			if err != nil {
				return err
			}
		case "--interval":
			val, next, err := requireFlagValue(args, i, "--interval")
			if err != nil {
				return err
			}
			i = next
			n, err := strconv.Atoi(val)
			if err != nil || n <= 0 {
				return fmt.Errorf("--interval must be a positive integer (seconds)")
			}
			interval = time.Duration(n) * time.Second
		default:
			if strings.HasPrefix(args[i], "-") {
				return fmt.Errorf("unknown flag: %s", args[i])
			}
			if filePath == "" {
				filePath = args[i]
			} else {
				return fmt.Errorf("unexpected argument: %s", args[i])
			}
		}
	}

	if filePath == "" {
		return fmt.Errorf("usage: promptctl watch <file> --as <name>")
	}
	if promptName == "" {
		return fmt.Errorf("--as <name> is required")
	}

	fmt.Printf("Watching %q → committing as %q (Ctrl+C to stop)\n", filePath, promptName)

	var lastMod time.Time
	var lastContent string

	for {
		info, err := os.Stat(filePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: cannot stat %s: %v\n", filePath, err)
			time.Sleep(interval)
			continue
		}

		if info.ModTime().After(lastMod) {
			data, err := os.ReadFile(filePath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "warning: cannot read %s: %v\n", filePath, err)
				time.Sleep(interval)
				continue
			}

			content := strings.TrimSuffix(string(data), "\n")
			if content != lastContent && strings.TrimSpace(content) != "" {
				if err := watchCommit(promptName, content, model, info.ModTime()); err != nil {
					fmt.Fprintf(os.Stderr, "commit error: %v\n", err)
				} else {
					lastContent = content
				}
			}
			lastMod = info.ModTime()
		}

		time.Sleep(interval)
	}
}

func watchCommit(name, content, model string, modTime time.Time) error {
	// Load once to get store dir for locking.
	store, err := db.Load()
	if err != nil {
		return err
	}

	// Acquire advisory lock before reload+save to prevent concurrent watch
	// processes from clobbering each other's commits.
	release, err := store.Lock()
	if err != nil {
		return err
	}
	defer release()

	// Reload after acquiring lock to pick up any changes made while we waited.
	store, err = db.Load()
	if err != nil {
		return err
	}

	p := store.GetOrCreatePrompt(name)
	if latest := p.Latest(); latest != nil && latest.Content == content {
		return nil
	}

	// Use the file's modification time so the commit timestamp matches the edit.
	msg := fmt.Sprintf("auto-commit %s", modTime.Format("2006-01-02 15:04:05"))
	v := p.AddVersion(content, msg, model, nil)

	if err := store.Save(); err != nil {
		return err
	}

	fmt.Printf("✓ Auto-committed %q as v%d\n", name, v.ID)
	return nil
}
