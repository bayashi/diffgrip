package server

import (
	"cmp"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bayashi/diffgrip/internal/comment"
	"github.com/bayashi/diffgrip/internal/gitread"
	"github.com/bayashi/diffgrip/internal/store"
)

type Server struct {
	Store   *store.Store
	Assets  fs.FS
	Page    string // address of the page, for links that agents give to people
	Version string

	picking sync.Mutex // one folder dialog at a time
	pages   listeners
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/sessions", s.sessions)
	mux.HandleFunc("POST /api/sessions", s.createSession)
	mux.HandleFunc("POST /api/sessions/changed", s.sessionsChanged)
	mux.HandleFunc("GET /api/sessions/{session}/repos", s.repos)
	mux.HandleFunc("GET /api/sessions/{session}/comments-text", s.sessionCommentsText)
	mux.HandleFunc("GET /api/repos/{repo}/status", s.withRepo(s.status))
	mux.HandleFunc("PATCH /api/sessions/{session}", s.renameSession)
	mux.HandleFunc("POST /api/sessions/{session}/move", s.moveSession)
	mux.HandleFunc("DELETE /api/sessions/{session}", s.removeSession)
	mux.HandleFunc("POST /api/repos", s.addRepo)
	mux.HandleFunc("DELETE /api/repos/{repo}", s.withRepo(s.removeRepo))
	mux.HandleFunc("POST /api/repos/{repo}/move", s.withRepo(s.moveRepo))
	mux.HandleFunc("PATCH /api/repos/{repo}/view", s.withRepo(s.setView))
	mux.HandleFunc("GET /api/folders", s.listFolder)
	mux.HandleFunc("POST /api/locate", s.locate)
	mux.HandleFunc("POST /api/pick-folder", s.pickFolder)
	mux.HandleFunc("GET /api/version", func(w http.ResponseWriter, _ *http.Request) { reply(w, http.StatusOK, s.Version) })
	mux.HandleFunc("GET /api/settings", s.settings)
	mux.HandleFunc("PUT /api/settings", s.setSettings)
	mux.HandleFunc("GET /api/editor", s.editor)
	mux.HandleFunc("PUT /api/editor", s.setEditor)
	mux.HandleFunc("POST /api/repos/{repo}/open", s.withRepo(s.openFile))
	mux.HandleFunc("GET /api/repos/{repo}/files", s.withRepo(s.files))
	mux.HandleFunc("GET /api/repos/{repo}/ignored-folder", s.withRepo(s.ignoredFolder))
	mux.HandleFunc("GET /api/repos/{repo}/branches", s.withRepo(s.branches))
	mux.HandleFunc("GET /api/repos/{repo}/branch-state", s.withRepo(s.branchState))
	mux.HandleFunc("POST /api/repos/{repo}/fetch", s.withRepo(s.fetch))
	mux.HandleFunc("GET /api/repos/{repo}/merged", s.withRepo(s.merged))
	mux.HandleFunc("GET /api/repos/{repo}/diff", s.withRepo(s.diff))
	mux.HandleFunc("GET /api/repos/{repo}/diff-state", s.withRepo(s.diffState))
	mux.HandleFunc("GET /api/repos/{repo}/diff-file", s.withRepo(s.diffFile))
	mux.HandleFunc("GET /api/repos/{repo}/whole-file", s.withRepo(s.wholeFile))
	mux.HandleFunc("GET /api/repos/{repo}/lines", s.withRepo(s.lines))
	mux.HandleFunc("GET /api/repos/{repo}/raw", s.withRepo(s.raw))
	mux.HandleFunc("GET /api/repos/{repo}/sizes", s.withRepo(s.sizes))
	mux.HandleFunc("GET /api/repos/{repo}/comments-text", s.withRepo(s.commentsText))
	mux.HandleFunc("PUT /api/repos/{repo}/viewed", s.withRepo(s.setViewed))
	mux.HandleFunc("POST /api/repos/{repo}/comments", s.withRepo(s.addComment))
	mux.HandleFunc("PATCH /api/repos/{repo}/comments/{id}", s.withRepo(s.updateComment))
	mux.HandleFunc("DELETE /api/repos/{repo}/comments/{id}", s.withRepo(s.deleteComment))
	mux.HandleFunc("POST /api/repos/{repo}/comments/{id}/replies", s.withRepo(s.saveReply))
	mux.HandleFunc("PUT /api/repos/{repo}/comments/{id}/replies/{reply}", s.withRepo(s.saveReply))
	mux.HandleFunc("DELETE /api/repos/{repo}/comments/{id}/replies/{reply}", s.withRepo(s.deleteReply))
	mux.HandleFunc("GET /api/events", s.events)
	mux.Handle("GET /", http.FileServerFS(s.Assets))
	return guard(mux)
}

