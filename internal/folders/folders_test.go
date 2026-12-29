package folders

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func repo(t *testing.T, path, log string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(path, ".git", "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"config": "[core]\n", "logs/HEAD": log} {
		if err := os.WriteFile(filepath.Join(path, ".git", name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLocateTellsClonesApart(t *testing.T) {
	home, other := t.TempDir(), t.TempDir()
	a, b, c := filepath.Join(home, "x", "app"), filepath.Join(home, "y", "app"), filepath.Join(other, "app")
	repo(t, a, "one")
	repo(t, b, "two")
	repo(t, c, "three")
	ctx := context.Background()
	if got := Locate(ctx, "app", Fingerprint(b), nil, []string{home}); !slices.Equal(got, []string{b}) {
		t.Errorf("got %v, want %s", got, b)
	}
	if got := Locate(ctx, "app", Fingerprint(c), []string{other}, []string{home}); !slices.Equal(got, []string{c}) {
		t.Errorf("next to a known repository: got %v", got)
	}
	if got := Locate(ctx, "../app", Fingerprint(c), []string{home}, []string{home}); len(got) != 0 {
		t.Errorf("a name must not be a path: got %v", got)
	}
}

func TestListShowsFoldersOnly(t *testing.T) {
	dir := t.TempDir()
	repo(t, filepath.Join(dir, "app"), "")
	os.Mkdir(filepath.Join(dir, "docs"), 0o755)
	os.Mkdir(filepath.Join(dir, ".hidden"), 0o755)
	os.WriteFile(filepath.Join(dir, "file"), nil, 0o600)
	l, err := List(dir)
	if err != nil || len(l.Folders) != 2 || !l.Folders[0].IsRepo || l.Folders[1].IsRepo {
		t.Errorf("got %+v, err %v", l, err)
	}
}

func TestNormalizeInWSL(t *testing.T) {
	t.Setenv("WSL_DISTRO_NAME", "Ubuntu")
	for in, want := range map[string]string{
		`"C:\Users\me\app"`:                  "/mnt/c/Users/me/app",
		`\\wsl.localhost\Ubuntu\home\me\app`: "/home/me/app",
		`\\wsl$\Ubuntu`:                      "/",
		" /home/me ":                         "/home/me",
	} {
		if got := Normalize(in); got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}

func TestToWindows(t *testing.T) {
	for in, want := range map[string]string{
		"/home/me/app":  `\\wsl.localhost\Ubuntu\home\me\app`,
		"/mnt/c/Users":  `C:\Users`,
		"/mnt/data/app": `\\wsl.localhost\Ubuntu\mnt\data\app`,
	} {
		if got := ToWindows(in, "Ubuntu"); got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}

func TestLocateSearchesEveryRoot(t *testing.T) {
	home, drive := t.TempDir(), t.TempDir()
	want := filepath.Join(drive, "Users", "me", "dev", "app")
	repo(t, want, "x")
	repo(t, filepath.Join(drive, "Users", "me", "AppData", "app"), "x")
	repo(t, filepath.Join(home, "other", "app"), "x") // inside another repository
	repo(t, filepath.Join(home, "other"), "y")
	fp := Fingerprint(want)
	if got := Locate(context.Background(), "app", fp, nil, []string{home, drive, "/nonexistent"}); !slices.Equal(got, []string{want}) {
		t.Errorf("got %v", got)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := Locate(ctx, "app", fp, nil, []string{drive}); len(got) != 0 {
		t.Errorf("after the time limit: got %v", got)
	}
}
