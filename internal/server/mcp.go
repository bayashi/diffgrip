package server

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bayashi/diffgrip/internal/comment"
	"github.com/bayashi/diffgrip/internal/folders"
	"github.com/bayashi/diffgrip/internal/gitread"
	"github.com/bayashi/diffgrip/internal/store"
)

const mcpInstructions = `diffgrip previews diffs across multiple Git repositories for a person, and holds the comments that they wrote on those diffs.
The person groups repositories into sessions. Call list_sessions with the paths of the repositories you work in to find their session.
Call list_comments with the ID of a session to read its open comments. Address each comment in the code, then call resolve_comments with its ID.
Tools take IDs. When you talk to the person, use the name of the session, because that is what they see.
Do not resolve a comment that you did not address. Tell the person why instead.
When the person should look at changes that you made, call create_session with the repositories that you changed and say whether you committed the changes, and which branch they are for if that is not the default branch. Give the person the link that it returns.
The person may give you a link to a place in diffgrip. Do not fetch it, because the page is empty without a browser. Read it: #SESSION/REPOSITORY/VIEW/INTO/FROM/FILE/LINES, where each part is URL-encoded and later parts can be empty or missing.
SESSION is the ID of a session. REPOSITORY is the folder name of a repository in it, a hyphen and 8 more characters. Call list_sessions for its full path. FILE is relative to that path, and LINES is such as L35 or L35-L50.
VIEW says which version the line numbers are from: "uncommitted" is the working directory, "commit:ID" is that commit, and "branch" is the latest commit of the branch FROM, or of the checked out branch when FROM is empty.`

type sessionsOutput struct {
	Sessions   []sessionInfo `json:"sessions"`
	NextCursor string        `json:"nextCursor,omitempty" jsonschema:"There are more repositories. Pass this as cursor to get the next ones. Left out at the end."`
}

type sessionInfo struct {
	ID           string     `json:"id" jsonschema:"Pass this to list_comments."`
	Name         string     `json:"name" jsonschema:"What the person sees on the tab. Use it only when you talk to them. It can change."`
	OpenComments int        `json:"openComments" jsonschema:"Number of open comments in the whole session."`
	Repositories []repoInfo `json:"repositories"`
	NotListed    int        `json:"notListed,omitempty" jsonschema:"Number of repositories in this session that are not in this answer."`
}

type listSessionsInput struct {
	Repositories []string `json:"repositories,omitempty" jsonschema:"Absolute paths of working directories, or of folders in them. Only sessions that have one of them are listed, with only these repositories. Leave it out to list all sessions."`
	Cursor       string   `json:"cursor,omitempty" jsonschema:"nextCursor of the answer before, to go on after it. Pass the same repositories again. These answers have only the sessions of the repositories in them."`
}

type repoInfo struct {
	Path         string           `json:"path" jsonschema:"Absolute path of the working directory."`
	Branch       string           `json:"branch,omitempty" jsonschema:"The checked out branch. Left out when no branch is checked out or there are no commits."`
	Commit       string           `json:"commit,omitempty" jsonschema:"Full ID of the checked out commit. Left out when there are no commits."`
	Uncommitted  *gitread.Changes `json:"uncommitted,omitempty" jsonschema:"Numbers of files with uncommitted changes."`
	OpenComments int              `json:"openComments"`
	Error        string           `json:"error,omitempty" jsonschema:"Why the repository could not be read."`
}

type createSessionInput struct {
	Name         string            `json:"name,omitempty" jsonschema:"A short name that tells the person what the changes are about. It is shown on a tab. Without it, the tab shows the ID."`
	Repositories []string          `json:"repositories" jsonschema:"Absolute paths of the working directories with the changes."`
	Show         string            `json:"show" jsonschema:"The diff that the person sees first. Use \"uncommitted\" for changes that you did not commit, or \"branch\" for commits on the checked out branch that are not on the branch they are compared with."`
	Into         map[string]string `json:"into,omitempty" jsonschema:"The branch that each repository is compared with when the person looks at its commits. The keys are paths from repositories, and the values are branch names, such as origin/develop. Pass it for a repository when the checked out branch was started from another branch than the default branch. The others are compared with their default branch."`
}

type listCommentsInput struct {
	Session    string `json:"session" jsonschema:"ID of a session, as list_sessions shows it."`
	Repository string `json:"repository,omitempty" jsonschema:"Absolute path of a repository in the session, or of a folder in it. Leave it out to read the comments of the whole session."`
	Cursor     string `json:"cursor,omitempty" jsonschema:"The cursor at the end of the answer before, to go on after it. Pass the same session and repository again. You can resolve comments in between."`
}

type resolveCommentsInput struct {
	IDs []string `json:"ids" jsonschema:"IDs of the comments that you addressed, as list_comments shows them."`
}

