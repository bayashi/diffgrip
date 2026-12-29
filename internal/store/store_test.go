package store

import (
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
)

func newStore(t *testing.T) *Store {
	return &Store{ConfigDir: t.TempDir(), DataDir: t.TempDir()}
}

func add(t *testing.T, s *Store, name string, repos ...string) string {
	t.Helper()
	id, err := s.AddSession(Session{Name: name, Repos: repos})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestConcurrentCommentsAreAllKept(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	var wg sync.WaitGroup
	for range 30 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.AddComment("s", "/r", Comment{Body: "x"}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	cs, err := s.Comments("s", "/r")
	if err != nil || len(cs) != 30 {
		t.Fatalf("got %d comments, err %v", len(cs), err)
	}
}

func TestAddRepoKeepsOtherSettings(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	if err := os.WriteFile(s.ConfigPath(), []byte(`{"theme":"dark","sessions":[{"name":"a","repos":["/x"],"note":"n"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, r := range []string{"/y", "/y"} {
		if err := s.AddRepo(RepoID("a"), r); err != nil {
			t.Fatal(err)
		}
	}
	p, err := s.Sessions()
	if err != nil || len(p) != 1 || strings.Join(p[0].Repos, ",") != "/x,/y" {
		t.Errorf("got %v, err %v", p, err)
	}
	data, _ := os.ReadFile(s.ConfigPath())
	if !strings.Contains(string(data), `"theme": "dark"`) || !strings.Contains(string(data), `"note": "n"`) {
		t.Errorf("settings were lost: %s", data)
	}
}

func TestBrokenJSONIsReportedAndKept(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	if err := os.WriteFile(s.ConfigPath(), []byte(`{oops`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.AddRepo("a", "/x"); err == nil || !strings.Contains(err.Error(), "config.json") {
		t.Errorf("got %v", err)
	}
	if data, _ := os.ReadFile(s.ConfigPath()); string(data) != "{oops" {
		t.Errorf("file was overwritten: %s", data)
	}
}

func TestEditSessions(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	a := add(t, s, "a")
	_, again := s.AddSession(Session{Name: "a"})
	steps := []struct {
		name string
		err  error
		want error
	}{
		{"create again", again, ErrSessionExists},
		{"blank name", s.RenameSession(a, ""), ErrSessionName},
		{"add", s.AddRepo(a, "/x"), nil},
		{"rename", s.RenameSession(a, "b"), nil},
		{"names are not IDs", s.RenameSession("b", "c"), ErrSessionMissing},
		{"add second", s.AddRepo(a, "/y"), nil},
		{"remove repo", s.RemoveRepo(a, "/x"), nil},
	}
	later := add(t, s, "a")
	steps = append(steps, steps[0])
	steps[len(steps)-1].name, steps[len(steps)-1].err = "rename to a used name", s.RenameSession(a, "a")
	for _, st := range steps {
		if st.err != st.want {
			t.Errorf("%s: got %v, want %v", st.name, st.err, st.want)
		}
	}
	p, err := s.Sessions()
	if err != nil || len(p) != 2 || p[0].Name != "b" || p[0].ID != a || strings.Join(p[0].Repos, ",") != "/y" || p[1].ID != later || len(p[1].Repos) != 0 {
		t.Errorf("got %v, err %v", p, err)
	}
	if err := s.RemoveSession(later); err != nil {
		t.Error(err)
	}
	if p, _ = s.Sessions(); len(p) != 1 {
		t.Errorf("got %v", p)
	}
}

func TestSessionsShareNothing(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	a, b := add(t, s, "a", "/x"), add(t, s, "b", "/x")
	_, err := s.AddComment(a, "/x", Comment{Body: "x"})
	if err := errors.Join(err, s.SetViewed(a, "/x", "branch", "f", "1"), s.SetView(a, "/x", func(v *View) { v.Folders["docs"] = true })); err != nil {
		t.Fatal(err)
	}
	check := func(session string, want int) {
		t.Helper()
		c, err1 := s.Comments(session, "/x")
		v, err2 := s.Viewed(session, "/x")
		m, err3 := s.Views(session)
		if err := errors.Join(err1, err2, err3); err != nil || len(c) != want || len(v) != want || len(m["/x"].Folders) != want {
			t.Errorf("%s: got %v %v %v, err %v", session, c, v, m, err)
		}
	}
	check(a, 1)
	check(b, 0)
	if err := s.RenameSession(a, "c"); err != nil {
		t.Fatal(err)
	}
	check(a, 1)
	if err := s.RemoveSession(a); err != nil {
		t.Fatal(err)
	}
	check(add(t, s, "c", "/x"), 0)
	r, err := s.RemovedSessions()
	if err != nil || len(r) != 1 || r[0].ID != a || r[0].Name != "c" || len(r[0].Comments) != 1 {
		t.Errorf("removed: got %v, err %v", r, err)
	}
	if err := errors.Join(s.DeleteRemoved(a), s.DeleteRemoved(b)); err != nil {
		t.Fatal(err)
	}
	if r, err = s.RemovedSessions(); err != nil || len(r) != 0 {
		t.Errorf("deleted: got %v, err %v", r, err)
	}
}

func TestMoveSession(t *testing.T) {
	t.Parallel()
	s := newStore(t)
	ids := map[string]string{"nope": "nope"}
	for _, n := range []string{"a", "b", "c"} {
		ids[n] = add(t, s, n, "/"+n)
	}
	for _, step := range []struct {
		name, before string
		err          error
		want         string
	}{
		{"c", "a", nil, "c,a,b"},
		{"c", "b", nil, "a,c,b"},
		{"a", "", nil, "c,b,a"},
		{"b", "b", nil, "c,b,a"},
		{"b", "nope", ErrSessionMissing, "c,b,a"},
		{"nope", "", ErrSessionMissing, "c,b,a"},
	} {
		if err := s.MoveSession(ids[step.name], ids[step.before]); err != step.err {
			t.Errorf("%+v: got %v", step, err)
		}
		ps, _ := s.Sessions()
		var names []string
		for _, p := range ps {
			if names = append(names, p.Name); len(p.Repos) != 1 || p.Repos[0] != "/"+p.Name {
				t.Errorf("%+v: %s has %v", step, p.Name, p.Repos)
			}
		}
		if got := strings.Join(names, ","); got != step.want {
			t.Errorf("%+v: got %s", step, got)
		}
	}
}
