package gitread

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	maxFile = 50 << 20 // bytes
	// maxRows keeps the page below the height that browsers can scroll.
	maxRows = 800_000
	// maxLineBytes cuts very long lines, such as those of minified files.
	maxLineBytes = 10_000
)

type WholeFile struct {
	Path     string
	Status   string // "" when the file has no changes
	Binary   bool
	TooLarge bool
	Note     string
	Hash     string // identifies this content
	Ignored  bool   // from the work tree, whatever the scope is
	Lines    []Line
}

// ErrNoFile is shown to people.
var ErrNoFile = errors.New("This file is not here any more.") //nolint:staticcheck

// ErrTooLarge is shown to people.
var ErrTooLarge = errors.New("This file is too large to render.") //nolint:staticcheck

// Sizes gives the bytes of a file before and after the change. nil means that
// the file is not on that side. A renamed file needs its old path too.
func Sizes(ctx context.Context, dir string, scope Scope, p Pair, path, oldPath string) (before, after *int64, err error) {
	revs, err := revsOf(ctx, dir, scope, p)
	if err != nil {
		return nil, nil, err
	}
	if oldPath == "" {
		oldPath = path
	}
	o, err := treeFile(ctx, dir, revs[0], oldPath)
	if err != nil {
		return nil, nil, err
	}
	n, err := newSide(ctx, dir, scope, revs, path)
	if err != nil {
		return nil, nil, err
	}
	if o.read != nil {
		before = &o.size
	}
	if n.read != nil {
		after = &n.size
	}
	return before, after, nil
}

func newSide(ctx context.Context, dir string, scope Scope, revs []string, path string) (source, error) {
	if scope == Uncommitted {
		return workFile(ctx, dir, path)
	}
	return treeFile(ctx, dir, revs[1], path)
}

// ReadRaw gives the content of one side, for files that ReadFile can show.
func ReadRaw(ctx context.Context, dir string, scope Scope, p Pair, path string, old, ignored bool, limit int) ([]byte, error) {
	revs, err := revsOf(ctx, dir, scope, p)
	if err != nil {
		return nil, err
	}
	var src source
	if old {
		src, err = treeFile(ctx, dir, revs[0], path)
	} else {
		src, err = newSide(ctx, dir, scope, revs, path)
	}
	if err == nil && src.read == nil && !old && ignored && isIgnored(ctx, dir, path) {
		src, err = diskFile(dir, path)
	}
	if err != nil {
		return nil, err
	}
	if src.read == nil {
		return nil, ErrNoFile
	}
	if src.size > int64(limit) {
		return nil, ErrTooLarge
	}
	data, err := src.read()
	if err == nil && len(data) > limit { // it grew
		return nil, ErrTooLarge
	}
	return data, err
}

// A renamed file needs its old path too.
func ReadFile(ctx context.Context, dir string, scope Scope, p Pair, path, oldPath string, noSpace, ignored bool) (*WholeFile, error) {
	revs, err := revsOf(ctx, dir, scope, p)
	if err != nil {
		return nil, err
	}
	src, err := newSide(ctx, dir, scope, revs, path)
	if err != nil {
		return nil, err
	}
	w := &WholeFile{Path: path}
	if src.read == nil && ignored && isIgnored(ctx, dir, path) {
		if src, err = diskFile(dir, path); err != nil {
			return nil, err
		}
		w.Ignored = src.read != nil
	}
	w.Status, w.Note = src.status, src.note
	if src.size > maxFile {
		w.TooLarge = true
		return w, nil
	}

	paths := []string{path}
	if oldPath != "" {
		paths = append(paths, oldPath)
	}
	files, err := patch(ctx, dir, paths, 0, nil, append(wholeArgs(noSpace), revs...)...)
	if err != nil {
		return nil, err
	}
	if noSpace && len(files) == 0 && src.read != nil && src.status == "" {
		// Git leaves out a file without other changes. Then its lines are those of
		// the file itself, below.
		all, err := patch(ctx, dir, paths, 1, nil, revs...)
		if err != nil {
			return nil, err
		}
		for _, f := range all {
			if f.Path == path {
				w.Status, w.Note = f.Status, spaceOnly
			}
		}
	}
	changed := false
	for _, f := range files {
		if f.Path != path {
			continue
		}
		changed = true
		w.Status, w.Binary, w.Hash = f.Status, f.Binary, f.Hash
		if f.Note != "" {
			w.Note = f.Note
		}
		for _, h := range f.Hunks {
			w.Lines = append(w.Lines, h.Lines...)
		}
	}
	if !changed && src.read == nil {
		return nil, ErrNoFile
	}
	// Without changed lines the diff has no content, so read the file itself.
	if len(w.Lines) == 0 && !w.Binary && src.read != nil {
		data, err := src.read()
		if err != nil {
			return nil, err
		}
		if len(data) > maxFile { // it grew
			w.TooLarge = true
			return w, nil
		}
		sum := sha256.Sum256(data)
		w.Hash = hex.EncodeToString(sum[:8])
		w.fill(data)
	}
	w.trim()
	return w, nil
}

