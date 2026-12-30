package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/kipyin/pokemaster/internal/game"
)

const hudRows = 4

func (m *Model) draw() tea.View {
	v := tea.View{AltScreen: true}
	if m.width < 40 || m.height < 14 {
		if m.width > 0 && m.height > 0 {
			v.Content = ansi.Truncate("请将窗口放大到 40x14 以上", m.width, "")
		}
		return v
	}
	draw, label := m.renderer()
	h := m.height - hudRows
	frame := draw(m.game.Snapshot, m.width, h)
	x, y := (m.width-frame.Cols)/2, (h-frame.Rows)/2
	var b strings.Builder
	if frame.Image != nil {
		// HP, menu selection and dialogue only change the HUD.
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

func health(name game.Species, hp, total int) string {
	n := (hp*8 + total - 1) / total
	return fmt.Sprintf("%s HP [%s%s] %d/%d", name, strings.Repeat("=", n), strings.Repeat(" ", 8-n), hp, total)
}

func (m *Model) hud(label string) string {
	s := m.game.Snapshot
	name := "苔溪镇"
	if s.Scene == game.Lab {
		name = "研究所"
	}
	colors := "256"
	if m.terminal.Profile == colorprofile.TrueColor {
		colors = "RGB"
	}
	place := fmt.Sprintf("%s  (%d,%d)", name, s.Pos.X, s.Pos.Y)
	stats, detail := health(game.Star, s.HP, game.MaxHP), ""
	hint := "北边红屋可治疗，南边高草有野生精灵。"
	controls := "WASD 移动 · Space 交互 · 1/2/3 切换渲染 · Q 退出"
	if s.Scene == game.Lab {
		hint = "找阿禾恢复体力，踩南边的黄垫出门。"
	}
	switch s.Ahead() {
	case game.NPC:
		hint = "Space  与面前的人交谈"
	case game.Sign:
		hint = "Space  阅读告示牌"
	case game.Door:
		hint = "向上走进研究所"
	case game.Reeds:
		hint = "前面是高草，小心遇敌。"
	}
	if s.Message != "" {
		hint = s.Message
		controls = "Space 继续 · 1/2/3 切换渲染 · Q 退出"
	}
	if s.Fighting() {
		detail = health(s.Battle.Wild, s.Battle.HP, s.Battle.MaxHP)
		hint = s.Battle.Log
		menu := "[攻击]   逃跑 "
		if s.Battle.Flee {
			menu = " 攻击   [逃跑]"
		}
		controls = menu + "  A/D 选 · Space 确认 · 1/2/3 · Q 退出"
	}
	line := func(style lipgloss.Style, left, right string) string {
		space := m.width - 2 - ansi.StringWidth(right)
		left = ansi.Truncate(left, space, "")
		return style.Render(" " + left + strings.Repeat(" ", space-ansi.StringWidth(left)) + right + " ")
	}
	return strings.Join([]string{
		line(status, place, label+"  "+colors),
		line(panel, stats, detail),
		line(prompt, hint, ""),
		line(keys, controls, ""),
	}, "\n")
}
