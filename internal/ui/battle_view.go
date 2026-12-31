package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

type battleView struct {
	Chrome
	loc     i18n.Locale
	compact bool
}

func (v battleView) style(token Token, text string) string {
	return v.Theme.Foreground(token).Render(text)
}

func (v battleView) pad(text string, width int) string {
	gap := width - v.Layout.StringWidth(text)
	if gap <= 0 {
		return text
	}
	return text + strings.Repeat(" ", gap)
}

// fitName keeps the trailing value intact and truncates only the name.
func (v battleView) fitName(name, suffix string, width int) string {
	if width <= 0 {
		return ""
	}
	suffixWidth := v.Layout.StringWidth(suffix)
	if suffixWidth >= width {
		return v.Layout.Truncate(suffix, width, v.Layout.Symbols.Ellipsis)
	}
	name = v.Layout.Truncate(name, width-suffixWidth, v.Layout.Symbols.Ellipsis)
	return name + suffix
}

func statusToken(status game.Status) Token {
	switch status {
	case game.StatusPsn:
		return TokenStatusPsn
	case game.StatusPar:
		return TokenStatusPar
	case game.StatusSlp:
		return TokenStatusSlp
	case game.StatusBrn:
		return TokenStatusBrn
	case game.StatusFrz:
		return TokenStatusFrz
	default:
		return TokenTextMuted
	}
}

func typeToken(element game.Element) Token {
	switch element {
	case game.TypeGrass:
		return TokenHPGreen
	case game.TypeFire:
		return TokenStatusBrn
	case game.TypeWater:
		return TokenAccentBlue
	case game.TypeElectric:
		return TokenAccentGold
	case game.TypeIce:
		return TokenStatusFrz
	case game.TypePoison:
		return TokenStatusPsn
	default:
		return TokenTextMuted
	}
}

func (v battleView) statusCapsule(status game.Status, compact, healthy bool) string {
	if status == game.StatusNone {
		if healthy && !compact {
			return v.style(TokenAccentMint, v.loc.Text(i18n.BattleHealthy))
		}
		return ""
	}
	id := status.NameID(compact)
	return v.style(statusToken(status), "["+v.loc.Text(id)+"]")
}

func (v battleView) partyBalls(snap game.Snapshot) string {
	count := snap.PartyCount()
	if count <= 0 {
		return ""
	}
	return v.style(TokenAccentGold, strings.Repeat(v.Layout.Symbols.Ball, count))
}

func (v battleView) enemyHUD(snap game.Snapshot) string {
	if snap.Battle.MaxHP <= 0 {
		return ""
	}
	w := 34
	if v.compact {
		w = 22
	}
	content := w - 4
	b := snap.Battle
	name := speciesName(v.loc, b.Wild)
	level := v.loc.Format(i18n.BattleLevel, b.Level)
	status := v.statusCapsule(b.Status, v.compact, false)
	sep, statusSep := "  ", "    "
	if v.compact {
		sep, statusSep = " ", " "
	}
	suffix := sep + level
	if status != "" {
		suffix += statusSep + status
	}
	row0 := v.fitName(name, suffix, content)
	numbers := fmt.Sprintf("%d/%d", b.HP, b.MaxHP)
	hpLabel := v.loc.Text(i18n.BattleHP)
	barCols := content - v.Layout.StringWidth(hpLabel) - 2 - v.Layout.StringWidth(numbers)
	if barCols < 1 {
		barCols = 1
	}
	row1 := hpLabel + " " + v.hpBar(b.HP, b.MaxHP, barCols) + " " + numbers
	return v.Window(Window{
		Width: w, Height: 4, Padding: 1, Alt: true,
		Lines: []string{row0, row1},
	})
}

