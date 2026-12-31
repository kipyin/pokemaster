package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

const optionsRowCount = 5

type optionsScreen struct {
	cursor   int
	writeErr error
}

func newOptionsScreen() Screen {
	return &optionsScreen{}
}

func (s *optionsScreen) Key(m *Model, code rune) (bool, tea.Cmd) {
	switch code {
	case 'w', tea.KeyUp:
		if s.cursor > 0 {
			s.cursor--
		}
	case 's', tea.KeyDown:
		if s.cursor < optionsRowCount-1 {
			s.cursor++
		}
	case 'a', tea.KeyLeft:
		if s.cursor < optionsRowCount-1 {
			s.change(m, -1)
		}
	case 'd', tea.KeyRight:
		if s.cursor < optionsRowCount-1 {
			s.change(m, 1)
		}
	case 'z', tea.KeyEnter, tea.KeySpace, 'e':
		if s.cursor == optionsRowCount-1 {
			return true, nil
		}
	case 'x', tea.KeyEscape:
		return true, nil
	}
	return false, nil
}

func cycleIndex(current, delta, count int) int {
	idx := (current + delta) % count
	if idx < 0 {
		idx += count
	}
	return idx
}

func rendererMode(setting string) string {
	switch setting {
	case "kitty":
		return "kitty"
	case "chars":
		return "chars"
	default:
		return "halfblock"
	}
}

func (s *optionsScreen) change(m *Model, delta int) {
	switch s.cursor {
	case 0:
		m.SetTextSpeed(TextSpeed(cycleIndex(int(m.textSpeed), delta, 3)))
	case 1:
		m.SetFrame(Frame(cycleIndex(int(m.frame)-1, delta, 3) + 1))
	case 2:
		values := [...]i18n.Locale{i18n.ZH, i18n.EN}
		current := 0
		if m.locale == i18n.EN {
			current = 1
		}
		m.locale = values[cycleIndex(current, delta, len(values))]
		m.langOverride = false
	case 3:
		values := [...]string{"kitty", "half", "chars"}
		current := 0
		for i, value := range values {
			if value == m.rendererSetting() {
				current = i
				break
			}
		}
		m.mode = rendererMode(values[cycleIndex(current, delta, len(values))])
		m.rendererOverride = false
	default:
		return
	}
	s.writeErr = m.persistConfig()
}

func frameKey(frame Frame) i18n.ID {
	switch frame {
	case FrameDouble:
		return i18n.MenuOptionsFrameDouble
	case FrameRound:
		return i18n.MenuOptionsFrameRound
	default:
		return i18n.MenuOptionsFrameClear
	}
}

func langKey(locale i18n.Locale) i18n.ID {
	if locale == i18n.EN {
		return i18n.MenuOptionsLanguageEN
	}
	return i18n.MenuOptionsLanguageZH
}

func rendererKey(mode string) i18n.ID {
	switch mode {
	case "kitty":
		return i18n.Kitty
	case "chars":
		return i18n.Chars
	default:
		return i18n.HalfBlock
	}
}

func rendererShortKey(setting string) i18n.ID {
	switch setting {
	case "kitty":
		return i18n.MenuOptionsRendererKitty
	case "chars":
		return i18n.MenuOptionsRendererChars
	default:
		return i18n.MenuOptionsRendererHalf
	}
}

