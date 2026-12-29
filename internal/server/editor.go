package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/bayashi/diffgrip/internal/editor"
)

func (s *Server) editorCommand() (editor.Command, error) {
	c, err := s.Store.Editor()
	if c.Args == nil {
		c.Args = []string{} // not null for the page
	}
	return c, err
}

func (s *Server) editor(w http.ResponseWriter, _ *http.Request) {
	c, err := s.editorCommand()
	if err != nil {
		storeError(w, err)
		return
	}
	problem := ""
	if c.Command != "" {
		if err := c.Check(); err != nil {
			problem = err.Error()
		}
	}
	reply(w, http.StatusOK, map[string]any{"command": c.Command, "args": c.Args, "problem": problem})
}

// setEditor saves the command that openFile runs. Only guard keeps other
// websites from it.
func (s *Server) setEditor(w http.ResponseWriter, r *http.Request) {
	var in editor.Command
	if !decode(w, r, &in) {
		return
	}
	in.Command = strings.TrimSpace(in.Command)
	if strings.ContainsRune(in.Command+strings.Join(in.Args, ""), 0) {
		fail(w, http.StatusBadRequest, "The command has a character that is not valid.")
		return
	}
	done(w, s.Store.SetEditor(in))
}

func (s *Server) openFile(w http.ResponseWriter, r *http.Request, at place) {
	var in struct {
		Path string `json:"path"`
		Line int    `json:"line"`
	}
	if !decode(w, r, &in) || !inside(w, in.Path) {
		return
	}
	file := filepath.Join(at.root, filepath.FromSlash(in.Path))
	real, err := filepath.EvalSymlinks(file)
	if err != nil {
		fail(w, http.StatusNotFound, "This file is not in the working directory: "+in.Path)
		return
	}
	root, err := filepath.EvalSymlinks(at.root)
	if err != nil {
		fail(w, http.StatusNotFound, err.Error())
		return
	}
	if rel, err := filepath.Rel(root, real); err != nil || !filepath.IsLocal(rel) {
		fail(w, http.StatusBadRequest, "This is a link to a file outside the repository: "+in.Path)
		return
	}
	if info, err := os.Stat(real); err != nil || !info.Mode().IsRegular() {
		fail(w, http.StatusBadRequest, "This is not a file: "+in.Path)
		return
	}
	c, err := s.editorCommand()
	if err != nil {
		storeError(w, err)
		return
	}
	if c.Command == "" {
		fail(w, http.StatusNotFound, "No editor is set. Choose one in Settings.")
		return
	}
	if err := c.Open(at.root, file, in.Line); err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	reply(w, http.StatusOK, map[string]any{})
}