func (v battleView) playerHUD(snap game.Snapshot) string {
	w, h := 35, 5
	if v.compact {
		w, h = 23, 4
	}
	content := w - 4
	p := snap.Party[0]
	if !p.Occupied {
		return v.Window(Window{Width: w, Height: h, Padding: 1, Alt: true})
	}
	name := speciesName(v.loc, p.Species)
	level := v.loc.Format(i18n.BattleLevel, p.Level)
	balls := v.partyBalls(snap)
	numbers := fmt.Sprintf("%d/%d", p.HP, p.MaxHP)
	hpLabel := v.loc.Text(i18n.BattleHP)
	expLabel := v.loc.Text(i18n.BattleEXP)
	if v.compact {
		status := v.statusCapsule(p.Status, true, false)
		rightW := v.Layout.StringWidth(status)
		leftMax := content - rightW
		if status != "" {
			leftMax--
		}
		suffix := " " + level
		if balls != "" {
			withBalls := suffix + " " + balls
			compact := v.style(TokenAccentGold, v.Layout.Symbols.Ball+strconv.Itoa(snap.PartyCount()))
			withCompact := suffix + " " + compact
			switch {
			case v.Layout.StringWidth(name)+v.Layout.StringWidth(withBalls) <= leftMax:
				suffix = withBalls
			case v.Layout.StringWidth(name)+v.Layout.StringWidth(withCompact) <= leftMax:
				suffix = withCompact
			default:
				suffix += compact
			}
		}
		row0 := v.Layout.Spread(v.fitName(name, suffix, leftMax), status, content)
		fixed := v.Layout.StringWidth(hpLabel) + 1 + 1 + v.Layout.StringWidth(numbers) + 1 + v.Layout.StringWidth(expLabel)
		avail := content - fixed
		hpCols, expCols := 1, 1
		if avail >= 2 {
			hpCols = max(1, avail*3/5)
			expCols = max(1, avail-hpCols)
			if hpCols+expCols > avail {
				hpCols = avail - 1
			}
		}
		row1 := hpLabel + " " + v.hpBar(p.HP, p.MaxHP, hpCols) + " " + numbers + " " +
			expLabel + v.meter(p.EXPGrid(), 64, expCols, TokenEXPBlue)
		return v.Window(Window{
			Width: w, Height: h, Padding: 1, Alt: true,
			Lines: []string{row0, row1},
		})
	}
	status := v.statusCapsule(p.Status, false, true)
	rightW := v.Layout.StringWidth(status)
	leftMax := content - rightW
	if status != "" {
		leftMax--
	}
	suffix := "  " + level
	if balls != "" {
		suffix += "  " + balls
	}
	row0 := v.Layout.Spread(v.fitName(name, suffix, leftMax), status, content)
	hpCols := content - v.Layout.StringWidth(hpLabel) - 2 - v.Layout.StringWidth(numbers)
	if hpCols < 1 {
		hpCols = 1
	}
	row1 := hpLabel + " " + v.hpBar(p.HP, p.MaxHP, hpCols) + " " + numbers
	expCols := content - v.Layout.StringWidth(expLabel) - 4 - v.Layout.StringWidth(level)
	if expCols < 1 {
		expCols = 1
	}
	row2 := expLabel + " " + v.meter(p.EXPGrid(), 64, expCols, TokenEXPBlue) + "  " + level
	return v.Window(Window{
		Width: w, Height: h, Padding: 1, Alt: true,
		Lines: []string{row0, row1, row2},
	})
}

