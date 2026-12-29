package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bayashi/diffgrip/internal/folders"
	"github.com/bayashi/diffgrip/internal/gitread"
	"github.com/bayashi/diffgrip/internal/store"
)

// It returns the ID when the app has to be started to show the session.
func createSession(ctx context.Context, st *store.Store, paths []string, name string, noOpen bool) (string, error) {
	roots, err := findRoots(ctx, paths)
	if err != nil {
		return "", err
	}
	scope, empty, err := firstDiff(ctx, roots)
	if err != nil {
		return "", err
	}
	title := strings.Join(strings.Fields(name), " ") // a tab has one line
	id, err := st.AddSession(store.Session{Name: title, Repos: roots, Scope: string(scope)})
	if errors.Is(err, store.ErrSessionExists) {
		return "", fmt.Errorf("a session named %q already exists", title)
	}
	if err != nil {
		return "", err
	}

	out := os.Stdout
	if noOpen {
		out = os.Stderr
	}
	if title == "" {
		fmt.Fprintf(out, "Created the session %s\n", id)
	} else {
		fmt.Fprintf(out, "Created the session %q (%s)\n", title, id)
	}
	nothing := "  (no uncommitted changes)"
	if scope == gitread.Branched {
		nothing = "  (no changes on this branch)"
	}
	for _, root := range roots {
		note := ""
		if slices.Contains(empty, root) {
			note = nothing
		}
		fmt.Fprintf(out, "  %s%s\n", root, note)
	}
	page := tellRunning(ctx, st)
	if page == "" {
		if !noOpen {
			return id, nil
		}
		// The next start opens the last session, so make it this one.
		if err := st.SetLastSession(id); err != nil {
			return "", err
		}
		fmt.Fprintln(os.Stderr, "diffgrip is not running. Start it with: diffgrip")
		return "", nil
	}
	link := page + "#" + url.PathEscape(id)
	fmt.Println(link)
	if !noOpen {
		openBrowser(link)
	}
	return "", nil
}

func findRoots(ctx context.Context, paths []string) ([]string, error) {
	var roots, bad []string
	for _, p := range paths {
		path, err := filepath.Abs(folders.Normalize(p))
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			bad = append(bad, fmt.Sprintf("  %s: This folder does not exist.", p))
			continue
		}
		root, err := gitread.Root(ctx, path)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			bad = append(bad, fmt.Sprintf("  %s: %v", p, err))
		} else if !slices.Contains(roots, root) {
			roots = append(roots, root)
		}
	}
	if len(bad) > 0 {
		return nil, fmt.Errorf("the session was not created:\n%s", strings.Join(bad, "\n"))
	}
	return roots, nil
}

// The strings are the repositories without changes in that diff.
func firstDiff(ctx context.Context, roots []string) (gitread.Scope, []string, error) {
	for _, scope := range []gitread.Scope{gitread.Uncommitted, gitread.Branched} {
		var empty []string
		for _, root := range roots {
			d, err := gitread.Changed(ctx, root, scope, gitread.Pair{})
			var compare gitread.CompareError // such as no default branch
			if err != nil && !errors.As(err, &compare) {
				return "", nil, fmt.Errorf("%s: %w", root, err)
			}
			if err != nil || len(d.Files) == 0 {
				empty = append(empty, root)
			}
		}
		if len(empty) < len(roots) {
			return scope, empty, nil
		}
	}
	return gitread.Uncommitted, roots, nil
}

// It returns the address of the page of the latest app, or "" when none is running.
func tellRunning(ctx context.Context, st *store.Store) string {
	page := ""
	client := &http.Client{Timeout: 2 * time.Second}
	for _, port := range st.Running() {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("http://127.0.0.1:%d/api/sessions/changed", port), nil)
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			continue
		}
		var app struct {
			Page string `json:"page"`
		}
		err = json.NewDecoder(res.Body).Decode(&app)
		res.Body.Close()
		if err == nil && res.StatusCode == http.StatusOK {
			page = cmp.Or(page, app.Page)
		}
	}
	return page
}
