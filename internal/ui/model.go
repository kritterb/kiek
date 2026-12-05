// Package ui is the Bubble Tea interface of kiek.
package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/kritterb/kiek/internal/git"
	"github.com/kritterb/kiek/internal/highlight"
	"github.com/kritterb/kiek/internal/tree"
)

// Options configure the UI.
type Options struct {
	Interval time.Duration // how often to look for changes; 0 disables auto refresh
	Theme    string        // Chroma style name
	StartTab string        // "changes" or "files"
}

type tab int

const (
	tabChanges tab = iota
	tabFiles
)

type focus int

const (
	focusList focus = iota
	focusView
)

// row is an entry of the Changes list: a section header or a change.
type row struct {
	header string
	change git.Change
}

// Model is the Bubble Tea model.
type Model struct {
	repo *git.Repo
	opts Options
	hl   *highlight.Highlighter
	dark bool

	width, height int
	tab           tab
	focus         focus
	help          bool
	fileDiff      bool // Files tab: show diff vs HEAD instead of content

	status   *git.Status
	sig      string
	loadedAt time.Time
	err      error

	rows     []row
	chCursor int
	chOffset int

	root     *tree.Node
	nodes    []*tree.Node
	trCursor int
	trOffset int

	view viewer
}

// New creates the model.
func New(repo *git.Repo, opts Options) *Model {
	m := &Model{repo: repo, opts: opts, hl: highlight.New(opts.Theme), dark: lipgloss.HasDarkBackground()}
	if opts.StartTab == "files" {
		m.tab = tabFiles
	}
	return m
}

type (
	tickMsg   struct{}
	sigMsg    string
	loadedMsg struct {
		status *git.Status
		files  []string
		sig    string
		err    error
	}
)

func (m *Model) Init() tea.Cmd { return m.load() }

func (m *Model) tick() tea.Cmd {
	if m.opts.Interval <= 0 {
		return nil
	}
	return tea.Tick(m.opts.Interval, func(time.Time) tea.Msg { return tickMsg{} })
}

// load reads status and file list in the background.
func (m *Model) load() tea.Cmd {
	repo := m.repo
	viewing := m.viewedPath()
	return func() tea.Msg {
		st, err := repo.Status()
		if err != nil {
			return loadedMsg{err: err}
		}
		files, err := repo.Files()
		return loadedMsg{status: st, files: files, sig: signature(repo, st, viewing), err: err}
	}
}

// checkSig computes the change signature in the background.
func (m *Model) checkSig() tea.Cmd {
	repo := m.repo
	viewing := m.viewedPath()
	return func() tea.Msg {
		st, err := repo.Status()
		if err != nil {
			return sigMsg("error:" + err.Error())
		}
		return sigMsg(signature(repo, st, viewing))
	}
}

// signature changes whenever something kiek shows may have changed: the
// status, the content of a changed file, the index, HEAD, or the viewed file.
func signature(repo *git.Repo, st *git.Status, viewing string) string {
	var b strings.Builder
	b.Write(st.Raw)
	stat := func(p string) {
		if fi, err := os.Stat(p); err == nil {
			fmt.Fprintf(&b, "|%s %d %d", p, fi.Size(), fi.ModTime().UnixNano())
		}
	}
	for _, c := range st.Changes {
		stat(filepath.Join(repo.Root, c.Path))
	}
	stat(filepath.Join(repo.GitDir, "index"))
	stat(filepath.Join(repo.GitDir, "HEAD"))
	if viewing != "" {
		stat(filepath.Join(repo.Root, viewing))
	}
	return b.String()
}

func (m *Model) viewedPath() string {
	if m.tab == tabFiles {
		if n := m.curNode(); n != nil && !n.Dir {
			return n.Path
		}
	}
	return ""
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.view.clamp(m.viewHeight())
		return m, nil
	case tickMsg:
		return m, m.checkSig()
	case sigMsg:
		if string(msg) != m.sig {
			return m, m.load()
		}
		return m, m.tick()
	case loadedMsg:
		m.err = msg.err
		if msg.status != nil {
			m.apply(msg.status, msg.files)
			m.sig = msg.sig
			m.loadedAt = time.Now()
		}
		return m, m.tick()
	case tea.MouseMsg:
		return m, m.mouse(msg)
	case tea.KeyMsg:
		return m, m.key(msg)
	}
	return m, nil
}

