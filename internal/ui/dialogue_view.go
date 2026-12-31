package ui

import (
	"strings"

	"github.com/kipyin/pokemaster/internal/i18n"
)

func (m *Model) dialogueMetrics() (contentWidth, maxLines, boxHeight int) {
	if m.width >= 80 {
		return m.width - 4, 2, 8
	}
	return m.width - 4, 4, 7
}

func (m *Model) signMetrics() (boxWidth, boxHeight, contentWidth, bodyRows int) {
	boxWidth = min(60, m.width-4)
	if boxWidth < 20 {
		boxWidth = max(12, m.width-2)
	}
	_, _, dialogueBox := m.dialogueMetrics()
	topArea := max(4, m.height-dialogueBox)
	boxHeight = min(10, topArea)
	if boxHeight < 4 {
		boxHeight = 4
	}
	contentWidth = boxWidth - 4
	if contentWidth < 1 {
		contentWidth = 1
	}
	bodyRows = boxHeight - 3
	if bodyRows < 1 {
		bodyRows = 1
	}
	return boxWidth, boxHeight, contentWidth, bodyRows
}

func (m *Model) dialoguePages(d *Dialogue, l Layout) []dialoguePage {
	if d.kind == dialogueSign {
		_, _, contentWidth, bodyRows := m.signMetrics()
		return d.pages(m.locale, l, contentWidth, bodyRows)
	}
	contentWidth, maxLines, boxHeight := m.dialogueMetrics()
	if d.fromGame && m.game.Fighting() {
		// Reserve two health rows, the action row and both borders.
		maxLines = min(maxLines, boxHeight-5)
	}
	return d.pages(m.locale, l, contentWidth, maxLines)
}

func (m *Model) multiVisible(itemCount int) int {
	_, _, boxHeight := m.dialogueMetrics()
	contentRows := boxHeight - 2
	itemArea := max(1, contentRows-2)
	if m.width >= 80 {
		if itemCount > itemArea {
			return max(1, itemArea-1)
		}
		return itemArea
	}
	return min(2, itemArea)
}

func (d *Dialogue) multiOffset(visible int) int {
	offset := min(d.offset, d.cursor, len(d.items)-visible)
	return max(0, offset, d.cursor-visible+1)
}

func blinkMarker(marker string) string {
	if marker == "" {
		return ""
	}
	return "\x1b[5m" + marker + "\x1b[25m"
}

func revealLines(lines []string, revealed int, layout Layout, cursor string, width int) []string {
	if revealed <= 0 {
		return []string{cursor}
	}
	var out []string
	remaining := revealed
	for _, line := range lines {
		parts := clusters(line)
		if remaining >= len(parts) {
			out = append(out, line)
			remaining -= len(parts)
			if remaining == 0 {
				if layout.StringWidth(line)+layout.StringWidth(cursor) <= width {
					out[len(out)-1] = line + cursor
				}
				return out
			}
			continue
		}
		partial := strings.Join(parts[:remaining], "")
		if layout.StringWidth(partial)+layout.StringWidth(cursor) <= width {
			partial += cursor
		}
		out = append(out, partial)
		return out
	}
	if len(out) > 0 && layout.StringWidth(out[len(out)-1])+layout.StringWidth(cursor) <= width {
		out[len(out)-1] += cursor
	}
	return out
}

func fitPrompt(lines []string, limit int, layout Layout, width int) []string {
	if limit <= 0 {
		return nil
	}
	if len(lines) <= limit {
		return lines
	}
	out := append([]string(nil), lines[:limit]...)
	out[limit-1] = layout.Truncate(out[limit-1]+layout.Symbols.Ellipsis, width, layout.Symbols.Ellipsis)
	return out
}

func (m *Model) renderDialogueBox(l Layout, chrome Chrome) []string {
	switch m.dialogue.kind {
	case dialogueYesNo:
		return m.renderYesNoBox(l, chrome)
	case dialogueMulti:
		return m.renderMultiBox(l, chrome)
	default:
		return m.renderMessageBox(l, chrome)
	}
}

