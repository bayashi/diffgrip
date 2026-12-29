package gitread

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func ReadDiff(ctx context.Context, dir string, scope Scope, p Pair) (*Diff, error) {
	c, err := Compare(ctx, dir, scope, p)
	if err != nil {
		return nil, err
	}
	return c.Diff(ctx, nil)
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func byPath(d *Diff) map[string]File {
	m := map[string]File{}
	for _, f := range d.Files {
		m[f.Path] = f
	}
	return m
}

func read(t *testing.T, dir string, s Scope) map[string]File {
	t.Helper()
	d, err := ReadDiff(context.Background(), dir, s, Pair{})
	if err != nil {
		t.Fatal(err)
	}
	return byPath(d)
}

func TestUncommitted(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	git(t, dir, "init", "-b", "main")
	write(t, dir, "edit.txt", "one\ntwo\nthree\n")
	write(t, dir, "gone file.txt", "bye\n")
	write(t, dir, "old name.txt", strings.Repeat("same line\n", 20))
	write(t, dir, "日本語 \"q\".txt", "a\n")
	write(t, dir, "bin", "a\x00b")
	write(t, dir, ".gitignore", "ignored\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "init")

	// "-- " and "++ " content must not be mistaken for file headers.
	write(t, dir, "edit.txt", "one\n++ b/fake\ndiff --git a/x b/x\nthree\n")
	write(t, dir, "日本語 \"q\".txt", "b\n")
	write(t, dir, "bin", "a\x00c")
	write(t, dir, "ignored", "x")
	write(t, dir, "new dir/new.txt", "hello\nworld")
	git(t, dir, "rm", "-q", "gone file.txt")
	git(t, dir, "mv", "old name.txt", "new name.txt")
	if err := os.Symlink("/etc/passwd", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}

	m := read(t, dir, Uncommitted)
	if len(m) != 7 {
		t.Errorf("got %d files: %v", len(m), m)
	}
	e := m["edit.txt"]
	if e.Status != "modified" || e.Additions != 2 || e.Deletions != 1 {
		t.Errorf("edit.txt: %+v", e)
	}
	if l := e.Hunks[0].Lines[2]; l.Kind != "add" || l.New != 2 || l.Text != "++ b/fake" {
		t.Errorf("line: %+v", l)
	}
	if f := m["gone file.txt"]; f.Status != "deleted" {
		t.Errorf("deleted: %+v", f)
	}
	if f := m["new name.txt"]; f.Status != "renamed" || f.OldPath != "old name.txt" {
		t.Errorf("renamed: %+v", f)
	}
	if f := m["日本語 \"q\".txt"]; f.Additions != 1 {
		t.Errorf("quoted path: %+v", f)
	}
	if !m["bin"].Binary {
		t.Error("bin must be binary")
	}
	if f := m["new dir/new.txt"]; f.Status != "added" || f.Additions != 2 {
		t.Errorf("untracked: %+v", f)
	}
	if f := m["link"]; f.Additions != 1 || f.Hunks[0].Lines[0].Text != "/etc/passwd" {
		t.Errorf("a symlink must show its target path, not follow it: %+v", f)
	}
}

func TestNoCommitsYet(t *testing.T) {
	t.Parallel()
	for _, format := range []string{"sha1", "sha256"} {
		dir := t.TempDir()
		git(t, dir, "init", "-b", "main", "--object-format="+format)
		write(t, dir, "staged.txt", "a\n")
		git(t, dir, "add", ".")
		write(t, dir, "new.txt", "b\n")
		if m := read(t, dir, Uncommitted); len(m) != 2 {
			t.Errorf("%s: got %v", format, m)
		}
		if s, err := ReadBranchState(context.Background(), dir, Pair{}); err != errNoCommits {
			t.Errorf("state: got %+v, err %v", s, err)
		}
		if _, err := ReadDiff(context.Background(), dir, Branched, Pair{}); err == nil {
			t.Errorf("%s: branch scope needs a commit", format)
		}
	}
}

func TestBranchStartsAtForkPoint(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	git(t, dir, "init", "-b", "main")
	write(t, dir, "a.txt", "a\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "init")
	git(t, dir, "switch", "-c", "feature")
	write(t, dir, "feature.txt", "f\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "feature")
	git(t, dir, "switch", "main")
	write(t, dir, "main-only.txt", "m\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "main")
	git(t, dir, "switch", "feature")
	write(t, dir, "uncommitted.txt", "u\n")
	m := read(t, dir, Branched)
	if _, ok := m["feature.txt"]; !ok || len(m) != 1 {
		t.Errorf("got %v", m)
	}
}

// A repository must not be able to run programs or be modified.
func TestReadOnly(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	git(t, dir, "init", "-b", "main")
	write(t, dir, "a.txt", "a\n")
	write(t, dir, ".gitattributes", "*.txt diff=evil\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "init")
	marker := filepath.Join(t.TempDir(), "ran")
	evil := filepath.Join(t.TempDir(), "evil.sh")
	if err := os.WriteFile(evil, []byte("#!/bin/sh\ntouch '"+marker+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"diff.external", "diff.evil.command", "diff.evil.textconv", "core.fsmonitor"} {
		git(t, dir, "config", key, evil)
	}
	write(t, dir, "a.txt", "b\n")
	index := filepath.Join(dir, ".git", "index")
	before, _ := os.ReadFile(index)
	if m := read(t, dir, Uncommitted); m["a.txt"].Additions != 1 {
		t.Errorf("got %+v", m)
	}
	if _, err := CountChanges(context.Background(), dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("a program from the repository's config ran")
	}
	if after, _ := os.ReadFile(index); string(before) != string(after) {
		t.Error("the index changed")
	}
	if _, err := run(context.Background(), dir, "commit", "-m", "x"); err == nil {
		t.Error("commit must be rejected")
	}
}

func TestCountChangesMatchesTheDiff(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	long := strings.Repeat("line\n", 20)
	for _, f := range []string{"edit", "gone", "staged gone", "old", "same"} {
		write(t, dir, f, f+"\n"+long)
	}
	git(t, dir, "add", ".")
	git(t, dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "x")
	write(t, dir, "edit", "changed\n"+long)
	write(t, dir, "new dir/a", "a\n")
	write(t, dir, "new dir/b", "b\n")
	write(t, dir, "brief", "x\n")
	git(t, dir, "add", "brief")
	git(t, dir, "rm", "-q", "staged gone")
	git(t, dir, "mv", "old", "renamed")
	for _, f := range []string{"gone", "brief"} {
		if err := os.Remove(filepath.Join(dir, f)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := CountChanges(context.Background(), dir)
	if want := (Changes{Deleted: 2, Modified: 1, Added: 2, Renamed: 1}); err != nil || got != want {
		t.Errorf("got %+v, want %+v, err %v", got, want, err)
	}
	var fromDiff Changes
	for _, f := range read(t, dir, Uncommitted) {
		switch f.Status {
		case "deleted":
			fromDiff.Deleted++
		case "modified":
			fromDiff.Modified++
		case "added":
			fromDiff.Added++
		case "renamed":
			fromDiff.Renamed++
		}
	}
	if fromDiff != got {
		t.Errorf("the diff has %+v, the count has %+v", fromDiff, got)
	}
}
