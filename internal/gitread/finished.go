package gitread

import (
	"context"
	"strings"
)

// Finished tells which of these branches are done: "merged" when the default
// branch has all their commits, or "gone" when the branch is deleted here. It
// leaves out branches that are still in use, and those that it is not sure of.
func Finished(ctx context.Context, dir string, names []string) (map[string]string, error) {
	out, err := run(ctx, dir, "for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes")
	if err != nil {
		return nil, err
	}
	refs := map[string]bool{}
	for _, ref := range strings.Fields(out) {
		refs[ref] = true
	}
	current, err := Branch(ctx, dir)
	if err != nil {
		return nil, err
	}
	// The default branch here can be ahead of the one on the remote.
	var targets []string
	def := ""
	if name, _, err := defaultBranch(ctx, dir); err == nil {
		def = strings.TrimPrefix(name, "origin/")
		for _, ref := range []string{"refs/remotes/origin/" + def, "refs/heads/" + def} {
			if refs[ref] {
				targets = append(targets, ref)
			}
		}
	}
	done := map[string]string{}
	for _, name := range names {
		ref := "refs/heads/" + name
		if !refs[ref] {
			ref = "refs/remotes/" + name
		}
		switch {
		case name == "" || name == current || name == def || name == "origin/"+def:
		case !refs[ref]:
			done[name] = "gone"
		default:
			for _, target := range targets {
				if merged(ctx, dir, ref, target) {
					done[name] = "merged"
				}
			}
		}
	}
	return done, ctx.Err()
}

// Merged tells whether into has the changes of from. It is false when that is
// not sure, as with merged.
func Merged(ctx context.Context, dir string, p Pair) (bool, error) {
	into, from, err := sides(ctx, dir, p)
	if err != nil {
		return false, err
	}
	done := merged(ctx, dir, from.commit, into.commit)
	return done, ctx.Err()
}

// merged is false when it cannot tell. That includes a branch without commits
// of its own, because it looks the same as one that was just created.
func merged(ctx context.Context, dir, ref, target string) bool {
	if _, err := run(ctx, dir, "merge-base", "--is-ancestor", ref, target); err == nil {
		tip, ok := commitOf(ctx, dir, ref)
		line, err := run(ctx, dir, "rev-list", "--first-parent", target)
		return ok && err == nil && !strings.Contains(line, tip)
	}
	// A rebase, or a squash of one commit, makes new commits with the same changes.
	n, err := run(ctx, dir, "rev-list", "--count", "--cherry-pick", "--right-only", target+"..."+ref)
	return err == nil && strings.TrimSpace(n) == "0"
}