func (s *Server) MCPHandler() http.Handler {
	srv := mcp.NewServer(&mcp.Implementation{Name: "diffgrip", Version: s.Version}, &mcp.ServerOptions{Instructions: mcpInstructions})
	no := false
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "list_sessions",
		Description: "List the sessions in diffgrip. A session is a group of Git repositories. Each repository has its working directory, branch, commit, and numbers of uncommitted files and open comments. Pass the repositories that you work in, because the whole list can be long. One answer has up to 100 repositories, and nextCursor when there are more.",
		Annotations: &mcp.ToolAnnotations{Title: "List sessions", ReadOnlyHint: true, OpenWorldHint: &no},
	}, s.listSessions)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "create_session",
		Description: "Add a session with the repositories that you changed, so that the person can look at the changes together. It returns the ID of the session and a link for the person.",
		Annotations: &mcp.ToolAnnotations{Title: "Create session", DestructiveHint: &no, OpenWorldHint: &no},
	}, s.createAgentSession)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "list_comments",
		Description: "Read the open comments that a person wrote in diffgrip on the changes in the repositories of one session. Each one has an ID, a file, lines and the code it is about. \"Added later\" is what the person wrote below their own comment. It belongs to the comment, and it is newer. A long list comes in parts, with a cursor for the next one at the end.",
		Annotations: &mcp.ToolAnnotations{Title: "List comments", ReadOnlyHint: true, OpenWorldHint: &no},
	}, s.listComments)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "resolve_comments",
		Description: "Mark comments as resolved after you addressed them in the code. The page that the person has open updates.",
		Annotations: &mcp.ToolAnnotations{Title: "Resolve comments", DestructiveHint: &no, IdempotentHint: true, OpenWorldHint: &no},
	}, s.resolveComments)
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true}))
	return guard(mux)
}

func (s *Server) openItems(session store.Session, roots []string) (items []comment.Item, resolved int, err error) {
	for _, root := range roots {
		open, done, err := s.openComments(session, root)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, comment.Items(root, open)...)
		resolved += done
	}
	return items, resolved, nil
}

func (s *Server) openComments(session store.Session, root string) (open []store.Comment, resolved int, err error) {
	all, err := s.Store.Comments(session.ID, root)
	for _, c := range all {
		switch c.Status {
		case "open":
			open = append(open, c)
		case "resolved":
			resolved++
		}
	}
	return open, resolved, err
}

func say(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}}}
}

func (s *Server) session(id string) (store.Session, error) {
	sessions, err := s.Store.Sessions()
	if err != nil {
		return store.Session{}, err
	}
	i := slices.IndexFunc(sessions, func(x store.Session) bool { return x.ID == id })
	if i < 0 {
		return store.Session{}, store.ErrSessionMissing
	}
	return sessions[i], nil
}

// maxListed keeps the answer short enough for an agent to read. The description
// of the tool has the same number.
const maxListed = 100

func (s *Server) listSessions(ctx context.Context, _ *mcp.CallToolRequest, in listSessionsInput) (*mcp.CallToolResult, sessionsOutput, error) {
	out := sessionsOutput{Sessions: []sessionInfo{}}
	sessions, err := s.Store.Sessions()
	if err != nil {
		return nil, out, err
	}
	wanted := map[string]bool{}
	for _, p := range in.Repositories {
		root, err := gitread.Root(ctx, folders.Normalize(p))
		if err != nil {
			return nil, out, fmt.Errorf("%s: %w", p, err)
		}
		wanted[root] = true
	}
	// The cursor is the last ID of an answer, and the parts are in the order of
	// the IDs. So nothing is skipped or repeated when the person moves, adds or
	// removes something in between.
	type entry struct{ id, root string }
	var entries []entry
	for _, x := range sessions {
		for _, root := range x.Repos {
			if id := x.RepoID(root); id > in.Cursor && (len(wanted) == 0 || wanted[root]) {
				entries = append(entries, entry{id, root})
			}
		}
	}
	slices.SortFunc(entries, func(a, b entry) int { return strings.Compare(a.id, b.id) })
	if len(entries) > maxListed {
		entries = entries[:maxListed]
		out.NextCursor = entries[maxListed-1].id
	}
	var roots []string
	chosen := map[string]bool{}
	for _, e := range entries {
		chosen[e.id] = true
		if !slices.Contains(roots, e.root) {
			roots = append(roots, e.root)
		}
	}
	// A repository can be in several sessions. Read each one once, a few at a time.
	infos := make([]repoInfo, len(roots))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 8)
	for i, root := range roots {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			infos[i] = s.repoInfo(ctx, root)
		}()
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, out, err
	}
	byRoot := map[string]repoInfo{}
	for _, r := range infos {
		byRoot[r.Path] = r
	}
	for _, x := range sessions {
		info := sessionInfo{ID: x.ID, Name: x.Name, Repositories: []repoInfo{}}
		for _, root := range x.Repos {
			open, _, err := s.openComments(x, root)
			info.OpenComments += len(open)
			if !chosen[x.RepoID(root)] {
				info.NotListed++
				continue
			}
			r := byRoot[root]
			if err != nil {
				r.Error = err.Error()
			}
			r.OpenComments = len(open)
			info.Repositories = append(info.Repositories, r)
		}
		if len(info.Repositories) > 0 || len(wanted) == 0 && in.Cursor == "" {
			out.Sessions = append(out.Sessions, info)
		}
	}
	return nil, out, nil
}

