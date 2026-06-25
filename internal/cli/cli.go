package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/naya-ai/promptctl/internal/db"
)

const version = "0.1.0"

var banner = `
██████╗ ██████╗  ██████╗ ███╗   ███╗██████╗ ████████╗ ██████╗████████╗██╗
██╔══██╗██╔══██╗██╔═══██╗████╗ ████║██╔══██╗╚══██╔══╝██╔════╝╚══██╔══╝██║
██████╔╝██████╔╝██║   ██║██╔████╔██║██████╔╝   ██║   ██║        ██║   ██║
██╔═══╝ ██╔══██╗██║   ██║██║╚██╔╝██║██╔═══╝    ██║   ██║        ██║   ██║
██║     ██║  ██║╚██████╔╝██║ ╚═╝ ██║██║        ██║   ╚██████╗   ██║   ███████╗
╚═╝     ╚═╝  ╚═╝ ╚═════╝ ╚═╝     ╚═╝╚═╝        ╚═╝    ╚═════╝   ╚═╝   ╚══════╝
`

// Execute is the CLI entry point.
func Execute() error {
	args := os.Args[1:]

	if len(args) == 0 {
		printHelp(os.Stdout)
		return nil
	}

	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "init":
		return cmdInit()
	case "commit":
		return cmdCommit(rest)
	case "log":
		return cmdLog(rest)
	case "diff":
		return cmdDiff(rest)
	case "rollback":
		return cmdRollback(rest)
	case "list":
		return cmdList(rest)
	case "show":
		return cmdShow(rest)
	case "delete":
		return cmdDelete(rest)
	case "rename":
		return cmdRename(rest)
	case "search":
		return cmdSearch(rest)
	case "export":
		return cmdExport(rest)
	case "watch":
		return cmdWatch(rest)
	case "prune":
		return cmdPrune(rest)
	case "copy":
		return cmdCopy(rest)
	case "stats":
		return cmdStats(rest)
	case "completion":
		return cmdCompletion(rest)
	case "version", "--version", "-v":
		fmt.Printf("promptctl v%s\n", version)
		return nil
	case "help", "--help", "-h":
		printHelp(os.Stdout)
		return nil
	default:
		return fmt.Errorf("unknown command: %q\nRun 'promptctl help' for usage", cmd)
	}
}

// wantsHelp reports whether any argument is --help or -h.
func wantsHelp(args []string) bool {
	for _, a := range args {
		if a == "--help" || a == "-h" {
			return true
		}
	}
	return false
}

// readContent reads prompt content from fileName, piped stdin, or interactive stdin.
func readContent(fileName string) (string, error) {
	if fileName != "" {
		data, err := os.ReadFile(fileName)
		if err != nil {
			return "", fmt.Errorf("reading file: %w", err)
		}
		return strings.TrimSuffix(string(data), "\n"), nil
	}

	stat, err := os.Stdin.Stat()
	if err != nil {
		return "", fmt.Errorf("stdin: %w", err)
	}
	if (stat.Mode() & os.ModeCharDevice) == 0 {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", err
		}
		return strings.TrimSuffix(string(data), "\n"), nil
	}

	fmt.Println("Enter prompt content (type END on a new line when done):")
	var sb strings.Builder
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "END" {
			break
		}
		sb.WriteString(line)
		sb.WriteString("\n")
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return strings.TrimSuffix(sb.String(), "\n"), nil
}

func sortedPromptNames(store *db.Store) []string {
	names := make([]string, 0, len(store.Prompts))
	for name := range store.Prompts {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func requireFlagValue(args []string, i int, flagName string) (string, int, error) {
	if i+1 >= len(args) {
		return "", i, fmt.Errorf("missing value for %s", flagName)
	}
	return args[i+1], i + 1, nil
}

func printHelp(w io.Writer) {
	fmt.Fprint(w, banner)
	fmt.Fprintf(w, "promptctl v%s — Git for your AI prompts\n\n", version)
	fmt.Fprintln(w, "USAGE:")
	fmt.Fprintln(w, "  promptctl <command> [arguments]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "COMMANDS:")
	fmt.Fprintln(w, "  init                                Initialize promptctl in current directory")
	fmt.Fprintln(w, "  commit <name> [-m \"msg\"]            Save a new version of a prompt")
	fmt.Fprintln(w, "                [--model name]        Tag with model name")
	fmt.Fprintln(w, "                [--tag tag]           Add a tag to this version")
	fmt.Fprintln(w, "                [--file path]         Read content from file instead of stdin")
	fmt.Fprintln(w, "  log [name] [--tag t] [--preview]    Show version history")
	fmt.Fprintln(w, "  list [--json] [--names]             List all tracked prompts")
	fmt.Fprintln(w, "  show <name> [version]               Show prompt content (defaults to latest)")
	fmt.Fprintln(w, "       [--raw] [--json] [--copy]      Raw, JSON, or copy to clipboard")
	fmt.Fprintln(w, "       [--version-at YYYY-MM-DD]      Show version that was latest on that date")
	fmt.Fprintln(w, "  diff <name> [v] [v1 v2]             Compare versions (no args = latest vs prev)")
	fmt.Fprintln(w, "  rollback <name> <version> [-m msg]  Restore a previous version")
	fmt.Fprintln(w, "  rename <old> <new>                  Rename a prompt")
	fmt.Fprintln(w, "  copy <src> <dst>                    Copy a prompt and its full history")
	fmt.Fprintln(w, "  delete <name>                       Delete a prompt and all its versions")
	fmt.Fprintln(w, "  search <query>                      Search content, messages, and tags")
	fmt.Fprintln(w, "  export <name>                       Export all versions to markdown (stdout)")
	fmt.Fprintln(w, "  watch <file> --as <name>            Auto-commit a file whenever it changes")
	fmt.Fprintln(w, "  prune <name> --keep <n>             Keep only the last N versions")
	fmt.Fprintln(w, "  stats                               Show store-wide stats")
	fmt.Fprintln(w, "  completion bash|zsh|fish            Print shell completion script")
	fmt.Fprintln(w, "  version                             Show version")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "EXAMPLES:")
	fmt.Fprintln(w, `  echo "You are helpful" | promptctl commit system -m "initial"`)
	fmt.Fprintln(w, "  promptctl commit system --file prompts/system.txt -m \"from file\"")
	fmt.Fprintln(w, "  promptctl log system --preview")
	fmt.Fprintln(w, "  promptctl diff system")
	fmt.Fprintln(w, "  promptctl rollback system 1 -m \"reverting — model changed\"")
	fmt.Fprintln(w, "  promptctl search \"helpful assistant\"")
	fmt.Fprintln(w, "  promptctl export system > system-history.md")
	fmt.Fprintln(w, "  promptctl watch prompts/system.txt --as system")
	fmt.Fprintln(w, "  promptctl show system --json")
	fmt.Fprintln(w, "  promptctl show system --copy")
	fmt.Fprintln(w, "  promptctl show system --version-at 2026-06-01")
	fmt.Fprintln(w, "  promptctl copy system system-experimental")
	fmt.Fprintln(w, "  promptctl stats")
	fmt.Fprintln(w, "  source <(promptctl completion zsh)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  github.com/naya-ai/promptctl")
}
