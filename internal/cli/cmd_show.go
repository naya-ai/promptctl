package cli

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/naya-ai/promptctl/internal/db"
)

func cmdShow(args []string) error {
	if wantsHelp(args) {
		fmt.Println("usage: promptctl show <name> [version] [--raw] [--json] [--copy] [--version-at YYYY-MM-DD]")
		return nil
	}

	raw := false
	jsonOut := false
	copyClip := false
	var versionAt string

	filtered := args[:0:0]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--raw":
			raw = true
		case "--json":
			jsonOut = true
		case "--copy":
			copyClip = true
		case "--version-at":
			var err error
			versionAt, i, err = requireFlagValue(args, i, "--version-at")
			if err != nil {
				return err
			}
		default:
			filtered = append(filtered, args[i])
		}
	}
	args = filtered

	if len(args) == 0 {
		return fmt.Errorf("usage: promptctl show <name> [version] [--raw] [--json] [--copy] [--version-at YYYY-MM-DD]")
	}

	store, err := db.Load()
	if err != nil {
		return err
	}

	p, err := store.GetPrompt(args[0])
	if err != nil {
		return err
	}

	var v *db.Version

	switch {
	case versionAt != "":
		cutoff, err := time.ParseInLocation("2006-01-02", versionAt, time.Local)
		if err != nil {
			return fmt.Errorf("--version-at: use YYYY-MM-DD format, got %q", versionAt)
		}
		cutoff = cutoff.Add(24*time.Hour - time.Nanosecond)
		for i := range p.Versions {
			if !p.Versions[i].CreatedAt.After(cutoff) {
				v = &p.Versions[i]
			}
		}
		if v == nil {
			return fmt.Errorf("no version of %q exists on or before %s", p.Name, versionAt)
		}
	case len(args) >= 2:
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid version: %s", args[1])
		}
		v, err = p.GetVersion(id)
		if err != nil {
			return err
		}
	default:
		v = p.Latest()
		if v == nil {
			return fmt.Errorf("no versions found for prompt %q", p.Name)
		}
	}

	if copyClip {
		if err := copyToClipboard(v.Content); err != nil {
			return fmt.Errorf("clipboard: %w", err)
		}
		fmt.Printf("✓ Copied %s v%d to clipboard\n", p.Name, v.ID)
		return nil
	}

	if raw {
		fmt.Println(v.Content)
		return nil
	}

	if jsonOut {
		data, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	fmt.Printf("prompt: %s  v%d\n", p.Name, v.ID)
	fmt.Printf("date:   %s\n", v.CreatedAt.Format("2006-01-02 15:04:05"))
	if v.Message != "" {
		fmt.Printf("msg:    %s\n", v.Message)
	}
	if v.Model != "" {
		fmt.Printf("model:  %s\n", v.Model)
	}
	if len(v.Tags) > 0 {
		fmt.Printf("tags:   %s\n", strings.Join(v.Tags, ", "))
	}
	fmt.Println(strings.Repeat("─", 50))
	fmt.Println(v.Content)
	return nil
}

func copyToClipboard(content string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("pbcopy")
	case "linux":
		if _, err := exec.LookPath("wl-copy"); err == nil {
			cmd = exec.Command("wl-copy")
		} else if _, err := exec.LookPath("xclip"); err == nil {
			cmd = exec.Command("xclip", "-selection", "clipboard")
		} else if _, err := exec.LookPath("xsel"); err == nil {
			cmd = exec.Command("xsel", "--clipboard", "--input")
		} else {
			return fmt.Errorf("no clipboard tool found (install wl-copy, xclip, or xsel)")
		}
	default:
		return fmt.Errorf("clipboard not supported on %s", runtime.GOOS)
	}
	cmd.Stdin = strings.NewReader(content)
	return cmd.Run()
}