func (m *Model) renderMessageBox(l Layout, chrome Chrome) []string {
	d := m.dialogue
	contentWidth, _, boxHeight := m.dialogueMetrics()
	contentRows := boxHeight - 2
	pages := m.dialoguePages(d, l)
	idx := min(d.page, len(pages)-1)
	page := pages[idx]
	typing := d.typing(pages)
	battle := d.fromGame && m.game.Fighting()
	lines := make([]string, contentRows)
	var fg, bg []Token
	shown := page.lines
	action := i18n.DialogueContinue
	right := ""
	if typing {
		shown = revealLines(page.lines, d.revealed, l, "▌", contentWidth)
		action = i18n.DialogueComplete
	} else if idx < len(pages)-1 {
		right = blinkMarker(l.Symbols.More)
	} else if battle {
		action = i18n.UIConfirm
	}
	body := lines[:contentRows-1]
	if battle {
		fg = []Token{TokenAccentGold, TokenAccentGold}
		bg = make([]Token, contentRows)
		bg[contentRows-1] = TokenPanelHUD
		player, wild := m.healthLabels()
		if l.StringWidth(player)+l.StringWidth(wild) < contentWidth {
			lines[0] = l.Spread(player, wild, contentWidth)
		} else {
			lines[0], lines[1] = player, wild
		}
		body = body[2:]
		keys := m.locale.Format(i18n.DialogueBattleKeys, m.locale.Text(action))
		lines[contentRows-1] = l.Spread(m.battleMenu(), keys+right, contentWidth)
	} else {
		footer := m.locale.Format(i18n.DialogueActionKey, m.locale.Text(action))
		lines[contentRows-1] = l.Spread(footer, right, contentWidth)
	}
	copy(body, shown)
	return strings.Split(chrome.Window(Window{
		Title: d.titleText(m.locale), Lines: lines, Width: m.width, Height: boxHeight,
		Padding: 1, TitleToken: d.titleToken(), LineTokens: fg, LineBgs: bg,
	}), "\n")
}

func (m *Model) renderYesNoBox(l Layout, chrome Chrome) []string {
	return m.renderYesNoBlock(m.dialogue, l, chrome)
}

func (m *Model) renderYesNoBlock(d *Dialogue, l Layout, chrome Chrome) []string {
	contentWidth, _, boxHeight := m.dialogueMetrics()
	contentRows := boxHeight - 2
	wide := m.width >= 80
	lines := make([]string, contentRows)
	fg := make([]Token, contentRows)
	bg := make([]Token, contentRows)
	promptLimit := 2
	if !wide {
		promptLimit = max(0, contentRows-3)
	}
	prompt := fitPrompt(l.Wrap(d.bodyText(m.locale), contentWidth), promptLimit, l, contentWidth)
	for i, line := range prompt {
		lines[i] = line
	}
	setChoices := func(lines []string, fg, bg []Token, row int) {
		for i, id := range []i18n.ID{i18n.DialogueYes, i18n.DialogueNo} {
			prefix := "  "
			if (id == i18n.DialogueYes) == d.choiceYes {
				prefix = l.Symbols.Cursor + " "
				fg[row+i], bg[row+i] = TokenSelectionFg, TokenSelectionBg
			}
			lines[row+i] = prefix + m.locale.Text(id)
		}
	}
	footer := m.locale.Format(i18n.DialogueChoiceKeys, m.locale.Text(i18n.UIConfirm), m.locale.Text(i18n.UICancel))
	lines[contentRows-1] = footer
	if wide {
		base := chrome.Window(Window{
			Title: d.titleText(m.locale), Lines: lines, Width: m.width, Height: boxHeight,
			Padding: 1, TitleToken: d.titleToken(), LineTokens: fg, LineBgs: bg,
		})
		popupRows := 3
		popupLines := make([]string, popupRows)
		popupFG := make([]Token, popupRows)
		popupBG := make([]Token, popupRows)
		setChoices(popupLines, popupFG, popupBG, 0)
		popupWidth := min(18, max(10, m.width-4))
		popup := chrome.Window(Window{
			Lines: popupLines, Width: popupWidth, Height: popupRows + 2,
			Padding: 1, Alt: true, LineTokens: popupFG, LineBgs: popupBG,
		})
		x := max(0, m.width-popupWidth-2)
		y := max(1, boxHeight-1-(popupRows+2))
		return strings.Split(chrome.Overlay(base, m.width, popup, x, y), "\n")
	}
	setChoices(lines, fg, bg, contentRows-3)
	return strings.Split(chrome.Window(Window{
		Title: d.titleText(m.locale), Lines: lines, Width: m.width, Height: boxHeight,
		Padding: 1, TitleToken: d.titleToken(), LineTokens: fg, LineBgs: bg,
	}), "\n")
}

