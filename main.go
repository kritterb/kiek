// kiek is a terminal viewer for git changes and files.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/kritterb/kiek/internal/git"
	"github.com/kritterb/kiek/internal/ui"
)

var version = "dev"

func main() {
	interval := flag.Duration("interval", time.Second, "how often to check for changes (0 turns auto refresh off)")
	theme := flag.String("theme", "", "Chroma syntax style, e.g. monokai, dracula, github (default: github-dark or github, following the terminal)")
	files := flag.Bool("files", false, "start in the Files tab")
	noMouse := flag.Bool("no-mouse", false, "do not capture the mouse (keeps the terminal's own text selection)")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "kiek – look at git changes and files in the terminal\n\nUsage: kiek [flags] [path]\n\nFlags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("kiek", version)
		return
	}
	dir := "."
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	repo, err := git.Open(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "kiek:", err)
		os.Exit(1)
	}
	opts := ui.Options{Interval: *interval, Theme: *theme}
	if *files {
		opts.StartTab = "files"
	}
	popts := []tea.ProgramOption{tea.WithAltScreen()}
	if !*noMouse {
		popts = append(popts, tea.WithMouseCellMotion())
	}
	if _, err := tea.NewProgram(ui.New(repo, opts), popts...).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "kiek:", err)
		os.Exit(1)
	}
}
