package ui

import (
	"strconv"
	"strings"

	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

const compactBagPopupWidth = 20

var bagGlyph = []string{
	"   .---.  ",
	"  /     \\ ",
	" |  o o  |",
	" |   -   |",
	"  \\_____/ ",
}

type bagView struct {
	Chrome
	loc     i18n.Locale
	compact bool
}

func (v bagView) backdrop(width, height int) string {
	row := v.Theme.Background(TokenBgBase).Render(strings.Repeat(" ", width))
	return strings.Repeat(row+"\n", height-1) + row
}

func (v bagView) center(text string, width int) string {
	w := v.Layout.StringWidth(text)
	if w >= width {
		return v.Layout.Truncate(text, width, "")
	}
	return strings.Repeat(" ", (width-w)/2) + text
}

func (s *bagScreen) Render(m *Model, base string) string {
	compact := m.width < 80 || m.height < 24
	v := bagView{m.chrome(), m.locale, compact}
	if s.battle && m.viewportReady() {
		return s.renderBattle(m, base, v, compact)
	}
	snap := m.game.Snapshot
	items := s.entries(snap)
	panelW := 78
	if compact {
		panelW = 38
	}
	x := max(0, (m.width-panelW)/2)
	listX, listY, listW, listH := x+25, 2, 53, 16
	descY, descH, descLines := 18, 4, 2
	if compact {
		listX, listW, listH = x, 38, 7
		descY, descH, descLines = 9, 3, 1
	}
	m.coverMap(0, 0, m.width, m.height)
	out := v.backdrop(m.width, m.height)
	put := func(panel string, px, py int) { out = v.Overlay(out, m.width, panel, px, py) }
	put(v.list(s, items, listW, listH), listX, listY)
	if !compact {
		put(v.card(s, snap, items), x, listY)
	}
	put(v.description(s, items, panelW, descH, descLines), x, descY)
	put(v.pocketLine(s, snap, panelW), x, 1)
	keys := i18n.MenuBagKeys
	if s.battle {
		keys = i18n.MenuBagBattleKeys
	} else if compact {
		keys = i18n.MenuBagKeysShort
	}
	put(v.HintBar(v.loc.Text(i18n.MenuStartBag), v.loc.Text(keys), m.width), 0, 0)
	_, slots := s.pocketCount(snap.Bag, s.pocket)
	capacity := len(snap.Bag[s.pocket])
	footer := v.loc.Format(i18n.MenuBagFooter, int(game.PocketCount), slots, capacity)
	if compact {
		footer = v.loc.Format(i18n.MenuBagCompactStatus, v.loc.Text(s.pocket.NameID()), int(s.pocket)+1, int(game.PocketCount), slots, capacity)
	}
	put(v.Footer(footer, v.loc.Text(i18n.MenuBagKeysShort), m.width), 0, m.height-1)
	if s.mode == bagActions && len(items) > 0 && s.cursor < len(items) {
		actions := s.actionIDs(items[s.cursor].ID.Info())
		popupW := 26
		if compact {
			popupW = compactBagPopupWidth
		}
		popupH := len(actions) + 2
		popupX := listX + listW - popupW - 1
		popupY := listY + listH - popupH - 1
		if compact {
			popupY = listY + 1
		}
		put(v.popup(s, items, actions, popupW), popupX, popupY)
	}
	return out
}

// renderBattle keeps the arena and both battle HUDs visible and replaces only
// the bottom bar with the battle bag.
func (s *bagScreen) renderBattle(m *Model, base string, v bagView, compact bool) string {
	snap := m.game.Snapshot
	bv := battleView{Chrome: v.Chrome, loc: v.loc, compact: compact}
	g := bv.geometry(m.width, m.height)
	keys := i18n.MenuBagKeysShort
	title := v.loc.Text(i18n.MenuStartBag)
	panelTitle := title + " · " + v.loc.Text(s.pocket.NameID())
	if compact {
		_, slots := s.pocketCount(snap.Bag, s.pocket)
		panelTitle = v.loc.Format(i18n.MenuBagCompactStatus, v.loc.Text(s.pocket.NameID()), int(s.pocket)+1, int(game.PocketCount), slots, len(snap.Bag[s.pocket]))
	} else {
		keys = i18n.MenuBagBattleKeys
		title = panelTitle
	}
	if s.rejected {
		panelTitle += " · " + v.loc.Text(i18n.MenuPartyNoEffect)
	}
	out := bv.scene(m, base, snap, g, title, v.loc.Text(keys))
	items := s.entries(snap)
	out = bv.bottomPanel(m, out, g, s.battlePanel(v, snap, items, panelTitle, g.panelW, g.panelH))
	if !compact && s.mode == bagActions && len(items) > 0 && s.cursor >= 0 && s.cursor < len(items) {
		actions := s.actionIDs(items[s.cursor].ID.Info())
		popupW := 26
		popup := v.popup(s, items, actions, popupW)
		px := g.panelX + g.panelW - popupW - 1
		py := g.panelY + g.panelH - (len(actions) + 2) - 1
		out = v.Overlay(out, m.width, popup, px, py)
	}
	return out
}

func (s *bagScreen) battlePanel(v bagView, snap game.Snapshot, items []game.BagSlot, title string, width, height int) string {
	contentWidth := max(1, width-4)
	contentRows := max(0, height-2)
	lines := make([]string, contentRows)
	tokens := make([]Token, contentRows)
	bgs := make([]Token, contentRows)
	for i := range lines {
		tokens[i], bgs[i] = TokenText, TokenPanel
	}
	markerFor := func(selected bool) (string, Token) {
		if selected {
			return v.Layout.Symbols.Cursor + " ", TokenPanelSel
		}
		return "  ", TokenPanel
	}
	if len(items) == 0 {
		if contentRows > 0 {
			lines[0] = v.loc.Text(i18n.MenuBagEmpty)
			tokens[0] = TokenTextMuted
		}
	} else if v.compact && s.mode == bagActions {
		_, _, more := s.fit(len(items), true)
		if s.cursor >= 0 && s.cursor < len(items) && contentRows > 0 {
			slot := items[s.cursor]
			marker, bg := markerFor(true)
			left := marker + v.loc.Text(slot.ID.Info().Name)
			right := " " + v.loc.Format(i18n.MenuBagStack, slot.Count)
			if more > 0 {
				right += " " + v.Layout.Symbols.More + " " + v.loc.Format(i18n.MenuBagMore, more)
			}
			lines[0] = v.Layout.Spread(left, right, contentWidth)
			bgs[0] = bg
			for i, id := range s.actionIDs(slot.ID.Info()) {
				if 1+i >= contentRows {
					break
				}
				actionMarker, actionBg := markerFor(i == s.action)
				lines[1+i] = actionMarker + v.loc.Text(id)
				bgs[1+i] = actionBg
			}
		}
	} else if v.compact {
		start, count, more := s.fit(len(items), true)
		for i := 0; i < count && i < contentRows; i++ {
			slot := items[start+i]
			marker, bg := markerFor(start+i == s.cursor)
			left := marker + v.loc.Text(slot.ID.Info().Name)
			right := " " + v.loc.Format(i18n.MenuBagStack, slot.Count)
			if more > 0 && i == count-1 {
				right += " " + v.Layout.Symbols.More + " " + v.loc.Format(i18n.MenuBagMore, more)
			}
			lines[i] = v.Layout.Spread(left, right, contentWidth)
			bgs[i] = bg
		}
	} else {
		start, count, more := s.fit(len(items), false)
		const nameCol, countCol, gap = 16, 4, 2
		descW := contentWidth - nameCol - countCol - gap
		for i := 0; i < count && i < contentRows; i++ {
			slot := items[start+i]
			marker, bg := markerFor(start+i == s.cursor)
			info := slot.ID.Info()
			name := v.Layout.Spread(marker+v.loc.Text(info.Name), "", nameCol)
			countText := v.Layout.Spread(v.loc.Format(i18n.MenuBagStack, slot.Count), "", countCol)
			desc := v.Layout.Truncate(v.loc.Text(info.Description), descW, v.Layout.Symbols.Ellipsis)
			lines[i] = name + countText + strings.Repeat(" ", gap) + desc
			bgs[i] = bg
		}
		if more > 0 && count < contentRows {
			lines[count] = v.Layout.Symbols.More + " " + v.loc.Format(i18n.MenuBagMore, more)
			tokens[count] = TokenTextMuted
		}
	}
	return v.Window(Window{
		Title: title, Width: width, Height: height, Padding: 1, Focus: true,
		Lines: lines, LineTokens: tokens, LineBgs: bgs,
	})
}

func (v bagView) card(s *bagScreen, snap game.Snapshot, items []game.BagSlot) string {
	_, slots := s.pocketCount(snap.Bag, s.pocket)
	selected := v.loc.Text(i18n.MenuBagEmpty)
	if len(items) > 0 && s.cursor < len(items) {
		selected = v.loc.Format(i18n.MenuBagSelected, v.loc.Text(items[s.cursor].ID.Info().Name))
	}
	lines := make([]string, 0, 14)
	for _, row := range bagGlyph {
		lines = append(lines, v.center(row, 20))
	}
	lines = append(lines, "",
		v.loc.Text(s.pocket.NameID()),
		v.loc.Format(i18n.MenuBagCount, slots, len(snap.Bag[s.pocket])),
		selected, "",
		v.loc.Text(i18n.MenuBagSwitch),
		v.loc.Text(i18n.MenuBagPick),
		v.loc.Text(i18n.MenuBagOpen),
		v.loc.Text(i18n.MenuBagBack),
	)
	return v.Window(Window{Title: v.loc.Text(i18n.MenuBagPocket), Width: 24, Height: 16, Padding: 1, Lines: lines})
}

func (v bagView) list(s *bagScreen, items []game.BagSlot, width, height int) string {
	contentWidth := max(1, width-4)
	if v.compact && s.mode == bagActions {
		contentWidth -= compactBagPopupWidth
	}
	contentRows := max(0, height-2)
	start, count, more := s.fit(len(items), v.compact)
	lines := make([]string, contentRows)
	tokens := make([]Token, contentRows)
	bgs := make([]Token, contentRows)
	for i := range lines {
		tokens[i], bgs[i] = TokenText, TokenPanel
	}
	if len(items) == 0 {
		if contentRows > 0 {
			lines[0] = v.loc.Text(i18n.MenuBagEmpty)
			tokens[0] = TokenTextMuted
		}
	} else {
		for i := 0; i < count && i < contentRows; i++ {
			slot := items[start+i]
			marker := " "
			if start+i == s.cursor {
				marker = v.Layout.Symbols.Cursor
				bgs[i] = TokenPanelSel
			}
			info := slot.ID.Info()
			name := marker + " " + v.loc.Text(info.Name)
			stack := v.loc.Format(i18n.MenuBagStack, slot.Count)
			if v.compact {
				lines[i] = v.Layout.Spread(name, " "+stack, contentWidth)
				continue
			}
			// Name and count stay in fixed columns so a long description cannot erase them.
			const nameCol, countCol, gap = 16, 4, 2
			descW := contentWidth - nameCol - countCol - gap
			countText := v.Layout.Spread(stack, "", countCol)
			desc := v.Layout.Truncate(v.loc.Text(info.Description), descW, v.Layout.Symbols.Ellipsis)
			lines[i] = v.Layout.Spread(name, "", nameCol) + countText + strings.Repeat(" ", gap) + desc
		}
		if more > 0 && count < contentRows {
			lines[count] = v.Layout.Symbols.More + " " + v.loc.Format(i18n.MenuBagMore, more)
			tokens[count] = TokenTextMuted
		}
	}
	return v.Window(Window{
		Title: v.loc.Text(s.pocket.NameID()), Width: width, Height: height, Padding: 1,
		Focus: s.mode == bagBrowse, Lines: lines, LineTokens: tokens, LineBgs: bgs,
	})
}

func (v bagView) description(s *bagScreen, items []game.BagSlot, width, height, maxLines int) string {
	contentWidth := max(1, width-4)
	text := v.loc.Text(i18n.MenuBagEmpty)
	if s.rejected {
		text = v.loc.Text(i18n.MenuPartyNoEffect)
	} else if s.cursor >= 0 && s.cursor < len(items) {
		info := items[s.cursor].ID.Info()
		text = v.loc.Format(i18n.MenuBagSummary, v.loc.Text(info.Name), v.loc.Text(info.Description))
	}
	wrapped := v.Layout.Wrap(text, contentWidth)
	lines := make([]string, 0, maxLines)
	for i := 0; i < maxLines && i < len(wrapped); i++ {
		lines = append(lines, wrapped[i])
	}
	if len(wrapped) > maxLines && len(lines) > 0 {
		last := lines[len(lines)-1]
		if !strings.HasSuffix(last, v.Layout.Symbols.Ellipsis) {
			last += v.Layout.Symbols.Ellipsis
		}
		lines[len(lines)-1] = v.Layout.Truncate(last, contentWidth, v.Layout.Symbols.Ellipsis)
	}
	return v.Window(Window{Title: v.loc.Text(i18n.MenuBagDesc), Width: width, Height: height, Padding: 1, Lines: lines})
}

func (v bagView) pocketLine(s *bagScreen, snap game.Snapshot, width int) string {
	if v.compact {
		markL, markR := "‹", "›"
		if v.Layout.AmbiguousWide {
			markL, markR = "<", ">"
		}
		_, slots := s.pocketCount(snap.Bag, s.pocket)
		left := markL + " " + v.loc.Format(i18n.MenuBagPocketOf, v.loc.Text(s.pocket.NameID()), int(s.pocket)+1, int(game.PocketCount)) + " " + markR
		right := v.loc.Format(i18n.MenuBagSlots, slots, len(snap.Bag[s.pocket]))
		return v.Theme.Style(TokenAccentGold, TokenBgBase).Render(v.Layout.Spread(left, right, width))
	}
	gaps := int(game.PocketCount) - 1
	cell := (width - gaps) / int(game.PocketCount)
	extra := (width - gaps) % int(game.PocketCount)
	var b strings.Builder
	for p := game.Pocket(0); p < game.PocketCount; p++ {
		w := cell
		if int(p) < extra {
			w++
		}
		count, _ := s.pocketCount(snap.Bag, p)
		marker := " "
		fg := TokenTextMuted
		if p == s.pocket {
			marker = v.Layout.Symbols.Cursor
			fg = TokenAccentGold
		}
		text := v.Layout.Spread(marker+" "+v.loc.Text(p.NameID()), strconv.Itoa(count), w)
		b.WriteString(v.Theme.Style(fg, TokenBgBase).Render(text))
		if p+1 < game.PocketCount {
			b.WriteString(v.Theme.Style(TokenBorderDim, TokenBgBase).Render("│"))
		}
	}
	return b.String()
}

func (v bagView) popup(s *bagScreen, items []game.BagSlot, actions []i18n.ID, width int) string {
	lines := make([]string, len(actions))
	bgs := make([]Token, len(actions))
	for i, id := range actions {
		marker := " "
		bgs[i] = TokenPanel
		if i == s.action {
			marker = v.Layout.Symbols.Cursor
			bgs[i] = TokenPanelSel
		}
		lines[i] = marker + " " + v.loc.Text(id)
	}
	title := v.loc.Text(items[s.cursor].ID.Info().Name)
	return v.Window(Window{
		Title: title, Width: width, Height: len(actions) + 2, Padding: 1, Focus: true,
		Lines: lines, LineBgs: bgs,
	})
}