// apply installs freshly loaded data, keeping selection, open directories and
// scroll position.
func (m *Model) apply(st *git.Status, files []string) {
	selKey := ""
	if c := m.curChange(); c != nil {
		selKey = c.Key()
	}
	m.status = st
	m.rows = nil
	for _, a := range []git.Area{git.Conflicted, git.Staged, git.Unstaged, git.Untracked} {
		cs := st.ByArea(a)
		if len(cs) == 0 {
			continue
		}
		m.rows = append(m.rows, row{header: fmt.Sprintf("%s (%d)", a, len(cs))})
		for _, c := range cs {
			m.rows = append(m.rows, row{change: c})
		}
	}
	m.chCursor = m.firstChange()
	for i, r := range m.rows {
		if r.header == "" && r.change.Key() == selKey {
			m.chCursor = i
		}
	}

	selPath := ""
	open := map[string]bool{}
	if n := m.curNode(); n != nil {
		selPath = n.Path
	}
	if m.root != nil {
		open = tree.OpenDirs(m.root)
	}
	m.root = tree.Build(files, st.PathCodes(), open)
	if selPath != "" {
		tree.Reveal(m.root, selPath)
	}
	m.nodes = tree.Visible(m.root)
	m.trCursor = 0
	for i, n := range m.nodes {
		if n.Path == selPath {
			m.trCursor = i
		}
	}
	m.refreshView()
}

func (m *Model) firstChange() int {
	for i, r := range m.rows {
		if r.header == "" {
			return i
		}
	}
	return 0
}

func (m *Model) curChange() *git.Change {
	if m.chCursor >= 0 && m.chCursor < len(m.rows) && m.rows[m.chCursor].header == "" {
		return &m.rows[m.chCursor].change
	}
	return nil
}

func (m *Model) curNode() *tree.Node {
	if m.trCursor >= 0 && m.trCursor < len(m.nodes) {
		return m.nodes[m.trCursor]
	}
	return nil
}

// refreshView renders what is selected in the current tab.
func (m *Model) refreshView() {
	switch m.tab {
	case tabChanges:
		if c := m.curChange(); c != nil {
			m.view.set(m.changeView(*c))
		} else {
			m.view.set(messageView("clean", "", "Nothing to show: the working tree is clean. Press 2 to browse files."))
		}
	case tabFiles:
		if n := m.curNode(); n != nil {
			m.view.set(m.fileView(n, m.fileDiff))
		} else {
			m.view.set(messageView("nofiles", "", "No files."))
		}
	}
	m.view.clamp(m.viewHeight())
}

// layout

func (m *Model) listWidth() int {
	w := m.width * 3 / 10
	return min(max(w, 24), 50, max(m.width-20, 10))
}

func (m *Model) bodyHeight() int { return max(m.height-2, 1) }
func (m *Model) viewHeight() int { return max(m.bodyHeight()-1, 1) }
func (m *Model) viewWidth() int  { return max(m.width-m.listWidth()-1, 1) }

func (m *Model) View() string {
	if m.width == 0 {
		return ""
	}
	if m.status == nil {
		if m.err != nil {
			return stErr.Render("kiek: " + m.err.Error())
		}
		return stDim.Render("loading…")
	}
	lw, vw, bh := m.listWidth(), m.viewWidth(), m.bodyHeight()
	left := m.renderList(lw, bh)
	var right []string
	if m.help {
		right = append([]string{m.viewTitle(vw, "Keys", "")}, helpLines(bh-1)...)
	} else {
		right = append([]string{m.viewTitle(vw, m.view.title, m.view.info)}, m.view.render(vw, bh-1)...)
	}
	sep := stSep.Render("│")
	var b strings.Builder
	b.WriteString(m.renderHeader())
	b.WriteByte('\n')
	for i := 0; i < bh; i++ {
		b.WriteString(fit(left[i], lw))
		b.WriteString(sep)
		b.WriteString(fit(right[i], vw))
		b.WriteByte('\n')
	}
	b.WriteString(m.renderFooter())
	return b.String()
}