// A problem goes to Error, so that the other repositories are still listed.
func (s *Server) repoInfo(ctx context.Context, root string) repoInfo {
	r := repoInfo{Path: root}
	branch, err := gitread.Branch(ctx, root)
	if err != nil {
		r.Error = err.Error()
		return r
	}
	r.Commit = gitread.Head(ctx, root)
	if r.Commit != "" && !strings.HasPrefix(r.Commit, branch) { // Branch gives a commit ID when detached
		r.Branch = branch
	}
	changes, err := gitread.CountChanges(ctx, root)
	if err != nil {
		r.Error = err.Error()
		return r
	}
	r.Uncommitted = &changes
	return r
}

func (s *Server) createAgentSession(ctx context.Context, _ *mcp.CallToolRequest, in createSessionInput) (*mcp.CallToolResult, any, error) {
	name := strings.Join(strings.Fields(in.Name), " ") // a tab has one line
	scope := gitread.Scope(in.Show)
	if scope != gitread.Uncommitted && scope != gitread.Branched {
		return nil, nil, fmt.Errorf("show must be %q or %q", gitread.Uncommitted, gitread.Branched)
	}
	if len(in.Repositories) == 0 {
		return nil, nil, errors.New("repositories is empty")
	}
	var roots, bad []string
	for _, p := range in.Repositories {
		path := folders.Normalize(p)
		if !filepath.IsAbs(path) {
			bad = append(bad, fmt.Sprintf("%s: not an absolute path", p))
			continue
		}
		root, err := gitread.Root(ctx, path)
		if err != nil {
			bad = append(bad, fmt.Sprintf("%s: %v", p, err))
			continue
		}
		if !slices.Contains(roots, root) {
			roots = append(roots, root)
		}
	}
	into := map[string]string{}
	for p, branch := range in.Into {
		root, err := gitread.Root(ctx, folders.Normalize(p))
		switch {
		case err != nil || !slices.Contains(roots, root):
			bad = append(bad, fmt.Sprintf("%s: it is in into, but not in repositories", p))
		case !gitread.HasBranch(ctx, root, branch):
			bad = append(bad, fmt.Sprintf("%s: there is no branch %q", p, branch))
		default:
			into[root] = branch
		}
	}
	if len(bad) > 0 {
		slices.Sort(bad)
		return nil, nil, fmt.Errorf("the session was not created:\n%s", strings.Join(bad, "\n"))
	}
	// An empty page would leave the person guessing, so check what they will see.
	var empty []string
	for _, root := range roots {
		d, err := gitread.Changed(ctx, root, scope, gitread.Pair{Into: into[root]})
		var compare gitread.CompareError
		switch {
		case errors.As(err, &compare):
			empty = append(empty, fmt.Sprintf("%s: %v", root, err))
		case err != nil:
			return nil, nil, fmt.Errorf("%s: %w", root, err)
		case len(d.Files) == 0:
			empty = append(empty, root+": no changes")
		}
	}
	if len(empty) == len(roots) {
		return nil, nil, fmt.Errorf("the session was not created, because there is nothing to see with show %q:\n%s", scope, strings.Join(empty, "\n"))
	}
	id, err := s.Store.AddSession(store.Session{Name: name, Repos: roots, Scope: string(scope), Into: into})
	if errors.Is(err, store.ErrSessionExists) {
		return nil, nil, fmt.Errorf("a session named %q already exists. Use another name, or leave it out. If the existing one has the same repositories, it already shows your changes", name)
	}
	if err != nil {
		return nil, nil, err
	}
	s.announce(sessionsChanged)
	note := ""
	if len(empty) > 0 {
		note = fmt.Sprintf("\n\nThese have nothing to see with show %q. Tell the person if their changes are in the other diff:\n%s", scope, strings.Join(empty, "\n"))
	}
	return say("Created the session %s, which the person sees as %q, with these repositories:\n%s%s\n\nThe person can open it here: %s#%s", id, cmp.Or(name, id), strings.Join(roots, "\n"), note, s.Page, url.PathEscape(id)), nil, nil
}