func (w *WholeFile) fill(data []byte) {
	if isBinary(data) {
		w.Binary = true
		return
	}
	if len(data) == 0 {
		return
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	w.Lines = make([]Line, len(lines))
	for i, l := range lines {
		w.Lines[i] = Line{Kind: "ctx", Old: i + 1, New: i + 1, Text: strings.ToValidUTF8(l, "\uFFFD")}
		if w.Status == "added" {
			w.Lines[i].Kind, w.Lines[i].Old = "add", 0
		}
	}
}

func (w *WholeFile) trim() {
	if len(w.Lines) > maxRows {
		w.Lines = w.Lines[:maxRows]
		w.Note = fmt.Sprintf("Only the first %d lines are shown.", maxRows)
	}
	for i := range w.Lines {
		l := &w.Lines[i]
		if len(l.Text) > maxLineBytes {
			end := maxLineBytes
			for !utf8.RuneStart(l.Text[end]) {
				end--
			}
			l.Text = l.Text[:end] + " … (the rest of this line is not shown)"
		}
	}
}

// read is nil when there is no such file.
type source struct {
	status string
	note   string
	size   int64
	read   func() ([]byte, error)
}

func workFile(ctx context.Context, dir, path string) (source, error) {
	var src source
	out, err := run(ctx, dir, "ls-files", "-t", "--cached", "--others", "--exclude-standard", "-z", "--", path)
	if err != nil {
		return src, err
	}
	listed := false
	for _, e := range strings.Split(out, "\x00") {
		if tag, name, ok := strings.Cut(e, " "); ok && name == path {
			listed = true
			if tag == "?" {
				src.status = "added"
			}
		}
	}
	if !listed {
		return src, nil
	}
	status := src.status
	src, err = diskFile(dir, path)
	src.status = status
	return src, err
}

func diskFile(dir, path string) (source, error) {
	var src source
	// A Root does not follow symbolic links that leave the repository.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return src, err
	}
	defer root.Close()
	name := filepath.FromSlash(path)
	st, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return src, nil
	}
	if err != nil {
		return src, err
	}
	switch {
	case st.Mode()&os.ModeSymlink != 0:
		target, err := root.Readlink(name)
		if err != nil {
			return src, err
		}
		src.note = "Symbolic link"
		src.read = func() ([]byte, error) { return []byte(target), nil }
	case st.Mode().IsRegular():
		src.size = st.Size()
		src.read = func() ([]byte, error) {
			root, err := os.OpenRoot(dir)
			if err != nil {
				return nil, err
			}
			defer root.Close()
			f, err := root.Open(name)
			if err != nil {
				return nil, err
			}
			defer f.Close()
			return io.ReadAll(io.LimitReader(f, maxFile+1))
		}
	default:
		src.note = "Not a regular file"
		src.read = func() ([]byte, error) { return nil, nil }
	}
	return src, nil
}

func treeFile(ctx context.Context, dir, commit, path string) (source, error) {
	var src source
	out, err := run(ctx, dir, "ls-tree", "-l", "-z", "--full-tree", commit, "--", path)
	if err != nil {
		return src, err
	}
	for _, e := range strings.Split(out, "\x00") {
		info, name, _ := strings.Cut(e, "\t")
		f := strings.Fields(info) // mode, type, ID, size
		if name != path || len(f) != 4 {
			continue
		}
		switch f[1] {
		case "blob":
			src.size, _ = strconv.ParseInt(f[3], 10, 64)
			if f[0] == "120000" {
				src.note = "Symbolic link"
			}
			src.read = func() ([]byte, error) {
				data, err := run(ctx, dir, "cat-file", "blob", f[2])
				return []byte(data), err
			}
		case "commit":
			src.note = "Submodule"
			src.read = func() ([]byte, error) { return []byte(f[2]), nil }
		}
	}
	return src, nil
}
