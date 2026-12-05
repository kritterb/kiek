package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m *Model) key(k tea.KeyMsg) tea.Cmd {
	// Bubble Tea groups fast-typed characters (key repeat, scripted input)
	// into one message; handle them one by one.
	if k.Type == tea.KeyRunes && len(k.Runes) > 1 && !k.Paste {
		var cmds []tea.Cmd
		for _, r := range k.Runes {
			cmds = append(cmds, m.key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}))
		}
		return tea.Batch(cmds...)
	}
	s := k.String()
	switch s {
	case "q", "ctrl+c":
		return tea.Quit
	case "?":
		m.help = !m.help
		return nil
	case "1":
		m.switchTab(tabChanges)
		return nil
	case "2":
		m.switchTab(tabFiles)
		return nil
	case "tab":
		if m.focus == focusList {
			m.focus = focusView
		} else {
			m.focus = focusList
		}
		return nil
	case "shift+tab":
		if m.tab == tabChanges {
			m.switchTab(tabFiles)
		} else {
			m.switchTab(tabChanges)
		}
		return nil
	case "r":
		return m.load()
	case "J":
		m.scroll(1)
		return nil
	case "K":
		m.scroll(-1)
		return nil
	case "n":
		m.view.nextHunk(1)
		m.view.clamp(m.viewHeight())
		return nil
	case "N":
		m.view.nextHunk(-1)
		m.view.clamp(m.viewHeight())
		return nil
	case "[":
		m.moveList(-1)
		return nil
	case "]":
		m.moveList(1)
		return nil
	case "esc":
		if m.help {
			m.help = false
		} else {
			m.focus = focusList
		}
		return nil
	case "d":
		if m.tab == tabFiles {
			m.fileDiff = !m.fileDiff
			m.refreshView()
		}
		return nil
	}
	if m.focus == focusView {
		m.viewKey(s)
	} else {
		m.listKey(s)
	}
	return nil
}

func (m *Model) switchTab(t tab) {
	if m.tab == t {
		return
	}
	m.tab = t
	m.focus = focusList
	m.help = false
	m.refreshView()
}

func (m *Model) scroll(n int) {
	m.view.y += n
	m.view.clamp(m.viewHeight())
}

func (m *Model) viewKey(s string) {
	h := m.viewHeight()
	switch s {
	case "j", "down":
		m.scroll(1)
	case "k", "up":
		m.scroll(-1)
	case " ", "pgdown", "f", "ctrl+f":
		m.scroll(h - 1)
	case "b", "pgup", "ctrl+b":
		m.scroll(-(h - 1))
	case "ctrl+d":
		m.scroll(h / 2)
	case "ctrl+u":
		m.scroll(-h / 2)
	case "g", "home":
		m.view.y = 0
	case "G", "end":
		m.scroll(len(m.view.lines))
	case "l", "right":
		m.view.x += 8
	case "h", "left":
		m.view.x -= 8
		m.view.clamp(h)
	case "0":
		m.view.x = 0
	}
}

func (m *Model) listKey(s string) {
	switch s {
	case "j", "down":
		m.moveList(1)
	case "k", "up":
		m.moveList(-1)
	case "g", "home":
		m.moveList(-1 << 30)
	case "G", "end":
		m.moveList(1 << 30)
	case "ctrl+d", "pgdown", " ":
		m.moveList(m.bodyHeight() / 2)
	case "ctrl+u", "pgup":
		m.moveList(-m.bodyHeight() / 2)
	case "enter", "l", "right":
		if m.tab == tabFiles {
			if n := m.curNode(); n != nil && n.Dir {
				n.Open = !n.Open || s != "enter"
				m.rebuildVisible()
				return
			}
		}
		m.focus = focusView
	case "h", "left":
		if m.tab != tabFiles {
			return
		}
		n := m.curNode()
		if n == nil {
			return
		}
		if n.Dir && n.Open {
			n.Open = false
			m.rebuildVisible()
			return
		}
		if n.Parent != nil && n.Parent.Parent != nil {
			for i, x := range m.nodes {
				if x == n.Parent {
					m.trCursor = i
				}
			}
			m.refreshView()
		}
	}
}

func (m *Model) rebuildVisible() {
	cur := m.curNode()
	m.nodes = visibleNodes(m)
	for i, n := range m.nodes {
		if n == cur {
			m.trCursor = i
		}
	}
	m.refreshView()
}

// moveList moves the cursor of the current list, skipping section headers.
func (m *Model) moveList(d int) {
	switch m.tab {
	case tabChanges:
		if len(m.rows) == 0 {
			return
		}
		old := m.chCursor
		c := min(max(m.chCursor+d, 0), len(m.rows)-1)
		step := 1
		if d < 0 {
			step = -1
		}
		for c >= 0 && c < len(m.rows) && m.rows[c].header != "" {
			c += step
		}
		if c < 0 || c >= len(m.rows) { // ran off the end: search the other way
			c = old
		}
		m.chCursor = c
	case tabFiles:
		if len(m.nodes) == 0 {
			return
		}
		m.trCursor = min(max(m.trCursor+d, 0), len(m.nodes)-1)
	}
	m.refreshView()
}

func (m *Model) mouse(msg tea.MouseMsg) tea.Cmd {
	inList := msg.X < m.listWidth()
	switch msg.Button {
	case tea.MouseButtonWheelDown:
		if inList {
			m.moveList(1)
		} else {
			m.scroll(3)
		}
	case tea.MouseButtonWheelUp:
		if inList {
			m.moveList(-1)
		} else {
			m.scroll(-3)
		}
	case tea.MouseButtonWheelRight:
		if !inList {
			m.view.x += 4
		}
	case tea.MouseButtonWheelLeft:
		if !inList {
			m.view.x -= 4
			m.view.clamp(m.viewHeight())
		}
	case tea.MouseButtonLeft:
		if msg.Action != tea.MouseActionPress {
			return nil
		}
		if !inList {
			m.focus = focusView
			return nil
		}
		m.focus = focusList
		row := msg.Y - 1 // header line
		if row < 0 {
			return nil
		}
		switch m.tab {
		case tabChanges:
			i := m.chOffset + row
			if i < len(m.rows) && m.rows[i].header == "" {
				m.chCursor = i
				m.refreshView()
			}
		case tabFiles:
			i := m.trOffset + row
			if i < len(m.nodes) {
				if i == m.trCursor && m.nodes[i].Dir {
					m.nodes[i].Open = !m.nodes[i].Open
					m.rebuildVisible()
					return nil
				}
				m.trCursor = i
				m.refreshView()
			}
		}
	}
	return nil
}