// fit cuts or pads s to exactly w cells.
func fit(s string, w int) string {
	if sw := ansi.StringWidth(s); sw > w {
		return ansi.Truncate(s, w, "…")
	} else if sw < w {
		return s + strings.Repeat(" ", w-sw)
	}
	return s
}

func (m *Model) renderHeader() string {
	st := m.status
	branch := st.Branch
	if branch == "(detached)" {
		branch = "detached HEAD"
	}
	parts := []string{stTitle.Render(" kiek"), m.repo.Name(), stDim.Render("⎇ ") + branch}
	if st.Ahead > 0 {
		parts = append(parts, lipgloss.NewStyle().Foreground(colAdded).Render(fmt.Sprintf("↑%d", st.Ahead)))
	}
	if st.Behind > 0 {
		parts = append(parts, lipgloss.NewStyle().Foreground(colRemoved).Render(fmt.Sprintf("↓%d", st.Behind)))
	}
	left := strings.Join(parts, " ")
	tabs := []string{"1 Changes", "2 Files"}
	if n := len(st.Changes); n > 0 {
		tabs[0] = fmt.Sprintf("1 Changes (%d)", n)
	}
	for i := range tabs {
		if tab(i) == m.tab {
			tabs[i] = stTabOn.Render(tabs[i])
		} else {
			tabs[i] = stTabOff.Render(tabs[i])
		}
	}
	left += "   " + strings.Join(tabs, "  ")
	right := ""
	if m.err != nil {
		right = stErr.Render(m.err.Error())
	} else if m.opts.Interval > 0 {
		right = stDim.Render("● live · " + m.loadedAt.Format("15:04:05"))
	} else {
		right = stDim.Render(m.loadedAt.Format("15:04:05"))
	}
	gap := m.width - ansi.StringWidth(left) - ansi.StringWidth(right) - 1
	if gap < 1 {
		return fit(left, m.width)
	}
	return left + strings.Repeat(" ", gap) + right + " "
}

