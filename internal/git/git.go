// Package git wraps the git command line. kiek shells out to git instead of
// re-implementing it, so behaviour (config, hooks, attributes) matches what the
// user sees on the command line. Later write operations (staging, rebase,
// merge helpers) belong here as well.
package git

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Repo is a git working tree.
type Repo struct {
	Root   string // absolute path of the working tree
	GitDir string // absolute path of the .git directory
}

// Open finds the repository that contains dir.
func Open(dir string) (*Repo, error) {
	out, err := run(dir, "rev-parse", "--show-toplevel", "--absolute-git-dir")
	if err != nil {
		return nil, fmt.Errorf("not inside a git repository: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) < 2 {
		return nil, errors.New("unexpected output from git rev-parse")
	}
	return &Repo{Root: lines[0], GitDir: lines[1]}, nil
}

// Name is the base name of the working tree.
func (r *Repo) Name() string { return filepath.Base(r.Root) }

// Run runs git in the repository root and returns stdout.
func (r *Repo) Run(args ...string) ([]byte, error) { return run(r.Root, args...) }

func run(dir string, args ...string) ([]byte, error) {
	full := append([]string{"-c", "core.quotepath=off", "--no-pager"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return out, fmt.Errorf("git %s: %s", args[0], msg)
	}
	return out, nil
}

// Diff returns the unified diff of one change. Untracked files have no diff in
// git; callers show their content instead.
func (r *Repo) Diff(c Change) ([]byte, error) {
	args := []string{"diff", "--no-color", "--no-ext-diff", "-M"}
	if c.Area == Staged {
		args = append(args, "--cached")
	}
	args = append(args, "--")
	if c.OrigPath != "" {
		args = append(args, c.OrigPath)
	}
	args = append(args, c.Path)
	return r.Run(args...)
}

// Files lists tracked and untracked (but not ignored) files, relative to the
// root. Files deleted from the working tree are left out.
func (r *Repo) Files() ([]string, error) {
	out, err := r.Run("ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var files []string
	for _, p := range strings.Split(string(out), "\x00") {
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		if _, err := os.Lstat(filepath.Join(r.Root, p)); err != nil {
			continue
		}
		files = append(files, p)
	}
	return files, nil
}

// DiffHEAD returns the diff of a path between HEAD and the working tree, i.e.
// staged and unstaged changes together.
func (r *Repo) DiffHEAD(path string) ([]byte, error) {
	return r.Run("diff", "--no-color", "--no-ext-diff", "HEAD", "--", path)
}
