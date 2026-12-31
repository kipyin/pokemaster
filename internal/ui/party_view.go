package ui

import (
	"strconv"
	"strings"

	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
	"github.com/kipyin/pokemaster/internal/render"
)

type partyView struct {
	Chrome
	loc     i18n.Locale
	compact bool
}

// Scale only the length. Color always comes from the unscaled grid.
func (c Chrome) meter(fill, total, columns int, color Token) string {
	cells := columns / c.Layout.StringWidth("█")
	n := (fill*cells + total - 1) / total
	return c.Theme.Foreground(color).Render(strings.Repeat("█", n) + strings.Repeat("░", cells-n))
}

func (c Chrome) hpBar(hp, maxHP, columns int) string {
	fill, color := game.HPGrid(hp, maxHP)
	token := [...]Token{game.HPGray: TokenHPZero, game.HPRed: TokenHPRed, game.HPYellow: TokenHPYellow, game.HPGreen: TokenHPGreen}[color]
	return c.meter(fill, 48, columns, token)
}

func (v partyView) status(p game.PartySlot) string {
	id := p.StatusID(v.compact)
	if id == i18n.None {
		if v.compact {
			return ""
		}
		return v.loc.Text(i18n.MenuPartyHealthy)
	}
	if id == i18n.StatusFainted {
		return v.Theme.Foreground(TokenHPZero).Render(v.loc.Text(id))
	}
	color := [...]Token{
		game.StatusPsn: TokenStatusPsn, game.StatusPar: TokenStatusPar, game.StatusSlp: TokenStatusSlp,
		game.StatusBrn: TokenStatusBrn, game.StatusFrz: TokenStatusFrz,
	}[p.Status]
	return v.Theme.Foreground(color).Render("[" + v.loc.Text(id) + "]")
}

func (v partyView) item(p game.PartySlot) string {
	id := p.HeldItem.Info().Name
	if id == i18n.None {
		id = i18n.MenuPartyNoItem
	}
	return v.loc.Text(i18n.MenuPartyItem) + "  " + v.loc.Text(id)
}

func (v partyView) hp(p game.PartySlot, columns int) string {
	numbers := v.loc.Format(i18n.MenuPartyHealth, p.HP, p.MaxHP)
	return v.loc.Text(i18n.MenuPartyHP) + " " + v.hpBar(p.HP, p.MaxHP, columns) + " " + padTo(v.Layout, numbers, 5)
}

func (v partyView) exp(p game.PartySlot, columns int) string {
	return v.loc.Text(i18n.MenuPartyEXP) + " " + v.meter(p.EXPGrid(), 64, columns, TokenEXPBlue) + "  " + v.loc.Format(i18n.MenuPartyLevel, p.Level)
}

func (v partyView) memberRow(p game.PartySlot, marker string, width int) string {
	if !p.Occupied {
		return "  " + v.loc.Text(i18n.MenuPartyEmpty)
	}
	name := marker + " " + speciesName(v.loc, p.Species)
	level := padTo(v.Layout, v.loc.Format(i18n.MenuPartyLevel, p.Level), 5)
	status := v.status(p)
	barWidth, gap := 6, "  "
	if v.compact {
		gap = " "
		status = padTo(v.Layout, status, 4)
		fixed := name + " " + level + gap + v.hp(p, 0) + " " + status
		barWidth = min(5, max(1, width-v.Layout.StringWidth(fixed)))
	} else {
		status = v.Layout.Spread("", status, 7)
	}
	right := " " + level + gap + v.hp(p, barWidth) + " " + status
	return v.Layout.Spread(name, right, width)
}

func portraitRows(p game.PartySlot, width int) []string {
	sprite := render.Portrait(p.Species)
	rows := strings.Split(sprite.Text, "\n")
	margin := strings.Repeat(" ", (width-sprite.Cols)/2)
	for i := range rows {
		rows[i] = margin + rows[i]
	}
	return rows
}

