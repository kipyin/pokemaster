package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

type bagMode int

const (
	bagBrowse bagMode = iota
	bagActions
)

type bagScreen struct {
	pocket         game.Pocket
	cursor, scroll int
	action         int
	mode           bagMode
	battle         bool
	rejected       bool
}

func newBattleBagScreen() Screen {
	return &bagScreen{battle: true}
}

func (s *bagScreen) entries(snap game.Snapshot) []game.BagSlot {
	var out []game.BagSlot
	for _, slot := range snap.Bag[s.pocket] {
		if slot.Count <= 0 {
			continue
		}
		if s.battle && !slot.ID.Info().InBattle {
			continue
		}
		out = append(out, slot)
	}
	return out
}

func (s *bagScreen) pocketCount(bag game.Bag, pocket game.Pocket) (items, slots int) {
	for _, slot := range bag[pocket] {
		if slot.Count <= 0 {
			continue
		}
		if s.battle && !slot.ID.Info().InBattle {
			continue
		}
		items += slot.Count
		slots++
	}
	return items, slots
}

func (s *bagScreen) actionIDs(info game.ItemInfo) []i18n.ID {
	if s.battle || !info.Tossable {
		return []i18n.ID{i18n.MenuBagUse, i18n.UICancel}
	}
	return []i18n.ID{i18n.MenuBagUse, i18n.MenuBagToss, i18n.UICancel}
}

func compactBattleWindow(cursor, total int) (start, end int) {
	const rows = 3
	start = max(0, cursor-rows+1)
	return start, min(total, start+rows)
}

func (s *bagScreen) fit(n int, compact bool) (start, count, more int) {
	if n <= 0 {
		s.cursor, s.scroll = 0, 0
		return 0, 0, 0
	}
	if s.cursor >= n {
		s.cursor = n - 1
	}
	if s.cursor < 0 {
		s.cursor = 0
	}
	if compact && s.battle {
		start, end := compactBattleWindow(s.cursor, n)
		return start, end - start, n - end
	}
	// The last row holds the scroll marker until all remaining items fit.
	rows := 8
	if compact {
		rows = 5
	}
	if s.battle {
		rows = 5
	}
	if n <= rows {
		s.scroll = 0
		return 0, n, 0
	}
	page := rows - 1
	if s.cursor < s.scroll {
		s.scroll = s.cursor
	}
	if s.cursor >= s.scroll+page {
		s.scroll = s.cursor - page + 1
	}
	if s.scroll+rows > n {
		s.scroll = n - rows
	}
	if s.scroll < 0 {
		s.scroll = 0
	}
	if s.scroll+rows >= n {
		return s.scroll, n - s.scroll, 0
	}
	return s.scroll, page, n - (s.scroll + page)
}

func (s *bagScreen) movePocket(delta int) {
	n := int(game.PocketCount)
	s.pocket = game.Pocket((int(s.pocket) + delta%n + n) % n)
	s.cursor, s.scroll, s.action = 0, 0, 0
	s.mode = bagBrowse
	s.rejected = false
}

func (s *bagScreen) Key(m *Model, code rune) (bool, tea.Cmd) {
	items := s.entries(m.game.Snapshot)
	switch code {
	case 'x', tea.KeyEscape:
		if s.mode == bagActions {
			s.mode = bagBrowse
			s.rejected = false
			return false, nil
		}
		return true, nil
	case 'a', tea.KeyLeft:
		if s.mode == bagBrowse {
			s.movePocket(-1)
		}
	case 'd', tea.KeyRight:
		if s.mode == bagBrowse {
			s.movePocket(1)
		}
	case 'w', tea.KeyUp:
		s.move(-1, items)
	case 's', tea.KeyDown:
		s.move(1, items)
	case 'z', tea.KeyEnter, tea.KeySpace, 'e':
		return s.confirm(m, items)
	}
	return false, nil
}

func (s *bagScreen) move(delta int, items []game.BagSlot) {
	s.rejected = false
	if s.mode == bagActions {
		n := 0
		if s.cursor >= 0 && s.cursor < len(items) {
			n = len(s.actionIDs(items[s.cursor].ID.Info()))
		}
		if next := s.action + delta; next >= 0 && next < n {
			s.action = next
		}
		return
	}
	if next := s.cursor + delta; next >= 0 && next < len(items) {
		s.cursor = next
	}
}

func (s *bagScreen) confirm(m *Model, items []game.BagSlot) (bool, tea.Cmd) {
	if len(items) == 0 || s.cursor < 0 || s.cursor >= len(items) {
		return false, nil
	}
	slot := items[s.cursor]
	info := slot.ID.Info()
	if s.mode == bagBrowse {
		s.mode, s.action, s.rejected = bagActions, 0, false
		return false, nil
	}
	actions := s.actionIDs(info)
	if s.action < 0 || s.action >= len(actions) {
		s.action = 0
	}
	switch actions[s.action] {
	case i18n.MenuBagUse:
		return s.use(m, slot.ID, info)
	case i18n.MenuBagToss:
		s.mode = bagBrowse
		if m.game.Toss(slot.ID, 1) {
			s.fit(len(s.entries(m.game.Snapshot)), m.width < 80 || m.height < 24)
		}
	default:
		s.mode = bagBrowse
	}
	return false, nil
}

func (s *bagScreen) use(m *Model, id game.ItemID, info game.ItemInfo) (bool, tea.Cmd) {
	s.mode = bagBrowse
	usable := info.InField
	if m.game.Fighting() {
		usable = info.InBattle
	}
	if info.TargetsParty() {
		if !usable || m.game.Bag.Count(id) == 0 {
			s.rejected = true
			return false, nil
		}
		m.pushScreen(newPartyItemUseScreen(id))
		return false, nil
	}
	ok := m.game.UseItem(id, 0)
	s.rejected = !ok
	s.fit(len(s.entries(m.game.Snapshot)), m.width < 80 || m.height < 24)
	if ok && s.battle {
		return true, nil
	}
	return false, nil
}
