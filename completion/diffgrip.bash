# bash completion for diffgrip. To use it, add this line to ~/.bashrc:
#   source <(diffgrip completion bash)
_diffgrip() {
  local cur=${COMP_WORDS[COMP_CWORD]} prev=${COMP_WORDS[COMP_CWORD-1]} words=
  local options="--name --port --port-mcp --no-open --version --help"
  COMPREPLY=()
  case $COMP_CWORD:${COMP_WORDS[1]} in
    1:-*) words=$options ;;
    1:*)
      words="prune completion help"
      compopt -o plusdirs 2>/dev/null ;; # bash 3 offers folders only when no command matches
    2:prune) [[ $cur == -* ]] && words="--help" ;;
    2:completion) words="bash zsh" ;;
    *:prune | *:completion | *:help) ;;
    *)
      case $prev:$cur in
        --name:* | --port:* | --port-mcp:* | =:* | *:=) ;;
        *:-*) words=$options ;;
        *) return ;; # no words, so bash offers folders
      esac ;;
  esac
  compopt +o dirnames 2>/dev/null # bash 3 does not have it
  COMPREPLY=($(compgen -W "$words" -- "$cur"))
}
complete -o dirnames -F _diffgrip diffgrip
