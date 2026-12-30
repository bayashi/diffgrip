package store

import (
	"cmp"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/bayashi/diffgrip/internal/editor"
	"github.com/gofrs/flock"
)

type Store struct {
	ConfigDir string
	DataDir   string
}

func Default() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dir := func(env, winEnv string, fallback ...string) string {
		if runtime.GOOS == "windows" {
			env = winEnv
		}
		if v := os.Getenv(env); filepath.IsAbs(v) {
			return filepath.Join(v, "diffgrip")
		}
		return filepath.Join(append(append([]string{home}, fallback...), "diffgrip")...)
	}
	return &Store{
		ConfigDir: dir("XDG_CONFIG_HOME", "APPDATA", ".config"),
		DataDir:   dir("XDG_DATA_HOME", "LOCALAPPDATA", ".local", "share"),
	}, nil
}

type Session struct {
	ID    string   `json:"id,omitempty"`
	Name  string   `json:"name"`
	Repos []string `json:"repos"`
	// Scope is the diff to show first, "uncommitted" or "branch". Without it, that
	// is "uncommitted". What the person chose later is in Views.
	Scope string `json:"scope,omitempty"`
	// Into is the branch to compare with, by repository. The default branch is
	// used for the others, and when the branch is gone.
	Into map[string]string `json:"into,omitempty"`
}

func (s *Store) ConfigPath() string { return filepath.Join(s.ConfigDir, "config.json") }

// People edit this file by hand, so "~/" is accepted in paths.
func (s *Store) Sessions() ([]Session, error) {
	var cfg struct {
		Sessions []Session `json:"sessions"`
	}
	if err := readJSON(s.ConfigPath(), &cfg); err != nil {
		return nil, err
	}
	for i := range cfg.Sessions {
		p := &cfg.Sessions[i]
		p.ID = sessionID(p.ID, p.Name)
		for i, r := range p.Repos {
			p.Repos[i] = cleanPath(r)
		}
		into := make(map[string]string, len(p.Into))
		for r, branch := range p.Into {
			into[cleanPath(r)] = branch
		}
		p.Into = into
	}
	return cfg.Sessions, nil
}

func (p Session) RepoID(root string) string { return p.ID + ":" + RepoID(root) }

// A session that a person wrote into the file has no ID, and gets one from its name.
func sessionID(id, name string) string {
	if id == "" || strings.Trim(id, ".") == "" || unsafeName.MatchString(id) {
		return RepoID(name)
	}
	return id
}

func newSessionID() string { return "s" + randomHex(4) }

func randomHex(size int) string {
	b := make([]byte, size)
	rand.Read(b) // never returns an error
	return hex.EncodeToString(b)
}

func now() time.Time { return time.Now().UTC().Truncate(time.Millisecond) }

var (
	ErrSessionExists  = errors.New("a session with this name already exists")
	ErrSessionMissing = errors.New("session not found")
	ErrSessionName    = errors.New("enter a session name")
)

