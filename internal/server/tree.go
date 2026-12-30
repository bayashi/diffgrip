package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/bayashi/diffgrip/internal/gitread"
	"github.com/bayashi/diffgrip/internal/store"
)

func (s *Server) settings(w http.ResponseWriter, _ *http.Request) {
	ui, err := s.Store.UI()
	if err != nil {
		storeError(w, err)
		return
	}
	reply(w, http.StatusOK, ui)
}

func (s *Server) setSettings(w http.ResponseWriter, r *http.Request) {
	// The request holds only what changed, so that a page does not bring back
	// old values of the rest.
	var change json.RawMessage
	if !decode(w, r, &change) {
		return
	}
	apply := func(ui *store.UI) error {
		d := json.NewDecoder(bytes.NewReader(change))
		d.DisallowUnknownFields()
		return d.Decode(ui)
	}
	if err := apply(&store.UI{}); err != nil {
		fail(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	done(w, s.Store.EditUI(apply))
}

func (s *Server) setView(w http.ResponseWriter, r *http.Request, at place) {
	var in struct {
		AllFiles *bool          `json:"allFiles"`
		Ignored  *bool          `json:"ignored"`
		Scope    *gitread.Scope `json:"scope"`
		Folder   *struct {
			Path string `json:"path"`
			Open *bool  `json:"open"` // null follows the contents again
		} `json:"folder"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Scope != nil && *in.Scope != gitread.Uncommitted && *in.Scope != gitread.Branched {
		fail(w, http.StatusBadRequest, `scope must be "uncommitted" or "branch"`)
		return
	}
	done(w, s.Store.SetView(at.session.ID, at.root, func(v *store.View) {
		if in.AllFiles != nil {
			v.AllFiles = in.AllFiles
		}
		if in.Ignored != nil {
			v.Ignored = *in.Ignored
		}
		if in.Scope != nil {
			v.Scope = string(*in.Scope)
		}
		if in.Folder != nil && in.Folder.Open == nil {
			delete(v.Folders, in.Folder.Path)
		} else if in.Folder != nil {
			v.Folders[in.Folder.Path] = *in.Folder.Open
		}
	}))
}

type treeFile struct {
	Path   string `json:"path"`
	Status string `json:"status,omitempty"` // "" when the file has no changes
	Viewed bool   `json:"viewed,omitempty"`
	// Ignored entries come from the work tree. A folder ends with "/", and the
	// page asks for its contents when the person opens it.
	Ignored bool `json:"ignored,omitempty"`
}

func (s *Server) files(w http.ResponseWriter, r *http.Request, at place) {
	scope := r.URL.Query().Get("scope")
	d, err := gitread.Changed(r.Context(), at.root, gitread.Scope(scope), at.pair(r))
	if err != nil {
		diffError(w, err)
		return
	}
	viewed, err := s.Store.Viewed(at.session.ID, at.root)
	if err != nil {
		storeError(w, err)
		return
	}
	out, seen := []treeFile{}, map[string]bool{}
	for _, f := range d.Files {
		seen[f.Path] = true
		out = append(out, treeFile{Path: f.Path, Status: f.Status, Viewed: viewed[scope+":"+f.Path] == f.Hash})
	}
	if r.URL.Query().Get("all") == "1" {
		all, err := gitread.ListFiles(r.Context(), at.root, gitread.Scope(scope), at.pair(r))
		if err != nil {
			diffError(w, err)
			return
		}
		for _, p := range all {
			if !seen[p] && !strings.HasSuffix(p, "/") { // "/" marks a nested repository
				seen[p] = true
				out = append(out, treeFile{Path: p})
			}
		}
	}
	if r.URL.Query().Get("ignored") == "1" {
		ignored, err := gitread.Ignored(r.Context(), at.root)
		if err != nil {
			diffError(w, err)
			return
		}
		for _, p := range ignored {
			if !seen[p] {
				out = append(out, treeFile{Path: p, Ignored: true})
			}
		}
	}
	slices.SortFunc(out, func(a, b treeFile) int { return strings.Compare(a.Path, b.Path) })
	reply(w, http.StatusOK, out)
}

func (s *Server) ignoredFolder(w http.ResponseWriter, r *http.Request, at place) {
	path := r.URL.Query().Get("path")
	if !inside(w, path) {
		return
	}
	entries, err := gitread.IgnoredFolder(r.Context(), at.root, path)
	if errors.Is(err, gitread.ErrNoFolder) {
		fail(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	reply(w, http.StatusOK, entries)
}
