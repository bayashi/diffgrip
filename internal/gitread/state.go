package gitread

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// State is a short text that differs when the diff may have changed. It costs
// less than the diff, because it reads no contents. latest is the newest time
// that a changed file was written, if there is one.
func State(ctx context.Context, dir string, scope Scope, p Pair) (state string, latest time.Time, err error) {
	h := sha256.New()
	switch scope {
	case Branched:
		into, from, err := sides(ctx, dir, p)
		if err != nil {
			return "", latest, err
		}
		fmt.Fprintf(h, "%q", []string{into.name, into.commit, from.name, from.commit})
	case Uncommitted:
		branch, err := Branch(ctx, dir)
		if err != nil {
			return "", latest, err
		}
		out, err := run(ctx, dir, "status", "--porcelain", "-z", "--no-renames", "--untracked-files=all")
		if err != nil {
			return "", latest, err
		}
		fmt.Fprintf(h, "%q", []string{branch, Head(ctx, dir)})
		// Only the paths count: "git add" changes the letters before them and
		// their order, but not the diff.
		var paths []string
		for _, entry := range strings.Split(out, "\x00") {
			if len(entry) > 3 {
				paths = append(paths, entry[3:])
			}
		}
		slices.Sort(paths)
		for _, path := range slices.Compact(paths) {
			fmt.Fprintf(h, "%q", path)
			// Git says only that a file differs from the commit, not that it was
			// edited once more.
			if info, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(path))); err == nil {
				fmt.Fprintf(h, "%d %d %d", info.Size(), info.ModTime().UnixNano(), info.Mode())
				if info.ModTime().After(latest) {
					latest = info.ModTime()
				}
			}
		}
	default:
		if !scope.Valid() {
			return "", latest, ErrScope
		}
		// a commit never changes
	}
	return hex.EncodeToString(h.Sum(nil)), latest, nil
}
