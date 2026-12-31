package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/game"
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

func screenStartProvider(m *Model) []StartEntry {
	open := func(id string) func(*Model) tea.Cmd {
		return func(m *Model) tea.Cmd {
			m.openScreen(id)
			return nil
		}
	}
	return []StartEntry{
		{ID: "party", LabelKey: i18n.MenuStartParty, Visible: true, Action: open("party")},
		{ID: "bag", LabelKey: i18n.MenuStartBag, Visible: true, Action: open("bag")},
	}
}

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

// RegisterScreen installs a factory for a named menu screen.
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

type startCardSlot func(m *Model, chrome Chrome, l Layout) (block string, x, y, width, height int)

type startMenu struct {
	cursor int
	offset int
	card   startCardSlot
}

func newStartMenu() *startMenu { return &startMenu{card: trainerCard} }

func startLocationID(scene game.Scene) i18n.ID {
	if scene == game.Lab {
		return i18n.Lab
	}
	return i18n.Town
}

// fitLeading keeps the trailing value intact and trims only the leading text
// when the row overflows the card's content columns.
func fitLeading(l Layout, lead, tail string, width int) string {
	if l.StringWidth(lead)+1+l.StringWidth(tail) > width {
		lead = l.Truncate(lead, width-1-l.StringWidth(tail), l.Symbols.Ellipsis)
	}
	return lead + " " + tail
}

func trainerSummary(l Layout, loc i18n.Locale, name string, level, hp, maxHP, width int) string {
	tail := loc.Format(i18n.MenuStartTrainerSummary, "", level, hp, maxHP)
	return fitLeading(l, name, strings.TrimPrefix(tail, " "), width)
}

func trainerCard(m *Model, chrome Chrome, l Layout) (string, int, int, int, int) {
	loc := m.locale
	snap := m.game.Snapshot
	lead := snap.Party[0]
	title := loc.Text(i18n.MenuStartTrainer)
	wide := m.width >= 80 && m.height >= 24
	if wide {
		const width, height = 28, 6
		const contentWidth = width - 4
		lines := make([]string, 4)
		if lead.Occupied {
			lines[0] = trainerSummary(l, loc, speciesName(loc, lead.Species), lead.Level, lead.HP, lead.MaxHP, contentWidth)
		} else {
			lines[0] = loc.Text(i18n.MenuPartyEmpty)
		}
		lines[1] = loc.Text(startLocationID(snap.Scene))
		lines[2] = loc.Format(i18n.MenuStartPartyCount, snap.PartyCount(), 6) + " · " + loc.Format(i18n.MenuStartItemCount, snap.Bag.Total())
		block := chrome.Window(Window{Title: title, Lines: lines, Width: width, Height: height, Padding: 1})
		return block, 2, startTop(m.height), width, height
	}
	const width, height = 18, 4
	const contentWidth = width - 4
	lines := make([]string, 2)
	if lead.Occupied {
		lines[0] = fitLeading(l, speciesName(loc, lead.Species), loc.Format(i18n.MenuPartyLevel, lead.Level), contentWidth)
		lines[1] = fitLeading(l, loc.Text(i18n.MenuPartyHP), loc.Format(i18n.MenuPartyHealth, lead.HP, lead.MaxHP), contentWidth)
	} else {
		lines[0] = loc.Text(i18n.MenuPartyEmpty)
	}
	block := chrome.Window(Window{Title: title, Lines: lines, Width: width, Height: height, Padding: 1})
	return block, 1, startTop(m.height), width, height
}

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
	chrome := m.chrome()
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
	out := base
	hint := locale.Text(i18n.MenuStartKeys)
	if m.width < 80 {
		hint = locale.Text(i18n.MenuStartTopShort)
	}
	bar := chrome.HintBar(locale.Text(i18n.MenuStartTitle), hint, m.width)
	m.coverMap(0, 0, m.width, 1)
	out = chrome.Overlay(out, m.width, bar, 0, 0)
	if s.card != nil {
		if block, x, y, cardWidth, cardHeight := s.card(m, chrome, l); block != "" {
			m.coverMap(x, y, cardWidth, cardHeight)
			out = chrome.Overlay(out, m.width, block, x, y)
		}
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
	m.coverMap(x, top, width, len(lines)+2)
	return chrome.Overlay(out, m.width, panel, x, top)
}