func (v battleView) moveRow(p game.PartySlot, slot int, selected bool, width int, reserve string) string {
	mv := p.Moves[slot]
	disabled := !mv.Usable()
	base := TokenText
	if disabled {
		base = TokenTextDim
	}
	marker := "  "
	if selected {
		marker = v.Layout.Symbols.Cursor + " "
	}
	name := v.loc.Text(mv.ID.NameID())
	typeText := "[" + v.loc.Text(mv.Type.NameID()) + "]"
	pp := v.loc.Format(i18n.BattlePP, mv.PP, mv.MaxPP)
	typeColor := typeToken(mv.Type)
	if disabled {
		typeColor = base
	}
	ppColor := base
	if mv.PP == 0 {
		ppColor = TokenDanger
	}
	if v.compact {
		right := v.style(ppColor, pp)
		if reserve != "" {
			right += " " + v.style(TokenTextMuted, reserve)
		}
		rightW := v.Layout.StringWidth(right)
		leftMax := width - rightW - 1
		if leftMax < 1 {
			leftMax = 1
		}
		markerW := v.Layout.StringWidth(marker)
		typeW := v.Layout.StringWidth(typeText)
		nameMax := leftMax - markerW - 1 - typeW
		if nameMax < 1 {
			nameMax = 1
		}
		name = v.Layout.Truncate(name, nameMax, v.Layout.Symbols.Ellipsis)
		var left string
		if disabled {
			left = v.style(base, marker+name+" "+typeText)
		} else {
			left = v.style(base, marker+name+" ") + v.style(typeColor, typeText)
		}
		gap := width - v.Layout.StringWidth(left) - rightW
		if gap < 0 {
			gap = 0
		}
		return left + strings.Repeat(" ", gap) + right
	}
	const nameCol, typeCol, ppCol = 16, 12, 14
	name = v.Layout.Truncate(name, nameCol, v.Layout.Symbols.Ellipsis)
	atk := v.loc.Text(i18n.BattleATKNone)
	if mv.Power > 0 {
		atk = v.loc.Format(i18n.BattleATK, mv.Power)
	}
	var b strings.Builder
	b.WriteString(v.style(base, marker))
	b.WriteString(v.style(base, v.pad(name, nameCol)))
	b.WriteString(v.style(typeColor, v.pad(typeText, typeCol)))
	b.WriteString(v.style(ppColor, v.pad(pp, ppCol)))
	b.WriteString(v.style(base, atk))
	return b.String()
}

func (v battleView) moveCell(p game.PartySlot, slot int, selected bool, width int) string {
	if width <= 0 {
		return ""
	}
	mv := p.Moves[slot]
	if mv.ID == 0 {
		return strings.Repeat(" ", width)
	}
	disabled := !mv.Usable()
	base := TokenText
	if disabled {
		base = TokenTextDim
	}
	marker := "  "
	if selected {
		marker = v.Layout.Symbols.Cursor + " "
	}
	typeText := "[" + v.loc.Text(mv.Type.NameID()) + "]"
	pp := v.loc.Format(i18n.BattlePP, mv.PP, mv.MaxPP)
	typeColor := typeToken(mv.Type)
	if disabled {
		typeColor = base
	}
	ppColor := base
	if mv.PP == 0 {
		ppColor = TokenDanger
	}
	markerW := v.Layout.StringWidth(marker)
	ppW := v.Layout.StringWidth(pp)
	typeW := v.Layout.StringWidth(typeText)
	nameMax := width - markerW - typeW - ppW - 2
	if nameMax < 1 {
		nameMax = 1
	}
	const nameCol = 8
	if nameCol < nameMax {
		nameMax = nameCol
	}
	name := v.Layout.Truncate(v.loc.Text(mv.ID.NameID()), nameMax, v.Layout.Symbols.Ellipsis)
	name = v.pad(name, nameMax)
	var left string
	if disabled {
		left = v.style(base, marker+name+" "+typeText)
	} else {
		left = v.style(base, marker+name+" ") + v.style(typeColor, typeText)
	}
	gap := width - v.Layout.StringWidth(left) - ppW
	if gap < 0 {
		gap = 0
	}
	return left + strings.Repeat(" ", gap) + v.style(ppColor, pp)
}

func (v battleView) commandRow(s *battleScreen, row, cellWidth int) string {
	labels := [...]i18n.ID{i18n.BattleFight, i18n.BattleBag, i18n.BattleParty, i18n.BattleRun}
	var b strings.Builder
	for col := 0; col < 2; col++ {
		idx := row*2 + col
		selected := s.col == col && s.row == row
		prefix := "  "
		if selected {
			prefix = v.Layout.Symbols.Cursor + " "
		}
		text := v.Layout.Truncate(prefix+v.loc.Text(labels[idx]), cellWidth, v.Layout.Symbols.Ellipsis)
		text = padTo(v.Layout, text, cellWidth)
		if selected {
			text = v.Theme.Style(TokenSelectionFg, TokenSelectionBg).Render(text)
		}
		b.WriteString(text)
	}
	return b.String()
}

