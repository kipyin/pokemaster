package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/i18n"
)

// StartEntry is one ordered entry of the Start pause menu.
type StartEntry struct {
	ID       string
	LabelKey i18n.ID
	Visible  bool
	Action   func(m *Model) tea.Cmd
}

// StartProvider contributes ordered entries to the Start pause menu.
type StartProvider func(m *Model) []StartEntry

func coreStartProvider(m *Model) []StartEntry {
	return []StartEntry{
		{ID: "options", LabelKey: i18n.MenuStartOptions, Visible: true, Action: func(m *Model) tea.Cmd {
			m.openScreen("options")
			return nil
		}},
		{ID: "exit", LabelKey: i18n.MenuStartExit, Visible: true, Action: func(m *Model) tea.Cmd {
			m.pushExitConfirm()
			return nil
		}},
	}
}

// RegisterStartProvider appends a provider to the Start menu entry list.
func (m *Model) RegisterStartProvider(p StartProvider) {
	if p != nil {
		m.startProviders = append(m.startProviders, p)
	}
}

// SetStartProviders replaces the Start menu providers in order.
func (m *Model) SetStartProviders(providers ...StartProvider) {
	m.startProviders = append([]StartProvider(nil), providers...)
}

func (m *Model) startEntries() []StartEntry {
	var entries []StartEntry
	for _, provider := range m.startProviders {
		if provider == nil {
			continue
		}
		for _, entry := range provider(m) {
			if entry.Visible && entry.LabelKey != i18n.None {
				entries = append(entries, entry)
			}
		}
	}
	return entries
}

// RegisterScreen installs a factory for a named menu screen. The Start menu
// opens the screen registered under "options".
func (m *Model) RegisterScreen(id string, factory func() Screen) {
	if factory == nil {
		delete(m.screenFactories, id)
		return
	}
	m.screenFactories[id] = factory
}

func (m *Model) openScreen(id string) {
	if m.screenFactories == nil {
		return
	}
	if factory := m.screenFactories[id]; factory != nil {
		m.pushScreen(factory())
	}
}

// startColumnWidth is the reserved right column for the Start menu.
func (m *Model) startColumnWidth() int {
	if m.width >= 80 {
		return 26
	}
	return 18
}

func startTop(height int) int {
	if height >= 24 {
		return 2
	}
	return 1
}

func startRightMargin(width int) int {
	if width >= 80 {
		return 2
	}
	return 1
}

type startMenu struct {
	cursor int
	offset int
}

func newStartMenu() *startMenu { return &startMenu{} }

func (s *startMenu) Key(m *Model, code rune) (bool, tea.Cmd) {
	entries := m.startEntries()
	switch code {
	case 'w', tea.KeyUp:
		if s.cursor > 0 {
			s.cursor--
		}
	case 's', tea.KeyDown:
		if s.cursor < len(entries)-1 {
			s.cursor++
		}
	case 'z', tea.KeyEnter, tea.KeySpace, 'e':
		if s.cursor >= 0 && s.cursor < len(entries) {
			if action := entries[s.cursor].Action; action != nil {
				return false, action(m)
			}
		}
	case 'x', tea.KeyEscape, 'm':
		return true, nil
	}
	return false, nil
}

func (s *startMenu) Render(m *Model, base string) string {
	entries := m.startEntries()
	if len(entries) == 0 {
		return base
	}
	if s.cursor >= len(entries) {
		s.cursor = len(entries) - 1
	}
	if s.cursor < 0 {
		s.cursor = 0
	}
	l := m.layout()
	locale := m.locale
	chrome := NewChrome(FrameClear, m.terminal.Profile, m.terminal.AmbiguousWide)
	width := m.startColumnWidth()
	top := startTop(m.height)
	mapRows := m.height - hudRows
	visible := min(len(entries), max(1, mapRows-top-2))
	if s.offset > len(entries)-visible {
		s.offset = max(0, len(entries)-visible)
	}
	if s.offset < 0 {
		s.offset = 0
	}
	if s.cursor < s.offset {
		s.offset = s.cursor
	}
	if s.cursor >= s.offset+visible {
		s.offset = s.cursor - visible + 1
	}
	lines := make([]string, visible)
	fg := make([]Token, visible)
	bg := make([]Token, visible)
	for i := 0; i < visible; i++ {
		idx := s.offset + i
		prefix := "  "
		if idx == s.cursor {
			prefix = l.Symbols.Cursor + " "
		}
		lines[i] = prefix + locale.Text(entries[idx].LabelKey)
		if idx == s.cursor {
			fg[i], bg[i] = TokenSelectionFg, TokenSelectionBg
		}
	}
	panel := chrome.Window(Window{
		Title: locale.Text(i18n.MenuStartTitle), Lines: lines, Width: width,
		Height: len(lines) + 2, Padding: 1, Focus: true,
		LineTokens: fg, LineBgs: bg,
	})
	x := m.width - width - startRightMargin(m.width)
	if x < 0 {
		x = 0
	}
	return chrome.Overlay(base, m.width, panel, x, top)
}
