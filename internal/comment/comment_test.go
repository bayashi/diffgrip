package comment

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bayashi/diffgrip/internal/store"
)

func TestFindFollowsMovedCode(t *testing.T) {
	c := store.Comment{StartLine: 5, Code: []string{"a", "b"}}
	lines := map[int]string{1: "a", 2: "b", 7: "a", 8: "b", 9: "a"}
	if n, ok := Find(lines, c); !ok || n != 7 {
		t.Errorf("got %d %v, want the closest full match at 7", n, ok)
	}
	if _, ok := Find(map[int]string{5: "a", 6: "changed"}, c); ok {
		t.Error("changed code must not match")
	}
}

func TestFormat(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("// new\nx := 1\ny := 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := Format(Items(root, []store.Comment{
		{ID: "1", Path: "a.go", Side: "new", StartLine: 1, EndLine: 2, Code: []string{"x := 1", "y := 2"}, Body: "Rename these"},
		{ID: "2", Path: "a.go", Side: "new", StartLine: 3, EndLine: 3, Code: []string{"gone"}, Body: "Why?"},
	}))
	for _, want := range []string{
		"# Repository: " + root,
		"a.go:L2-L3 [comment 1]\n> x := 1\n> y := 2\nRename these",
		"a.go:L3 (the code has changed since this comment) [comment 2]",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}
