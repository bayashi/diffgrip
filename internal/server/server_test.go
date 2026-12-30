package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bayashi/diffgrip/internal/store"
)

func setup(t *testing.T) (http.Handler, string) {
	t.Helper()
	root := t.TempDir()
	if out, err := exec.Command("git", "-C", root, "init", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\ntwo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	st := &store.Store{ConfigDir: t.TempDir(), DataDir: t.TempDir()}
	if _, err := st.AddSession(store.Session{Name: "p", Repos: []string{root}}); err != nil {
		t.Fatal(err)
	}
	s := &Server{Store: st, Assets: fstest.MapFS{}}
	sessions, err := st.Sessions()
	if err != nil {
		t.Fatal(err)
	}
	return s.Handler(), "/api/repos/" + sessions[0].RepoID(root)
}

func call(h http.Handler, method, url, body string, edit ...func(*http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://127.0.0.1:4977"+url, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	for _, e := range edit {
		e(r)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestGuard(t *testing.T) {
	h, _ := setup(t)
	for name, tc := range map[string]struct {
		method string
		edit   func(*http.Request)
		want   int
	}{
		"local":          {"GET", func(*http.Request) {}, 200},
		"rebound host":   {"GET", func(r *http.Request) { r.Host = "evil.example:4977" }, 403},
		"other origin":   {"POST", func(r *http.Request) { r.Header.Set("Origin", "http://evil.example") }, 403},
		"other port":     {"GET", func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:1") }, 403},
		"image or link":  {"GET", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, 403},
		"other local":    {"GET", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") }, 403},
		"own page":       {"GET", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-origin") }, 200},
		"typed address":  {"GET", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "none") }, 200},
		"form-like body": {"POST", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415},
	} {
		if w := call(h, tc.method, "/api/sessions", "", tc.edit); w.Code != tc.want {
			t.Errorf("%s: got %d, want %d", name, w.Code, tc.want)
		}
	}
}

func TestCommentFlow(t *testing.T) {
	h, repo := setup(t)
	w := call(h, "POST", repo+"/comments", `{"path":"a.txt","side":"new","startLine":2,"code":["two"],"body":"Why two?"}`)
	if w.Code != 201 {
		t.Fatalf("add: %d %s", w.Code, w.Body)
	}
	var c store.Comment
	json.Unmarshal(w.Body.Bytes(), &c)

	type diff struct {
		Files []struct {
			Hash   string
			Viewed bool
		}
		Comments []struct {
			Line   int
			Status string
		}
	}
	get := func() (d diff) {
		w := call(h, "GET", repo+"/diff?scope=uncommitted", "")
		if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil || len(d.Files) != 1 || len(d.Comments) != 1 {
			t.Fatalf("diff: %s", w.Body)
		}
		return d
	}
	d := get()
	if d.Comments[0].Line != 2 || d.Files[0].Viewed {
		t.Errorf("got %+v", d)
	}
	call(h, "PUT", repo+"/viewed", `{"scope":"uncommitted","path":"a.txt","hash":"`+d.Files[0].Hash+`"}`)
	if w := call(h, "PATCH", repo+"/comments/"+c.ID, `{"status":"resolved"}`); w.Code != 200 {
		t.Errorf("resolve: %s", w.Body)
	}
	if d = get(); !d.Files[0].Viewed || d.Comments[0].Status != "resolved" {
		t.Errorf("got %+v", d)
	}
	for url, body := range map[string]string{
		repo + "/comments":              `{"path":"../x","side":"new","startLine":1,"code":["a"],"body":"b"}`,
		"/api/repos/unknown-1/comments": `{}`,
	} {
		if w := call(h, "POST", url, body); w.Code < 400 {
			t.Errorf("%s must fail, got %d", url, w.Code)
		}
	}
}

func TestTreeFiles(t *testing.T) {
	h, repo := setup(t)
	if w := call(h, "GET", repo+"/files?scope=uncommitted&all=1", ""); strings.TrimSpace(w.Body.String()) != `[{"path":"a.txt","status":"added"}]` {
		t.Errorf("got %s", w.Body)
	}
	if w := call(h, "GET", repo+"/files?scope=nope", ""); w.Code != 400 {
		t.Errorf("got %d", w.Code)
	}
}

func TestSettings(t *testing.T) {
	h, repo := setup(t)
	get := func() string { return strings.TrimSpace(call(h, "GET", "/api/settings", "").Body.String()) }
	if got := get(); got != `{"sidebarWidth":350,"branchSort":"recent","session":"","theme":"system","fontSize":14,"ignoreSpace":false,"diffView":"unified","stickyHeader":true,"markUnseen":true,"showSpaces":false,"allFiles":false,"editBinary":false,"tabAction":"left","commitRows":5,"fetchOnReload":false}` {
		t.Errorf("defaults: %s", got)
	}
	call(h, "PUT", "/api/settings", `{"sidebarWidth":9999,"branchSort":"name","session":""}`)
	call(h, "PATCH", repo+"/view", `{"allFiles":true}`)
	if got := get(); got != `{"sidebarWidth":800,"branchSort":"name","session":"","theme":"system","fontSize":14,"ignoreSpace":false,"diffView":"unified","stickyHeader":true,"markUnseen":true,"showSpaces":false,"allFiles":false,"editBinary":false,"tabAction":"left","commitRows":5,"fetchOnReload":false}` {
		t.Errorf("saved: %s", got)
	}
	if w := call(h, "GET", "/api/sessions", ""); !strings.Contains(w.Body.String(), `"name":"p"`) {
		t.Errorf("settings must keep sessions: %s", w.Body)
	}
	id, _, _ := strings.Cut(strings.TrimPrefix(repo, "/api/repos/"), ":")
	if w := call(h, "GET", "/api/sessions/"+id+"/repos", ""); !strings.Contains(w.Body.String(), `"allFiles":true`) {
		t.Errorf("all files: %s", w.Body)
	}
}

func TestNothingToCompare(t *testing.T) {
	h, repo := setup(t) // a repository without commits
	for _, path := range []string{"/diff?scope=branch", "/files?scope=branch"} {
		if w := call(h, "GET", repo+path, ""); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "no commits yet") {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
		}
	}
}

func TestFetchNeedsTheSetting(t *testing.T) {
	h, repo := setup(t) // without a remote, so that a fetch does nothing
	if w := call(h, "POST", repo+"/fetch", ""); w.Code != 403 {
		t.Errorf("off: got %d %s", w.Code, w.Body)
	}
	call(h, "PUT", "/api/settings", `{"fetchOnReload":true}`)
	if w := call(h, "POST", repo+"/fetch", ""); w.Code != 200 {
		t.Errorf("on: got %d %s", w.Code, w.Body)
	}
}