func (m *Model) renderMultiBox(l Layout, chrome Chrome) []string {
	d := m.dialogue
	contentWidth, _, boxHeight := m.dialogueMetrics()
	contentRows := boxHeight - 2
	lines := make([]string, contentRows)
	fg := make([]Token, contentRows)
	bg := make([]Token, contentRows)
	lines[0] = l.Truncate(d.bodyText(m.locale), contentWidth, l.Symbols.Ellipsis)
	visible := m.multiVisible(len(d.items))
	offset := d.multiOffset(visible)
	for i := 0; i < visible && offset+i < len(d.items); i++ {
		idx := offset + i
		prefix := "  "
		if idx == d.cursor {
			prefix = l.Symbols.Cursor + " "
		}
		check := "[ ] "
		if idx < len(d.selected) && d.selected[idx] {
			check = "[x] "
		}
		left := prefix + check + d.items[idx].label(m.locale)
		row := l.Spread(left, d.items[idx].detail(m.locale), contentWidth)
		lines[1+i] = row
		if idx == d.cursor {
			fg[1+i], bg[1+i] = TokenSelectionFg, TokenSelectionBg
		}
	}
	row := 1 + visible
	if offset+visible < len(d.items) && row < contentRows-1 {
		remaining := len(d.items) - (offset + visible)
		lines[row] = l.Truncate(l.Symbols.More+" "+m.locale.Format(i18n.DialogueMoreItems, remaining), contentWidth, l.Symbols.Ellipsis)
	}
	footer := m.locale.Format(i18n.DialogueMultiKeys, m.locale.Text(i18n.DialogueToggle), m.locale.Text(i18n.UIConfirm), m.locale.Text(i18n.UICancel))
	lines[contentRows-1] = l.Truncate(footer, contentWidth, l.Symbols.Ellipsis)
	return strings.Split(chrome.Window(Window{
		Title: d.titleText(m.locale), Lines: lines, Width: m.width, Height: boxHeight,
		Padding: 1, TitleToken: d.titleToken(), LineTokens: fg, LineBgs: bg,
	}), "\n")
}

func (m *Model) renderSignBox(l Layout, chrome Chrome) []string {
	d := m.dialogue
	boxWidth, boxHeight, contentWidth, bodyRows := m.signMetrics()
	contentRows := boxHeight - 2
	pages := m.dialoguePages(d, l)
	idx := min(d.page, len(pages)-1)
	lines := make([]string, contentRows)
	page := pages[idx]
	for i := 0; i < len(page.lines) && i < bodyRows && i < contentRows-1; i++ {
		lines[i] = page.lines[i]
	}
	footer := m.locale.Format(i18n.DialogueActionKey, m.locale.Text(i18n.UIClose))
	right := ""
	if idx < len(pages)-1 {
		footer = m.locale.Format(i18n.DialogueActionKey, m.locale.Text(i18n.DialogueContinue))
		right = blinkMarker(l.Symbols.More)
	}
	lines[contentRows-1] = l.Spread(footer, right, contentWidth)
	return strings.Split(chrome.Window(Window{
		Title: d.titleText(m.locale), Lines: lines, Width: boxWidth, Height: boxHeight,
		Padding: 1, TitleToken: d.titleToken(),
	}), "\n")
}

func padLines(lines []string, width int, layout Layout) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		w := layout.StringWidth(line)
		if w < width {
			out[i] = line + strings.Repeat(" ", width-w)
		} else {
			out[i] = line
		}
	}
	return out
}
