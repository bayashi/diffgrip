package store

import "path/filepath"

type View struct {
	// AllFiles is nil until the person chooses. Then UI.AllFiles counts.
	AllFiles *bool `json:"allFiles,omitempty"`
	Ignored  bool  `json:"ignored,omitempty"`
	// Scope is the chosen diff, or "" for the first one of the session.
	Scope string `json:"scope,omitempty"`
	// Folders holds the folders of the tree that the person opened (true) or
	// closed (false). The others follow their contents.
	Folders map[string]bool `json:"folders,omitempty"`
}

type viewsFile struct {
	Repos map[string]View `json:"repos"` // by path
}

func (s *Store) viewsPath(session string) string {
	return filepath.Join(s.sessionDir(session), "views.json")
}

func (s *Store) Views(session string) (map[string]View, error) {
	var f viewsFile
	err := readJSON(s.viewsPath(session), &f)
	return f.Repos, err
}

func (s *Store) SetView(session, repo string, edit func(*View)) error {
	return s.editViews(session, func(views map[string]View) {
		v := views[repo]
		if v.Folders == nil {
			v.Folders = map[string]bool{}
		}
		edit(&v)
		views[repo] = v
	})
}

func (s *Store) editViews(session string, edit func(map[string]View)) error {
	return s.locked(session, s.sessionDir(session), func() error {
		var f viewsFile
		if err := readJSON(s.viewsPath(session), &f); err != nil {
			return err
		}
		if f.Repos == nil {
			f.Repos = map[string]View{}
		}
		edit(f.Repos)
		return writeJSON(s.viewsPath(session), f)
	})
}
