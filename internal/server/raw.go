package server

import (
	"errors"
	"net/http"
	"path"
	"strings"

	"github.com/bayashi/diffgrip/internal/gitread"
)

const (
	maxMarkdown = 1 << 20  // bytes
	maxImage    = 20 << 20 // bytes
)

// Only these are served, because the page would run or show other types as its own.
var rawTypes = map[string]string{
	".md": "text/plain; charset=utf-8", ".markdown": "text/plain; charset=utf-8", ".mdc": "text/plain; charset=utf-8",
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif", ".webp": "image/webp",
	".avif": "image/avif", ".bmp": "image/bmp", ".ico": "image/x-icon", ".svg": "image/svg+xml",
}

type fileSizes struct {
	Old *int64 `json:"old,omitempty"` // bytes
	New *int64 `json:"new,omitempty"`
}

func (s *Server) sizes(w http.ResponseWriter, r *http.Request, at place) {
	q := r.URL.Query()
	name, old := q.Get("path"), q.Get("oldPath")
	if !inside(w, name) || old != "" && !inside(w, old) {
		return
	}
	before, after, err := gitread.Sizes(r.Context(), at.root, gitread.Scope(q.Get("scope")), at.pair(r), name, old)
	if err != nil {
		diffError(w, err)
		return
	}
	reply(w, http.StatusOK, fileSizes{before, after})
}

// raw gives a Markdown file or an image for the page to show. With side=old the
// path is the one before the change.
func (s *Server) raw(w http.ResponseWriter, r *http.Request, at place) {
	q := r.URL.Query()
	name := q.Get("path")
	if !inside(w, name) {
		return
	}
	kind := rawTypes[strings.ToLower(path.Ext(name))]
	if kind == "" {
		fail(w, http.StatusUnsupportedMediaType, "This type of file cannot be rendered.")
		return
	}
	limit := maxImage
	if strings.HasPrefix(kind, "text/") {
		limit = maxMarkdown
	}
	views, err := s.Store.Views(at.session.ID)
	if err != nil {
		storeError(w, err)
		return
	}
	data, err := gitread.ReadRaw(r.Context(), at.root, gitread.Scope(q.Get("scope")), at.pair(r), name, q.Get("side") == "old", views[at.root].Ignored, limit)
	switch {
	case errors.Is(err, gitread.ErrNoFile):
		fail(w, http.StatusNotFound, err.Error())
		return
	case errors.Is(err, gitread.ErrTooLarge):
		fail(w, http.StatusRequestEntityTooLarge, err.Error())
		return
	case err != nil:
		diffError(w, err)
		return
	}
	// An SVG can have scripts, which would run when it is opened by itself.
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src data:")
	w.Header().Set("Content-Type", kind)
	_, _ = w.Write(data)
}
