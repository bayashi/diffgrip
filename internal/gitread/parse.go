package gitread

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
)

// Old or New is 0 when the line does not exist on that side.
type Line struct {
	Kind string `json:"kind"` // "add", "del" or "ctx"
	Old  int    `json:"old,omitempty"`
	New  int    `json:"new,omitempty"`
	Text string `json:"text"`
}

type Hunk struct {
	Header string `json:"header"`
	Lines  []Line `json:"lines"`
}

type File struct {
	Path      string `json:"path"`
	OldPath   string `json:"oldPath,omitempty"`
	Status    string `json:"status"` // "added", "deleted", "modified" or "renamed"
	Binary    bool   `json:"binary,omitempty"`
	TooLarge  bool   `json:"tooLarge,omitempty"`
	Note      string `json:"note,omitempty"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	Hash      string `json:"hash"` // identifies this file's change
	Hunks     []Hunk `json:"hunks"`
	Later     int    `json:"later,omitempty"` // rows of the hunks that Budget left out; File reads them
	SpaceOnly bool   `json:"-"`               // the changes were left out by IgnoreSpace
}

// maxLines is the number of diff lines above which a file's content is dropped.
const maxLines = 20000

// Budget limits how many lines a Diff holds, so that very many files do not
// fill the memory. nil means no limit.
type Budget struct {
	Lines int
	Keep  func(path string) bool // these keep their lines anyway; can be nil
}

func (b *Budget) fit(f *File) {
	if b == nil || len(f.Hunks) == 0 {
		return
	}
	n := 0
	for _, h := range f.Hunks {
		n += len(h.Lines)
	}
	if n > b.Lines && (b.Keep == nil || !b.Keep(f.Path)) {
		f.Later, f.Hunks = n+len(f.Hunks), []Hunk{}
		return
	}
	b.Lines -= n
}

func parsePatch(patch string, limit int, b *Budget) []File {
	files := []File{}
	for patch != "" {
		// Content lines always start with ' ', '+', '-' or '\', so this
		// marker can only be a file header.
		next := strings.Index(patch[1:], "\ndiff --git ")
		section := patch
		if next >= 0 {
			section, patch = patch[:next+2], patch[next+2:]
		} else {
			patch = ""
		}
		if strings.HasPrefix(section, "diff --git ") {
			f := parseFile(section, limit)
			b.fit(&f)
			files = append(files, f)
		}
	}
	return files
}

func parseFile(section string, limit int) File {
	sum := sha256.Sum256([]byte(section))
	f := File{Status: "modified", Hash: hex.EncodeToString(sum[:8]), Hunks: []Hunk{}}
	lines := strings.Split(strings.TrimSuffix(section, "\n"), "\n")

	oldPath, newPath := splitGitHeader(strings.TrimPrefix(lines[0], "diff --git "))
	var oldMode, newMode string
	i := 1
	for ; i < len(lines) && !strings.HasPrefix(lines[i], "@@ "); i++ {
		l := lines[i]
		switch {
		case strings.HasPrefix(l, "new file mode "):
			f.Status = "added"
		case strings.HasPrefix(l, "deleted file mode "):
			f.Status = "deleted"
		case strings.HasPrefix(l, "rename from "):
			f.Status = "renamed"
			oldPath = unquote(strings.TrimPrefix(l, "rename from "))
		case strings.HasPrefix(l, "rename to "):
			newPath = unquote(strings.TrimPrefix(l, "rename to "))
		case strings.HasPrefix(l, "old mode "):
			oldMode = strings.TrimPrefix(l, "old mode ")
		case strings.HasPrefix(l, "new mode "):
			newMode = strings.TrimPrefix(l, "new mode ")
		case strings.HasPrefix(l, "Binary files "):
			f.Binary = true
		case strings.HasPrefix(l, "--- "):
			if p := headerPath(l[4:], "a/"); p != "" {
				oldPath = p
			}
		case strings.HasPrefix(l, "+++ "):
			if p := headerPath(l[4:], "b/"); p != "" {
				newPath = p
			}
		}
	}
	if oldMode != "" && newMode != "" {
		f.Note = "Mode changed from " + oldMode + " to " + newMode
	}
	f.Path = newPath
	if f.Status == "deleted" {
		f.Path = oldPath
	}
	if f.Status == "renamed" {
		f.OldPath = oldPath
	}

	total := len(lines) - i
	var oldNo, newNo int
	for ; i < len(lines); i++ {
		l := lines[i]
		if strings.HasPrefix(l, "@@ ") {
			oldNo, newNo = hunkStarts(l)
			f.Hunks = append(f.Hunks, Hunk{Header: l, Lines: []Line{}})
			continue
		}
		if l == "" || len(f.Hunks) == 0 {
			continue
		}
		h := &f.Hunks[len(f.Hunks)-1]
		text := strings.ToValidUTF8(l[1:], "\uFFFD")
		switch l[0] {
		case '+':
			h.Lines = append(h.Lines, Line{Kind: "add", New: newNo, Text: text})
			newNo++
			f.Additions++
		case '-':
			h.Lines = append(h.Lines, Line{Kind: "del", Old: oldNo, Text: text})
			oldNo++
			f.Deletions++
		case ' ':
			h.Lines = append(h.Lines, Line{Kind: "ctx", Old: oldNo, New: newNo, Text: text})
			oldNo++
			newNo++
		}
	}
	if limit > 0 && total > limit {
		f.TooLarge = true
		f.Hunks = []Hunk{}
	}
	return f
}

// hunkStarts reads the start lines from "@@ -1,2 +3,4 @@".
func hunkStarts(header string) (oldNo, newNo int) {
	parts := strings.Fields(header)
	if len(parts) < 3 {
		return 0, 0
	}
	start := func(s string) int {
		s, _, _ = strings.Cut(s[1:], ",")
		n, _ := strconv.Atoi(s)
		return n
	}
	return start(parts[1]), start(parts[2])
}

// splitGitHeader handles "a/x b/x". Git omits other path headers only when both
// names are equal, so an unquoted header can be split in the middle.
func splitGitHeader(s string) (string, string) {
	if strings.HasPrefix(s, `"`) {
		for i := 1; i < len(s); i++ {
			if s[i] == '\\' {
				i++
			} else if s[i] == '"' {
				p := strings.TrimPrefix(unquote(s[:i+1]), "a/")
				return p, p
			}
		}
	}
	if len(s) < 5 {
		return s, s
	}
	p := strings.TrimPrefix(s[:len(s)/2], "a/")
	return p, p
}

func headerPath(s, prefix string) string {
	s = strings.TrimSuffix(s, "\t") // Git adds a tab after names with spaces
	if s == "/dev/null" {
		return ""
	}
	return strings.TrimPrefix(unquote(s), prefix)
}

// unquote decodes Git's C-style quoted paths.
func unquote(s string) string {
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return s
	}
	s = s[1 : len(s)-1]
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		if s[i] >= '0' && s[i] <= '3' && i+2 < len(s) {
			if n, err := strconv.ParseUint(s[i:i+3], 8, 8); err == nil {
				b.WriteByte(byte(n))
				i += 2
				continue
			}
		}
		if j := strings.IndexByte(`abtnvfr`, s[i]); j >= 0 {
			b.WriteByte("\a\b\t\n\v\f\r"[j])
		} else {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