func (v battleView) rootLines(s *battleScreen, snap game.Snapshot, contentWidth, contentRows int) ([]string, []Token) {
	lines := make([]string, contentRows)
	tokens := make([]Token, contentRows)
	for i := range tokens {
		tokens[i] = TokenText
	}
	intro := ""
	if snap.Message.ID == i18n.Encounter {
		intro = gameMessageBody(v.loc, snap.Message)
	}
	cell := contentWidth / 2
	prompt := v.loc.Text(i18n.BattlePromptIdle)
	if snap.Party[0].Occupied {
		prompt = v.loc.Format(i18n.BattlePrompt, speciesName(v.loc, snap.Party[0].Species))
	}
	if v.compact {
		if intro == "" {
			intro = prompt
		}
		if contentRows > 0 {
			lines[0] = intro
		}
		for r := 0; r < 2 && 1+r < contentRows; r++ {
			lines[1+r] = v.commandRow(s, r, cell)
		}
		return lines, tokens
	}
	if contentRows > 0 {
		lines[0] = intro
	}
	if contentRows > 1 {
		lines[1] = prompt
	}
	for r := 0; r < 2 && 2+r < contentRows; r++ {
		lines[2+r] = v.commandRow(s, r, cell)
	}
	if contentRows > 4 {
		lines[4] = v.loc.Text(i18n.BattleRootKeys)
		tokens[4] = TokenTextMuted
	}
	return lines, tokens
}

func (v battleView) movesLines(s *battleScreen, snap game.Snapshot, contentWidth, contentRows int) ([]string, []Token) {
	lines := make([]string, contentRows)
	tokens := make([]Token, contentRows)
	for i := range tokens {
		tokens[i] = TokenText
	}
	p := snap.Party[0]
	if !v.compact {
		if contentRows > 0 {
			target := v.loc.Format(i18n.BattleTarget,
				v.loc.Format(i18n.BattleWild, speciesName(v.loc, snap.Battle.Wild)),
				snap.Battle.HP, snap.Battle.MaxHP)
			lines[0] = v.Layout.Truncate(target, contentWidth, v.Layout.Symbols.Ellipsis)
			tokens[0] = TokenTextMuted
		}
		cellWidth := contentWidth / 2
		for row := 0; row < 2 && 1+row < contentRows; row++ {
			left, right := row*2, row*2+1
			lines[1+row] = v.moveCell(p, left, s.moveCursor == left, cellWidth-2) +
				"  " + v.moveCell(p, right, s.moveCursor == right, contentWidth-cellWidth)
		}
		return lines, tokens
	}
	var slots []int
	for i, mv := range p.Moves {
		if mv.ID != 0 {
			slots = append(slots, i)
		}
	}
	visible := contentRows
	if visible < 1 {
		return lines, tokens
	}
	selected := -1
	for i, slot := range slots {
		if slot == s.moveCursor {
			selected = i
			break
		}
	}
	offset := 0
	if selected >= visible {
		offset = selected - visible + 1
	}
	if maxOffset := max(0, len(slots)-visible); offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}
	remaining := len(slots) - (offset + visible)
	for i := 0; i < visible && offset+i < len(slots); i++ {
		slot := slots[offset+i]
		reserve := ""
		if i == visible-1 && remaining > 0 {
			reserve = v.Layout.Symbols.More + " " + v.loc.Format(i18n.BattleMoreMoves, remaining)
		}
		lines[i] = v.moveRow(p, slot, slot == s.moveCursor, contentWidth, reserve)
	}
	return lines, tokens
}

func (v battleView) wildAction(msg game.Message) string {
	wild := speciesName(v.loc, msg.Wild)
	switch {
	case msg.WildBlocked != game.StatusNone:
		if msg.Wild == msg.Lead {
			return v.loc.Format(i18n.BattleReportWildBlocked, wild)
		}
		return v.loc.Format(i18n.BattleBlocked, wild)
	case msg.WildFirst:
		return v.loc.Format(i18n.BattleReportFirstStrike, wild, msg.Counter)
	default:
		return v.loc.Format(i18n.BattleReportCounter, wild, msg.Counter)
	}
}