func (v partyView) lead(p game.PartySlot, marker string) string {
	card := Window{Title: v.loc.Text(i18n.MenuPartyLead), Width: 30, Height: 20, Padding: 1, Focus: marker != " "}
	nameRow := 0
	if v.compact {
		card.Width, card.Height = 38, 4
	}
	if !p.Occupied {
		card.Lines = []string{v.loc.Text(i18n.MenuPartyEmpty)}
	} else if v.compact {
		card.Lines = []string{v.memberRow(p, marker, 34), v.exp(p, 10)}
	} else {
		card.Lines = portraitRows(p, 26)
		nameRow = len(card.Lines)
		name := marker + " " + speciesName(v.loc, p.Species)
		card.Lines = append(card.Lines,
			v.Layout.Spread(name, v.loc.Format(i18n.MenuPartyLevel, p.Level), 26),
			v.hp(p, 14), v.exp(p, 14),
			v.loc.Text(i18n.MenuPartyStatus)+"  "+v.status(p), v.item(p), "")
		label := v.loc.Text(i18n.MenuPartyMoves) + "  "
		for i := 0; i < len(p.Moves); i += 2 {
			var pair []string
			for _, move := range p.Moves[i : i+2] {
				if move.ID != 0 {
					pair = append(pair, v.loc.Text(move.ID.NameID()))
				}
			}
			card.Lines = append(card.Lines, label+strings.Join(pair, " / "))
			label = strings.Repeat(" ", v.Layout.StringWidth(label))
		}
		card.Lines = append(card.Lines, "", v.Layout.Spread(v.loc.Text(i18n.MenuPartyLeadSlot), v.loc.Text(p.Species.Type().NameID()), 26))
	}
	if card.Focus {
		card.LineBgs = make([]Token, card.Height-2)
		card.LineBgs[nameRow] = TokenPanelSel
	}
	return v.Window(card)
}

func (v partyView) reserve(p game.PartySlot, marker string, disabled bool) string {
	focus := marker != " "
	fg, bg := TokenText, TokenPanel
	if disabled {
		fg = TokenTextDim
	}
	if focus {
		bg = TokenPanelSel
	}
	if v.compact {
		return v.panelLine(fg, bg, padTo(v.Layout, v.memberRow(p, marker, 38), 38))
	}
	info := ""
	if p.Occupied {
		info = "  " + v.item(p) + "  ·  " + v.loc.Text(i18n.MenuPartyType) + "  " + v.loc.Text(p.Species.Type().NameID())
	}
	return v.Window(Window{
		Width: 46, Height: 4, Padding: 1, Focus: focus,
		Lines:      []string{v.memberRow(p, marker, 42), info},
		LineTokens: []Token{fg, TokenTextMuted}, LineBgs: []Token{bg, bg},
	})
}

func (s *partyScreen) battleEntries(snap game.Snapshot) []int {
	entries := make([]int, 0, len(snap.Party))
	start := 0
	if s.mode == partySwitch {
		start = 1
	}
	for i := start; i < len(snap.Party); i++ {
		entries = append(entries, i)
	}
	return entries
}

// battlePreview is the compact inline target preview: HP change or status cure.
func (v partyView) battlePreview(s *partyScreen, snap game.Snapshot, index int) (string, bool) {
	if s.mode != partyItemUse || index < 0 || index >= len(snap.Party) {
		return "", false
	}
	p := snap.Party[index]
	after, ok := snap.PreviewItem(s.item, index)
	if !ok {
		return v.loc.Text(i18n.MenuPartyNoEffect), false
	}
	if after.HP != p.HP {
		return v.loc.Format(i18n.MenuPartyChangeShort, strconv.Itoa(p.HP), strconv.Itoa(after.HP)), false
	}
	return v.loc.Format(i18n.MenuPartyChangeShort, "["+v.loc.Text(p.StatusID(true))+"]", v.loc.Text(i18n.MenuPartyHealthy)), true
}

// battleCompactRow fits one party member into the compact bottom bar.
func (v partyView) battleCompactRow(p game.PartySlot, marker string, width int, withLevel bool, effect string, replacesStatus bool) string {
	if !p.Occupied {
		return "  " + v.loc.Text(i18n.MenuPartyEmpty)
	}
	rest := ""
	if withLevel {
		rest += " " + v.loc.Format(i18n.MenuPartyLevel, p.Level)
	}
	rest += " " + v.loc.Format(i18n.MenuPartyHealth, p.HP, p.MaxHP)
	status := v.status(p)
	if status != "" && !replacesStatus {
		rest += " " + status
	}
	if effect != "" {
		rest += " " + effect
	}
	nameW := width - v.Layout.StringWidth(rest) - v.Layout.StringWidth(marker)
	name := v.Layout.Truncate(speciesName(v.loc, p.Species), max(1, nameW), v.Layout.Symbols.Ellipsis)
	return marker + name + rest
}

