package ui

import (
	"fmt"
	"image"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
	"github.com/kipyin/pokemaster/internal/render"
)

const hudRows = 4

func (m *Model) draw() {
	m.view = tea.View{AltScreen: true}
	if !m.viewportReady() {
		if m.width > 0 && m.height > 0 {
			layout := m.layout()
			m.view.Content = layout.Truncate(m.locale.Text(i18n.Resize), m.width, layout.Symbols.Ellipsis)
		}
		return
	}
	draw, label := m.renderer()
	battle := m.battleActive()
	h := m.height - hudRows
	if battle {
		h = m.height
	}
	frame := draw(m.game.Snapshot, m.width, h)
	x, y := (m.width-frame.Cols)/2, (h-frame.Rows)/2
	lines := m.mapLines(frame, h, x, y)
	if frame.Image != nil {
		// The HUD and dialogue can change without replacing the map image.
		s := m.game.Snapshot
		key := fmt.Sprintf("%d/%v/%d/%t/%d/%dx%d", s.Scene, s.Pos, s.Facing, s.Fighting(), s.Battle.Wild, frame.Cols, frame.Rows)
		if s.Fighting() {
			key += fmt.Sprintf("/%d", s.Party[0].Species)
		}
		m.view.Images = []tea.Image{{
			Image: frame.Image, Key: key, X: x, Y: y,
			Width: frame.Cols, Height: frame.Rows, Fit: tea.FitStretch,
		}}
	}
	if !battle {
		lines = append(lines, strings.Split(m.hud(label), "\n")...)
	}
	layout := m.layout()
	base := strings.Join(padLines(lines, m.width, layout), "\n")
	if m.dialogue != nil && !battle {
		chrome := m.chrome()
		if m.dialogue.kind == dialogueSign {
			boxWidth, _, _, _ := m.signMetrics()
			signLines := m.renderSignBox(layout, chrome)
			_, _, dialogueBox := m.dialogueMetrics()
			topArea := max(4, m.height-dialogueBox)
			sx := max(0, (m.width-boxWidth)/2)
			sy := max(0, (topArea-len(signLines))/2)
			m.coverMap(sx, sy, boxWidth, len(signLines))
			base = chrome.Overlay(base, m.width, strings.Join(signLines, "\n"), sx, sy)
		} else {
			boxLines := m.renderDialogueBox(layout, chrome)
			boxTop := max(0, len(lines)-len(boxLines))
			m.coverMap(0, boxTop, m.width, len(boxLines))
			base = chrome.Overlay(base, m.width, strings.Join(boxLines, "\n"), 0, boxTop)
		}
	}
	for _, screen := range m.screens {
		base = screen.Render(m, base)
	}
	m.view.Content = base
}

// Bubble Tea draws images over text. Clip the same cached map to the cells
// outside each panel, keeping an empty placement when completely covered.
func (m *Model) coverMap(x, y, width, height int) {
	if len(m.view.Images) == 0 {
		return
	}
	panel := image.Rect(x, y, x+width, y+height)
	var visible []tea.Image
	for _, im := range m.view.Images {
		box := image.Rect(im.X, im.Y, im.X+im.Width, im.Y+im.Height)
		if im.Clip != nil {
			box = *im.Clip
		}
		cut := box.Intersect(panel)
		if cut.Empty() {
			visible = append(visible, im)
			continue
		}
		for _, part := range []image.Rectangle{
			image.Rect(box.Min.X, box.Min.Y, box.Max.X, cut.Min.Y),
			image.Rect(box.Min.X, cut.Max.Y, box.Max.X, box.Max.Y),
			image.Rect(box.Min.X, cut.Min.Y, cut.Min.X, cut.Max.Y),
			image.Rect(cut.Max.X, cut.Min.Y, box.Max.X, cut.Max.Y),
		} {
			if !part.Empty() {
				im.Clip = &part
				visible = append(visible, im)
			}
		}
	}
	if len(visible) == 0 {
		im := m.view.Images[0]
		im.Clip = &image.Rectangle{}
		visible = append(visible, im)
	}
	m.view.Images = visible
}

