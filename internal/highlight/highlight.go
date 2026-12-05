// Package highlight turns source text into styled terminal lines with Chroma.
package highlight

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/lipgloss"
)

// MaxBytes is the largest text that gets highlighted; bigger text is shown plain.
const MaxBytes = 1 << 20

// Highlighter renders text with one Chroma style.
type Highlighter struct {
	style *chroma.Style
	cache map[cacheKey]lipgloss.Style
}

type cacheKey struct {
	entry chroma.StyleEntry
	bg    string
}

// New returns a highlighter for the named Chroma style. Unknown names fall
// back to a style that suits the terminal background.
func New(name string) *Highlighter {
	s := styles.Get(name)
	if name == "" || s == styles.Fallback && name != "swapoff" {
		if lipgloss.HasDarkBackground() {
			s = styles.Get("github-dark")
		} else {
			s = styles.Get("github")
		}
	}
	return &Highlighter{style: s, cache: map[cacheKey]lipgloss.Style{}}
}

// Seg is a run of text with one token type.
type Seg struct {
	Text string
	Type chroma.TokenType
}

// Line is a highlighted line.
type Line []Seg

// Plain returns the text of the line without styling.
func (l Line) Plain() string {
	var b strings.Builder
	for _, s := range l {
		b.WriteString(s.Text)
	}
	return b.String()
}

// Lines splits text into highlighted lines, choosing the lexer from the file
// name and falling back to content analysis. Tabs are expanded.
func Lines(filename, text string) []Line {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	raw := strings.Split(text, "\n")
	for i, l := range raw {
		raw[i] = ExpandTabs(l, 4)
	}
	lexer := lexers.Match(filename)
	if lexer == nil && len(text) < MaxBytes {
		lexer = lexers.Analyse(text)
	}
	if lexer == nil || len(text) > MaxBytes {
		out := make([]Line, len(raw))
		for i, l := range raw {
			out[i] = Line{{Text: l, Type: chroma.Text}}
		}
		return out
	}
	lexer = chroma.Coalesce(lexer)
	it, err := lexer.Tokenise(nil, strings.Join(raw, "\n"))
	if err != nil {
		out := make([]Line, len(raw))
		for i, l := range raw {
			out[i] = Line{{Text: l, Type: chroma.Text}}
		}
		return out
	}
	out := make([]Line, 0, len(raw))
	cur := Line{}
	for _, tok := range it.Tokens() {
		parts := strings.Split(tok.Value, "\n")
		for i, p := range parts {
			if i > 0 {
				out = append(out, cur)
				cur = Line{}
			}
			if p != "" {
				cur = append(cur, Seg{Text: p, Type: tok.Type})
			}
		}
	}
	out = append(out, cur)
	// Lexers may add a trailing newline; keep the line count stable.
	for len(out) > len(raw) {
		out = out[:len(out)-1]
	}
	for len(out) < len(raw) {
		out = append(out, Line{})
	}
	return out
}

// Render styles a line. bg may be empty for the terminal's own background.
func (h *Highlighter) Render(l Line, bg string) string {
	var b strings.Builder
	for _, s := range l {
		b.WriteString(h.styleFor(s.Type, bg).Render(s.Text))
	}
	return b.String()
}

func (h *Highlighter) styleFor(t chroma.TokenType, bg string) lipgloss.Style {
	if t == chroma.Error { // lexer hiccups should not look like alarms
		t = chroma.Text
	}
	e := h.style.Get(t)
	k := cacheKey{entry: e, bg: bg}
	if st, ok := h.cache[k]; ok {
		return st
	}
	st := lipgloss.NewStyle()
	if e.Colour.IsSet() {
		st = st.Foreground(lipgloss.Color(e.Colour.String()))
	}
	if e.Bold == chroma.Yes {
		st = st.Bold(true)
	}
	if e.Italic == chroma.Yes {
		st = st.Italic(true)
	}
	if e.Underline == chroma.Yes {
		st = st.Underline(true)
	}
	if bg != "" {
		st = st.Background(lipgloss.Color(bg))
	}
	h.cache[k] = st
	return st
}

// ExpandTabs replaces tabs with spaces up to the next tab stop.
func ExpandTabs(s string, width int) string {
	if !strings.Contains(s, "\t") {
		return s
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		if r == '\t' {
			n := width - col%width
			b.WriteString(strings.Repeat(" ", n))
			col += n
			continue
		}
		b.WriteRune(r)
		col++
	}
	return b.String()
}
