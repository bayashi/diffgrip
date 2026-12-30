package gitread

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

type Scope string

const (
	// Uncommitted compares the work tree, including new files, with HEAD.
	Uncommitted Scope = "uncommitted"
	// Branched compares one branch with the point where it left another.
	Branched Scope = "branch"
	// commitScope and a full hash compare that commit with its first parent.
	commitScope = "commit:"
)

var fullHash = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

func (s Scope) commit() (string, bool) {
	id, ok := strings.CutPrefix(string(s), commitScope)
	return id, ok && fullHash.MatchString(id)
}

func (s Scope) Valid() bool {
	_, ok := s.commit()
	return ok || s == Uncommitted || s == Branched
}

type Diff struct {
	Files []File `json:"files"`
}

var ErrScope = errors.New("unknown diff scope")

// Read-only diff flags that also neutralize per-user and per-repository
// settings which would run programs or change the output format.
var diffArgs = []string{
	"diff", "--no-ext-diff", "--no-textconv", "--no-color", "--no-relative",
	"--src-prefix=a/", "--dst-prefix=b/", "--full-index", "--find-renames",
	"--submodule=short", "--unified=3", "--inter-hunk-context=0",
	"--output-indicator-new=+", "--output-indicator-old=-", "--output-indicator-context= ",
}

// wholeContext makes Git show all unchanged lines.
const wholeContext = "--unified=1000000000"

// Comparison holds commit IDs, so that several reads of it fit together even
// when someone commits in between.
type Comparison struct {
	dir   string
	scope Scope
	revs  []string
}

func Compare(ctx context.Context, dir string, scope Scope, p Pair) (*Comparison, error) {
	revs, err := revsOf(ctx, dir, scope, p)
	if err != nil {
		return nil, err
	}
	return &Comparison{dir, scope, revs}, nil
}

// Changed is the diff without its lines.
func Changed(ctx context.Context, dir string, scope Scope, p Pair) (*Diff, error) {
	c, err := Compare(ctx, dir, scope, p)
	if err != nil {
		return nil, err
	}
	return c.Diff(ctx, &Budget{})
}

func (c *Comparison) Diff(ctx context.Context, b *Budget) (*Diff, error) {
	files, err := patch(ctx, c.dir, nil, maxLines, b, c.revs...)
	if err != nil {
		return nil, err
	}
	if c.scope == Uncommitted {
		if files, err = addUntracked(ctx, c.dir, files, b); err != nil {
			return nil, err
		}
	}
	return &Diff{Files: files}, nil
}

// File is one file of the Diff, with its lines. A renamed file needs its old
// path too. The result is nil when the file has no changes.
func (c *Comparison) File(ctx context.Context, path, oldPath string, noSpace bool) (*File, error) {
	paths := []string{path}
	if oldPath != "" {
		paths = append(paths, oldPath)
	}
	files, err := patch(ctx, c.dir, paths, maxLines, nil, c.revs...)
	if err != nil {
		return nil, err
	}
	files = slices.DeleteFunc(files, func(f File) bool { return f.Path != path })
	if len(files) == 0 && c.scope == Uncommitted {
		if files, err = addUntracked(ctx, c.dir, nil, nil, path); err != nil {
			return nil, err
		}
		files = slices.DeleteFunc(files, func(f File) bool { return f.Path != path })
	}
	if len(files) == 0 {
		return nil, nil
	}
	d := &Diff{Files: files[:1]}
	if noSpace {
		err = c.IgnoreSpace(ctx, d, paths...)
	}
	return &d.Files[0], err
}

const ignoreSpace = "--ignore-all-space"

const spaceOnly = "Only whitespace changes"

// The files and their hashes stay, so a file does not vanish or lose its Viewed mark.
// Without paths, d must have all files.
func (c *Comparison) IgnoreSpace(ctx context.Context, d *Diff, paths ...string) error {
	later := map[string]bool{}
	for _, f := range d.Files {
		later[f.Path] = f.Later > 0
	}
	b := &Budget{Keep: func(path string) bool { return !later[path] }}
	files, err := patch(ctx, c.dir, paths, maxLines, b, append([]string{ignoreSpace}, c.revs...)...)
	if err != nil {
		return err
	}
	rest := map[string]File{}
	for _, f := range files {
		rest[f.Path] = f
	}
	for i := range d.Files {
		f := &d.Files[i]
		if f.Binary || f.Status != "modified" && f.Status != "renamed" || f.Additions+f.Deletions == 0 {
			continue
		}
		n := rest[f.Path] // Git leaves the file out when nothing remains
		f.TooLarge, f.Additions, f.Deletions, f.Hunks, f.Later = n.TooLarge, n.Additions, n.Deletions, n.Hunks, n.Later
		if f.Additions+f.Deletions == 0 {
			f.Hunks = []Hunk{}
			if f.SpaceOnly = true; f.Note == "" {
				f.Note = spaceOnly
			}
		}
	}
	return nil
}

// One read gives the whole file, so its lines always belong together, even when
// something edits it meanwhile. Files that Git does not track are left out:
// Diff already shows all of them.
func (c *Comparison) Whole(ctx context.Context, paths []string, noSpace bool) ([]File, error) {
	return patch(ctx, c.dir, paths, maxLines, nil, append(wholeArgs(noSpace), c.revs...)...)
}

func wholeArgs(noSpace bool) []string {
	if noSpace {
		return []string{wholeContext, ignoreSpace}
	}
	return []string{wholeContext}
}