// guard keeps other websites away from the API. The Host check stops DNS
// rebinding, and the Origin check stops cross-site writes. Browsers send no
// Origin when a page loads an image or opens a link, so Sec-Fetch-Site is
// checked too. Even a read that the other site cannot see does harm: on Windows,
// listing \\host\share connects to that host and can send it a hash of the
// person's password.
func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host != "localhost" && host != "127.0.0.1" {
			fail(w, http.StatusForbidden, "unexpected Host header")
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
			fail(w, http.StatusForbidden, "cross-origin requests are not allowed")
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			// "none" is an address that the person typed. Programs that are not
			// browsers, and old browsers, do not send the header.
			switch r.Header.Get("Sec-Fetch-Site") {
			case "", "none", "same-origin":
			default:
				fail(w, http.StatusForbidden, "requests from other sites are not allowed")
				return
			}
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			// Browsers cannot send this type across origins without asking.
			t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if t != "application/json" {
				fail(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func fail(w http.ResponseWriter, code int, msg string) {
	reply(w, code, map[string]string{"error": msg})
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func inside(w http.ResponseWriter, path string) bool {
	if filepath.IsLocal(filepath.FromSlash(path)) {
		return true
	}
	fail(w, http.StatusBadRequest, "path must be inside the repository")
	return false
}

func storeError(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrSessionMissing), errors.Is(err, store.ErrRepoMissing):
		code = http.StatusNotFound
	case errors.Is(err, store.ErrSessionExists):
		code = http.StatusConflict
	case errors.Is(err, store.ErrSessionName):
		code = http.StatusBadRequest
	}
	fail(w, code, err.Error())
}

type place struct {
	session store.Session
	root    string
}

// withRepo resolves the ID against registered repositories, so requests cannot
// name an arbitrary directory.
func (s *Server) withRepo(h func(http.ResponseWriter, *http.Request, place)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessions, err := s.Store.Sessions()
		if err != nil {
			storeError(w, err)
			return
		}
		for _, p := range sessions {
			for _, root := range p.Repos {
				if p.RepoID(root) == r.PathValue("repo") {
					h(w, r, place{p, root})
					return
				}
			}
		}
		fail(w, http.StatusNotFound, "repository is not registered")
	}
}

type fileView struct {
	gitread.File
	Viewed bool `json:"viewed"`
}

type commentView struct {
	store.Comment
	// Line is where the commented code starts in the file, or 0 when it is gone
	// or the file is not in this diff. The diff may not show this line.
	Line int `json:"line"`
}

func diffError(w http.ResponseWriter, err error) {
	code := http.StatusUnprocessableEntity
	if errors.Is(err, gitread.ErrScope) {
		code = http.StatusBadRequest
	}
	if _, ok := errors.AsType[gitread.CompareError](err); ok {
		code = http.StatusConflict
	}
	fail(w, code, err.Error())
}

// pair falls back to the branch that the agent gave when it created the session.
func (at place) pair(r *http.Request) gitread.Pair {
	q := r.URL.Query()
	return gitread.Pair{Into: cmp.Or(q.Get("into"), at.session.Into[at.root]), From: q.Get("from")}
}

func (s *Server) branches(w http.ResponseWriter, r *http.Request, at place) {
	names, err := gitread.Branches(r.Context(), at.root)
	if err != nil {
		diffError(w, err)
		return
	}
	reply(w, http.StatusOK, names)
}

func (s *Server) branchState(w http.ResponseWriter, r *http.Request, at place) {
	state, err := gitread.ReadBranchState(r.Context(), at.root, at.pair(r))
	if err != nil {
		diffError(w, err)
		return
	}
	reply(w, http.StatusOK, state)
}

func (s *Server) fetch(w http.ResponseWriter, r *http.Request, at place) {
	ui, err := s.Store.UI()
	if err != nil {
		storeError(w, err)
		return
	}
	if !ui.FetchOnReload {
		fail(w, http.StatusForbidden, "git fetch is turned off in Settings")
		return
	}
	if err := gitread.Fetch(r.Context(), at.root); err != nil {
		fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	reply(w, http.StatusOK, struct{}{})
}

// It is not part of branchState, because it can take longer in a large repository.
func (s *Server) merged(w http.ResponseWriter, r *http.Request, at place) {
	done, err := gitread.Merged(r.Context(), at.root, at.pair(r))
	if err != nil {
		diffError(w, err)
		return
	}
	reply(w, http.StatusOK, done)
}

func (s *Server) noSpace() bool {
	ui, err := s.Store.UI()
	return err == nil && ui.IgnoreSpace
}

// maxDiffLines keeps the answer small when there are very many files. The page
// asks for the rest with diffFile, when the person gets near it.
const maxDiffLines = 10_000

func (s *Server) diff(w http.ResponseWriter, r *http.Request, at place) {
	scope := gitread.Scope(r.URL.Query().Get("scope"))
	// At the same time as the diff, because each can take a second on a slow disk.
	state := make(chan string, 1)
	start := time.Now()
	go func() {
		id, latest, err := gitread.State(r.Context(), at.root, scope, at.pair(r))
		// The diff may have a file as it was before this. "" differs from every
		// state. A time in the future is only a wrong clock.
		if err != nil || latest.After(start) && !latest.After(time.Now()) {
			id = ""
		}
		state <- id
	}()
	compared, err := gitread.Compare(r.Context(), at.root, scope, at.pair(r))
	if err != nil {
		diffError(w, err)
		return
	}
	comments, err := s.Store.Comments(at.session.ID, at.root)
	if err != nil {
		storeError(w, err)
		return
	}
	commented := map[string]bool{} // their lines are needed to place the comments
	for _, c := range comments {
		commented[c.Path] = true
	}
	d, err := compared.Diff(r.Context(), &gitread.Budget{Lines: maxDiffLines, Keep: func(path string) bool { return commented[path] }})
	noSpace := s.noSpace()
	if err == nil && noSpace {
		err = compared.IgnoreSpace(r.Context(), d)
	}
	if err != nil {
		diffError(w, err)
		return
	}
	viewed, err := s.Store.Viewed(at.session.ID, at.root)
	if err != nil {
		storeError(w, err)
		return
	}
	files := make([]fileView, len(d.Files))
	byPath := map[string]gitread.File{}
	for i, f := range d.Files {
		files[i] = fileView{File: f, Viewed: viewed[string(scope)+":"+f.Path] == f.Hash}
		byPath[f.Path] = f
	}
	// Look in the whole file. Short code, such as a single brace, could
	// otherwise match a wrong line that the diff happens to show.
	var paths []string
	for _, c := range comments {
		f, ok := byPath[c.Path]
		if !ok || len(f.Hunks) == 0 && !f.SpaceOnly || f.Status != "modified" && f.Status != "renamed" || slices.Contains(paths, f.Path) {
			continue
		}
		if paths = append(paths, f.Path); f.OldPath != "" {
			paths = append(paths, f.OldPath)
		}
	}
	if len(paths) > 0 {
		whole, err := compared.Whole(r.Context(), paths, false)
		if err != nil {
			diffError(w, err)
			return
		}
		for _, f := range whole {
			if _, ok := byPath[f.Path]; ok && !f.TooLarge {
				byPath[f.Path] = f
			}
		}
	}
	views := make([]commentView, len(comments))
	for i, c := range comments {
		views[i].Comment = c
		if f, ok := byPath[c.Path]; ok {
			if n, ok := comment.Find(comment.DiffLines(f, c.Side), c); ok {
				views[i].Line = n
			}
		}
	}
	reply(w, http.StatusOK, map[string]any{
		"files": files, "comments": views, "ignoreSpace": noSpace, "state": <-state,
	})
}

func (s *Server) diffState(w http.ResponseWriter, r *http.Request, at place) {
	state, _, err := gitread.State(r.Context(), at.root, gitread.Scope(r.URL.Query().Get("scope")), at.pair(r))
	if err != nil {
		diffError(w, err)
		return
	}
	reply(w, http.StatusOK, state)
}

func (s *Server) diffFile(w http.ResponseWriter, r *http.Request, at place) {
	q := r.URL.Query()
	path, old := q.Get("path"), q.Get("oldPath")
	if !inside(w, path) || old != "" && !inside(w, old) {
		return
	}
	compared, err := gitread.Compare(r.Context(), at.root, gitread.Scope(q.Get("scope")), at.pair(r))
	if err != nil {
		diffError(w, err)
		return
	}
	f, err := compared.File(r.Context(), path, old, s.noSpace())
	if err != nil {
		diffError(w, err)
		return
	}
	if f == nil {
		fail(w, http.StatusNotFound, "This file has no changes any more. Reload to see the current state.")
		return
	}
	reply(w, http.StatusOK, f)
}

func (s *Server) wholeFile(w http.ResponseWriter, r *http.Request, at place) {
	q := r.URL.Query()
	path, paths := q.Get("path"), []string{q.Get("path")}
	if old := q.Get("oldPath"); old != "" {
		paths = append(paths, old)
	}
	for _, p := range paths {
		if !inside(w, p) {
			return
		}
	}
	compared, err := gitread.Compare(r.Context(), at.root, gitread.Scope(q.Get("scope")), at.pair(r))
	if err != nil {
		diffError(w, err)
		return
	}
	files, err := compared.Whole(r.Context(), paths, s.noSpace())
	if err != nil {
		diffError(w, err)
		return
	}
	i := slices.IndexFunc(files, func(f gitread.File) bool { return f.Path == path })
	if i < 0 {
		fail(w, http.StatusNotFound, "This file has no changes any more. Reload to see the current state.")
		return
	}
	if files[i].TooLarge {
		fail(w, http.StatusUnprocessableEntity, "This file is too large to show more lines.")
		return
	}
	reply(w, http.StatusOK, files[i])
}

func (s *Server) commentsText(w http.ResponseWriter, r *http.Request, at place) {
	comments, err := s.Store.Comments(at.session.ID, at.root)
	if err != nil {
		storeError(w, err)
		return
	}
	id := r.URL.Query().Get("comment")
	comments = slices.DeleteFunc(comments, func(c store.Comment) bool {
		if id != "" {
			return c.ID != id
		}
		return c.Status != "open"
	})
	reply(w, http.StatusOK, map[string]string{"text": comment.Format(comment.Items(at.root, comments))})
}

func (s *Server) sessionCommentsText(w http.ResponseWriter, r *http.Request) {
	session, err := s.session(r.PathValue("session"))
	if err != nil {
		storeError(w, err)
		return
	}
	items, resolved, err := s.openItems(session, session.Repos)
	if err != nil {
		storeError(w, err)
		return
	}
	counts := map[string]int{} // repositories without open comments are left out
	for _, it := range items {
		counts[session.RepoID(it.Repo)]++
	}
	reply(w, http.StatusOK, map[string]any{"counts": counts, "resolved": resolved, "text": comment.Format(items)})
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		fail(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return false
	}
	return true
}

func (s *Server) setViewed(w http.ResponseWriter, r *http.Request, at place) {
	var in struct {
		Scope gitread.Scope `json:"scope"`
		Path  string        `json:"path"`
		Hash  string        `json:"hash"` // "" clears the mark
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Path == "" || !in.Scope.Valid() {
		fail(w, http.StatusBadRequest, "scope and path are required")
		return
	}
	done(w, s.Store.SetViewed(at.session.ID, at.root, string(in.Scope), in.Path, in.Hash))
}

func (s *Server) addComment(w http.ResponseWriter, r *http.Request, at place) {
	var in struct {
		Path      string   `json:"path"`
		Side      string   `json:"side"`
		StartLine int      `json:"startLine"`
		Code      []string `json:"code"`
		Before    []string `json:"before"`
		After     []string `json:"after"`
		Body      string   `json:"body"`
	}
	if !decode(w, r, &in) || !inside(w, in.Path) {
		return
	}
	switch {
	case in.Side != "old" && in.Side != "new":
		fail(w, http.StatusBadRequest, `side must be "old" or "new"`)
	case in.StartLine < 1 || len(in.Code) == 0:
		fail(w, http.StatusBadRequest, "startLine and code are required")
	case strings.TrimSpace(in.Body) == "":
		fail(w, http.StatusBadRequest, "body is required")
	default:
		var origin store.Comment
		if scope := r.URL.Query().Get("scope"); scope != "" {
			var err error
			if origin.Branch, origin.Commit, err = gitread.Origin(r.Context(), at.root, gitread.Scope(scope), at.pair(r)); err != nil {
				diffError(w, err)
				return
			}
			origin.Scope, _, _ = strings.Cut(scope, ":")
		}
		c, err := s.Store.AddComment(at.session.ID, at.root, store.Comment{
			Scope: origin.Scope, Branch: origin.Branch, Commit: origin.Commit,
			Path: in.Path, Side: in.Side,
			StartLine: in.StartLine, EndLine: in.StartLine + len(in.Code) - 1,
			Code: in.Code, Before: in.Before, After: in.After, Body: strings.TrimSpace(in.Body),
		})
		if err != nil {
			storeError(w, err)
			return
		}
		reply(w, http.StatusCreated, c)
	}
}

func (s *Server) updateComment(w http.ResponseWriter, r *http.Request, at place) {
	var in struct {
		Body   *string `json:"body"`
		Status *string `json:"status"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Body != nil && strings.TrimSpace(*in.Body) == "" {
		fail(w, http.StatusBadRequest, "body must not be empty")
		return
	}
	if in.Status != nil && *in.Status != "open" && *in.Status != "resolved" {
		fail(w, http.StatusBadRequest, `status must be "open" or "resolved"`)
		return
	}
	c, err := s.Store.UpdateComment(at.session.ID, at.root, r.PathValue("id"), in.Body, in.Status)
	if err != nil {
		storeError(w, err)
		return
	}
	reply(w, http.StatusOK, c)
}

func (s *Server) saveReply(w http.ResponseWriter, r *http.Request, at place) {
	var in struct {
		Body string `json:"body"`
	}
	if !decode(w, r, &in) {
		return
	}
	body := strings.TrimSpace(in.Body)
	if body == "" {
		fail(w, http.StatusBadRequest, "body is required")
		return
	}
	if reply := r.PathValue("reply"); reply != "" {
		done(w, s.Store.UpdateReply(at.session.ID, at.root, r.PathValue("id"), reply, body))
		return
	}
	done(w, s.Store.AddReply(at.session.ID, at.root, r.PathValue("id"), body))
}

func (s *Server) deleteReply(w http.ResponseWriter, r *http.Request, at place) {
	done(w, s.Store.DeleteReply(at.session.ID, at.root, r.PathValue("id"), r.PathValue("reply")))
}

func (s *Server) deleteComment(w http.ResponseWriter, r *http.Request, at place) {
	done(w, s.Store.DeleteComment(at.session.ID, at.root, r.PathValue("id")))
}
