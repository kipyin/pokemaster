package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/i18n"
)

// Screen is one page on the menu screen stack. The top screen receives keys
// and draws itself over the base view.
type Screen interface {
	Key(m *Model, code rune) (pop bool, cmd tea.Cmd)
	Render(m *Model, base string) string
}

func (m *Model) pushScreen(s Screen) {
	if s != nil {
		m.screens = append(m.screens, s)
	}
}

func (m *Model) popScreen() {
	if len(m.screens) > 0 {
		m.screens = m.screens[:len(m.screens)-1]
	}
}

func (m *Model) topScreen() Screen {
	if len(m.screens) == 0 {
		return nil
	}
	return m.screens[len(m.screens)-1]
}

func (m *Model) confirmOpen() bool {
	_, ok := m.topScreen().(*confirmScreen)
	return ok
}

func (m *Model) pushExitConfirm() {
	d := NewYesNoDialogue(i18n.MenuStartTitle, i18n.MenuStartExitPrompt, ChoiceDestructive)
	m.pushScreen(&confirmScreen{dialogue: d})
}

type confirmScreen struct {
	dialogue *Dialogue
}

func (s *confirmScreen) Key(m *Model, code rune) (bool, tea.Cmd) {
	d := s.dialogue
	switch code {
	case 'w', tea.KeyUp, 'a', tea.KeyLeft:
		d.choiceYes = true
	case 's', tea.KeyDown, 'd', tea.KeyRight:
		d.choiceYes = false
	case 'z', tea.KeyEnter, tea.KeySpace, 'e':
		if d.choiceYes {
			return false, tea.Quit
		}
		return true, nil
	case 'x', tea.KeyEscape:
		return true, nil
	}
	return false, nil
}

func (s *confirmScreen) Render(m *Model, base string) string {
	l := m.layout()
	chrome := NewChrome(FrameClear, m.terminal.Profile, m.terminal.AmbiguousWide)
	block := m.renderYesNoBlock(s.dialogue, l, chrome)
	lines := strings.Split(base, "\n")
	top := max(0, len(lines)-len(block))
	return chrome.Overlay(base, m.width, strings.Join(block, "\n"), 0, top)
}

// panelScreen is a minimal returnable screen shown until a named screen is registered.
type panelScreen struct {
	title i18n.ID
}

func (s *panelScreen) Key(m *Model, code rune) (bool, tea.Cmd) {
	switch code {
	case 'x', tea.KeyEscape:
		return true, nil
	}
	return false, nil
}

func (s *panelScreen) Render(m *Model, base string) string {
	chrome := NewChrome(FrameClear, m.terminal.Profile, m.terminal.AmbiguousWide)
	width := min(46, m.width-4)
	if width < 12 {
		width = max(10, m.width-2)
	}
	hint := "X/Esc " + m.locale.Text(i18n.UIBack)
	panel := chrome.Window(Window{
		Title: m.locale.Text(s.title), Lines: []string{"", hint},
		Width: width, Height: 4, Padding: 1, Focus: true,
	})
	x := max(0, (m.width-width)/2)
	return chrome.Overlay(base, m.width, panel, x, 2)
}
