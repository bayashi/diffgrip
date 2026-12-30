package gitread

import (
	"context"
	"maps"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestBranchPair(t *testing.T) {
	t.Parallel()
	ctx, dir := context.Background(), t.TempDir()
	commit := func(file, msg string) {
		write(t, dir, file, file+"\n")
		git(t, dir, "add", ".")
		git(t, dir, "commit", "-m", msg)
	}
	git(t, dir, "init", "-b", "main")
	commit("a", "init")
	git(t, dir, "switch", "-c", "develop")
	commit("dev", "develop work")
	git(t, dir, "switch", "-c", "feature/x")
	commit("one", "First 日本語\n\nbody")
	commit("two", "Second")
	git(t, dir, "switch", "-c", "other", "main")
	commit("other", "Other")
	// showSignature would make "git log" run this program.
	git(t, dir, "config", "log.showSignature", "true")
	git(t, dir, "config", "gpg.program", "/nonexistent")

	for _, c := range []struct {
		pair              Pair
		into, from, files string
		subjects          string
	}{
		{Pair{}, "main", "other", "other", "Other"},
		{Pair{From: "feature/x"}, "main", "feature/x", "dev,one,two", "Second|First 日本語|develop work"},
		{Pair{Into: "develop", From: "feature/x"}, "develop", "feature/x", "one,two", "Second|First 日本語"},
		{Pair{Into: "gone", From: "--all"}, "main", "other", "other", "Other"},
		{Pair{From: "feature/x~1"}, "main", "other", "other", "Other"},
	} {
		s, err := ReadBranchState(ctx, dir, c.pair)
		if err != nil {
			t.Fatal(err)
		}
		var subjects []string
		for _, k := range s.Commits {
			subjects = append(subjects, k.Subject)
			if k.ID == "" || k.Author != "t" || k.Date.IsZero() {
				t.Errorf("commit: %+v", k)
			}
		}
		if s.Into != c.into || s.From != c.from || s.Current != "other" || strings.Join(subjects, "|") != c.subjects || s.Count != len(subjects) {
			t.Errorf("%+v: got %+v", c.pair, s)
		}
		d, err := ReadDiff(ctx, dir, Branched, c.pair)
		if err != nil {
			t.Fatal(err)
		}
		var files []string
		for _, f := range d.Files {
			files = append(files, f.Path)
		}
		if strings.Join(files, ",") != c.files {
			t.Errorf("%+v: got files %v", c.pair, files)
		}
	}
	if all, err := ListFiles(ctx, dir, Branched, Pair{From: "develop"}); err != nil || strings.Join(all, ",") != "a,dev" {
		t.Errorf("files: %v, err %v", all, err)
	}
	names, err := Branches(ctx, dir)
	slices.Sort(names)
	if err != nil || strings.Join(names, ",") != "develop,feature/x,main,other" {
		t.Errorf("branches: %v, err %v", names, err)
	}
}

func TestBranchStateWithoutDefault(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	git(t, dir, "init", "-b", "trunk")
	git(t, dir, "commit", "--allow-empty", "-m", "x")
	s, err := ReadBranchState(context.Background(), dir, Pair{})
	if err != nil || s.Into != "" || s.From != "trunk" || s.Count != 0 {
		t.Errorf("got %+v, err %v", s, err)
	}
	if out, err := exec.Command("git", "-C", dir, "status", "--short").Output(); err != nil || len(out) != 0 {
		t.Errorf("status: %s, err %v", out, err)
	}
}

func TestCommitChanges(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	git(t, dir, "init", "-b", "main")
	write(t, dir, "keep", "1\n")
	write(t, dir, "gone", "gone\n")
	write(t, dir, "old", "a long enough line to be found again\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "init")
	git(t, dir, "switch", "-c", "feature")
	write(t, dir, "keep", "2\n")
	write(t, dir, "new\nMline", "n\n")
	write(t, dir, "日本", "n\n")
	git(t, dir, "rm", "-q", "gone")
	git(t, dir, "mv", "old", "moved")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "all")
	git(t, dir, "commit", "--allow-empty", "-m", "nothing")
	git(t, dir, "switch", "main")
	git(t, dir, "commit", "--allow-empty", "-m", "on main")
	git(t, dir, "switch", "feature")
	git(t, dir, "merge", "--no-ff", "-m", "merge main", "main")
	for _, kv := range [][2]string{{"color.ui", "always"}, {"diff.renames", "false"}, {"log.showSignature", "true"}} {
		git(t, dir, "config", kv[0], kv[1])
	}
	s, err := ReadBranchState(context.Background(), dir, Pair{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Changes{}
	for _, c := range s.Commits {
		got[c.Subject] = c.Changes
	}
	want := map[string]Changes{"merge main": {}, "nothing": {}, "all": {Modified: 1, Added: 2, Deleted: 1, Renamed: 1}}
	if !maps.Equal(got, want) || s.Count != 3 {
		t.Errorf("got %+v, count %d", got, s.Count)
	}
}

func TestCommitScope(t *testing.T) {
	t.Parallel()
	ctx, dir := context.Background(), t.TempDir()
	git(t, dir, "init", "-b", "main")
	hash := func() Scope {
		id, _ := commitOf(ctx, dir, "HEAD")
		return Scope(commitScope + id)
	}
	write(t, dir, "a", "1\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "root")
	root := hash()
	write(t, dir, "a", "2\n")
	write(t, dir, "b", "b\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "second")
	second := hash()
	write(t, dir, "later", "x\n")

	for _, c := range []struct {
		scope      Scope
		files, all string
	}{{root, "a added", "a"}, {second, "a modified,b added", "a,b"}} {
		d, err := ReadDiff(ctx, dir, c.scope, Pair{})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range d.Files {
			got = append(got, f.Path+" "+f.Status)
		}
		all, err := ListFiles(ctx, dir, c.scope, Pair{})
		if strings.Join(got, ",") != c.files || strings.Join(all, ",") != c.all || err != nil {
			t.Errorf("%s: got %v, all %v, err %v", c.scope, got, all, err)
		}
	}
	for _, bad := range []Scope{"commit:", "commit:HEAD", "commit:--all", second[:20], second + "~1", "x"} {
		if _, err := ReadDiff(ctx, dir, bad, Pair{}); err != ErrScope || bad.Valid() {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if _, err := ReadDiff(ctx, dir, Scope(commitScope+strings.Repeat("1", 40)), Pair{}); err == nil {
		t.Error("an unknown commit must fail")
	}
}

func TestMerged(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	commit := func(names ...string) {
		for _, name := range names {
			write(t, dir, name, name+"\n")
			git(t, dir, "add", ".")
			git(t, dir, "commit", "-m", name)
		}
	}
	git(t, dir, "init", "-b", "main")
	commit("init")
	for branch, files := range map[string][]string{
		"merge": {"m1", "m2"}, "rebase": {"r1", "r2"}, "squash": {"s1"}, "squash2": {"t1", "t2"}, "open": {"o1"},
	} {
		git(t, dir, "switch", "-c", branch, "main")
		commit(files...)
	}
	git(t, dir, "switch", "main")
	git(t, dir, "merge", "--no-ff", "-m", "merge", "merge")
	git(t, dir, "cherry-pick", "rebase~1", "rebase")
	for _, branch := range []string{"squash", "squash2"} {
		git(t, dir, "merge", "--squash", branch)
		git(t, dir, "commit", "-m", branch)
	}
	git(t, dir, "branch", "fresh")
	for from, want := range map[string]bool{
		"merge": true, "rebase": true, "squash": true, "open": false, "main": false,
		"squash2": false, "fresh": false, // these cannot be told apart from branches that are not merged
	} {
		if got, err := Merged(context.Background(), dir, Pair{Into: "main", From: from}); err != nil || got != want {
			t.Errorf("%s: got %v, want %v, err %v", from, got, want, err)
		}
	}
}
