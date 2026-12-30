// Diffgrip shows diffs across multiple Git repositories in one place, in a local, browser-based UI.
//
// Install it from a release: https://github.com/bayashi/diffgrip/releases.
// A binary made with "go install" has no UI, because the built web files are not in the repository.
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"slices"
	"strconv"
	"syscall"
	"time"

	"github.com/bayashi/diffgrip/internal/server"
	"github.com/bayashi/diffgrip/internal/store"
	"github.com/bayashi/diffgrip/web"
)

const usage = `diffgrip previews diffs across multiple Git repositories in your browser.

Usage:
  diffgrip [options]          Start the app
  diffgrip [options] PATH...  Create a session with these repositories and open
                              it. When diffgrip is not running, this starts it
  diffgrip prune              Remove comments from removed sessions and
                              repositories, and from branches that are merged
                              or deleted. It shows a list and asks first
  diffgrip completion         Print a script for Tab completion (bash or zsh)
  diffgrip help               Show this help

PATH is a Git repository, or a folder in one, such as "." for the current one.
For a folder with the name of a command, write ./prune.

Options:
  --name NAME    Name of the new session (default: its ID)
  --port N       Use another port for the page (default 4999, or the next free one)
  --port-mcp N   Use another port for the MCP server, which AI agents connect to (default 9949)
  --no-open      Do not open the browser. With PATH, this also does not start
                 diffgrip, and only the URL goes to standard output
  --version      Show the version
`

const defaultPort, defaultMCPPort = 4999, 9949

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "diffgrip:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	st, err := store.Default()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if len(args) > 0 && args[0] == "help" {
		fmt.Print(usage)
		return nil
	}
	if len(args) > 0 && args[0] == "completion" {
		return completion(args[1:])
	}
	if len(args) > 0 && args[0] == "prune" {
		if len(args) > 1 {
			if slices.Contains([]string{"-h", "-help", "--help"}, args[1]) {
				fmt.Print(pruneUsage)
				return nil
			}
			return fmt.Errorf("unexpected argument %q (see diffgrip prune --help)", args[1])
		}
		return prune(ctx, st, stop) // stop: Ctrl+C ends the program at the question
	}
	fs := flag.NewFlagSet("diffgrip", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // main prints the error
	port := fs.Int("port", defaultPort, "")
	mcpPort := fs.Int("port-mcp", defaultMCPPort, "")
	noOpen := fs.Bool("no-open", false, "")
	name := fs.String("name", "", "")
	showVersion := fs.Bool("version", false, "")
	var paths []string
	for { // options can come after paths
		if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
			fmt.Print(usage)
			return nil
		} else if err != nil {
			return fmt.Errorf("%w (see diffgrip help)", err)
		}
		rest := fs.Args()
		if used := len(args) - len(rest); len(rest) == 0 || used > 0 && args[used-1] == "--" {
			paths = append(paths, rest...)
			break
		}
		paths = append(paths, rest[0])
		args = rest[1:]
	}
	if *showVersion {
		fmt.Println("diffgrip", version())
		return nil
	}
	named, ports := false, false
	fs.Visit(func(f *flag.Flag) {
		named = named || f.Name == "name"
		ports = ports || f.Name == "port" || f.Name == "port-mcp"
	})
	if len(paths) == 0 {
		if named {
			return errors.New("--name needs a repository, such as: diffgrip --name NAME .")
		}
		return serve(ctx, st, *port, *mcpPort, !*noOpen, "")
	}
	if ports && *noOpen {
		return errors.New("--port and --port-mcp have no effect here, because --no-open with a repository does not start diffgrip")
	}
	if ports && tellRunning(ctx, st) != "" {
		return errors.New("diffgrip is already running, so --port and --port-mcp have no effect. Leave them out")
	}
	id, err := createSession(ctx, st, paths, *name, *noOpen)
	if err != nil || id == "" {
		return err
	}
	return serve(ctx, st, *port, *mcpPort, true, id)
}

// session is the ID of the session that the browser opens, or "" for the last one.
func serve(ctx context.Context, st *store.Store, port, mcpPort int, open bool, session string) error {
	ln, err := listen(port)
	if err != nil {
		return err
	}
	if err := st.EnsureIDs(); err != nil {
		fmt.Fprintln(os.Stderr, err) // the page shows it too
	} else if all, err := st.Sessions(); err == nil && len(all) == 0 {
		// So that a new person can drop a repository right away.
		if _, err := st.AddSession(store.Session{}); err != nil {
			fmt.Fprintln(os.Stderr, "could not create the first session:", err)
		}
	}
	app := &server.Server{Store: st, Assets: web.Assets(), Version: version()}
	srv := &http.Server{Handler: app.Handler(), ReadHeaderTimeout: 10 * time.Second}
	srv.RegisterOnShutdown(app.Stop)
	url := "http://" + ln.Addr().String() + "/"
	app.Page = cmp.Or(os.Getenv("DIFFGRIP_PAGE"), url) // "make dev" serves the page elsewhere
	if end, err := st.SetRunning(ln.Addr().(*net.TCPAddr).Port); err != nil {
		fmt.Fprintln(os.Stderr, "diffgrip PATH cannot find this app:", err)
	} else {
		defer end()
	}
	fmt.Printf("diffgrip is running at %s (Ctrl+C to stop)\n", url)
	agents := &http.Server{Handler: app.MCPHandler(), ReadHeaderTimeout: 10 * time.Second}
	defer agents.Close()
	// Agents are set up with a fixed address, so this does not try other ports.
	if ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(mcpPort))); err != nil {
		fmt.Fprintf(os.Stderr, "AI agents cannot connect: port %d is in use. Is another diffgrip running?\n", mcpPort)
	} else {
		fmt.Printf("MCP server for AI agents: http://%s/mcp\n", ln.Addr())
		go agents.Serve(ln)
	}
	if open {
		if session != "" {
			url += "#" + session
		}
		openBrowser(url)
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return srv.Shutdown(c)
	}
}

func listen(port int) (net.Listener, error) {
	var err error
	for i := range 10 {
		var ln net.Listener
		if ln, err = net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port+i))); err == nil {
			return ln, nil
		}
		if port == 0 {
			break
		}
	}
	return nil, err
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch {
	case runtime.GOOS == "darwin":
		cmd = exec.Command("open", url)
	case runtime.GOOS == "windows":
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	case os.Getenv("WSL_DISTRO_NAME") != "":
		cmd = exec.Command("/mnt/c/Windows/System32/rundll32.exe", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "Could not open a browser. Open the URL above yourself.")
		return
	}
	go cmd.Wait()
}