func (s *Server) listComments(ctx context.Context, _ *mcp.CallToolRequest, in listCommentsInput) (*mcp.CallToolResult, any, error) {
	session, err := s.session(in.Session)
	if errors.Is(err, store.ErrSessionMissing) {
		return nil, nil, fmt.Errorf("no session has the ID %q. Call list_sessions to see the IDs", in.Session)
	}
	if err != nil {
		return nil, nil, err
	}
	roots := session.Repos
	if in.Repository != "" {
		root, err := gitread.Root(ctx, folders.Normalize(in.Repository))
		if err != nil {
			return nil, nil, err
		}
		if !slices.Contains(roots, root) {
			return nil, nil, fmt.Errorf("%s is not in the session %s", root, session.ID)
		}
		roots = []string{root}
	}
	items, more, next, err := s.commentPart(session, roots, in.Cursor)
	if err != nil {
		return nil, nil, err
	}
	if len(items) == 0 {
		if in.Cursor != "" {
			return say("No more open comments."), nil, nil
		}
		return say("No open comments."), nil, nil
	}
	rest := ""
	if more > 0 {
		rest = fmt.Sprintf("\n\nOpen comments that are not in this answer yet: %d. To read them, call list_comments again with this cursor: %s", more, next)
	}
	return say("%s\nAfter you address a comment, call resolve_comments with its ID.%s", comment.Format(items), rest), nil, nil
}

// One answer of list_comments ends at whichever comes first.
const maxComments, maxCommentBytes = 100, 40_000

// A mark is the place of a comment in the list. It does not depend on the other
// comments, because agents resolve them between two parts.
type mark struct {
	repo string
	at   int64 // nanoseconds
	id   string
}

func (m mark) compare(o mark) int {
	return cmp.Or(strings.Compare(m.repo, o.repo), cmp.Compare(m.at, o.at), strings.Compare(m.id, o.id))
}

func (m mark) String() string { return fmt.Sprintf("%s/%d/%s", m.repo, m.at, m.id) }

func parseMark(s string) (mark, error) {
	if s == "" {
		return mark{}, nil
	}
	parts := strings.Split(s, "/")
	if len(parts) == 3 {
		if at, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
			return mark{parts[0], at, parts[2]}, nil
		}
	}
	return mark{}, fmt.Errorf("the cursor %q is not valid. Leave it out to start again", s)
}

// more is the number of open comments after these, and next is the cursor for them.
func (s *Server) commentPart(session store.Session, roots []string, cursor string) (items []comment.Item, more int, next mark, err error) {
	after, err := parseMark(cursor)
	if err != nil {
		return nil, 0, next, err
	}
	roots = slices.Clone(roots)
	slices.SortFunc(roots, func(a, b string) int { return strings.Compare(store.RepoID(a), store.RepoID(b)) })
	size, full := 0, false
	for _, root := range roots {
		open, _, err := s.openComments(session, root) // the oldest first
		if err != nil {
			return nil, 0, next, err
		}
		place := func(c store.Comment) mark { return mark{store.RepoID(root), c.CreatedAt.UnixNano(), c.ID} }
		open = slices.DeleteFunc(open, func(c store.Comment) bool { return place(c).compare(after) <= 0 })
		if full {
			more += len(open)
			continue
		}
		part := open[:min(len(open), maxComments-len(items))]
		for _, it := range comment.Items(root, part) {
			bytes := len(comment.Format([]comment.Item{it}))
			if full = len(items) > 0 && size+bytes > maxCommentBytes; full {
				break
			}
			size += bytes
			items = append(items, it)
			next = place(it.Comment)
			open = open[1:]
		}
		more += len(open)
		full = full || len(items) == maxComments
	}
	return items, more, next, nil
}

func (s *Server) resolveComments(_ context.Context, _ *mcp.CallToolRequest, in resolveCommentsInput) (*mcp.CallToolResult, any, error) {
	if len(in.IDs) == 0 {
		return nil, nil, errors.New("ids is empty")
	}
	sessions, err := s.Store.Sessions()
	if err != nil {
		return nil, nil, err
	}
	left := slices.Clone(in.IDs)
	for _, x := range sessions {
		for _, root := range x.Repos {
			done, err := s.Store.ResolveByAI(x.ID, root, left)
			if err != nil {
				return nil, nil, err
			}
			if len(done) > 0 {
				left = slices.DeleteFunc(left, func(id string) bool { return slices.Contains(done, id) })
				s.announce(x.RepoID(root))
			}
		}
	}
	if len(left) > 0 {
		return nil, nil, fmt.Errorf("resolved %d of %d. No comment has the ID %s", len(in.IDs)-len(left), len(in.IDs), strings.Join(left, ", "))
	}
	return say("Resolved %d.", len(in.IDs)), nil, nil
}
