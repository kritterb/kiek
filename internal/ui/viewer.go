package ui

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/kritterb/kiek/internal/diff"
	"github.com/kritterb/kiek/internal/git"
	"github.com/kritterb/kiek/internal/highlight"
	"github.com/kritterb/kiek/internal/tree"
)

// maxFileBytes is the largest file kiek reads into the viewer.
const maxFileBytes = 8 << 20

// vline is a rendered line of the viewer. The gutter stays put when scrolling
// sideways; the body is cut to the visible columns.
type vline struct {
	gutter string
	body   string
	bg     string // background to pad the line with, "" for none
	hunk   bool
}

// viewer is the right-hand pane.
type viewer struct {
	key     string // what is shown, to keep the scroll position on refresh
	title   string
	info    string // short summary shown in the title bar
	lines   []vline
	gutterW int
	y, x    int
}

func (v *viewer) set(nv viewer) {
	if nv.key == v.key {
		nv.y, nv.x = v.y, v.x
	}
	*v = nv
}

func (v *viewer) clamp(height int) {
	if max := len(v.lines) - height; v.y > max {
		v.y = max
	}
	if v.y < 0 {
		v.y = 0
	}
	if v.x < 0 {
		v.x = 0
	}
}

func (v *viewer) nextHunk(dir int) {
	for i := v.y + dir; i >= 0 && i < len(v.lines); i += dir {
		if v.lines[i].hunk {
			v.y = i
			return
		}
	}
}

// render draws the viewer into width x height cells.
func (v *viewer) render(width, height int) []string {
	out := make([]string, 0, height)
	bodyW := width - v.gutterW
	if bodyW < 1 {
		bodyW = 1
	}
	for i := v.y; i < len(v.lines) && len(out) < height; i++ {
		l := v.lines[i]
		body := ansi.Cut(l.body, v.x, v.x+bodyW)
		if pad := bodyW - ansi.StringWidth(body); pad > 0 {
			sp := strings.Repeat(" ", pad)
			if l.bg != "" {
				sp = lipgloss.NewStyle().Background(lipgloss.Color(l.bg)).Render(sp)
			}
			body += sp
		}
		out = append(out, l.gutter+body)
	}
	for len(out) < height {
		out = append(out, "")
	}
	return out
}

func messageView(key, title, msg string) viewer {
	return viewer{key: key, title: title, lines: []vline{{body: ""}, {body: "  " + stDim.Render(msg)}}}
}

// changeView renders the diff of one entry of the Changes list.
func (m *Model) changeView(c git.Change) viewer {
	key := "change:" + c.Key()
	title := c.Path
	if c.OrigPath != "" {
		title = c.OrigPath + " → " + c.Path
	}
	if c.Area == git.Untracked {
		v := m.contentAsDiff(key, c.Path)
		v.title = title
		v.info = "untracked · " + v.info
		return v
	}
	out, err := m.repo.Diff(c)
	if err != nil {
		return messageView(key, title, err.Error())
	}
	v := m.diffView(key, c.Path, diff.Parse(string(out)))
	v.title = title
	v.info = strings.ToLower(c.Area.String()) + " · " + v.info
	return v
}

// fileView renders a file of the tree, either its content or its diff
// against HEAD.
func (m *Model) fileView(n *tree.Node, asDiff bool) viewer {
	if n.Dir {
		return m.dirView(n)
	}
	if asDiff && n.Code != 0 {
		key := "filediff:" + n.Path
		var v viewer
		if n.Code == '?' {
			v = m.contentAsDiff(key, n.Path)
		} else if out, err := m.repo.DiffHEAD(n.Path); err != nil {
			v = messageView(key, n.Path, err.Error())
		} else {
			v = m.diffView(key, n.Path, diff.Parse(string(out)))
		}
		v.title = n.Path
		v.info = "diff vs HEAD · " + v.info
		return v
	}
	key := "file:" + n.Path
	data, err := m.readFile(n.Path)
	if err != nil {
		return messageView(key, n.Path, err.Error())
	}
	if isBinary(data) {
		return messageView(key, n.Path, fmt.Sprintf("binary file, %s", humanBytes(len(data))))
	}
	text := strings.TrimSuffix(string(data), "\n")
	hl := highlight.Lines(n.Path, text)
	w := digits(len(hl))
	v := viewer{key: key, title: n.Path, gutterW: w + 2, info: fmt.Sprintf("%d lines · %s", len(hl), humanBytes(len(data)))}
	for i, l := range hl {
		g := stDim.Render(fmt.Sprintf("%*d ", w, i+1)) + " "
		v.lines = append(v.lines, vline{gutter: g, body: m.hl.Render(l, "")})
	}
	return v
}

func (m *Model) dirView(n *tree.Node) viewer {
	v := viewer{key: "dir:" + n.Path, title: n.Path + "/", gutterW: 2}
	files, dirs := 0, 0
	for _, c := range n.Children {
		name := c.Name
		if c.Dir {
			dirs++
			name = stTitle.Render(name + "/")
		} else {
			files++
			name = codeStyle(c.Code).Render(name)
		}
		v.lines = append(v.lines, vline{gutter: "  ", body: name})
	}
	v.info = fmt.Sprintf("%d dirs · %d files", dirs, files)
	return v
}

