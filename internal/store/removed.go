package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

type Removed struct {
	ID       string
	Name     string
	Comments []Comment
}

// removedFile keeps the name, because the ID does not have all of it.
type removedFile struct {
	Name string `json:"name"`
}

func (s *Store) removedPath(id string) string {
	return filepath.Join(s.sessionDir(id), "removed.json")
}

// Without comments there is nothing worth keeping.
func (s *Store) retire(id, name string) error {
	dir := s.sessionDir(id)
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return s.locked(id, dir, func() error {
		comments, err := s.allComments(id)
		if err != nil {
			return err
		}
		if len(comments) == 0 {
			return os.RemoveAll(dir)
		}
		return writeJSON(s.removedPath(id), removedFile{name})
	})
}

func (s *Store) allComments(id string) ([]Comment, error) {
	repos, err := os.ReadDir(s.sessionDir(id))
	if err != nil {
		return nil, err
	}
	var out []Comment
	for _, r := range repos {
		if !r.IsDir() {
			continue
		}
		c, err := readComments(filepath.Join(s.sessionDir(id), r.Name(), "comments.json"))
		if err != nil {
			return nil, err
		}
		out = append(out, c...)
	}
	return out, nil
}

func (s *Store) RemovedSessions() ([]Removed, error) {
	sessions, err := s.Sessions()
	if err != nil {
		return nil, err
	}
	dirs, err := os.ReadDir(filepath.Join(s.DataDir, "sessions"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var out []Removed
	for _, d := range dirs {
		id := d.Name()
		if !d.IsDir() || slices.ContainsFunc(sessions, func(p Session) bool { return p.ID == id }) {
			continue
		}
		// A person may have taken the session out of config.json by hand.
		f := removedFile{Name: id}
		if err := readJSON(s.removedPath(id), &f); err != nil {
			return nil, err
		}
		comments, err := s.allComments(id)
		if err != nil {
			return nil, err
		}
		out = append(out, Removed{ID: id, Name: f.Name, Comments: comments})
	}
	return out, nil
}

func (s *Store) DeleteRemoved(id string) error {
	sessions, err := s.Sessions()
	if err != nil {
		return err
	}
	if slices.ContainsFunc(sessions, func(p Session) bool { return p.ID == id }) {
		return nil
	}
	dir := s.sessionDir(id)
	return s.locked(id, dir, func() error { return os.RemoveAll(dir) })
}

type RemovedRepo struct {
	Session, SessionName string
	Path                 string
	Comments             []Comment
	dir                  string
}

// RemovedRepos are those with comments that a session does not have any more.
func (s *Store) RemovedRepos() ([]RemovedRepo, error) {
	sessions, err := s.Sessions()
	if err != nil {
		return nil, err
	}
	var out []RemovedRepo
	for _, p := range sessions {
		dirs, err := os.ReadDir(s.sessionDir(p.ID))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		for _, d := range dirs {
			if !d.IsDir() || p.has(d.Name()) {
				continue
			}
			path := filepath.Join(s.sessionDir(p.ID), d.Name(), "comments.json")
			var f commentsFile
			if err := readJSON(path, &f); err != nil {
				return nil, err
			}
			comments, err := readComments(path)
			if err != nil {
				return nil, err
			}
			if len(comments) > 0 {
				out = append(out, RemovedRepo{p.ID, p.Name, f.Repo, comments, d.Name()})
			}
		}
	}
	return out, nil
}

func (p Session) has(dir string) bool {
	return slices.ContainsFunc(p.Repos, func(root string) bool { return RepoID(root) == dir })
}

// It keeps a repository that came back to its session meanwhile.
func (s *Store) DeleteRemovedRepo(r RemovedRepo) error {
	sessions, err := s.Sessions()
	if err != nil {
		return err
	}
	if slices.ContainsFunc(sessions, func(p Session) bool { return p.ID == r.Session && p.has(r.dir) }) {
		return nil
	}
	dir := filepath.Join(s.sessionDir(r.Session), r.dir)
	return s.locked(r.Session, dir, func() error { return os.RemoveAll(dir) })
}