func (s *optionsScreen) settingRow(m *Model, l Layout, width, setting int, wide bool) string {
	loc := m.locale
	prefix := "  "
	if s.cursor == setting {
		prefix = l.Symbols.Cursor + " "
	}
	labels := [...]i18n.ID{
		i18n.MenuOptionsTextSpeed, i18n.MenuOptionsFrame,
		i18n.MenuOptionsLanguage, i18n.MenuOptionsRenderer,
	}
	label := loc.Text(labels[setting])
	var value, right string
	switch setting {
	case 0:
		tiers := [...]i18n.ID{i18n.MenuOptionsSlow, i18n.MenuOptionsMid, i18n.MenuOptionsFast}
		parts := make([]string, len(tiers))
		for i, id := range tiers {
			name := loc.Text(id)
			if i == int(m.textSpeed) {
				name = "[" + name + "]"
			}
			parts[i] = name
		}
		value = strings.Join(parts, " ")
		right = loc.Format(i18n.MenuOptionsMilliseconds, m.textSpeed.Milliseconds())
	case 1:
		value = "‹ " + loc.Text(frameKey(m.frame)) + " ›"
		right = loc.Text(i18n.MenuOptionsImmediate)
	case 2:
		value = "‹ " + loc.Text(langKey(m.locale)) + " ›"
	case 3:
		value = "‹ " + loc.Text(rendererKey(m.mode)) + " ›"
	}
	if !wide {
		right = ""
	}
	return l.Spread(prefix+label+"  "+value, right, width)
}

func (s *optionsScreen) optionsPanel(m *Model, l Layout, chrome Chrome, width, height int) string {
	loc := m.locale
	contentWidth := width - 4
	contentRows := height - 2
	lines := make([]string, contentRows)
	fg := make([]Token, contentRows)
	bg := make([]Token, contentRows)
	wide := height >= 12
	rowAt := func(setting int) int {
		if wide {
			return setting * 2
		}
		return setting
	}
	for setting := 0; setting < 4; setting++ {
		row := rowAt(setting)
		if row >= contentRows {
			continue
		}
		lines[row] = s.settingRow(m, l, contentWidth, setting, wide)
		if s.cursor == setting {
			fg[row], bg[row] = TokenSelectionFg, TokenSelectionBg
		}
	}
	dividerRow := rowAt(3) + 1
	if dividerRow < contentRows {
		lines[dividerRow] = strings.Repeat(chrome.Frame.Glyphs().Horizontal, contentWidth)
		fg[dividerRow] = TokenBorder
	}
	cancelRow := dividerRow + 1
	if cancelRow < contentRows {
		prefix := "  "
		if s.cursor == optionsRowCount-1 {
			prefix = l.Symbols.Cursor + " "
		}
		lines[cancelRow] = l.Spread(prefix+loc.Text(i18n.MenuOptionsCancel), loc.Text(i18n.UIBack), contentWidth)
		if s.cursor == optionsRowCount-1 {
			fg[cancelRow], bg[cancelRow] = TokenSelectionFg, TokenSelectionBg
		}
	}
	statusRow := cancelRow + 1
	if statusRow < contentRows {
		if s.writeErr != nil {
			lines[statusRow] = loc.Text(i18n.ErrorConfigWrite)
			fg[statusRow] = TokenDanger
		} else if warning := m.rendererWarning(); warning != "" {
			lines[statusRow] = warning
			fg[statusRow] = TokenAccentGold
		} else {
			lines[statusRow] = loc.Text(i18n.MenuOptionsChangesApply)
			fg[statusRow] = TokenTextMuted
		}
	}
	return chrome.Window(Window{
		Title: loc.Text(i18n.MenuOptionsPanelTitle), Lines: lines, Width: width, Height: height,
		Padding: 1, Focus: true, LineTokens: fg, LineBgs: bg,
	})
}

