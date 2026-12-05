package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/kritterb/kiek/internal/git"
)

func gitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestModelShowsChanges(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitCmd(t, dir, "init", "-q", "-b", "main")
	write("main.go", "package main\n\nfunc main() {}\n")
	write("pkg/util.go", "package pkg\n")
	gitCmd(t, dir, "add", ".")
	gitCmd(t, dir, "commit", "-qm", "init")
	write("main.go", "package main\n\nfunc main() { println(\"hi\") }\n")
	write("notes.txt", "todo\n")

	repo, err := git.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := New(repo, Options{})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 20})
	m.Update(m.Init()())

	screen := ansi.Strip(m.View())
	for _, want := range []string{"Unstaged (1)", "main.go", "Untracked (1)", "notes.txt", `println("hi")`, "main"} {
		if !strings.Contains(screen, want) {
			t.Errorf("screen lacks %q:\n%s", want, screen)
		}
	}
	if lines := strings.Split(screen, "\n"); len(lines) != 20 {
		t.Errorf("view has %d lines, want 20", len(lines))
	}

	// Files tab: unfold pkg/ and open util.go.
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("2l")})
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	screen = ansi.Strip(m.View())
	if !strings.Contains(screen, "package pkg") {
		t.Errorf("file view lacks util.go content:\n%s", screen)
	}
}