func (m *Model) renderFooter() string {
	var keys [][2]string
	if m.focus == focusList {
		keys = [][2]string{{"j/k", "move"}, {"enter", "open"}, {"J/K", "scroll"}}
		if m.tab == tabChanges {
			keys = append(keys, [2]string{"n/N", "hunk"})
		} else {
			keys = append(keys, [2]string{"h/l", "fold"}, [2]string{"d", "diff/file"})
		}
	} else {
		keys = [][2]string{{"j/k", "scroll"}, {"h/l", "sideways"}, {"space", "page"}, {"n/N", "hunk"}, {"esc", "back"}}
	}
	keys = append(keys, [2]string{"tab", "1/2"}, [2]string{"?", "help"}, [2]string{"q", "quit"})
	var parts []string
	for _, k := range keys {
		parts = append(parts, stKey.Render(k[0])+" "+stDim.Render(k[1]))
	}
	right := ""
	if len(m.view.lines) > m.viewHeight() {
		pct := 100 * (m.view.y + m.viewHeight()) / len(m.view.lines)
		right = stDim.Render(fmt.Sprintf("%d%% ", min(pct, 100)))
	}
	left := " " + strings.Join(parts, "  ")
	gap := m.width - ansi.StringWidth(left) - ansi.StringWidth(right)
	if gap < 1 {
		return fit(left, m.width)
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m *Model) viewTitle(w int, title, info string) string {
	t := " " + stTitle.Render(title)
	if info != "" {
		t += "  " + stDim.Render(info)
	}
	if m.view.x > 0 && !m.help {
		t += stDim.Render(fmt.Sprintf("  ⇠ col %d", m.view.x+1))
	}
	return stBar.Render(fit(t, w))
}

func (m *Model) renderList(w, h int) []string {
	out := make([]string, 0, h)
	sel := stSelected
	if m.focus != focusList {
		sel = stSelDim
	}
	switch m.tab {
	case tabChanges:
		if len(m.rows) == 0 {
			out = append(out, "", " "+lipgloss.NewStyle().Foreground(colAdded).Render("✓ working tree clean"))
			break
		}
		m.chOffset = scrollTo(m.chCursor, m.chOffset, h, len(m.rows))
		for i := m.chOffset; i < len(m.rows) && len(out) < h; i++ {
			r := m.rows[i]
			if r.header != "" {
				out = append(out, stSection.Render(" "+r.header))
				continue
			}
			c := r.change
			name := c.Path
			if c.OrigPath != "" {
				name = c.OrigPath + " → " + c.Path
			}
			name = truncLeft(name, w-5)
			line := "  " + codeStyle(c.Code).Render(string(c.Code)) + " " + name
			if i == m.chCursor {
				line = sel.Render(fit("  "+string(c.Code)+" "+name, w))
			}
			out = append(out, line)
		}
	case tabFiles:
		m.trOffset = scrollTo(m.trCursor, m.trOffset, h, len(m.nodes))
		for i := m.trOffset; i < len(m.nodes) && len(out) < h; i++ {
			n := m.nodes[i]
			indent := strings.Repeat("  ", n.Depth)
			icon, name := "  ", n.Name
			st := codeStyle(n.Code)
			if n.Dir {
				icon = "▸ "
				if n.Open {
					icon = "▾ "
				}
				name += "/"
				st = lipgloss.NewStyle().Foreground(colAccent)
				if n.Code != 0 {
					st = st.Foreground(colChanged)
				}
			}
			mark := ""
			if !n.Dir && n.Code != 0 {
				mark = " " + string(n.Code)
			}
			plain := " " + indent + icon + name
			if i == m.trCursor {
				out = append(out, sel.Render(fit(plain+mark, w)))
				continue
			}
			out = append(out, " "+indent+stDim.Render(icon)+st.Render(name)+st.Render(mark))
		}
	}
	for len(out) < h {
		out = append(out, "")
	}
	return out
}

// scrollTo returns the list offset that keeps cursor visible with a margin.
func scrollTo(cursor, offset, height, n int) int {
	margin := min(3, height/4)
	if cursor < offset+margin {
		offset = cursor - margin
	}
	if cursor >= offset+height-margin {
		offset = cursor - height + margin + 1
	}
	return max(0, min(offset, n-height))
}

func truncLeft(s string, w int) string {
	if w < 2 || ansi.StringWidth(s) <= w {
		return s
	}
	return "…" + ansi.TruncateLeft(s, ansi.StringWidth(s)-w+1, "")
}

var helpText = [][2]string{
	{"", "Anywhere"},
	{"1 / 2", "Changes / Files"},
	{"tab", "switch between list and viewer"},
	{"J / K", "scroll the viewer from the list"},
	{"n / N", "next / previous hunk"},
	{"r", "refresh now"},
	{"?", "toggle this help"},
	{"q, ctrl+c", "quit"},
	{"", "List"},
	{"j k ↑ ↓", "move"},
	{"g / G", "first / last"},
	{"enter, l, →", "open file in viewer / unfold directory"},
	{"h, ←", "fold directory / go to parent"},
	{"d", "Files: toggle diff vs HEAD for changed files"},
	{"", "Viewer"},
	{"j k ↑ ↓", "scroll a line"},
	{"space / b", "page down / up"},
	{"ctrl+d / ctrl+u", "half page down / up"},
	{"g / G", "top / bottom"},
	{"h l ← →", "scroll sideways"},
	{"0", "back to column 1"},
	{"[ / ]", "previous / next file"},
	{"esc", "back to the list"},
}

func helpLines(h int) []string {
	var out []string
	out = append(out, "")
	for _, k := range helpText {
		if k[0] == "" {
			out = append(out, "", " "+stSection.Render(k[1]))
			continue
		}
		out = append(out, fmt.Sprintf("   %s %s", stKey.Render(k[0])+strings.Repeat(" ", max(0, 16-ansi.StringWidth(k[0]))), stDim.Render(k[1])))
	}
	for len(out) < h {
		out = append(out, "")
	}
	return out[:h]
}

func visibleNodes(m *Model) []*tree.Node { return tree.Visible(m.root) }