// battleCell fits a full-width party member into one half of the 78-column bar.
func (v partyView) battleCell(p game.PartySlot, marker string, width int) string {
	if !p.Occupied {
		return padTo(v.Layout, "  "+v.loc.Text(i18n.MenuPartyEmpty), width)
	}
	markerW := v.Layout.StringWidth(marker) + 1
	level := v.loc.Format(i18n.MenuPartyLevel, p.Level)
	numbers := v.loc.Format(i18n.MenuPartyHealth, p.HP, p.MaxHP)
	status := v.status(p)
	build := func(barCols int) (string, int) {
		rest := " " + level + " " + v.hpBar(p.HP, p.MaxHP, barCols) + " " + numbers
		if status != "" {
			rest += " " + status
		}
		return rest, width - markerW - v.Layout.StringWidth(rest)
	}
	rest, nameW := build(4)
	if nameW < 3 {
		rest, nameW = build(1)
	}
	name := v.Layout.Truncate(speciesName(v.loc, p.Species), max(1, nameW), v.Layout.Symbols.Ellipsis)
	return padTo(v.Layout, marker+" "+name+rest, width)
}

// renderBattle keeps the arena and both battle HUDs visible and swaps only the
// bottom bar for the switch or item-target list.
func (s *partyScreen) renderBattle(m *Model, base string, v partyView, snap game.Snapshot) string {
	bv := battleView{Chrome: v.Chrome, loc: v.loc, compact: v.compact}
	g := bv.geometry(m.width, m.height)
	index := s.selection(snap)
	action, keys := v.action(s, snap, index)
	title := v.loc.Text(i18n.MenuStartParty)
	if s.mode == partySwitch {
		title += " · " + v.loc.Text(i18n.MenuPartySwitch)
	}
	hint := keys
	if !v.compact {
		hint = v.loc.Text(i18n.MenuPartyPick)
	}
	out := bv.scene(m, base, snap, g, title, hint)
	return bv.bottomPanel(m, out, g, s.battlePanel(v, snap, index, action, keys, g.panelW, g.panelH))
}

func (s *partyScreen) battlePanel(v partyView, snap game.Snapshot, index int, action, keys string, width, height int) string {
	contentWidth := max(1, width-4)
	contentRows := max(0, height-2)
	entries := s.battleEntries(snap)
	pos := -1
	for i, idx := range entries {
		if idx == index {
			pos = i
			break
		}
	}
	lines := make([]string, contentRows)
	tokens := make([]Token, contentRows)
	for i := range tokens {
		tokens[i] = TokenText
	}
	title := v.loc.Text(i18n.MenuStartParty)
	switch {
	case v.compact && index < 0:
		title += " · " + action
	case s.mode == partySwitch:
		title += " · " + v.loc.Text(i18n.MenuPartySwitch)
	case v.compact:
		title += " · " + v.loc.Text(s.item.Info().Name)
	}
	if !v.compact {
		lines[0] = v.Layout.Truncate(action, contentWidth, v.Layout.Symbols.Ellipsis)
		tokens[0] = TokenAccentGold
		const cellW, cellGap = 36, 2
		for slot, idx := range entries {
			row := 1 + slot/2
			if row >= contentRows-1 {
				break
			}
			marker := " "
			if idx == index {
				marker = v.Layout.Symbols.Cursor
			}
			cell := v.battleCell(snap.Party[idx], marker, cellW)
			if slot%2 == 0 {
				lines[row] = cell + strings.Repeat(" ", cellGap)
			} else {
				lines[row] += cell
			}
		}
		if contentRows > 4 {
			lines[4] = v.Layout.Truncate(keys, contentWidth, v.Layout.Symbols.Ellipsis)
			tokens[4] = TokenTextMuted
		}
		return v.Window(Window{Title: title, Width: width, Height: height, Padding: 1, Focus: true, Lines: lines, LineTokens: tokens})
	}
	start, end := compactBattleWindow(pos, len(entries))
	more := 0
	for i := end; i < len(entries); i++ {
		if s.selectable(snap, entries[i]) {
			more++
		}
	}
	if more > 0 {
		title += "  " + v.Layout.Symbols.More + " " + v.loc.Format(i18n.MenuBagMore, more)
	}
	for r := 0; r < contentRows && start+r < end; r++ {
		idx := entries[start+r]
		marker := "  "
		if idx == index {
			marker = v.Layout.Symbols.Cursor + " "
		}
		effect, replaces := "", false
		if idx == index {
			effect, replaces = v.battlePreview(s, snap, idx)
		}
		lines[r] = v.battleCompactRow(snap.Party[idx], marker, contentWidth, s.mode == partySwitch, effect, replaces)
	}
	return v.Window(Window{Title: title, Width: width, Height: height, Padding: 1, Focus: true, Lines: lines, LineTokens: tokens})
}