func previewHealth(l Layout, loc i18n.Locale, lead game.PartySlot, width int) string {
	if !lead.Occupied || lead.MaxHP <= 0 {
		return ""
	}
	hp, total := lead.HP, lead.MaxHP
	health := func(bar string) string {
		return loc.Format(i18n.MenuOptionsPreviewHealth, speciesName(loc, lead.Species), bar, hp, total)
	}
	blockWidth := max(1, l.StringWidth("█"))
	cells := (width - l.StringWidth(health(""))) / blockWidth
	cells = min(max(cells, 0), 8)
	filled := 0
	if cells > 0 && hp > 0 {
		filled = (hp*cells + total - 1) / total
		filled = min(max(filled, 1), cells)
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", cells-filled)
	return l.Truncate(health(bar), width, l.Symbols.Ellipsis)
}

func (s *optionsScreen) previewBox(m *Model, chrome Chrome, width int) string {
	loc := m.locale
	l := m.layout()
	inner := width - 4
	wrapped := l.Wrap(loc.Text(i18n.DialogueBodyHealed), inner)
	line1, line2 := "", ""
	if len(wrapped) > 0 {
		line1 = wrapped[0]
	}
	if len(wrapped) > 1 {
		line2 = wrapped[1]
	}
	line2 = l.Spread(line2, l.Symbols.More, inner)
	return chrome.Window(Window{
		Title: loc.Text(i18n.DialogueSpeakerAhe), Lines: []string{line1, line2},
		Width: width, Height: 4, Padding: 1, TitleToken: TokenSpeakerNeutral,
	})
}

func (s *optionsScreen) previewPanel(m *Model, l Layout, chrome Chrome, width, height int) string {
	loc := m.locale
	contentWidth := width - 4
	contentRows := height - 2
	lines := make([]string, contentRows)
	wide := height >= 12
	if wide {
		if contentRows > 5 {
			lines[5] = previewHealth(l, loc, m.game.Party[0], contentWidth)
		}
		if contentRows > 6 {
			lines[6] = l.Truncate(loc.Text(i18n.MenuOptionsTextSpeed)+"  "+loc.Format(i18n.MenuOptionsMilliseconds, m.textSpeed.Milliseconds()), contentWidth, l.Symbols.Ellipsis)
		}
		if contentRows > 7 {
			lines[7] = l.Truncate(loc.Text(i18n.MenuOptionsFrame)+"  "+loc.Text(frameKey(m.frame)), contentWidth, l.Symbols.Ellipsis)
		}
		if contentRows > 8 {
			lines[8] = l.Truncate(loc.Text(i18n.MenuOptionsLangShort)+" "+loc.Text(langKey(m.locale))+" · "+loc.Text(rendererShortKey(m.rendererSetting())), contentWidth, l.Symbols.Ellipsis)
		}
		if contentRows > 9 {
			lines[9] = l.Truncate(loc.Text(i18n.MenuOptionsPreviewHint), contentWidth, l.Symbols.Ellipsis)
		}
	} else if contentRows > 0 {
		lines[0] = l.Spread(loc.Text(i18n.MenuOptionsSampleText), l.Symbols.More, contentWidth)
	}
	panel := chrome.Window(Window{
		Title: loc.Text(i18n.MenuOptionsPreview), Lines: lines, Width: width, Height: height, Padding: 1,
	})
	if wide {
		panel = chrome.Overlay(panel, width, s.previewBox(m, chrome, contentWidth), 2, 1)
	}
	return panel
}

func padTo(l Layout, s string, width int) string {
	gap := width - l.StringWidth(s)
	if gap <= 0 {
		return s
	}
	return s + strings.Repeat(" ", gap)
}

func (s *optionsScreen) samplesPanel(m *Model, l Layout, width int) string {
	loc := m.locale
	chrome := m.chrome()
	panel := chrome.Window(Window{
		Title: loc.Text(i18n.MenuOptionsFrameSamples),
		Lines: make([]string, 6), Width: width, Height: 8, Padding: 1,
	})
	contentWidth := width - 4
	colWidth := max(1, contentWidth/3)
	const blockWidth = 22
	for i, frame := range []Frame{FrameClear, FrameDouble, FrameRound} {
		frameChrome := NewChrome(frame, m.terminal.Profile, m.terminal.AmbiguousWide)
		label := loc.Text(frameKey(frame))
		if frame == m.frame {
			label = "[" + label + "]"
		}
		box := frameChrome.Window(Window{
			Lines: []string{l.Spread(loc.Text(i18n.MenuOptionsSampleText), l.Symbols.More, 16), ""},
			Width: 20, Height: 4, Padding: 1,
		})
		boxLines := strings.Split(box, "\n")
		column := make([]string, 5)
		column[0] = chrome.Theme.Background(TokenPanel).Render(padTo(l, label, blockWidth))
		for j := 0; j < 4 && j < len(boxLines); j++ {
			column[j+1] = padTo(l, "  "+boxLines[j], blockWidth)
		}
		x := 2 + i*colWidth
		if x+blockWidth > width-1 {
			break
		}
		panel = chrome.Overlay(panel, width, strings.Join(column, "\n"), x, 1)
	}
	return panel
}

func (s *optionsScreen) Render(m *Model, base string) string {
	if !m.viewportReady() {
		return base
	}
	l := m.layout()
	chrome := m.chrome()
	loc := m.locale
	wide := m.width >= 80 && m.height >= 24
	m.coverMap(0, 0, m.width, m.height)
	blank := strings.TrimSuffix(strings.Repeat(chrome.Theme.Background(TokenBgBase).Render(strings.Repeat(" ", m.width))+"\n", m.height), "\n")
	out := chrome.Overlay(base, m.width, blank, 0, 0)
	hintRight := loc.Text(i18n.MenuOptionsHint)
	if !wide {
		hintRight = loc.Text(i18n.MenuOptionsHintCompact)
	}
	out = chrome.Overlay(out, m.width, chrome.HintBar(loc.Text(i18n.MenuOptionsTitle), hintRight, m.width), 0, 0)
	if wide {
		return s.renderWide(m, out, chrome, l)
	}
	return s.renderCompact(m, out, chrome, l)
}

func (s *optionsScreen) renderWide(m *Model, out string, chrome Chrome, l Layout) string {
	const optWidth, prevWidth, mainHeight = 46, 30, 12
	top := 1
	optX := 1
	prevX := optX + optWidth + 2
	if prevX+prevWidth > m.width-1 {
		prevX = max(0, m.width-prevWidth-1)
	}
	out = chrome.Overlay(out, m.width, s.optionsPanel(m, l, chrome, optWidth, mainHeight), optX, top)
	out = chrome.Overlay(out, m.width, s.previewPanel(m, l, chrome, prevWidth, mainHeight), prevX, top)
	footerY := m.height - 1
	samplesY := top + mainHeight + 1
	const samplesHeight = 8
	if samplesY+samplesHeight <= footerY {
		out = chrome.Overlay(out, m.width, s.samplesPanel(m, l, m.width-2), 1, samplesY)
	}
	out = chrome.Overlay(out, m.width, chrome.Footer(m.locale.Text(i18n.MenuOptionsFooter), m.locale.Text(i18n.MenuOptionsFooterRight), m.width), 0, footerY)
	return out
}

func (s *optionsScreen) renderCompact(m *Model, out string, chrome Chrome, l Layout) string {
	width := min(46, m.width-2)
	if width < 20 {
		width = max(10, m.width-2)
	}
	x := max(0, (m.width-width)/2)
	if x > 1 {
		x = 1
	}
	top := 1
	const optHeight = 9
	out = chrome.Overlay(out, m.width, s.optionsPanel(m, l, chrome, width, optHeight), x, top)
	footerY := m.height - 1
	prevY := top + optHeight
	const prevHeight = 3
	if prevY+prevHeight <= footerY {
		out = chrome.Overlay(out, m.width, s.previewPanel(m, l, chrome, width, prevHeight), x, prevY)
	}
	footerLeft := m.locale.Text(i18n.MenuOptionsCancel) + " " + m.locale.Text(i18n.UIBack)
	out = chrome.Overlay(out, m.width, chrome.Footer(footerLeft, m.locale.Text(i18n.MenuOptionsBackKeys), m.width), 0, footerY)
	return out
}