func (s *Store) AddSession(add Session) (string, error) {
	id := newSessionID()
	add.Name = cmp.Or(add.Name, id)
	return id, s.editSessions(func(ps *sessionList) error {
		if err := ps.checkName(add.Name); err != nil {
			return err
		}
		// Nothing reads createdAt yet. It is for sorting later.
		p := map[string]any{"id": id, "name": add.Name, "createdAt": time.Now().UTC().Format(time.RFC3339), "repos": []any{}}
		if add.Scope != "" {
			p["scope"] = add.Scope
		}
		if len(add.Into) > 0 {
			p["into"] = add.Into
		}
		*ps = append(*ps, p)
		for _, r := range add.Repos {
			if err := ps.addRepo(len(*ps)-1, r); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) RenameSession(id, to string) error {
	return s.editSessions(func(ps *sessionList) error {
		i := ps.index(id)
		if i < 0 {
			return ErrSessionMissing
		}
		if (*ps)[i]["name"] == to {
			return nil
		}
		if err := ps.checkName(to); err != nil {
			return err
		}
		(*ps)[i]["name"] = to
		return nil
	})
}

// An empty before means the end.
func (s *Store) MoveSession(id, before string) error {
	return s.editSessions(func(ps *sessionList) error {
		i := ps.index(id)
		if i < 0 || (before != "" && ps.index(before) < 0) {
			return ErrSessionMissing
		}
		if id == before {
			return nil
		}
		p := (*ps)[i]
		*ps = slices.Delete(*ps, i, i+1)
		j := len(*ps)
		if before != "" {
			j = ps.index(before)
		}
		*ps = slices.Insert(*ps, j, p)
		return nil
	})
}

func (s *Store) RemoveSession(id string) error {
	var name string
	err := s.editSessions(func(ps *sessionList) error {
		i := ps.index(id)
		if i < 0 {
			return ErrSessionMissing
		}
		name, _ = (*ps)[i]["name"].(string)
		*ps = slices.Delete(*ps, i, i+1)
		return nil
	})
	if err != nil {
		return err
	}
	return s.retire(id, name)
}

func (s *Store) AddRepo(session, repo string) error {
	return s.editSessions(func(ps *sessionList) error {
		i := ps.index(session)
		if i < 0 {
			return ErrSessionMissing
		}
		return ps.addRepo(i, repo)
	})
}

func (s *Store) RemoveRepo(session, repo string) error {
	err := s.editSessions(func(ps *sessionList) error {
		i := ps.index(session)
		if i < 0 {
			return ErrSessionMissing
		}
		return ps.removeRepo(i, repo)
	})
	if err != nil {
		return err
	}
	return s.editViews(session, func(v map[string]View) { delete(v, repo) })
}

var ErrRepoMissing = errors.New("this repository is not in the session any more")

// An empty before means the end.
func (s *Store) MoveRepo(session, repo, before string) error {
	return s.editSessions(func(ps *sessionList) error {
		i := ps.index(session)
		if i < 0 {
			return ErrSessionMissing
		}
		repos, err := ps.repos(i)
		if err != nil {
			return err
		}
		from := indexOf(repos, repo)
		if from < 0 {
			return ErrRepoMissing
		}
		if RepoID(repo) == before {
			return nil
		}
		r := repos[from]
		repos = slices.Delete(repos, from, from+1)
		to := len(repos)
		if before != "" {
			to = slices.IndexFunc(repos, func(r any) bool {
				path, ok := r.(string)
				return ok && RepoID(cleanPath(path)) == before
			})
			if to < 0 {
				return ErrRepoMissing
			}
		}
		(*ps)[i]["repos"] = slices.Insert(repos, to, r)
		return nil
	})
}

// sessionList is the raw "sessions" list, so that unknown settings survive.
type sessionList []map[string]any

func (ps sessionList) index(id string) int {
	return slices.IndexFunc(ps, func(p map[string]any) bool { return p["id"] == id })
}

// checkName keeps two tabs from looking the same.
func (ps sessionList) checkName(name string) error {
	if name == "" || name != strings.TrimSpace(name) {
		return ErrSessionName
	}
	if slices.ContainsFunc(ps, func(p map[string]any) bool { return p["name"] == name }) {
		return ErrSessionExists
	}
	return nil
}

// People can copy a session together with its ID.
func (ps sessionList) fixIDs() error {
	seen := map[string]bool{}
	for _, p := range ps {
		id, _ := p["id"].(string)
		name, _ := p["name"].(string)
		id = sessionID(id, name)
		if seen[id] {
			id = newSessionID()
		}
		seen[id] = true
		p["id"] = id
	}
	return nil
}

func (ps sessionList) repos(i int) ([]any, error) {
	if ps[i]["repos"] == nil {
		return nil, nil
	}
	repos, ok := ps[i]["repos"].([]any)
	if !ok {
		return nil, errors.New(`config.json: "repos" must be a list`)
	}
	return repos, nil
}

func (ps sessionList) addRepo(i int, repo string) error {
	repos, err := ps.repos(i)
	if err == nil && indexOf(repos, repo) < 0 {
		ps[i]["repos"] = append(repos, repo)
	}
	return err
}

func (ps sessionList) removeRepo(i int, repo string) error {
	repos, err := ps.repos(i)
	if j := indexOf(repos, repo); j >= 0 {
		ps[i]["repos"] = slices.Delete(repos, j, j+1)
	}
	if into, ok := ps[i]["into"].(map[string]any); ok {
		maps.DeleteFunc(into, func(path string, _ any) bool { return cleanPath(path) == repo })
	}
	return err
}

func indexOf(repos []any, repo string) int {
	return slices.IndexFunc(repos, func(r any) bool {
		path, ok := r.(string)
		return ok && cleanPath(path) == repo
	})
}

func cleanPath(p string) string {
	if rest, ok := strings.CutPrefix(p, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, rest)
		}
	}
	return filepath.Clean(p)
}

func (s *Store) EnsureIDs() error {
	var cfg struct {
		Sessions []struct{ ID, Name string }
	}
	if err := readJSON(s.ConfigPath(), &cfg); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, p := range cfg.Sessions {
		if seen[p.ID] || sessionID(p.ID, p.Name) != p.ID {
			return s.editSessions(func(*sessionList) error { return nil })
		}
		seen[p.ID] = true
	}
	return nil
}

func (s *Store) editSessions(edit func(*sessionList) error) error {
	return s.editConfig(func(cfg map[string]any) error {
		raw, ok := cfg["sessions"].([]any)
		if !ok && cfg["sessions"] != nil {
			return errors.New(`config.json: "sessions" must be a list`)
		}
		ps := sessionList{}
		for _, r := range raw {
			p, ok := r.(map[string]any)
			if !ok {
				return errors.New(`config.json: each session must be an object`)
			}
			ps = append(ps, p)
		}
		if err := ps.fixIDs(); err != nil {
			return err
		}
		if err := edit(&ps); err != nil {
			return err
		}
		cfg["sessions"] = ps
		return nil
	})
}

func (s *Store) editConfig(edit func(map[string]any) error) error {
	return s.locked("config", s.ConfigDir, func() error {
		cfg := map[string]any{}
		if err := readJSON(s.ConfigPath(), &cfg); err != nil {
			return err
		}
		if err := edit(cfg); err != nil {
			return err
		}
		return writeJSON(s.ConfigPath(), cfg)
	})
}

type UI struct {
	SidebarWidth int    `json:"sidebarWidth"` // pixels
	BranchSort   string `json:"branchSort"`   // the list of branches: "recent" or "name"
	Session      string `json:"session"`      // the last open session; it may be gone
	Theme        string `json:"theme"`        // "system" or a color theme that the page has
	FontSize     int    `json:"fontSize"`     // pixels of the body text
	IgnoreSpace  bool   `json:"ignoreSpace"`
	DiffView     string `json:"diffView"` // "unified" or "split"
	StickyHeader bool   `json:"stickyHeader"`
	MarkUnseen   bool   `json:"markUnseen"` // invisible characters
	ShowSpaces   bool   `json:"showSpaces"`
	AllFiles     bool   `json:"allFiles"`   // for repositories where the person did not choose
	EditBinary   bool   `json:"editBinary"` // Open in Editor for binary files
	TabAction    string `json:"tabAction"`  // where tabs have the button to remove a session: "left", "right" or "menu"
	CommitRows   int    `json:"commitRows"` // how many commits the list shows without scrolling
	// FetchOnReload lets the reload button run "git fetch".
	FetchOnReload bool `json:"fetchOnReload"`
}

const minSidebar, maxSidebar = 200, 800
const minFont, maxFont = 10, 18
const minCommits, maxCommits = 1, 100 // the page gets 100 commits at most

var tabActions = []string{"left", "right", "menu"} // the first is the default

var themeName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

func (s *Store) UI() (UI, error) {
	var cfg struct {
		UI UI `json:"ui"`
	}
	cfg.UI.StickyHeader = true // unless config.json says otherwise
	cfg.UI.MarkUnseen = true
	err := readJSON(s.ConfigPath(), &cfg)
	if cfg.UI.SidebarWidth < minSidebar || cfg.UI.SidebarWidth > maxSidebar {
		cfg.UI.SidebarWidth = 350
	}
	if cfg.UI.BranchSort != "name" {
		cfg.UI.BranchSort = "recent"
	}
	if !themeName.MatchString(cfg.UI.Theme) {
		cfg.UI.Theme = "system"
	}
	if cfg.UI.FontSize < minFont || cfg.UI.FontSize > maxFont {
		cfg.UI.FontSize = 14
	}
	if cfg.UI.CommitRows < minCommits || cfg.UI.CommitRows > maxCommits {
		cfg.UI.CommitRows = 5
	}
	if !slices.Contains(tabActions, cfg.UI.TabAction) {
		cfg.UI.TabAction = tabActions[0]
	}
	if cfg.UI.DiffView != "split" {
		cfg.UI.DiffView = "unified"
	}
	return cfg.UI, err
}

func (s *Store) EditUI(edit func(*UI) error) error {
	return s.editUI(func(m map[string]any) error {
		ui, err := s.UI() // inside the lock, so that no change of another request is lost
		if err != nil {
			return err
		}
		if err := edit(&ui); err != nil {
			return err
		}
		m["sidebarWidth"] = min(max(ui.SidebarWidth, minSidebar), maxSidebar)
		m["branchSort"] = ui.BranchSort
		m["session"] = ui.Session
		m["ignoreSpace"] = ui.IgnoreSpace
		m["stickyHeader"] = ui.StickyHeader
		m["markUnseen"] = ui.MarkUnseen
		m["showSpaces"] = ui.ShowSpaces
		m["allFiles"] = ui.AllFiles
		m["editBinary"] = ui.EditBinary
		m["commitRows"] = min(max(ui.CommitRows, minCommits), maxCommits)
		m["fetchOnReload"] = ui.FetchOnReload
		if ui.DiffView == "unified" || ui.DiffView == "split" {
			m["diffView"] = ui.DiffView
		}
		if slices.Contains(tabActions, ui.TabAction) {
			m["tabAction"] = ui.TabAction
		}
		if themeName.MatchString(ui.Theme) {
			m["theme"] = ui.Theme
		}
		if ui.FontSize >= minFont && ui.FontSize <= maxFont {
			m["fontSize"] = ui.FontSize
		}
		return nil
	})
}

func (s *Store) SetLastSession(id string) error {
	return s.editUI(func(m map[string]any) error {
		m["session"] = id
		return nil
	})
}

func (s *Store) Editor() (editor.Command, error) {
	var cfg struct {
		Editor editor.Command `json:"editor"`
	}
	err := readJSON(s.ConfigPath(), &cfg)
	return cfg.Editor, err
}

func (s *Store) SetEditor(c editor.Command) error {
	return s.editConfig(func(cfg map[string]any) error {
		cfg["editor"] = c
		return nil
	})
}

func (s *Store) editUI(edit func(map[string]any) error) error {
	return s.editConfig(func(cfg map[string]any) error {
		m, _ := cfg["ui"].(map[string]any)
		if m == nil {
			m = map[string]any{}
		}
		if err := edit(m); err != nil {
			return err
		}
		cfg["ui"] = m
		return nil
	})
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func RepoID(root string) string {
	sum := sha256.Sum256([]byte(root))
	name := strings.Trim(unsafeName.ReplaceAllString(filepath.Base(root), "_"), ".")
	return name + "-" + hex.EncodeToString(sum[:4])
}

func (s *Store) sessionDir(session string) string {
	return filepath.Join(s.DataDir, "sessions", session)
}

func (s *Store) repoDir(session, root string) string {
	return filepath.Join(s.sessionDir(session), RepoID(root))
}

type Comment struct {
	ID         string   `json:"id"`
	Status     string   `json:"status"`               // "open" or "resolved"
	ResolvedBy string   `json:"resolvedBy,omitempty"` // "ai" when an agent resolved it
	Path       string   `json:"path"`
	Side       string   `json:"side"` // "old" or "new"
	StartLine  int      `json:"startLine"`
	EndLine    int      `json:"endLine"`
	Code       []string `json:"code"` // the commented lines, used to find them again
	// Before and After are the lines around the code, the nearest first. They
	// tell equal lines apart. Older comments do not have them.
	Before []string `json:"before,omitempty"`
	After  []string `json:"after,omitempty"`
	Body   string   `json:"body"`

	// Where the comment was written. Empty in comments from before this was kept.
	Scope  string `json:"scope,omitempty"`  // "uncommitted", "branch" or "commit"
	Branch string `json:"branch,omitempty"` // the branch on the page
	Commit string `json:"commit,omitempty"` // that commit, or the last one of the branch

	Replies []Reply `json:"replies,omitempty"` // the oldest first

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Reply struct {
	ID        string    `json:"id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type commentsFile struct {
	Repo     string             `json:"repo"`
	Comments map[string]Comment `json:"comments"`
}

var ErrNotFound = errors.New("comment not found")

func (s *Store) commentsPath(session, root string) string {
	return filepath.Join(s.repoDir(session, root), "comments.json")
}

func (s *Store) Comments(session, root string) ([]Comment, error) {
	return readComments(s.commentsPath(session, root))
}

func readComments(path string) ([]Comment, error) {
	var f commentsFile
	if err := readJSON(path, &f); err != nil {
		return nil, err
	}
	out := make([]Comment, 0, len(f.Comments))
	for _, c := range f.Comments {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b Comment) int {
		if n := a.CreatedAt.Compare(b.CreatedAt); n != 0 {
			return n
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out, nil
}

func (s *Store) AddComment(session, root string, c Comment) (Comment, error) {
	at := now()
	c.ID, c.Status, c.CreatedAt, c.UpdatedAt = randomHex(6), "open", at, at
	err := s.editComments(session, root, func(m map[string]Comment) error {
		m[c.ID] = c
		return nil
	})
	return c, err
}

func (s *Store) ResolveByAI(session, root string, ids []string) (found []string, err error) {
	comments, err := s.Comments(session, root)
	if err != nil || !slices.ContainsFunc(comments, func(c Comment) bool { return slices.Contains(ids, c.ID) }) {
		return nil, err
	}
	err = s.editComments(session, root, func(m map[string]Comment) error {
		for _, id := range ids {
			c, ok := m[id]
			if !ok {
				continue
			}
			found = append(found, id)
			if c.Status == "open" {
				c.Status, c.ResolvedBy, c.UpdatedAt = "resolved", "ai", now()
				m[id] = c
			}
		}
		return nil
	})
	return found, err
}

// nil leaves a field as it is.
func (s *Store) UpdateComment(session, root, id string, body, status *string) (Comment, error) {
	var saved Comment
	err := s.editComment(session, root, id, func(c *Comment) error {
		if body != nil {
			c.Body = *body
		}
		if status != nil {
			c.ResolvedBy = ""
			c.Status = *status
		}
		c.UpdatedAt = now()
		saved = *c
		return nil
	})
	return saved, err
}

// A reply opens a resolved comment again, because agents read only open ones.
func (s *Store) AddReply(session, root, id, body string) error {
	at := now()
	return s.editComment(session, root, id, func(c *Comment) error {
		c.Replies = append(c.Replies, Reply{ID: randomHex(6), Body: body, CreatedAt: at, UpdatedAt: at})
		c.Status, c.ResolvedBy = "open", ""
		return nil
	})
}

func (s *Store) UpdateReply(session, root, id, reply, body string) error {
	return s.editComment(session, root, id, func(c *Comment) error {
		i := slices.IndexFunc(c.Replies, func(r Reply) bool { return r.ID == reply })
		if i < 0 {
			return ErrNotFound
		}
		c.Replies[i].Body, c.Replies[i].UpdatedAt = body, now()
		return nil
	})
}

func (s *Store) DeleteReply(session, root, id, reply string) error {
	return s.editComment(session, root, id, func(c *Comment) error {
		n := len(c.Replies)
		c.Replies = slices.DeleteFunc(c.Replies, func(r Reply) bool { return r.ID == reply })
		if len(c.Replies) == n {
			return ErrNotFound
		}
		return nil
	})
}

func (s *Store) editComment(session, root, id string, edit func(*Comment) error) error {
	return s.editComments(session, root, func(m map[string]Comment) error {
		c, ok := m[id]
		if !ok {
			return ErrNotFound
		}
		if err := edit(&c); err != nil {
			return err
		}
		m[id] = c
		return nil
	})
}

func (s *Store) DeleteComment(session, root, id string) error {
	return s.editComments(session, root, func(m map[string]Comment) error {
		if _, ok := m[id]; !ok {
			return ErrNotFound
		}
		delete(m, id)
		return nil
	})
}

func (s *Store) DeleteComments(session, root string, ids []string) error {
	return s.editComments(session, root, func(m map[string]Comment) error {
		for _, id := range ids {
			delete(m, id)
		}
		return nil
	})
}

func (s *Store) editComments(session, root string, edit func(map[string]Comment) error) error {
	return s.locked(session, s.repoDir(session, root), func() error {
		var f commentsFile
		if err := readJSON(s.commentsPath(session, root), &f); err != nil {
			return err
		}
		f.Repo = root
		if f.Comments == nil {
			f.Comments = map[string]Comment{}
		}
		if err := edit(f.Comments); err != nil {
			return err
		}
		return writeJSON(s.commentsPath(session, root), f)
	})
}

type viewedFile struct {
	Repo string `json:"repo"`
	// Viewed maps "<scope>:<path>" to the hash of the change that was viewed.
	Viewed map[string]string `json:"viewed"`
}

func (s *Store) viewedPath(session, root string) string {
	return filepath.Join(s.repoDir(session, root), "viewed.json")
}

func (s *Store) Viewed(session, root string) (map[string]string, error) {
	var f viewedFile
	err := readJSON(s.viewedPath(session, root), &f)
	return f.Viewed, err
}

// An empty hash clears the mark.
func (s *Store) SetViewed(session, root, scope, path, hash string) error {
	return s.locked(session, s.repoDir(session, root), func() error {
		var f viewedFile
		if err := readJSON(s.viewedPath(session, root), &f); err != nil {
			return err
		}
		f.Repo = root
		if f.Viewed == nil {
			f.Viewed = map[string]string{}
		}
		if hash == "" {
			delete(f.Viewed, scope+":"+path)
		} else {
			f.Viewed[scope+":"+path] = hash
		}
		return writeJSON(s.viewedPath(session, root), f)
	})
}

// locked serializes writers of dir across processes, such as two running
// servers. The lock files are kept together, away from the data. They stay
// after use: deleting one could let two processes hold the same lock.
func (s *Store) locked(name, dir string, fn func() error) error {
	locks := filepath.Join(s.DataDir, "locks")
	for _, d := range []string{dir, locks} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	l := flock.New(filepath.Join(locks, name+".lock"))
	if err := l.Lock(); err != nil {
		return err
	}
	defer l.Unlock()
	return fn()
}

// readJSON leaves v unchanged when the file does not exist.
func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// writeJSON replaces the file in one step, so readers never see half of it.
func writeJSON(path string, v any) error {
	// Keep a config.json that is a symbolic link, as in dotfiles setups.
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		if path, err = filepath.EvalSymlinks(path); err != nil {
			return err
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	enc := json.NewEncoder(tmp)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err = enc.Encode(v)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