func (v partyView) action(s *partyScreen, snap game.Snapshot, index int) (string, string) {
	l := v.loc
	if index < 0 {
		if s.mode == partySwitch {
			return l.Text(i18n.MenuPartyNoSwitch), l.Text(i18n.MenuPartyCancelKeys)
		}
		return l.Text(i18n.MenuPartyEmpty), l.Text(i18n.MenuPartyBackKeys)
	}
	p := snap.Party[index]
	name := speciesName(l, p.Species)
	switch s.mode {
	case partySwitch:
		return l.Format(i18n.MenuPartySwitchTo, name), l.Text(i18n.MenuPartySwitchKeys)
	case partyItemUse:
		item := l.Text(s.item.Info().Name)
		target, change := i18n.MenuPartyUse, i18n.MenuPartyChange
		if v.compact {
			target, change = i18n.MenuPartyChange, i18n.MenuPartyChangeShort
		}
		prompt := l.Format(target, item, name)
		after, ok := snap.PreviewItem(s.item, index)
		keys := i18n.MenuPartyUseKeys
		var effect string
		if !ok {
			keys, effect = i18n.MenuPartyCancelKeys, l.Text(i18n.MenuPartyNoEffect)
		} else if after.HP != p.HP {
			effect = l.Text(i18n.MenuPartyHP) + " " + l.Format(change, strconv.Itoa(p.HP), strconv.Itoa(after.HP))
		} else {
			effect = l.Format(change, "["+l.Text(p.StatusID(v.compact))+"]", l.Text(i18n.MenuPartyHealthy))
		}
		if v.compact && v.Layout.StringWidth(prompt+"  "+effect) > 34 {
			return v.Layout.Spread(prompt, " "+effect, 34), l.Text(keys)
		}
		return prompt + "  " + effect, l.Text(keys)
	case partyReorder:
		action := l.Text(i18n.MenuPartyChooseSlot)
		if s.source != index {
			action = l.Format(i18n.MenuPartySwap, speciesName(l, snap.Party[s.source].Species), name)
		}
		return action, l.Text(i18n.MenuPartySwapKeys)
	default:
		action := name + "  " + l.Format(i18n.MenuPartyLevel, p.Level) + "  " + l.Text(p.Species.Type().NameID()) + "  " + v.item(p)
		if !v.compact {
			action += "  " + l.Text(i18n.MenuPartyStatus) + "  " + v.status(p)
		}
		return action, l.Text(i18n.MenuPartyBrowseKeys)
	}
}

func (v partyView) background(width, height int) string {
	row := v.Theme.Background(TokenBgBase).Render(strings.Repeat(" ", width))
	return strings.Repeat(row+"\n", height-1) + row
}

