package gitread

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// allowed lists the only Git subcommands diffgrip may run. All of them are
// used in read-only forms.
var allowed = map[string]bool{
	"cat-file":     true,
	"check-ignore": true,
	"diff":         true,
	"for-each-ref": true,
	"log":          true,
	"ls-files":     true,
	"ls-tree":      true,
	"merge-base":   true,
	"remote":       true,
	"rev-list":     true,
	"rev-parse":    true,
	"status":       true,
}

func run(ctx context.Context, dir string, args ...string) (string, error) {
	if len(args) == 0 || !allowed[args[0]] {
		return "", fmt.Errorf("git subcommand is not allowed: %v", args)
	}
	full := append([]string{
		"-c", "core.fsmonitor=false", // a repository may point this at a program
		"-c", "core.quotePath=false",
	}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Dir = dir
	cmd.Env = append(gitEnv(os.Environ()),
		"GIT_OPTIONAL_LOCKS=0", // do not refresh the index on disk
		"GIT_LITERAL_PATHSPECS=1",
		"GIT_NO_LAZY_FETCH=1",
		"GIT_TERMINAL_PROMPT=0",
		"LC_ALL=C",
	)
	if args[0] == "check-ignore" { // it fails with this setting
		cmd.Env = append(cmd.Env, "GIT_LITERAL_PATHSPECS=0")
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", args[0], msg)
	}
	return stdout.String(), nil
}

// gitEnv drops variables that would point Git at another repository or change
// diff output, such as those set when diffgrip is started from a Git hook.
func gitEnv(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		key, _, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(key) {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_PREFIX",
			"GIT_OBJECT_DIRECTORY", "GIT_COMMON_DIR", "GIT_NAMESPACE",
			"GIT_EXTERNAL_DIFF", "GIT_DIFF_OPTS":
			continue
		}
		out = append(out, kv)
	}
	return out
}

var errNotRepo = errors.New("This folder is not a Git repository.")

func Root(ctx context.Context, dir string) (string, error) {
	out, err := run(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		if strings.Contains(err.Error(), "not a git repository") {
			return "", errNotRepo
		}
		return "", err
	}
	root := strings.TrimRight(out, "\r\n")
	if root == "" {
		return "", errors.New("not a Git work tree")
	}
	return filepath.Clean(filepath.FromSlash(root)), nil
}

// Without a branch this is a short commit ID.
func Branch(ctx context.Context, dir string) (string, error) {
	out, err := run(ctx, dir, "rev-parse", "--symbolic-full-name", "HEAD")
	if err != nil {
		if !hasHead(ctx, dir) {
			return "(no commits)", nil
		}
		return "", err
	}
	name := strings.TrimSpace(out)
	if b, ok := strings.CutPrefix(name, "refs/heads/"); ok {
		return b, nil
	}
	out, err = run(ctx, dir, "rev-parse", "--short", "HEAD")
	return strings.TrimSpace(out), err
}

// This is "" before the first commit.
func Head(ctx context.Context, dir string) string {
	id, _ := commitOf(ctx, dir, "HEAD")
	return id
}

type Changes struct {
	Modified int `json:"modified"`
	Added    int `json:"added"`
	Deleted  int `json:"deleted"`
	Renamed  int `json:"renamed"`
}

func CountChanges(ctx context.Context, dir string) (Changes, error) {
	var c Changes
	out, err := run(ctx, dir, "status", "--porcelain", "-z", "--renames", "--untracked-files=all")
	if err != nil {
		return c, err
	}
	entries := strings.Split(out, "\x00")
	for i := 0; i < len(entries); i++ {
		if len(entries[i]) < 3 {
			continue
		}
		index, tree := entries[i][0], entries[i][1]
		renamed := index == 'R' || index == 'C' || tree == 'R' || tree == 'C'
		if renamed {
			i++ // the old path follows
		}
		switch {
		case index == 'A' && tree == 'D': // added, then deleted: same as HEAD
		case index == 'D' || tree == 'D':
			c.Deleted++
		case renamed:
			c.Renamed++
		case index == 'A' || index == '?' || tree == 'A': // tree is A after "git add -N"
			c.Added++
		default:
			c.Modified++
		}
	}
	return c, nil
}

func hasHead(ctx context.Context, dir string) bool {
	_, err := run(ctx, dir, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	return err == nil
}

func commitOf(ctx context.Context, dir, ref string) (string, bool) {
	out, err := run(ctx, dir, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	return strings.TrimSpace(out), err == nil
}
