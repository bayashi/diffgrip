package gitread

import (
	"context"
	"errors"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// A folder ends with "/" and stands for all that is in it, so this stays fast
// when there is a node_modules.
func Ignored(ctx context.Context, dir string) ([]string, error) {
	out, err := run(ctx, dir, "ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "-z")
	if err != nil || out == "" {
		return nil, err
	}
	all := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	// Git also names a folder that it does not ignore when all in it is ignored,
	// and then what is in it.
	parents := map[string]bool{}
	for _, p := range all {
		for dir := path.Dir(strings.TrimSuffix(p, "/")); dir != "."; dir = path.Dir(dir) {
			parents[dir+"/"] = true
		}
	}
	return slices.DeleteFunc(all, func(p string) bool { return parents[p] }), nil
}

// ErrNoFolder is shown to people.
var ErrNoFolder = errors.New("This folder is not here any more.") //nolint:staticcheck

func IgnoredFolder(ctx context.Context, dir, folder string) ([]string, error) {
	if !isIgnored(ctx, dir, folder) {
		return nil, ErrNoFolder
	}
	root, err := os.OpenRoot(dir) // does not follow links out of the repository
	if err != nil {
		return nil, err
	}
	defer root.Close()
	f, err := root.Open(filepath.FromSlash(folder))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoFolder
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, err := f.ReadDir(-1)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, e := range entries {
		if inGit(e.Name()) {
			continue
		}
		name := path.Join(folder, e.Name())
		if e.IsDir() { // not a link to a folder, which could lead back here
			name += "/"
		}
		out = append(out, name)
	}
	return out, nil
}

func isIgnored(ctx context.Context, dir, name string) bool {
	if inGit(name) {
		return false
	}
	// "./" keeps Git from reading a ":" at the start as something special. It fails
	// for a path that is not ignored, or that goes through a symbolic link.
	_, err := run(ctx, dir, "check-ignore", "--quiet", "--", "./"+name)
	return err == nil
}

func inGit(name string) bool {
	return slices.ContainsFunc(strings.Split(name, "/"), func(part string) bool { return strings.EqualFold(part, ".git") })
}
