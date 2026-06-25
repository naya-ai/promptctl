package cli

import (
	"fmt"
)

func cmdCompletion(args []string) error {
	if wantsHelp(args) || len(args) == 0 {
		if len(args) == 0 {
			return fmt.Errorf("usage: promptctl completion bash|zsh|fish")
		}
		fmt.Println("usage: promptctl completion bash|zsh|fish")
		return nil
	}

	switch args[0] {
	case "bash":
		fmt.Print(bashCompletion)
	case "zsh":
		fmt.Print(zshCompletion)
	case "fish":
		fmt.Print(fishCompletion)
	default:
		return fmt.Errorf("unknown shell %q — supported: bash, zsh, fish", args[0])
	}
	return nil
}

const bashCompletion = `# promptctl bash completion
# Add to ~/.bashrc:  source <(promptctl completion bash)

_promptctl() {
    local cur prev
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"

    local commands="init commit log diff rollback list show copy delete rename search export watch prune stats completion version help"

    if [[ $COMP_CWORD -eq 1 ]]; then
        COMPREPLY=($(compgen -W "$commands" -- "$cur"))
        return 0
    fi

    local cmd="${COMP_WORDS[1]}"
    local prompts
    prompts=$(promptctl list --names 2>/dev/null)

    case "$cmd" in
        commit|log|diff|rollback|show|delete|search|export|prune)
            if [[ $COMP_CWORD -eq 2 ]]; then
                COMPREPLY=($(compgen -W "$prompts" -- "$cur"))
            fi
            ;;
        copy|rename)
            if [[ $COMP_CWORD -eq 2 || $COMP_CWORD -eq 3 ]]; then
                COMPREPLY=($(compgen -W "$prompts" -- "$cur"))
            fi
            ;;
        completion)
            COMPREPLY=($(compgen -W "bash zsh fish" -- "$cur"))
            ;;
    esac
}

complete -F _promptctl promptctl
`

const zshCompletion = `# promptctl zsh completion
# Add to ~/.zshrc:  source <(promptctl completion zsh)

_promptctl() {
    local -a commands
    commands=(
        'init:Initialize promptctl in current directory'
        'commit:Save a new version of a prompt'
        'log:Show version history'
        'diff:Compare versions'
        'rollback:Restore a previous version'
        'list:List all tracked prompts'
        'show:Show prompt content'
        'copy:Copy a prompt and its full history'
        'delete:Delete a prompt'
        'rename:Rename a prompt'
        'search:Search content, messages, and tags'
        'export:Export all versions to markdown'
        'watch:Auto-commit a file on change'
        'prune:Keep only the last N versions'
        'stats:Show store-wide stats'
        'completion:Print shell completion script'
        'version:Show version'
    )

    _arguments -C '1: :->cmd' '*: :->args'

    case $state in
        cmd)
            _describe 'command' commands
            ;;
        args)
            local -a prompts
            prompts=(${(f)"$(promptctl list --names 2>/dev/null)"})
            case $words[2] in
                commit|log|diff|rollback|show|delete|search|export|prune|rename|copy)
                    _describe 'prompt' prompts
                    ;;
                completion)
                    _values 'shell' bash zsh fish
                    ;;
            esac
            ;;
    esac
}

compdef _promptctl promptctl
`

const fishCompletion = `# promptctl fish completion
# Save to ~/.config/fish/completions/promptctl.fish

function __promptctl_prompts
    promptctl list --names 2>/dev/null
end

set -l cmds init commit log diff rollback list show copy delete rename search export watch prune stats completion version help

complete -c promptctl -f
complete -c promptctl -n "not __fish_seen_subcommand_from $cmds" -a "$cmds"

for cmd in commit log diff rollback show delete search export prune
    complete -c promptctl -n "__fish_seen_subcommand_from $cmd" -a "(__promptctl_prompts)"
end

complete -c promptctl -n "__fish_seen_subcommand_from copy" -a "(__promptctl_prompts)"
complete -c promptctl -n "__fish_seen_subcommand_from rename" -a "(__promptctl_prompts)"
complete -c promptctl -n "__fish_seen_subcommand_from completion" -a "bash zsh fish"
`