func (m *Model) mapLines(frame render.Frame, h, x, y int) []string {
	lines := make([]string, h)
	if frame.Image != nil {
		return lines
	}
	margin := strings.Repeat(" ", max(0, x))
	for i, line := range strings.Split(frame.Text, "\n") {
		row := y + i
		if row >= 0 && row < h {
			lines[row] = margin + line
		}
	}
	return lines
}

func health(l i18n.Locale, name string, hp, total int) string {
	if total <= 0 {
		return ""
	}
	n := min(8, max(0, (hp*8+total-1)/total))
	return l.Format(i18n.HUDHealth, name, strings.Repeat("=", n), strings.Repeat(" ", 8-n), hp, total)
}

func speciesName(l i18n.Locale, species game.Species) string {
	return l.Text(species.NameID())
}

func hint(l i18n.Locale, s game.Snapshot) string {
	msg := s.Message
	switch msg.ID {
	case i18n.Healed, i18n.Villager, i18n.BridgeKeeper, i18n.Sign:
		return l.Text(msg.ID)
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
		return gameMessageBody(l, msg)
	}
}

func (m *Model) controls() string {
	s, l := m.game.Snapshot, m.locale
	layout := m.layout()
	if len(m.screens) > 0 {
		for _, id := range []i18n.ID{i18n.MenuStartKeys, i18n.MenuStartShort, i18n.MenuStartCompact} {
			if text := l.Text(id); layout.StringWidth(text) <= m.width-2 {
				return text
			}
		}
		return l.Text(i18n.MenuStartCompact)
	}
	full, short, compact := i18n.ExploreKeys, i18n.ExploreShort, i18n.ExploreCompact
	menu := ""
	if s.Fighting() {
		full, short, compact = i18n.BattleRootKeys, i18n.BattleRootKeys, i18n.BattleHintCompact
	} else if s.Message.ID != i18n.None {
		full, short, compact = i18n.DialogueKeys, i18n.DialogueShort, i18n.DialogueCompact
	}
	for _, id := range []i18n.ID{full, short, compact} {
		if text := menu + l.Text(id); layout.StringWidth(text) <= m.width-2 {
			return text
		}
	}
	return menu + l.Text(compact)
}

func (m *Model) hud(label string) string {
	s, l := m.game.Snapshot, m.locale
	layout := m.layout()
	theme := ThemeFor(m.terminal.Profile)
	name := l.Text(i18n.Town)
	if s.Scene == game.Lab {
		name = l.Text(i18n.Lab)
	}
	colors := l.Text(i18n.HUDColor256)
	if m.terminal.Profile == colorprofile.TrueColor {
		colors = l.Text(i18n.HUDColorRGB)
	}
	place := fmt.Sprintf("%s  (%d,%d)", name, s.Pos.X, s.Pos.Y)
	lead := s.Party[0]
	stats, detail := health(l, speciesName(l, lead.Species), lead.HP, lead.MaxHP), ""
	if s.Fighting() {
		detail = health(l, speciesName(l, s.Battle.Wild), s.Battle.HP, s.Battle.MaxHP)
	}
	line := func(style lipgloss.Style, left, right string) string {
		return style.Render(" " + layout.Spread(left, right, max(0, m.width-2)) + " ")
	}
	messageHint := hint(l, s)
	if m.dialogue != nil && m.dialogue.kind == dialogueSign {
		messageHint = ""
	}
	if m.confirmOpen() {
		messageHint = l.Text(i18n.DialogueHint)
	} else if len(m.screens) > 0 {
		messageHint = l.Text(i18n.MenuStartHint)
	}
	return strings.Join([]string{
		line(theme.Style(TokenStatusFg, TokenStatusBg).Bold(true), place, label+"  "+colors),
		line(theme.Style(TokenAccentGold, TokenPanel), stats, detail),
		line(theme.Style(TokenText, TokenPanel), messageHint, ""),
		line(theme.Style(TokenTextMuted, TokenPanelHUD), m.controls(), ""),
	}, "\n")
}
