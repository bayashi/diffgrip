package gitread

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// An empty or unknown name means the default: the default branch, and what is checked out.
type Pair struct{ Into, From string }

type Commit struct {
	ID      string    `json:"id"`
	Subject string    `json:"subject"`
	Author  string    `json:"author"`
	Date    time.Time `json:"date"`
	Changes Changes   `json:"changes"` // all zero for a merge
}

type BranchState struct {
	Into    string   `json:"into"` // "" when there is no default branch
	From    string   `json:"from"`
	Current string   `json:"current"`          // what is checked out
	GitHub  string   `json:"gitHub,omitempty"` // the page that compares the two there
	Count   int      `json:"count"`
	Commits []Commit `json:"commits"` // newest first, at most maxCommits
}

const maxCommits = 100

// CompareError means that the repository is fine but has no two branches to
// compare. The message is shown to people.
type CompareError string

func (e CompareError) Error() string { return string(e) }

const (
	errNoCommits CompareError = "This repository has no commits yet."
	errNoDefault CompareError = "Could not find a default branch (origin/HEAD, main or master)."
)

type side struct{ name, commit string }

// The error is errNoDefault when only Into is missing.
func sides(ctx context.Context, dir string, p Pair) (into, from side, err error) {
	head, ok := commitOf(ctx, dir, "HEAD")
	if !ok {
		return into, from, errNoCommits
	}
	if c, ok := branchCommit(ctx, dir, p.From); ok {
		from = side{p.From, c}
	} else {
		if from.name, err = Branch(ctx, dir); err != nil {
			return into, from, err
		}
		from.commit = head
	}
	if c, ok := branchCommit(ctx, dir, p.Into); ok {
		return side{p.Into, c}, from, nil
	}
	into.name, into.commit, err = defaultBranch(ctx, dir)
	return into, from, err
}

func HasBranch(ctx context.Context, dir, name string) bool {
	_, ok := branchCommit(ctx, dir, name)
	return ok
}

// branchCommit accepts branch names only, not other revision syntax.
func branchCommit(ctx context.Context, dir, name string) (string, bool) {
	if name == "" || strings.ContainsAny(name, "~^:?*[\\ ") || strings.Contains(name, "..") || strings.Contains(name, "@{") {
		return "", false
	}
	for _, prefix := range []string{"refs/heads/", "refs/remotes/"} {
		if c, ok := commitOf(ctx, dir, prefix+name); ok {
			return c, true
		}
	}
	return "", false
}

func ReadBranchState(ctx context.Context, dir string, p Pair) (*BranchState, error) {
	into, from, err := sides(ctx, dir, p)
	if err != nil && !errors.Is(err, errNoDefault) {
		return nil, err
	}
	s := &BranchState{Into: into.name, From: from.name, Commits: []Commit{}}
	if s.Current, err = Branch(ctx, dir); err != nil || into.commit == "" {
		return s, err
	}
	s.GitHub = gitHubURL(ctx, dir, into.name, from.name)
	span := into.commit + ".." + from.commit
	out, err := run(ctx, dir, "rev-list", "--count", span, "--")
	if err != nil {
		return nil, err
	}
	if s.Count, err = strconv.Atoi(strings.TrimSpace(out)); err != nil {
		return nil, err
	}
	s.Commits, err = commits(ctx, dir, span)
	return s, err
}

func commits(ctx context.Context, dir, span string) ([]Commit, error) {
	// --no-show-signature: the repository's config could make Git run a program.
	out, err := run(ctx, dir, "log", "--max-count="+strconv.Itoa(maxCommits), "--no-show-signature", "--no-color", "--no-ext-diff",
		"--encoding=UTF-8", "--format=%H%x00%s%x00%an%x00%aI", "--root", "--name-status", "--find-renames", span, "--")
	if err != nil {
		return nil, err
	}
	list := []Commit{}
	for _, line := range strings.Split(out, "\n") {
		if f := strings.Split(line, "\x00"); len(f) == 4 {
			date, _ := time.Parse(time.RFC3339, f[3])
			list = append(list, Commit{ID: f[0], Subject: strings.ToValidUTF8(f[1], "\uFFFD"), Author: strings.ToValidUTF8(f[2], "\uFFFD"), Date: date})
			continue
		}
		if line == "" || len(list) == 0 {
			continue
		}
		c := &list[len(list)-1].Changes
		switch line[0] { // "M<tab>path". Git quotes line breaks in paths
		case 'A':
			c.Added++
		case 'D':
			c.Deleted++
		case 'R', 'C':
			c.Renamed++
		default:
			c.Modified++
		}
	}
	return list, nil
}

func Branches(ctx context.Context, dir string) ([]string, error) {
	out, err := run(ctx, dir, "for-each-ref", "--sort=-committerdate", "--format=%(refname)%00%(symref)", "refs/heads", "refs/remotes")
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, line := range strings.Split(out, "\n") {
		ref, target, ok := strings.Cut(line, "\x00")
		if !ok || target != "" { // origin/HEAD only points at another branch
			continue
		}
		names = append(names, strings.TrimPrefix(strings.TrimPrefix(ref, "refs/heads/"), "refs/remotes/"))
	}
	return names, nil
}

func listTree(ctx context.Context, dir, commit string) ([]string, error) {
	out, err := run(ctx, dir, "ls-tree", "-r", "-z", "--name-only", "--full-tree", commit)
	if err != nil || out == "" {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00"), nil
}

func branchRevs(ctx context.Context, dir string, p Pair) ([]string, error) {
	into, from, err := sides(ctx, dir, p)
	if err != nil {
		return nil, err
	}
	out, err := run(ctx, dir, "merge-base", into.commit, from.commit)
	if err != nil {
		return nil, CompareError(fmt.Sprintf("%s and %s have no common commit.", into.name, from.name))
	}
	return []string{strings.TrimSpace(out), from.commit}, nil
}

// For uncommitted changes the commit is the one they are based on. Both can be empty.
func Origin(ctx context.Context, dir string, scope Scope, p Pair) (branch, commit string, err error) {
	if !scope.Valid() {
		return "", "", ErrScope
	}
	if scope == Uncommitted {
		commit, ok := commitOf(ctx, dir, "HEAD")
		if !ok {
			return "", "", nil
		}
		branch, err = Branch(ctx, dir)
		return branch, commit, err
	}
	_, from, err := sides(ctx, dir, p)
	if err != nil && !errors.Is(err, errNoDefault) {
		return "", "", err
	}
	id, ok := scope.commit()
	if !ok {
		return from.name, from.commit, nil
	}
	if _, err := run(ctx, dir, "merge-base", "--is-ancestor", id, from.commit); err != nil {
		return "", id, nil // not on this branch
	}
	return from.name, id, nil
}
