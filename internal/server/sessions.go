package server

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bayashi/diffgrip/internal/folders"
	"github.com/bayashi/diffgrip/internal/gitread"
	"github.com/bayashi/diffgrip/internal/store"
)

func done(w http.ResponseWriter, err error) {
	if err != nil {
		storeError(w, err)
		return
	}
	reply(w, http.StatusOK, struct{}{})
}

type sessionRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// sessions lists IDs and names only. Repositories load per session, and their
// Git status loads per repository, so a long list stays cheap.
func (s *Server) sessions(w http.ResponseWriter, _ *http.Request) {
	sessions, err := s.Store.Sessions()
	if err != nil {
		storeError(w, err)
		return
	}
	out := make([]sessionRef, len(sessions))
	for i, p := range sessions {
		out[i] = sessionRef{p.ID, p.Name}
	}
	reply(w, http.StatusOK, out)
}

type repoRef struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Path     string          `json:"path"`
	AllFiles bool            `json:"allFiles"`
	Ignored  bool            `json:"ignored"`
	Scope    gitread.Scope   `json:"scope"`
	Folders  map[string]bool `json:"folders,omitempty"`
}

func (s *Server) repos(w http.ResponseWriter, r *http.Request) {
	sessions, err := s.Store.Sessions()
	if err != nil {
		storeError(w, err)
		return
	}
	for _, p := range sessions {
		if p.ID != r.PathValue("session") {
			continue
		}
		views, err := s.Store.Views(p.ID)
		if err != nil {
			storeError(w, err)
			return
		}
		ui, err := s.Store.UI()
		if err != nil {
			storeError(w, err)
			return
		}
		out := make([]repoRef, len(p.Repos))
		for i, root := range p.Repos {
			v := views[root]
			out[i] = repoRef{ID: p.RepoID(root), Name: filepath.Base(root), Path: root, AllFiles: ui.AllFiles, Ignored: v.Ignored, Scope: gitread.Uncommitted, Folders: v.Folders}
			if v.AllFiles != nil {
				out[i].AllFiles = *v.AllFiles
			}
			if cmp.Or(v.Scope, p.Scope) == string(gitread.Branched) {
				out[i].Scope = gitread.Branched
			}
		}
		reply(w, http.StatusOK, out)
		return
	}
	storeError(w, store.ErrSessionMissing)
}

func (s *Server) status(w http.ResponseWriter, r *http.Request, at place) {
	var out struct {
		Branch  string          `json:"branch"`
		Changes gitread.Changes `json:"changes"`
		Error   string          `json:"error,omitempty"`
	}
	var err error
	if out.Branch, err = gitread.Branch(r.Context(), at.root); err == nil {
		out.Changes, err = gitread.CountChanges(r.Context(), at.root)
	}
	if err != nil {
		out.Error = err.Error()
	}
	reply(w, http.StatusOK, out)
}

func (s *Server) createSession(w http.ResponseWriter, _ *http.Request) {
	id, err := s.Store.AddSession(store.Session{})
	if err != nil {
		storeError(w, err)
		return
	}
	reply(w, http.StatusCreated, map[string]string{"id": id})
}

// sessionsChanged hears from "diffgrip PATH", which runs as another process.
func (s *Server) sessionsChanged(w http.ResponseWriter, _ *http.Request) {
	s.announce(sessionsChanged)
	reply(w, http.StatusOK, map[string]string{"page": s.Page})
}

func (s *Server) renameSession(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if decode(w, r, &in) {
		done(w, s.Store.RenameSession(r.PathValue("session"), strings.TrimSpace(in.Name)))
	}
}

func (s *Server) moveSession(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Before string `json:"before"` // "" means the end
	}
	if decode(w, r, &in) {
		done(w, s.Store.MoveSession(r.PathValue("session"), in.Before))
	}
}

func (s *Server) removeSession(w http.ResponseWriter, r *http.Request) {
	done(w, s.Store.RemoveSession(r.PathValue("session")))
}

func (s *Server) addRepo(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Path    string `json:"path"`
		Session string `json:"session"`
	}
	if !decode(w, r, &in) {
		return
	}
	path := folders.Normalize(in.Path)
	if !filepath.IsAbs(path) {
		fail(w, http.StatusBadRequest, "enter a full path")
		return
	}
	root, err := gitread.Root(r.Context(), path)
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := s.Store.AddRepo(in.Session, root); err != nil {
		done(w, err)
		return
	}
	session, err := s.session(in.Session)
	if err != nil {
		storeError(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]string{"id": session.RepoID(root)})
}

func (s *Server) removeRepo(w http.ResponseWriter, r *http.Request, at place) {
	done(w, s.Store.RemoveRepo(at.session.ID, at.root))
}

func (s *Server) moveRepo(w http.ResponseWriter, r *http.Request, at place) {
	var in struct {
		Before string `json:"before"` // a repository ID; "" means the end
	}
	if decode(w, r, &in) {
		_, before, _ := strings.Cut(in.Before, ":")
		done(w, s.Store.MoveRepo(at.session.ID, at.root, before))
	}
}

func (s *Server) repoParents() []string {
	sessions, err := s.Store.Sessions()
	if err != nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, p := range sessions {
		for _, root := range p.Repos {
			if dir := filepath.Dir(root); !seen[dir] {
				seen[dir] = true
				out = append(out, dir)
			}
		}
	}
	return out
}

func (s *Server) startFolder() string {
	for _, p := range s.repoParents() {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	home, _ := os.UserHomeDir()
	return home
}

func (s *Server) pickFolder(w http.ResponseWriter, r *http.Request) {
	if !s.picking.TryLock() {
		fail(w, http.StatusConflict, "a folder window is already open")
		return
	}
	defer s.picking.Unlock()
	path, err := folders.Pick(r.Context(), s.startFolder())
	if errors.Is(err, folders.ErrNoDialog) {
		fail(w, http.StatusNotImplemented, err.Error())
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	reply(w, http.StatusOK, map[string]string{"path": path})
}

func (s *Server) listFolder(w http.ResponseWriter, r *http.Request) {
	path := folders.Normalize(r.URL.Query().Get("path"))
	if path == "" {
		path = s.startFolder()
	}
	if !filepath.IsAbs(path) {
		fail(w, http.StatusBadRequest, "enter a full path")
		return
	}
	l, err := folders.List(path)
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	reply(w, http.StatusOK, l)
}

// locate finds a dropped folder. Browsers hide its path from the page.
func (s *Server) locate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name        string `json:"name"`
		Fingerprint string `json:"fingerprint"`
	}
	if !decode(w, r, &in) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	paths := folders.Locate(ctx, in.Name, in.Fingerprint, s.repoParents(), folders.Roots())
	reply(w, http.StatusOK, map[string]any{"paths": append([]string{}, paths...)})
}
