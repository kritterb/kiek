package ui

import "github.com/charmbracelet/lipgloss"

var (
	colAccent  = lipgloss.AdaptiveColor{Light: "#0969da", Dark: "#58a6ff"}
	colDim     = lipgloss.AdaptiveColor{Light: "#6e7781", Dark: "#7d8590"}
	colAdded   = lipgloss.AdaptiveColor{Light: "#1a7f37", Dark: "#3fb950"}
	colRemoved = lipgloss.AdaptiveColor{Light: "#cf222e", Dark: "#f85149"}
	colChanged = lipgloss.AdaptiveColor{Light: "#9a6700", Dark: "#d29922"}
	colConfl   = lipgloss.AdaptiveColor{Light: "#8250df", Dark: "#bc8cff"}
	colSel     = lipgloss.AdaptiveColor{Light: "#ddf4ff", Dark: "#1f2a3a"}
	colSelDim  = lipgloss.AdaptiveColor{Light: "#eaeef2", Dark: "#262c36"}
	colBar     = lipgloss.AdaptiveColor{Light: "#f6f8fa", Dark: "#161b22"}

	stBar      = lipgloss.NewStyle().Background(colBar)
	stTitle    = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	stDim      = lipgloss.NewStyle().Foreground(colDim)
	stSection  = lipgloss.NewStyle().Bold(true).Foreground(colDim)
	stTabOn    = lipgloss.NewStyle().Bold(true).Foreground(colAccent).Underline(true)
	stTabOff   = lipgloss.NewStyle().Foreground(colDim)
	stSep      = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#d0d7de", Dark: "#30363d"})
	stHunk     = lipgloss.NewStyle().Foreground(colAccent)
	stMeta     = lipgloss.NewStyle().Foreground(colDim).Italic(true)
	stErr      = lipgloss.NewStyle().Foreground(colRemoved)
	stKey      = lipgloss.NewStyle().Bold(true)
	stSelected = lipgloss.NewStyle().Background(colSel).Bold(true)
	stSelDim   = lipgloss.NewStyle().Background(colSelDim)
)

// Line backgrounds for added and removed diff lines, as hex for Chroma output.
func diffBG(dark bool) (added, removed string) {
	if dark {
		return "#12261e", "#2d1517"
	}
	return "#e6ffec", "#ffebe9"
}

func codeStyle(code byte) lipgloss.Style {
	switch code {
	case 'A', '?':
		return lipgloss.NewStyle().Foreground(colAdded)
	case 'D':
		return lipgloss.NewStyle().Foreground(colRemoved)
	case 'U':
		return lipgloss.NewStyle().Foreground(colConfl).Bold(true)
	case 0:
		return lipgloss.NewStyle()
	default:
		return lipgloss.NewStyle().Foreground(colChanged)
	}
}
