package server

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/bayashi/diffgrip/internal/gitread"
)

const maxCount = 2000

type filePart struct {
	Status   string         `json:"status,omitempty"`
	Binary   bool           `json:"binary,omitempty"`
	TooLarge bool           `json:"tooLarge,omitempty"`
	Note     string         `json:"note,omitempty"`
	Ignored  bool           `json:"ignored,omitempty"`
	Version  string         `json:"version"` // rows of different versions do not fit together
	Total    int            `json:"total"`   // rows in the whole file, with removed lines
	Start    int            `json:"start"`   // counts rows from 0
	Lines    []gitread.Line `json:"lines"`
}

func (s *Server) lines(w http.ResponseWriter, r *http.Request, at place) {
	q := r.URL.Query()
	path, old := q.Get("path"), q.Get("oldPath")
	if !inside(w, path) || old != "" && !inside(w, old) {
		return
	}
	start, err1 := strconv.Atoi(q.Get("start"))
	count, err2 := strconv.Atoi(q.Get("count"))
	if err1 != nil || err2 != nil || start < 0 || count < 1 || count > maxCount {
		fail(w, http.StatusBadRequest, "start and count are not valid")
		return
	}
	line := 0
	if v := q.Get("line"); v != "" {
		var err error
		if line, err = strconv.Atoi(v); err != nil || line < 1 {
			fail(w, http.StatusBadRequest, "line is not valid")
			return
		}
	}
	views, err := s.Store.Views(at.session.ID)
	if err != nil {
		storeError(w, err)
		return
	}
	f, err := gitread.ReadFile(r.Context(), at.root, gitread.Scope(q.Get("scope")), at.pair(r), path, old, s.noSpace(), views[at.root].Ignored)
	if errors.Is(err, gitread.ErrNoFile) {
		fail(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		diffError(w, err)
		return
	}
	if line > 0 {
		start = rowOf(f.Lines, line, f.Status == "deleted")
	}
	start = min(start, len(f.Lines))
	reply(w, http.StatusOK, filePart{
		Status: f.Status, Binary: f.Binary, TooLarge: f.TooLarge, Note: f.Note, Ignored: f.Ignored,
		Version: f.Hash, Total: len(f.Lines), Start: start,
		Lines: append([]gitread.Line{}, f.Lines[start:min(start+count, len(f.Lines))]...),
	})
}

// Removed lines have no number, unless the whole file is removed.
func rowOf(lines []gitread.Line, number int, removed bool) int {
	row := 0
	for i, l := range lines {
		n := l.New
		if removed {
			n = l.Old
		}
		if n > number {
			break
		}
		if n > 0 {
			row = i
		}
	}
	return row
}
