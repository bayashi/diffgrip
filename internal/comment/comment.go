package comment

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bayashi/diffgrip/internal/gitread"
	"github.com/bayashi/diffgrip/internal/store"
)

func Find(lines map[int]string, c store.Comment) (start int, ok bool) {
	if len(c.Code) == 0 {
		return 0, false
	}
	best, most := -1, -1
	for n, text := range lines {
		if text != c.Code[0] || !matches(lines, n, c.Code) {
			continue
		}
		alike := same(lines, n-1, -1, c.Before) + same(lines, n+len(c.Code), 1, c.After)
		d, bd := abs(n-c.StartLine), abs(best-c.StartLine)
		if alike > most || alike == most && (d < bd || d == bd && n < best) {
			best, most = n, alike
		}
	}
	return best, best >= 0
}

func same(lines map[int]string, start, step int, want []string) int {
	for i, text := range want {
		if got, ok := lines[start+i*step]; !ok || got != text {
			return i
		}
	}
	return len(want)
}

func matches(lines map[int]string, start int, code []string) bool {
	for i, want := range code {
		if got, ok := lines[start+i]; !ok || got != want {
			return false
		}
	}
	return true
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func DiffLines(f gitread.File, side string) map[int]string {
	out := map[int]string{}
	for _, h := range f.Hunks {
		for _, l := range h.Lines {
			n := l.New
			if side == "old" {
				n = l.Old
			}
			if n > 0 {
				out[n] = l.Text
			}
		}
	}
	return out
}

func workTreeLines(root, path string) map[int]string {
	out := map[int]string{}
	if !filepath.IsLocal(filepath.FromSlash(path)) {
		return out
	}
	full := filepath.Join(root, filepath.FromSlash(path))
	if st, err := os.Lstat(full); err != nil || !st.Mode().IsRegular() {
		return out
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return out
	}
	text := strings.ToValidUTF8(string(data), "\uFFFD")
	for i, l := range strings.Split(text, "\n") {
		out[i+1] = l
	}
	return out
}

type Item struct {
	store.Comment
	Repo string `json:"repo"`
	// CurrentLine is where the code starts now, or 0 when it is gone or the
	// comment is on the old side.
	CurrentLine int `json:"currentLine"`
}

func Items(root string, comments []store.Comment) []Item {
	files := map[string]map[int]string{}
	out := make([]Item, 0, len(comments))
	for _, c := range comments {
		it := Item{Comment: c, Repo: root}
		if c.Side == "new" {
			if files[c.Path] == nil {
				files[c.Path] = workTreeLines(root, c.Path)
			}
			if n, ok := Find(files[c.Path], c); ok {
				it.CurrentLine = n
			}
		}
		out = append(out, it)
	}
	return out
}

func origin(c store.Comment) string {
	on := ""
	if c.Branch != "" {
		on = " on " + c.Branch
	}
	switch c.Scope {
	case "uncommitted":
		return " (on uncommitted changes" + on + ")"
	case "branch":
		return " (on branch " + c.Branch + ")"
	case "commit":
		return " (on commit " + c.Commit[:min(len(c.Commit), 12)] + on + ")"
	}
	return ""
}

func Format(items []Item) string {
	var b strings.Builder
	repo := ""
	for _, it := range items {
		if it.Repo != repo {
			repo = it.Repo
			fmt.Fprintf(&b, "# Repository: %s\n\n", repo)
		}
		start, note := it.StartLine, ""
		switch {
		case it.Side == "old":
			note = " (line numbers from before the change)"
		case it.CurrentLine > 0:
			start = it.CurrentLine
		default:
			note = " (the code has changed since this comment)"
		}
		end := start + it.EndLine - it.StartLine
		loc := fmt.Sprintf("L%d", start)
		if end > start {
			loc += fmt.Sprintf("-L%d", end)
		}
		fmt.Fprintf(&b, "%s:%s%s [comment %s]%s\n", it.Path, loc, note, it.ID, origin(it.Comment))
		for _, l := range it.Code {
			fmt.Fprintf(&b, "> %s\n", strings.TrimSuffix(l, "\r"))
		}
		fmt.Fprintf(&b, "%s\n", strings.TrimSpace(it.Body))
		for _, r := range it.Replies {
			fmt.Fprintf(&b, "\nAdded later: %s\n", strings.TrimSpace(r.Body))
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}