func (m *Model) readFile(rel string) ([]byte, error) {
	p := filepath.Join(m.repo.Root, filepath.FromSlash(rel))
	fi, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	if fi.IsDir() {
		return nil, fmt.Errorf("%s is a directory (submodule?)", rel)
	}
	if fi.Size() > maxFileBytes {
		return nil, fmt.Errorf("file too large to show (%s)", humanBytes(int(fi.Size())))
	}
	return os.ReadFile(p)
}

// contentAsDiff shows a new file as a diff that adds every line.
func (m *Model) contentAsDiff(key, rel string) viewer {
	data, err := m.readFile(rel)
	if err != nil {
		return messageView(key, rel, err.Error())
	}
	if isBinary(data) {
		v := messageView(key, rel, fmt.Sprintf("new binary file, %s", humanBytes(len(data))))
		v.info = "binary"
		return v
	}
	return m.diffView(key, rel, diff.FromContent(string(data)))
}

// diffView renders a parsed diff with syntax highlighting. Each side of the
// diff is highlighted as one text so multi-line constructs keep their colour.
func (m *Model) diffView(key, path string, d *diff.File) viewer {
	v := viewer{key: key, info: fmt.Sprintf("%s %s",
		lipgloss.NewStyle().Foreground(colAdded).Render(fmt.Sprintf("+%d", d.Added)),
		lipgloss.NewStyle().Foreground(colRemoved).Render(fmt.Sprintf("-%d", d.Removed)))}
	if d.Binary {
		v.lines = []vline{{}, {body: "  " + stDim.Render("binary file changed")}}
		return v
	}
	if len(d.Lines) == 0 {
		v.lines = []vline{{}, {body: "  " + stDim.Render("no textual changes (mode change or empty file)")}}
		return v
	}
	var oldText, newText []string
	maxN := 0
	for _, l := range d.Lines {
		switch l.Kind {
		case diff.Context:
			oldText = append(oldText, l.Text)
			newText = append(newText, l.Text)
		case diff.Added:
			newText = append(newText, l.Text)
		case diff.Removed:
			oldText = append(oldText, l.Text)
		}
		maxN = max(maxN, l.Old, l.New)
	}
	oldHL := highlight.Lines(path, strings.Join(oldText, "\n"))
	newHL := highlight.Lines(path, strings.Join(newText, "\n"))
	w := digits(maxN)
	v.gutterW = 2*w + 4
	addBG, delBG := diffBG(m.dark)
	num := func(n int) string {
		if n == 0 {
			return strings.Repeat(" ", w)
		}
		return fmt.Sprintf("%*d", w, n)
	}
	oi, ni := 0, 0
	for _, l := range d.Lines {
		switch l.Kind {
		case diff.Meta:
			if t := metaText(l.Text); t != "" {
				v.lines = append(v.lines, vline{gutter: strings.Repeat(" ", v.gutterW), body: stMeta.Render(t)})
			}
		case diff.NoNewline:
			v.lines = append(v.lines, vline{gutter: strings.Repeat(" ", v.gutterW), body: stMeta.Render(strings.TrimPrefix(l.Text, `\ `))})
		case diff.Hunk:
			v.lines = append(v.lines, vline{gutter: stHunk.Render(strings.Repeat("─", v.gutterW-1)) + " ", body: stHunk.Render(l.Text), hunk: true})
		case diff.Context:
			g := stDim.Render(num(l.Old)+" "+num(l.New)) + "   "
			v.lines = append(v.lines, vline{gutter: g, body: m.hl.Render(pick(oldHL, oi), "")})
			oi++
			ni++
		case diff.Added:
			g := stDim.Render(num(0)+" "+num(l.New)) + " " + lipgloss.NewStyle().Foreground(colAdded).Background(lipgloss.Color(addBG)).Render("+ ")
			v.lines = append(v.lines, vline{gutter: g, body: m.hl.Render(pick(newHL, ni), addBG), bg: addBG})
			ni++
		case diff.Removed:
			g := stDim.Render(num(l.Old)+" "+num(0)) + " " + lipgloss.NewStyle().Foreground(colRemoved).Background(lipgloss.Color(delBG)).Render("- ")
			v.lines = append(v.lines, vline{gutter: g, body: m.hl.Render(pick(oldHL, oi), delBG), bg: delBG})
			oi++
		}
	}
	return v
}

func pick(ls []highlight.Line, i int) highlight.Line {
	if i < len(ls) {
		return ls[i]
	}
	return nil
}

// metaText keeps the diff header lines that tell the reader something.
func metaText(s string) string {
	for _, p := range []string{"new file", "deleted file", "old mode", "new mode", "rename from", "rename to", "similarity", "copy from", "copy to", "Binary files"} {
		if strings.HasPrefix(s, p) {
			return s
		}
	}
	return ""
}

func isBinary(b []byte) bool {
	if len(b) > 8000 {
		b = b[:8000]
	}
	return bytes.IndexByte(b, 0) >= 0
}

func digits(n int) int {
	d := 1
	for n >= 10 {
		n /= 10
		d++
	}
	return d
}

func humanBytes(n int) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
