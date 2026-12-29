package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/bayashi/diffgrip/internal/gitread"
	"github.com/bayashi/diffgrip/internal/store"
)

const pruneUsage = `Remove comments that are no longer needed: those from removed sessions,
from repositories that you removed from a session, and from branches that are
merged or deleted, open comments included.
It shows a list and asks first. This cannot be undone.

Usage:
  diffgrip prune
`

// asking is called before prune waits for the answer.
func prune(ctx context.Context, st *store.Store, asking func()) error {
	sessions, err := st.Sessions()
	if err != nil {
		return err
	}
	type place struct{ id, session, root string }
	var places []place
	for _, p := range sessions {
		for _, r := range p.Repos {
			places = append(places, place{p.ID, p.Name, r})
		}
	}
	remove := map[place][]string{} // comment IDs
	total := 0
	for _, at := range places {
		root := at.root
		comments, err := st.Comments(at.id, root)
		if err != nil {
			return err
		}
		byBranch := map[string][]store.Comment{}
		var names []string
		for _, c := range comments {
			// Without a branch, diffgrip recorded a short commit ID as its name.
			if c.Branch == "" || strings.HasPrefix(c.Commit, c.Branch) {
				continue
			}
			if byBranch[c.Branch] == nil {
				names = append(names, c.Branch)
			}
			byBranch[c.Branch] = append(byBranch[c.Branch], c)
		}
		if len(names) == 0 {
			continue
		}
		done, err := gitread.Finished(ctx, root, names)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Skipped %s: %v\n", root, err)
			continue
		}
		slices.Sort(names)
		for _, name := range names {
			if done[name] == "" {
				continue
			}
			if remove[at] == nil {
				fmt.Printf("%s in %s\n", root, at.session)
			}
			for _, c := range byBranch[name] {
				remove[at] = append(remove[at], c.ID)
			}
			total += len(byBranch[name])
			fmt.Printf("  %-6s  %s  %s\n", done[name], name, countOpen(byBranch[name]))
		}
	}
	removed, err := st.RemovedSessions()
	if err != nil {
		return err
	}
	if len(removed) > 0 {
		fmt.Println("Removed sessions")
	}
	for _, r := range removed {
		total += len(r.Comments)
		fmt.Printf("  %s  %s\n", r.Name, countOpen(r.Comments))
	}
	gone, err := st.RemovedRepos()
	if err != nil {
		return err
	}
	if len(gone) > 0 {
		fmt.Println("Repositories that are no longer in their session")
	}
	for _, r := range gone {
		total += len(r.Comments)
		fmt.Printf("  %s in %s  %s\n", r.Path, r.SessionName, countOpen(r.Comments))
	}
	if total == 0 && len(removed) == 0 {
		fmt.Println("No comments from removed sessions or repositories, or from merged or deleted branches.")
		return nil
	}
	fmt.Printf("Remove %s? This cannot be undone. [y/N] ", count(total))
	asking()
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
		fmt.Println("Nothing removed.")
		return nil
	}
	for at, ids := range remove {
		if err := st.DeleteComments(at.id, at.root, ids); err != nil {
			return err
		}
	}
	for _, r := range removed {
		if err := st.DeleteRemoved(r.ID); err != nil {
			return err
		}
	}
	for _, r := range gone {
		if err := st.DeleteRemovedRepo(r); err != nil {
			return err
		}
	}
	fmt.Printf("Removed %s.\n", count(total))
	return nil
}

func countOpen(comments []store.Comment) string {
	open := 0
	for _, c := range comments {
		if c.Status == "open" {
			open++
		}
	}
	if open == 0 {
		return count(len(comments))
	}
	return fmt.Sprintf("%s (%d open)", count(len(comments)), open)
}

func count(n int) string {
	if n == 1 {
		return "1 comment"
	}
	return fmt.Sprintf("%d comments", n)
}
