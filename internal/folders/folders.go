package folders

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

type Folder struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	IsRepo bool   `json:"isRepo"`
}

type Listing struct {
	Path    string   `json:"path"`
	Parent  string   `json:"parent"` // "" at the top
	IsRepo  bool     `json:"isRepo"`
	Folders []Folder `json:"folders"`
}

func List(path string) (*Listing, error) {
	path = filepath.Clean(path)
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	l := &Listing{Path: path, IsRepo: isRepo(path), Folders: []Folder{}}
	if parent := filepath.Dir(path); parent != path {
		l.Parent = parent
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		full := filepath.Join(path, e.Name())
		if e.Type()&fs.ModeSymlink != 0 {
			if st, err := os.Stat(full); err != nil || !st.IsDir() {
				continue
			}
		} else if !e.IsDir() {
			continue
		}
		l.Folders = append(l.Folders, Folder{Name: e.Name(), Path: full, IsRepo: isRepo(full)})
	}
	slices.SortFunc(l.Folders, func(a, b Folder) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return l, nil
}

func isRepo(path string) bool {
	_, err := os.Lstat(filepath.Join(path, ".git"))
	return err == nil
}

// Fingerprint identifies one clone. The web UI computes the same value from a
// dropped folder: SHA-256 of .git/config, a zero byte and .git/logs/HEAD. In a
// linked worktree, .git is a file, and its content takes the place of config.
func Fingerprint(root string) string {
	git := filepath.Join(root, ".git")
	config, err := os.ReadFile(git)
	var log []byte
	if err != nil {
		config, _ = os.ReadFile(filepath.Join(git, "config"))
		log, _ = os.ReadFile(filepath.Join(git, "logs", "HEAD"))
	}
	sum := sha256.Sum256(slices.Concat(config, []byte{0}, log))
	return hex.EncodeToString(sum[:])
}

const maxDepth = 6

func Roots() []string {
	var roots []string
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots, home)
	}
	if os.Getenv("WSL_DISTRO_NAME") != "" {
		drives, _ := filepath.Glob("/mnt/[a-z]")
		roots = append(roots, drives...)
	}
	return roots
}

func skip(name string) bool {
	switch name {
	case "node_modules", "AppData", "ProgramData", "Program Files", "Program Files (x86)", "Windows":
		return true
	}
	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "$")
}

func Locate(ctx context.Context, name, fingerprint string, parents, roots []string) []string {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return []string{}
	}
	var (
		mu    sync.Mutex
		found = []string{}
		wg    sync.WaitGroup
		slots = make(chan struct{}, 32) // folders read at once
	)
	check := func(path string) {
		if !isRepo(path) || Fingerprint(path) != fingerprint {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if !slices.Contains(found, path) {
			found = append(found, path)
		}
	}
	var visit func(path string, depth int)
	visit = func(path string, depth int) {
		slots <- struct{}{}
		defer func() { <-slots }()
		if ctx.Err() != nil {
			return
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return // skip what cannot be read
		}
		if depth > 0 && slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return e.Name() == ".git" }) {
			if filepath.Base(path) == name {
				check(path)
			}
			return
		}
		if depth == maxDepth {
			return
		}
		for _, e := range entries {
			if e.IsDir() && !skip(e.Name()) {
				wg.Go(func() { visit(filepath.Join(path, e.Name()), depth+1) })
			}
		}
	}
	for _, p := range parents {
		wg.Go(func() { check(filepath.Join(p, name)) })
	}
	for _, r := range roots {
		wg.Go(func() { visit(r, 0) })
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done(): // a drive may not answer
	}
	mu.Lock()
	defer mu.Unlock()
	return slices.Sorted(slices.Values(found))
}

var (
	drivePath = regexp.MustCompile(`^([A-Za-z]):[\\/]`)
	wslPath   = regexp.MustCompile(`(?i)^[\\/]{2}wsl(?:\.localhost|\$)[\\/][^\\/]+`)
)

// Normalize cleans up a typed or pasted path: quotes from "Copy as path", "~",
// and, inside WSL, Windows paths.
func Normalize(path string) string {
	path = strings.Trim(strings.TrimSpace(path), `"`)
	if path == "~" || strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(home, path[1:])
		}
	}
	if os.Getenv("WSL_DISTRO_NAME") == "" {
		return path
	}
	if m := drivePath.FindStringSubmatch(path); m != nil {
		return "/mnt/" + strings.ToLower(m[1]) + "/" + strings.ReplaceAll(path[3:], `\`, "/")
	}
	if m := wslPath.FindString(path); m != "" {
		return "/" + strings.TrimLeft(strings.ReplaceAll(path[len(m):], `\`, "/"), "/")
	}
	return path
}
