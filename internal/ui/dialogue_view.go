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
	contentWidth, maxLines, _ := m.dialogueMetrics()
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

func (m *Model) normalizeDialogue() {
	d := m.dialogue
	if d == nil {
		return
	}
	if d.kind == dialogueYesNo {
		return
	}
	if d.kind == dialogueMulti {
		if len(d.items) == 0 {
			d.cursor, d.offset = 0, 0
			return
		}
		if d.cursor >= len(d.items) {
			d.cursor = len(d.items) - 1
		}
		visible := m.multiVisible(len(d.items))
		maxOffset := max(0, len(d.items)-visible)
		if d.offset > maxOffset {
			d.offset = maxOffset
		}
		if d.offset < 0 {
			d.offset = 0
		}
		if d.cursor < d.offset {
			d.offset = d.cursor
		}
		if d.cursor >= d.offset+visible {
			d.offset = d.cursor - visible + 1
		}
		return
	}
	pages := m.dialoguePages(d, m.layout())
	d.clampPage(len(pages))
	if d.phase == phaseTyping && d.page < len(pages) {
		if d.revealed > pages[d.page].clusters {
			d.revealed = pages[d.page].clusters
		}
		if d.revealed >= pages[d.page].clusters {
			d.phase = phaseWaiting
			d.gen++
		}
	}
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
	contentWidth, maxLines, boxHeight := m.dialogueMetrics()
	contentRows := boxHeight - 2
	pages := m.dialoguePages(d, l)
	idx := d.page
	if idx >= len(pages) {
		idx = len(pages) - 1
	}
	if idx < 0 {
		idx = 0
	}
	page := pages[idx]
	phase := d.phase
	if phase == phaseTyping && d.revealed >= page.clusters {
		phase = phaseWaiting
	}
	lines := make([]string, contentRows)
	var shown []string
	if phase == phaseTyping {
		shown = revealLines(page.lines, d.revealed, l, "▌", contentWidth)
	} else {
		shown = page.lines
	}
	for i := 0; i < len(shown) && i < maxLines && i < contentRows-1; i++ {
		lines[i] = shown[i]
	}
	footer := "Z " + m.locale.Text(i18n.DialogueContinue)
	if phase == phaseTyping {
		footer = "Z " + m.locale.Text(i18n.DialogueComplete)
	}
	right := ""
	if phase == phaseWaiting && idx < len(pages)-1 {
		right = blinkMarker(l.Symbols.More)
	}
	lines[contentRows-1] = l.Spread(footer, right, contentWidth)
	return strings.Split(chrome.Window(Window{
		Title: d.titleText(m.locale), Lines: lines, Width: m.width, Height: boxHeight,
		Padding: 1, TitleToken: d.titleToken(),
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
	yesText := l.Symbols.Cursor + " " + m.locale.Text(i18n.DialogueYes)
	noText := "  " + m.locale.Text(i18n.DialogueNo)
	footer := "Z " + m.locale.Text(i18n.UIConfirm) + "  X " + m.locale.Text(i18n.UICancel)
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
		popupLines[0], popupLines[1] = yesText, noText
		if d.choiceYes {
			popupFG[0], popupBG[0] = TokenSelectionFg, TokenSelectionBg
		} else {
			popupFG[1], popupBG[1] = TokenSelectionFg, TokenSelectionBg
		}
		popupWidth := min(18, max(10, m.width-4))
		popup := chrome.Window(Window{
			Lines: popupLines, Width: popupWidth, Height: popupRows + 2,
			Padding: 1, Alt: true, LineTokens: popupFG, LineBgs: popupBG,
		})
		x := max(0, m.width-popupWidth-2)
		y := max(1, boxHeight-1-(popupRows+2))
		return strings.Split(chrome.Overlay(base, m.width, popup, x, y), "\n")
	}
	optRow := contentRows - 3
	if optRow < 0 {
		optRow = 0
	}
	lines[optRow] = yesText
	if optRow+1 < contentRows-1 {
		lines[optRow+1] = noText
	}
	if d.choiceYes {
		fg[optRow], bg[optRow] = TokenSelectionFg, TokenSelectionBg
	} else if optRow+1 < contentRows-1 {
		fg[optRow+1], bg[optRow+1] = TokenSelectionFg, TokenSelectionBg
	}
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
	offset := d.offset
	maxOffset := max(0, len(d.items)-visible)
	offset = min(max(0, offset), maxOffset)
	if d.cursor < offset {
		offset = d.cursor
	}
	if d.cursor >= offset+visible {
		offset = d.cursor - visible + 1
	}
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
	footer := "Z " + m.locale.Text(i18n.DialogueToggle) + "  Enter " + m.locale.Text(i18n.UIConfirm) + "  X " + m.locale.Text(i18n.UICancel)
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
	idx := d.page
	if idx >= len(pages) {
		idx = len(pages) - 1
	}
	if idx < 0 {
		idx = 0
	}
	lines := make([]string, contentRows)
	page := pages[idx]
	for i := 0; i < len(page.lines) && i < bodyRows && i < contentRows-1; i++ {
		lines[i] = page.lines[i]
	}
	footer := "Z " + m.locale.Text(i18n.UIClose)
	right := ""
	if idx < len(pages)-1 {
		footer = "Z " + m.locale.Text(i18n.DialogueContinue)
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
