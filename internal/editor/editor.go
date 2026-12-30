package editor

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/bayashi/diffgrip/internal/folders"
)

// {path}, {file}, {line} and {repo} in Args are replaced.
type Command struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

func distro() string { return os.Getenv("WSL_DISTRO_NAME") }

func (c Command) Check() error {
	_, err := resolve(c.Command)
	return err
}

// A relative path is refused, because it could name a program inside the repository.
func resolve(command string) (string, error) {
	if rest, ok := strings.CutPrefix(command, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		command = filepath.Join(home, rest)
	}
	if !filepath.IsAbs(command) && strings.ContainsAny(command, `/\`) {
		return "", fmt.Errorf("the editor command must be a name or a full path: %s", command)
	}
	path, err := exec.LookPath(command)
	if err != nil {
		return "", fmt.Errorf("editor command not found: %s", command)
	}
	return path, nil
}

// grace is how long a failure to start is waited for.
const grace = 1500 * time.Millisecond

func (c Command) Open(repo, file string, line int) error {
	program, err := resolve(c.Command)
	if err != nil {
		return err
	}
	name, repoArg := filepath.Base(file), repo
	switch ext := strings.ToLower(filepath.Ext(program)); {
	case runtime.GOOS == "windows" && (ext == ".cmd" || ext == ".bat"):
		// These run in cmd.exe, which gives some characters a meaning.
		if strings.ContainsAny(file+repo, "&|<>^%!\"\r\n") {
			return errors.New("the path has a character that is not safe to pass to this editor")
		}
	case distro() != "" && ext == ".exe":
		file, repoArg = folders.ToWindows(file, distro()), folders.ToWindows(repo, distro())
	}
	fill := strings.NewReplacer("{path}", file, "{file}", name, "{line}", strconv.Itoa(max(line, 1)), "{repo}", repoArg)
	args, named := make([]string, len(c.Args)), false
	for i, a := range c.Args {
		args[i] = fill.Replace(a)
		// An editor would take a file named "--something" as an option.
		if strings.HasPrefix(a, "{file}") && strings.HasPrefix(name, "-") {
			args[i] = "./" + args[i]
		}
		named = named || strings.Contains(a, "{path}")
	}
	if !named {
		args = append(args, file)
	}

	// The output goes to a file, not a pipe. A pipe would break, and could stop
	// the editor halfway, when diffgrip ends first.
	out, err := os.CreateTemp("", "diffgrip-editor-*.log")
	if err != nil {
		return err
	}
	cmd := exec.Command(program, args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = repo, out, out
	detach(cmd)
	if err := cmd.Start(); err != nil {
		out.Close()
		os.Remove(out.Name())
		return fmt.Errorf("could not start the editor: %w", err)
	}
	ended := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		if err != nil {
			err = fmt.Errorf("the editor command failed (%w): %s\n%s", err, strings.Join(append([]string{program}, args...), " "), tail(out))
			log.Print(err)
		}
		out.Close()
		os.Remove(out.Name())
		ended <- err
	}()
	select {
	case err := <-ended:
		return err
	case <-time.After(grace):
		return nil
	}
}

func tail(f *os.File) string {
	const most = 500
	info, err := f.Stat()
	if err != nil {
		return ""
	}
	b, _ := io.ReadAll(io.NewSectionReader(f, max(0, info.Size()-most), most))
	return strings.TrimSpace(strings.ToValidUTF8(string(b), ""))
}