func (s *partyScreen) Render(m *Model, base string) string {
	v := partyView{m.chrome(), m.locale, m.width < 80 || m.height < 24}
	snap := m.game.Snapshot
	if (s.mode == partySwitch || s.mode == partyItemUse) && snap.Fighting() && m.viewportReady() {
		return s.renderBattle(m, base, v, snap)
	}
	index := s.selection(snap)
	marker := func(i int) string {
		if s.mode == partyReorder {
			if i == s.source {
				if v.Layout.AmbiguousWide {
					return ">"
				}
				return v.Layout.Symbols.Cursor
			}
			if i == index {
				return v.Layout.Symbols.Target
			}
		} else if i == index {
			return v.Layout.Symbols.Cursor
		}
		return " "
	}
	m.coverMap(0, 0, m.width, m.height)
	out := v.background(m.width, m.height)
	put := func(panel string, x, y int) { out = v.Overlay(out, m.width, panel, x, y) }
	x := (m.width - 78) / 2
	if v.compact {
		x = (m.width - 38) / 2
	}
	put(v.lead(snap.Party[0], marker(0)), x, 1)
	reserves := snap.Party[1:]
	start, end, more := 0, len(reserves), 0
	if v.compact && snap.Fighting() {
		start, end = compactBattleWindow(index-1, len(reserves))
		for i := end; i < len(reserves); i++ {
			if s.selectable(snap, i+1) {
				more++
			}
		}
	}
	for row, p := range reserves[start:end] {
		i := start + row + 1
		panel := v.reserve(p, marker(i), !s.selectable(snap, i))
		if v.compact {
			put(panel, x, 5+row)
		} else {
			put(panel, x+32, 1+4*row)
		}
	}
	if more > 0 {
		label := v.Layout.Symbols.More + " " + v.loc.Format(i18n.MenuBagMore, more)
		put(v.panelLine(TokenTextMuted, TokenPanel, padTo(v.Layout, label, 38)), x, 5+end-start)
	}
	loc := m.locale
	action, keys := v.action(s, snap, index)
	pick := loc.Text(i18n.MenuPartyPick)
	if v.compact {
		put(v.Window(Window{Title: loc.Text(i18n.MenuPartyAction), Width: 38, Lines: []string{action}, Padding: 1}), x, m.height-4)
		put(v.Footer(keys, "", m.width), 0, m.height-1)
	} else {
		pick += "  " + keys
		put(v.Theme.Style(TokenAccentGold, TokenBgBase).Render(action), x+1, m.height-3)
		put(v.Theme.Style(TokenText, TokenBgBase).Render(keys), x+1, m.height-2)
		footer := loc.Format(i18n.MenuStartPartyCount, snap.PartyCount(), len(snap.Party))
		if snap.Party[0].Occupied {
			footer += " · " + loc.Text(i18n.MenuPartyLead) + " " + speciesName(loc, snap.Party[0].Species)
		}
		put(v.Footer(footer, loc.Text(i18n.MenuPartyBackKeys), m.width), 0, m.height-1)
	}
	title := loc.Text(i18n.MenuStartParty)
	if s.mode == partySwitch {
		title += " · " + loc.Text(i18n.MenuPartySwitch)
	}
	put(v.HintBar(title, pick, m.width), 0, 0)
	return out
}

func (d partyDetails) Render(m *Model, _ string) string {
	v := partyView{m.chrome(), m.locale, m.width < 80 || m.height < 24}
	p := m.game.Snapshot.Party[d.index]
	l := v.loc
	lines := []string{
		v.Layout.Spread(speciesName(l, p.Species)+"  "+l.Format(i18n.MenuPartyLevel, p.Level), l.Text(p.Species.Type().NameID()), 34),
		v.Layout.Spread(v.hp(p, 14), v.status(p), 34),
		v.Layout.Spread(v.exp(p, 14), l.Format(i18n.MenuPartyHealth, p.EXP, p.NextEXP), 34),
		v.item(p), "", l.Text(i18n.MenuPartyMoves),
	}
	for _, move := range p.Moves {
		if move.ID != 0 {
			lines = append(lines, v.Layout.Spread(l.Text(move.ID.NameID())+"  "+l.Text(move.Type.NameID()), l.Format(i18n.BattlePP, move.PP, move.MaxPP), 34))
		}
	}
	height := 12
	if !v.compact {
		lines = append(portraitRows(p, 34), lines...)
		height = 20
	}
	panel := v.Window(Window{Title: l.Text(i18n.MenuPartyDetails), Width: 38, Height: height, Padding: 1, Focus: true, Lines: lines})
	out := v.background(m.width, m.height)
	out = v.Overlay(out, m.width, v.HintBar(l.Text(i18n.MenuStartParty), "", m.width), 0, 0)
	out = v.Overlay(out, m.width, panel, (m.width-38)/2, (m.height-height)/2)
	return v.Overlay(out, m.width, v.Footer("", l.Text(i18n.MenuPartyBackKeys), m.width), 0, m.height-1)
}
