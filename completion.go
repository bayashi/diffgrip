package main

import (
	"embed"
	"fmt"
	"os"
	"slices"
)

//go:embed completion
var completions embed.FS

const completionUsage = `Print a script that completes diffgrip commands with the Tab key.

Usage:
  diffgrip completion bash|zsh

bash: add this line to ~/.bashrc
  source <(diffgrip completion bash)

zsh: add this line to ~/.zshrc, after compinit
  source <(diffgrip completion zsh)
`

func completion(args []string) error {
	if len(args) == 0 || slices.Contains([]string{"-h", "-help", "--help"}, args[0]) {
		fmt.Print(completionUsage)
		return nil
	}
	if len(args) > 1 {
		return fmt.Errorf("unexpected argument %q (see diffgrip completion --help)", args[1])
	}
	if args[0] != "bash" && args[0] != "zsh" {
		return fmt.Errorf("no completion for %q (use bash or zsh)", args[0])
	}
	script, err := completions.ReadFile("completion/diffgrip." + args[0])
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(script)
	return err
}