func revsOf(ctx context.Context, dir string, scope Scope, p Pair) ([]string, error) {
	switch scope {
	case Uncommitted:
		if head, ok := commitOf(ctx, dir, "HEAD"); ok {
			return []string{head}, nil
		}
		tree, err := emptyTree(ctx, dir)
		return []string{tree}, err
	case Branched:
		return branchRevs(ctx, dir, p)
	}
	if id, ok := scope.commit(); ok {
		return commitRevs(ctx, dir, id)
	}
	return nil, ErrScope
}

func ListFiles(ctx context.Context, dir string, scope Scope, p Pair) ([]string, error) {
	if id, ok := scope.commit(); ok {
		return listTree(ctx, dir, id)
	}
	if scope == Branched {
		_, from, err := sides(ctx, dir, p)
		if err != nil {
			return nil, err
		}
		return listTree(ctx, dir, from.commit)
	}
	out, err := run(ctx, dir, "ls-files", "--cached", "--others", "--exclude-standard", "--deduplicate", "-z")
	if err != nil || out == "" {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00"), nil
}

// A limit of 0 keeps all.
func patch(ctx context.Context, dir string, paths []string, limit int, b *Budget, revs ...string) ([]File, error) {
	args := append(append([]string{}, diffArgs...), revs...)
	out, err := run(ctx, dir, append(append(args, "--"), paths...)...)
	if err != nil {
		return nil, err
	}
	return parsePatch(out, limit, b), nil
}

func commitRevs(ctx context.Context, dir, id string) ([]string, error) {
	if _, ok := commitOf(ctx, dir, id); !ok {
		return nil, errors.New("This commit is no longer in the repository.") //nolint:staticcheck // shown to people
	}
	parent, ok := commitOf(ctx, dir, id+"^1")
	if !ok {
		var err error
		if parent, err = emptyTree(ctx, dir); err != nil {
			return nil, err
		}
	}
	return []string{parent, id}, nil
}

// Without paths it adds all of them.
func addUntracked(ctx context.Context, dir string, files []File, b *Budget, paths ...string) ([]File, error) {
	out, err := run(ctx, dir, append([]string{"ls-files", "--others", "--exclude-standard", "-z", "--"}, paths...)...)
	if err != nil {
		return nil, err
	}
	for _, p := range strings.Split(out, "\x00") {
		if p == "" {
			continue
		}
		if f, ok := untracked(dir, p); ok {
			b.fit(&f)
			files = append(files, f)
		}
	}
	sort.SliceStable(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

func defaultBranch(ctx context.Context, dir string) (name, commit string, err error) {
	for _, ref := range []string{
		"refs/remotes/origin/HEAD",
		"refs/remotes/origin/main", "refs/heads/main",
		"refs/remotes/origin/master", "refs/heads/master",
	} {
		c, ok := commitOf(ctx, dir, ref)
		if !ok {
			continue
		}
		out, err := run(ctx, dir, "rev-parse", "--abbrev-ref", ref)
		if err != nil {
			return "", "", err
		}
		return strings.TrimSpace(out), c, nil
	}
	return "", "", errNoDefault
}

func emptyTree(ctx context.Context, dir string) (string, error) {
	out, err := run(ctx, dir, "rev-parse", "--show-object-format")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) == "sha256" {
		return "6ef19b41225c5369f1c104d45d8d85efa9b057b53b14b4b9b939dd74decc5321", nil
	}
	return "4b825dc642cb6eb9a060e54bf8d69288fbee4904", nil
}

const maxUntracked = 1 << 20

const sniffed = 8000 // bytes, as many as Git looks at

func isBinary(data []byte) bool {
	return bytes.IndexByte(data[:min(len(data), sniffed)], 0) >= 0
}

func startsBinary(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	head, _ := io.ReadAll(io.LimitReader(f, sniffed))
	return isBinary(head)
}

// It does not follow symbolic links, so a link cannot expose a file outside the repository.
func untracked(dir, path string) (File, bool) {
	f := File{Path: path, Status: "added", Hunks: []Hunk{}}
	full := filepath.Join(dir, filepath.FromSlash(path))
	st, err := os.Lstat(full)
	if err != nil {
		return f, false
	}
	var data []byte
	switch {
	case st.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(full)
		if err != nil {
			return f, false
		}
		data, f.Note = []byte(target), "Symbolic link"
	case !st.Mode().IsRegular():
		return f, false // nested repositories and special files
	case st.Size() > maxUntracked:
		f.Binary = startsBinary(full)
		f.TooLarge = !f.Binary
		f.Hash = fmt.Sprintf("%x-%x", st.Size(), st.ModTime().UnixNano())
		return f, true
	default:
		file, err := os.Open(full)
		if err != nil {
			f.Note = "Could not read this file"
			return f, true
		}
		defer file.Close()
		if data, err = io.ReadAll(io.LimitReader(file, maxUntracked+1)); err != nil {
			f.Note = "Could not read this file"
			return f, true
		}
	}
	sum := sha256.Sum256(append([]byte(path+"\x00"), data...))
	f.Hash = hex.EncodeToString(sum[:8])
	if isBinary(data) {
		f.Binary = true
		return f, true
	}
	if len(data) == 0 {
		return f, true
	}
	text := strings.ToValidUTF8(string(data), "\uFFFD")
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	f.Additions = len(lines)
	if len(lines) > maxLines {
		f.TooLarge = true
		return f, true
	}
	h := Hunk{Header: fmt.Sprintf("@@ -0,0 +1,%d @@", len(lines)), Lines: make([]Line, len(lines))}
	for i, l := range lines {
		h.Lines[i] = Line{Kind: "add", New: i + 1, Text: l}
	}
	f.Hunks = []Hunk{h}
	return f, true
}
