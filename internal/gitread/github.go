package gitread

import (
	"context"
	"net/url"
	"regexp"
	"strings"
)

// The ways to write a GitHub repository as a remote.
var gitHubRemote = regexp.MustCompile(`^(?:https?://(?:[^/@]*@)?github\.com/|ssh://(?:[^/@]*@)?(?:ssh\.)?github\.com(?::\d+)?/|(?:[^/@:]*@)?github\.com:/?)([\w.-]+)/([\w.-]+?)(?:\.git)?/?$`)

type gitHubRepo struct{ owner, name string }

// gitHubRemotes gives the remotes that are on GitHub, by name.
//
// The URL of a remote can have a password in it. After a clone with an access
// token, as in https://user:TOKEN@github.com/owner/repo.git, Git keeps that URL
// in .git/config and "git remote -v" prints it as it is. So the output stays in
// this function, and only the owner and the name of the repository leave it. Do
// not return, log or put in an error the output or a URL from it.
func gitHubRemotes(ctx context.Context, dir string) map[string]gitHubRepo {
	out, err := run(ctx, dir, "remote", "-v")
	if err != nil {
		return nil
	}
	remotes := map[string]gitHubRepo{}
	for _, line := range strings.Split(out, "\n") {
		name, rest, _ := strings.Cut(line, "\t")
		if m := gitHubRemote.FindStringSubmatch(strings.TrimSuffix(rest, " (push)")); m != nil {
			remotes[name] = gitHubRepo{m[1], m[2]}
		}
	}
	return remotes
}

// gitHubURL is the page that compares the two branches on GitHub. It is "" when
// one of them was not pushed there, as far as the last fetch or push knows.
func gitHubURL(ctx context.Context, dir, into, from string) string {
	remotes := gitHubRemotes(ctx, dir)
	if len(remotes) == 0 {
		return ""
	}
	intoRepo, intoBranch, ok := pushed(ctx, dir, remotes, into)
	if !ok {
		return ""
	}
	fromRepo, fromBranch, ok := pushed(ctx, dir, remotes, from)
	if !ok || fromRepo == intoRepo && fromBranch == intoBranch {
		return ""
	}
	head := escapeBranch(fromBranch)
	if fromRepo != intoRepo { // a fork
		head = fromRepo.owner + ":" + fromRepo.name + ":" + head
	}
	return "https://github.com/" + intoRepo.owner + "/" + intoRepo.name + "/compare/" + escapeBranch(intoBranch) + "..." + head
}

// pushed finds where a branch is on GitHub.
func pushed(ctx context.Context, dir string, remotes map[string]gitHubRepo, name string) (repo gitHubRepo, branch string, ok bool) {
	var refs []string
	if _, local := commitOf(ctx, dir, "refs/heads/"+name); local {
		out, err := run(ctx, dir, "for-each-ref", "--format=%(push)%00%(upstream)", "refs/heads/"+name)
		if err != nil {
			return repo, "", false
		}
		push, upstream, _ := strings.Cut(strings.TrimSpace(out), "\x00")
		refs = append(refs, push)
		// A new branch often has the branch that it was started from as its upstream.
		if strings.HasSuffix(upstream, "/"+name) {
			refs = append(refs, upstream)
		}
		refs = append(refs, "refs/remotes/origin/"+name)
	} else {
		refs = []string{"refs/remotes/" + name}
	}
	for _, ref := range refs {
		short, isRemote := strings.CutPrefix(ref, "refs/remotes/")
		if !isRemote {
			continue
		}
		for remote, r := range remotes {
			b, found := strings.CutPrefix(short, remote+"/")
			if !found {
				continue
			}
			if _, exists := commitOf(ctx, dir, ref); exists {
				return r, b, true
			}
		}
	}
	return repo, "", false
}

func escapeBranch(name string) string {
	return strings.ReplaceAll(url.PathEscape(name), "%2F", "/")
}