func (v battleView) playerAction(msg game.Message, width int) string {
	lead := speciesName(v.loc, msg.Lead)
	switch {
	case msg.ID == i18n.Victory:
		win := gameMessageBody(v.loc, msg)
		if v.Layout.StringWidth(win) > width {
			return v.loc.Format(i18n.BattleReportVictoryShort, lead, msg.Hit)
		}
		return win
	case msg.Blocked != game.StatusNone:
		return v.loc.Format(i18n.BattleBlocked, lead)
	case msg.Hit > 0:
		move, target := v.loc.Text(msg.Move.NameID()), speciesName(v.loc, msg.Wild)
		attack := v.loc.Format(i18n.BattleReportAttack, lead, move, target, msg.Hit)
		if v.Layout.StringWidth(attack) > width {
			return v.loc.Format(i18n.BattleReportAttackShort, lead, move, target, msg.Hit)
		}
		return attack
	case msg.ID == i18n.BattleSwitch, msg.ID == i18n.BattleUsedItem, msg.ID == i18n.BattleBrokeFree:
		return gameMessageBody(v.loc, msg)
	}
	return ""
}

func (v battleView) reportTextLines(msg game.Message, width int) []string {
	if msg.ID == i18n.None {
		return nil
	}
	if msg.Counter == 0 && msg.WildBlocked == game.StatusNone {
		return v.Layout.Wrap(gameMessageBody(v.loc, msg), width)
	}

	var events []string
	if msg.WildFirst {
		events = append(events, v.wildAction(msg))
	}
	if action := v.playerAction(msg, width); action != "" {
		events = append(events, action)
	}
	if !msg.WildFirst {
		events = append(events, v.wildAction(msg))
	}
	if msg.LeadFainted {
		events = append(events, v.loc.Format(i18n.BattleFainted, speciesName(v.loc, msg.Lead)))
	}
	if msg.ID == i18n.Defeat || msg.ID == i18n.BattlePoisonVictory {
		result := gameMessageBody(v.loc, msg)
		if msg.ID == i18n.Defeat && v.Layout.StringWidth(result) > width {
			result = v.loc.Text(i18n.BattleReportDefeatShort)
		}
		events = append(events, result)
	}
	return events[max(0, len(events)-2):]
}

func battleSummary(l i18n.Locale, snap game.Snapshot) string {
	p := snap.Party[0]
	if !p.Occupied {
		return ""
	}
	lead := speciesName(l, p.Species)
	if snap.Fighting() {
		wild := l.Format(i18n.BattleWild, speciesName(l, snap.Battle.Wild))
		return l.Format(i18n.BattleReportSummary, lead, p.HP, p.MaxHP, wild, snap.Battle.HP, snap.Battle.MaxHP)
	}
	return l.Format(i18n.BattleReportSummarySingle, lead, p.HP, p.MaxHP)
}

func (v battleView) reportLines(snap game.Snapshot, contentWidth, contentRows int) ([]string, []Token) {
	lines := make([]string, contentRows)
	tokens := make([]Token, contentRows)
	for i := range tokens {
		tokens[i] = TokenText
	}
	copy(lines[:min(2, contentRows)], v.reportTextLines(snap.Message, contentWidth))
	if v.compact {
		if contentRows > 2 {
			lines[2] = v.Layout.Spread(v.loc.Text(i18n.BattleContinue), v.Layout.Symbols.More, contentWidth)
			tokens[2] = TokenTextMuted
		}
		return lines, tokens
	}
	if contentRows > 2 {
		lines[2] = v.Layout.Truncate(battleSummary(v.loc, snap), contentWidth, v.Layout.Symbols.Ellipsis)
		tokens[2] = TokenTextMuted
	}
	if contentRows > 4 {
		lines[4] = v.Layout.Spread(v.loc.Text(i18n.BattleContinue), v.Layout.Symbols.More, contentWidth)
		tokens[4] = TokenTextMuted
	}
	return lines, tokens
}

