#!/bin/bash

_planner_completion() {
    local cur="${COMP_WORDS[COMP_CWORD]}"
    local prev="${COMP_WORDS[COMP_CWORD-1]}"
    local cmd="${COMP_WORDS[0]}"

    # First argument completion (commands)
    if [[ ${COMP_CWORD} -eq 1 ]]; then
        COMPREPLY=( $(compgen -W "add edit move delete show tree complete" -- "$cur") )
        return 0
    fi

    # Sub-command completions (paths)
    local action="${COMP_WORDS[1]}"
    case "$action" in
        show|edit|move|delete|add)
            # Fetch path completions from the CLI tool
            # Using a while loop instead of mapfile for compatibility with older Bash versions
            COMPREPLY=()
            while IFS= read -r line; do
                COMPREPLY+=("$line")
            done < <( "$cmd" complete "$cur" 2>/dev/null )
            ;;
        *)
            ;;
    esac
}

# The -o filenames option tells bash to properly escape spaces in completions
complete -o filenames -F _planner_completion planner ./planner
