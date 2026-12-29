#compdef diffgrip
# zsh completion for diffgrip. To use it, add this line to ~/.zshrc, after compinit:
#   source <(diffgrip completion zsh)
_diffgrip() {
  if (( CURRENT == 2 )) && [[ $words[2] != -* ]]; then
    local -a commands=(
      'prune:Remove comments that are no longer needed'
      'completion:Print a completion script for your shell'
      'help:Show the help'
    )
    _describe command commands
    _files -/
    return
  fi
  case $words[2] in
    prune)
      (( CURRENT == 3 )) && [[ $words[3] == -* ]] && compadd -- --help ;;
    completion)
      (( CURRENT == 3 )) && compadd bash zsh ;;
    help) ;;
    *)
      _arguments \
        '--name=[Name of the new session]:name:' \
        '--port=[Port for the page]:port:' \
        '--port-mcp=[Port for the MCP server]:port:' \
        '--no-open[Do not open the browser]' \
        '(- *)--version[Show the version]' \
        '(- *)--help[Show the help]' \
        '*:repository:_files -/' ;;
  esac
}
compdef _diffgrip diffgrip
