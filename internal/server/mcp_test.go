package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bayashi/diffgrip/internal/store"
)

const testPage = "http://127.0.0.1:4977/"

// The tests call the tools through HTTP with a real client, as an agent does.
func connect(t *testing.T) (*store.Store, func(tool string, args map[string]any) (text string, failed bool)) {
	t.Helper()
	st := &store.Store{ConfigDir: t.TempDir(), DataDir: t.TempDir()}
	web := httptest.NewServer((&Server{Store: st, Page: testPage}).MCPHandler())
	t.Cleanup(web.Close)
	ctx := context.Background()
	c, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx,
		&mcp.StreamableClientTransport{Endpoint: web.URL + "/mcp", DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return st, func(tool string, args map[string]any) (string, bool) {
		t.Helper()
		r, err := c.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
		if err != nil {
			t.Fatalf("%s: %v", tool, err)
		}
		return r.Content[0].(*mcp.TextContent).Text, r.IsError
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// changedRepo has the branch feature with one commit, started from develop,
// which has one commit more than main.
func changedRepo(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git(t, root, "init", "-b", "main")
	for _, branch := range []string{"main", "develop", "feature"} {
		if branch != "main" {
			git(t, root, "switch", "-c", branch)
		}
		if err := os.WriteFile(filepath.Join(root, branch+".txt"), []byte(branch+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		git(t, root, "add", ".")
		git(t, root, "commit", "-m", branch)
	}
	return root
}

func TestMCPCreateSession(t *testing.T) {
	t.Parallel()
	st, use := connect(t)
	a, b := changedRepo(t), changedRepo(t)
	if err := os.WriteFile(filepath.Join(b, "new.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	for want, args := range map[string]map[string]any{
		"show must be":            {"repositories": []string{a}, "show": "all"},
		"repositories is empty":   {"repositories": []string{}, "show": "branch"},
		"not an absolute path":    {"repositories": []string{a, "app"}, "show": "branch"},
		"not in repositories":     {"repositories": []string{a}, "show": "branch", "into": map[string]string{b: "develop"}},
		`there is no branch "x"`:  {"repositories": []string{a}, "show": "branch", "into": map[string]string{a: "x"}},
		"there is nothing to see": {"repositories": []string{a}, "show": "uncommitted"},
	} {
		if text, failed := use("create_session", args); !failed || !strings.Contains(text, want) {
			t.Errorf("want the error %q, got %q", want, text)
		}
	}
	if all, err := st.Sessions(); err != nil || len(all) != 0 {
		t.Fatalf("an error must not leave a session: %v, err %v", all, err)
	}

	args := map[string]any{"name": " Add\nlogin ", "repositories": []string{a, b, a}, "show": "branch", "into": map[string]string{a: "develop"}}
	text, failed := use("create_session", args)
	all, err := st.Sessions()
	if failed || err != nil || len(all) != 1 {
		t.Fatalf("got %q, sessions %v, err %v", text, all, err)
	}
	s := all[0]
	if s.Name != "Add login" || !slices.Equal(s.Repos, []string{a, b}) {
		t.Errorf("got %+v", s)
	}
	if !strings.Contains(text, testPage+"#"+s.ID) {
		t.Errorf("no link in %q", text)
	}
	// The page must open on the diff that the agent asked for.
	if s.Scope != "branch" || len(s.Into) != 1 || s.Into[a] != "develop" {
		t.Errorf("got scope %q, into %v", s.Scope, s.Into)
	}
	if text, failed = use("create_session", args); !failed || !strings.Contains(text, "already exists") {
		t.Errorf("the same name: got %q", text)
	}

	// One repository without changes is told, but does not stop the others.
	if text, failed = use("create_session", map[string]any{"repositories": []string{a, b}, "show": "uncommitted"}); failed || !strings.Contains(text, a+": no changes") || strings.Contains(text, b+": no changes") {
		t.Errorf("got %q", text)
	}
}

func TestMCPCommentFlow(t *testing.T) {
	t.Parallel()
	st, use := connect(t)
	a, b := changedRepo(t), changedRepo(t)
	id, err := st.AddSession(store.Session{Name: "work", Repos: []string{a, b}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddSession(store.Session{Name: "other", Repos: []string{b}}); err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for root, body := range map[string]string{a: "Rename this", b: "Why?"} {
		c, err := st.AddComment(id, root, store.Comment{Path: "main.txt", Side: "new", StartLine: 1, EndLine: 1, Code: []string{"main"}, Body: body})
		if err != nil {
			t.Fatal(err)
		}
		ids[root] = c.ID
	}

	// An agent knows a folder that it works in, not the session.
	folder := filepath.Join(a, "sub")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	list := func() sessionInfo {
		t.Helper()
		text, failed := use("list_sessions", map[string]any{"repositories": []string{folder}})
		var out sessionsOutput
		if err := json.Unmarshal([]byte(text), &out); failed || err != nil || len(out.Sessions) != 1 || len(out.Sessions[0].Repositories) != 1 {
			t.Fatalf("got %q", text)
		}
		return out.Sessions[0]
	}
	s := list()
	if r := s.Repositories[0]; s.ID != id || s.Name != "work" || s.OpenComments != 2 || s.NotListed != 1 || r.Path != a || r.Branch != "feature" || r.OpenComments != 1 {
		t.Errorf("got %+v", s)
	}

	comments := func(args map[string]any) string {
		t.Helper()
		text, failed := use("list_comments", args)
		if failed {
			t.Fatalf("got %q", text)
		}
		return text
	}
	all := comments(map[string]any{"session": id})
	for _, want := range []string{"# Repository: " + a, "main.txt:L1 [comment " + ids[a] + "]\n> main\nRename this", "[comment " + ids[b] + "]"} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in:\n%s", want, all)
		}
	}
	if one := comments(map[string]any{"session": id, "repository": folder}); !strings.Contains(one, ids[a]) || strings.Contains(one, ids[b]) {
		t.Errorf("one repository: got\n%s", one)
	}

	if text, failed := use("resolve_comments", map[string]any{"ids": []string{ids[a], "nope"}}); !failed || !strings.Contains(text, "resolved 1 of 2") || !strings.Contains(text, "nope") {
		t.Errorf("got %q", text)
	}
	if left := comments(map[string]any{"session": id}); strings.Contains(left, ids[a]) || !strings.Contains(left, ids[b]) {
		t.Errorf("after resolving: got\n%s", left)
	}
	if s := list(); s.OpenComments != 1 {
		t.Errorf("after resolving: got %+v", s)
	}
	if text, failed := use("resolve_comments", map[string]any{"ids": []string{ids[b]}}); failed || text != "Resolved 1." {
		t.Errorf("got %q", text)
	}
	if none := comments(map[string]any{"session": id}); none != "No open comments." {
		t.Errorf("got %q", none)
	}

	for want, args := range map[string]map[string]any{
		"no session has the ID": {"session": "work"}, // the name is not the ID
		"is not in the session": {"session": id, "repository": changedRepo(t)},
		"is not valid":          {"session": id, "cursor": "x"},
	} {
		if text, failed := use("list_comments", args); !failed || !strings.Contains(text, want) {
			t.Errorf("want the error %q, got %q", want, text)
		}
	}
}

// Agents resolve comments between two parts, and must still see each one once.
func TestMCPLongCommentList(t *testing.T) {
	t.Parallel()
	st, use := connect(t)
	id, err := st.AddSession(store.Session{Name: "long", Repos: []string{"/a", "/b"}})
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for i := range maxComments + 20 {
		c, err := st.AddComment(id, []string{"/a", "/b"}[i%2], store.Comment{Path: "f", Side: "new", StartLine: 1, EndLine: 1, Code: []string{"x"}, Body: "b"})
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, c.ID)
	}
	var got []string
	args := map[string]any{"session": id}
	for part, size := range []int{maxComments, 20} {
		text, failed := use("list_comments", args)
		var ids []string
		for _, m := range regexp.MustCompile(`\[comment (\S+)\]`).FindAllStringSubmatch(text, -1) {
			ids = append(ids, m[1])
		}
		if failed || len(ids) != size {
			t.Fatalf("part %d: got %d comments, want %d", part, len(ids), size)
		}
		got = append(got, ids...)
		// The last one stays open, and must not come again.
		if text, failed := use("resolve_comments", map[string]any{"ids": ids[:size-1]}); failed {
			t.Fatal(text)
		}
		cursor := regexp.MustCompile(`with this cursor: (\S+)`).FindStringSubmatch(text)
		if (cursor != nil) != (part == 0) {
			t.Fatalf("part %d: cursor %v", part, cursor)
		}
		if cursor != nil {
			args["cursor"] = cursor[1]
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Error("the parts do not have every comment once")
	}
}

func TestMCPLongSessionList(t *testing.T) {
	t.Parallel()
	st, use := connect(t)
	var repos []string
	for i := range maxListed + 1 {
		repos = append(repos, fmt.Sprintf("/nonexistent/%d", i))
	}
	if _, err := st.AddSession(store.Session{Name: "long", Repos: repos}); err != nil {
		t.Fatal(err)
	}
	var got []string
	cursor := ""
	for part, size := range []int{maxListed, 1} {
		text, failed := use("list_sessions", map[string]any{"cursor": cursor})
		var out sessionsOutput
		if err := json.Unmarshal([]byte(text), &out); failed || err != nil || len(out.Sessions) != 1 {
			t.Fatalf("part %d: got %q", part, text)
		}
		s := out.Sessions[0]
		if len(s.Repositories) != size || s.NotListed != len(repos)-size || (out.NextCursor != "") != (part == 0) {
			t.Errorf("part %d: %d repositories, %d not listed, cursor %q", part, len(s.Repositories), s.NotListed, out.NextCursor)
		}
		for _, r := range s.Repositories {
			if r.Error == "" {
				t.Errorf("%s cannot be read, and the answer must say so", r.Path)
			}
			got = append(got, r.Path)
		}
		cursor = out.NextCursor
	}
	slices.Sort(got)
	slices.Sort(repos)
	if !slices.Equal(got, repos) {
		t.Error("the parts do not have every repository once")
	}
}

func TestMCPRefusesOtherSites(t *testing.T) {
	t.Parallel()
	h := (&Server{Store: &store.Store{ConfigDir: t.TempDir(), DataDir: t.TempDir()}}).MCPHandler()
	const body = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	accept := func(r *http.Request) { r.Header.Set("Accept", "application/json, text/event-stream") }
	if w := call(h, "POST", "/mcp", body, accept); w.Code != 200 || !strings.Contains(w.Body.String(), "create_session") {
		t.Errorf("an agent: got %d %s", w.Code, w.Body)
	}
	for name, edit := range map[string]func(*http.Request){
		"rebound host": func(r *http.Request) { r.Host = "evil.example:4978" },
		"other origin": func(r *http.Request) { r.Header.Set("Origin", "http://evil.example") },
	} {
		if w := call(h, "POST", "/mcp", body, accept, edit); w.Code != 403 {
			t.Errorf("%s: got %d", name, w.Code)
		}
	}
}
