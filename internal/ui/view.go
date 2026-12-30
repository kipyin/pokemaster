package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

const hudRows = 4

func (m *Model) draw() tea.View {
	v := tea.View{AltScreen: true}
	if m.width < 40 || m.height < 14 {
		if m.width > 0 && m.height > 0 {
			v.Content = ansi.Truncate(m.locale.Text(i18n.Resize), m.width, "")
		}
		return v
	}
	draw, label := m.renderer()
	h := m.height - hudRows
	frame := draw(m.game.Snapshot, m.width, h)
	x, y := (m.width-frame.Cols)/2, (h-frame.Rows)/2
	var b strings.Builder
	if frame.Image != nil {
		// The HUD can change language, HP or menu selection without replacing the image.
		s := m.game.Snapshot
		key := fmt.Sprintf("%d/%v/%d/%t/%d/%dx%d", s.Scene, s.Pos, s.Facing, s.Fighting(), s.Battle.Wild, frame.Cols, frame.Rows)
		v.Images = []tea.Image{{
			Image: frame.Image, Key: key, X: x, Y: y,
			Width: frame.Cols, Height: frame.Rows, Fit: tea.FitStretch,
		}}
		b.WriteString(strings.Repeat("\n", h))
	} else {
		b.WriteString(strings.Repeat("\n", y))
		margin := strings.Repeat(" ", x)
		for line := range strings.SplitSeq(frame.Text, "\n") {
			b.WriteString(margin)
			b.WriteString(line)
			b.WriteByte('\n')
		}
		b.WriteString(strings.Repeat("\n", h-y-frame.Rows))
	}
	b.WriteString(m.hud(label))
	v.Content = b.String()
	return v
}

var (
	status = lipgloss.NewStyle().Foreground(lipgloss.Color("#12263a")).Background(lipgloss.Color("#7ae0be")).Bold(true)
	panel  = lipgloss.NewStyle().Foreground(lipgloss.Color("#ffdf8e")).Background(lipgloss.Color("#17233d"))
	prompt = panel.Foreground(lipgloss.Color("#fffae8"))
	keys   = panel.Foreground(lipgloss.Color("#a7c9de")).Background(lipgloss.Color("#243453"))
)

func health(name string, hp, total int) string {
	n := (hp*8 + total - 1) / total
	return fmt.Sprintf("%s HP [%s%s] %d/%d", name, strings.Repeat("=", n), strings.Repeat(" ", 8-n), hp, total)
}

func speciesName(l i18n.Locale, species game.Species) string {
	id := [...]i18n.ID{
		game.Star: i18n.Star, game.Bud: i18n.Bud, game.Moth: i18n.Moth, game.Ray: i18n.Ray,
	}[species]
	return l.Text(id)
}

func hint(l i18n.Locale, s game.Snapshot) string {
	msg := s.Message
	switch msg.ID {
	case i18n.Encounter:
		return l.Format(msg.ID, speciesName(l, msg.Wild))
	case i18n.Exchange:
		return l.Format(msg.ID, l.Text(i18n.Star), msg.Hit, speciesName(l, msg.Wild), msg.Counter)
	case i18n.Victory:
		return l.Format(msg.ID, l.Text(i18n.Star), msg.Hit, speciesName(l, msg.Wild))
	case i18n.Defeat:
		return l.Format(msg.ID, l.Text(i18n.Star))
	case i18n.None:
		switch s.Ahead() {
		case game.NPC:
			return l.Text(i18n.Talk)
		case game.Sign:
			return l.Text(i18n.Read)
		case game.Door:
			return l.Text(i18n.EnterLab)
		case game.Reeds:
			return l.Text(i18n.TallGrass)
		}
		if s.Scene == game.Lab {
			return l.Text(i18n.LabHint)
		}
		return l.Text(i18n.Welcome)
	default:
		return l.Text(msg.ID)
	}
}

func (m *Model) controls() string {
	s, l := m.game.Snapshot, m.locale
	full, short := i18n.ExploreKeys, i18n.ExploreShort
	menu, keysOnly := "", "WASD Space 1/2/3 L Q"
	if s.Fighting() {
		attack, run := l.Text(i18n.Attack), l.Text(i18n.Run)
		if s.Battle.Flee {
			menu = attack + " [" + run + "]  "
		} else {
			menu = "[" + attack + "] " + run + "  "
		}
		full, short, keysOnly = i18n.BattleKeys, i18n.BattleShort, "A/D Space 1/2/3 L Q"
	} else if s.Message.ID != i18n.None {
		full, short, keysOnly = i18n.DialogueKeys, i18n.DialogueShort, "Space 1/2/3 L Q"
	}
	for _, id := range []i18n.ID{full, short} {
		if text := menu + l.Text(id); ansi.StringWidth(text) <= m.width-2 {
			return text
		}
	}
	return menu + keysOnly
}

func (m *Model) hud(label string) string {
	s, l := m.game.Snapshot, m.locale
	name := l.Text(i18n.Town)
	if s.Scene == game.Lab {
		name = l.Text(i18n.Lab)
	}
	colors := "256"
	if m.terminal.Profile == colorprofile.TrueColor {
		colors = "RGB"
	}
	place := fmt.Sprintf("%s  (%d,%d)", name, s.Pos.X, s.Pos.Y)
	stats, detail := health(l.Text(i18n.Star), s.HP, game.MaxHP), ""
	if s.Fighting() {
		detail = health(speciesName(l, s.Battle.Wild), s.Battle.HP, s.Battle.MaxHP)
	}
	line := func(style lipgloss.Style, left, right string) string {
		width := max(0, m.width-2)
		right = ansi.Truncate(right, width, "")
		space := max(0, width-ansi.StringWidth(right))
		left = ansi.Truncate(left, space, "")
		return style.Render(" " + left + strings.Repeat(" ", max(0, space-ansi.StringWidth(left))) + right + " ")
	}
	return strings.Join([]string{
		line(status, place, label+"  "+colors),
		line(panel, stats, detail),
		line(prompt, hint(l, s), ""),
		line(keys, m.controls(), ""),
	}, "\n")
}
