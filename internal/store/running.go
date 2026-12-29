package store

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strconv"
)

func (s *Store) runningDir() string { return filepath.Join(s.DataDir, "running") }

// Call the result when the app ends.
func (s *Store) SetRunning(port int) (end func(), err error) {
	if err := os.MkdirAll(s.runningDir(), 0o700); err != nil {
		return nil, err
	}
	path := filepath.Join(s.runningDir(), strconv.Itoa(port))
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		return nil, err
	}
	return func() { os.Remove(path) }, nil
}

// The latest is first. An app that was killed can still be there.
func (s *Store) Running() []int {
	type app struct {
		port int
		at   int64
	}
	var apps []app
	files, _ := os.ReadDir(s.runningDir())
	for _, f := range files {
		port, err := strconv.Atoi(f.Name())
		info, infoErr := f.Info()
		if err == nil && infoErr == nil {
			apps = append(apps, app{port, info.ModTime().UnixNano()})
		}
	}
	slices.SortFunc(apps, func(a, b app) int { return cmp.Compare(b.at, a.at) })
	ports := make([]int, len(apps))
	for i, a := range apps {
		ports[i] = a.port
	}
	return ports
}