func (v battleView) panel(s *battleScreen, snap game.Snapshot, width, height int) string {
	contentWidth := width - 4
	contentRows := height - 2
	title := v.loc.Text(i18n.BattleTitle)
	var lines []string
	var tokens []Token
	switch s.state {
	case battleMoves:
		title = v.loc.Text(i18n.BattleMovesTitle)
		lines, tokens = v.movesLines(s, snap, contentWidth, contentRows)
	case battleReport:
		title = v.loc.Text(i18n.BattleReportTitle)
		lines, tokens = v.reportLines(snap, contentWidth, contentRows)
	default:
		lines, tokens = v.rootLines(s, snap, contentWidth, contentRows)
	}
	return v.Window(Window{
		Title: title, Lines: lines, Width: width, Height: height,
		Padding: 1, Focus: true, LineTokens: tokens,
	})
}

// battleGeometry locks the bottom bar and both HUD cards to the battle panel,
// so intermediate terminal sizes keep the same three-part layout.
type battleGeometry struct {
	panelX, panelY, panelW, panelH int
	enemyX, enemyY, enemyW         int
	playerX, playerY, playerW      int
	playerH                        int
}

func (v battleView) geometry(width, height int) battleGeometry {
	if v.compact {
		g := battleGeometry{panelW: 38, panelH: 5, enemyW: 22, playerW: 23, playerH: 4}
		g.panelX = max(0, (width-g.panelW)/2)
		g.panelY = max(0, height-g.panelH)
		g.enemyX, g.enemyY = g.panelX, 1
		g.playerX, g.playerY = g.panelX+g.panelW-g.playerW, g.panelY-g.playerH
		return g
	}
	g := battleGeometry{panelW: 78, panelH: 7, enemyW: 34, playerW: 35, playerH: 5}
	g.panelX = max(0, (width-g.panelW)/2)
	g.panelY = max(0, height-g.panelH)
	g.enemyX, g.enemyY = g.panelX+1, 1
	g.playerX, g.playerY = g.panelX+g.panelW-1-g.playerW, g.panelY-7
	return g
}

// scene draws the shared battle chrome: top hint bar, enemy HUD, player HUD.
// It keeps the arena image visible outside those covered cells.
func (v battleView) scene(m *Model, base string, snap game.Snapshot, g battleGeometry, title, hint string) string {
	out := v.Overlay(base, m.width, v.HintBar(title, hint, m.width), 0, 0)
	m.coverMap(0, 0, m.width, 1)
	if snap.Battle.MaxHP > 0 {
		out = v.Overlay(out, m.width, v.enemyHUD(snap), g.enemyX, g.enemyY)
		m.coverMap(g.enemyX, g.enemyY, g.enemyW, 4)
	}
	out = v.Overlay(out, m.width, v.playerHUD(snap), g.playerX, g.playerY)
	m.coverMap(g.playerX, g.playerY, g.playerW, g.playerH)
	return out
}

func (v battleView) bottomPanel(m *Model, base string, g battleGeometry, panel string) string {
	out := v.Overlay(base, m.width, panel, g.panelX, g.panelY)
	m.coverMap(g.panelX, g.panelY, g.panelW, g.panelH)
	return out
}

func (s *battleScreen) Render(m *Model, base string) string {
	if !m.viewportReady() {
		return base
	}
	v := battleView{m.chrome(), m.locale, m.width < 80 || m.height < 24}
	snap := m.game.Snapshot
	g := v.geometry(m.width, m.height)
	hint := v.loc.Text(i18n.BattleHint)
	if v.compact {
		hint = v.loc.Text(i18n.BattleHintCompact)
	}
	if s.state == battleReport {
		hint = v.loc.Text(i18n.BattleContinue)
	}
	out := v.scene(m, base, snap, g, v.loc.Text(i18n.BattleTitle), hint)
	return v.bottomPanel(m, out, g, v.panel(s, snap, g.panelW, g.panelH))
}
