package gitread

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

const fetchLimit = 30 * time.Second

// Fetch is the only thing here that changes a repository or uses the network,
// so it is not part of run. The caller must have checked that the person turned
// it on: Git can start programs that the repository names, such as an SSH command.
func Fetch(ctx context.Context, dir string) error {
	ctx, cancel := context.WithTimeout(ctx, fetchLimit)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-c", "core.fsmonitor=false", "fetch", "--quiet", "--no-recurse-submodules", "--no-auto-gc")
	cmd.Dir = dir
	// Nobody sees a question for a password, so it must fail instead of waiting.
	cmd.Env = append(gitEnv(os.Environ()),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_ASKPASS=", // "" also stops core.askPass and SSH_ASKPASS
		"SSH_ASKPASS_REQUIRE=never",
		"GCM_INTERACTIVE=never",
		"LC_ALL=C",
	)
	detachTerminal(cmd)
	cmd.WaitDelay = 2 * time.Second // a program that Git started can keep stderr open
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	switch {
	case err == nil:
		return nil
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return errors.New("git fetch took too long, so it was stopped.") //nolint:staticcheck // shown to people
	}
	return errors.New("git fetch: " + cmp.Or(fetchReason(stderr.String()), err.Error()))
}

// A URL can have a password in it. Git leaves it out of its own messages, but
// the programs that it starts may not.
var urlUser = regexp.MustCompile(`://[^/\s]*@`)

func fetchReason(out string) string {
	out, _, _ = strings.Cut(strings.TrimSpace(out), "\n\n") // general advice follows
	return urlUser.ReplaceAllString(strings.Join(strings.Fields(out), " "), "://")
}
