package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/game"
)

type partyMode int

const (
	partyBrowse partyMode = iota
	partyReorder
	partyItemUse
	partySwitch
)

type partyScreen struct {
	item           game.ItemID
	mode           partyMode
	cursor, source int
}

func newPartyItemUseScreen(item game.ItemID) Screen {
	return &partyScreen{mode: partyItemUse, item: item}
}

func newPartySwitchScreen() Screen {
	return &partyScreen{mode: partySwitch}
}

func (s *partyScreen) selectable(snap game.Snapshot, index int) bool {
	if s.mode == partySwitch {
		return snap.CanSwitch(index)
	}
	return snap.Party[index].Occupied
}

func (s *partyScreen) selection(snap game.Snapshot) int {
	if s.selectable(snap, s.cursor) {
		return s.cursor
	}
	for i := range snap.Party {
		if s.selectable(snap, i) {
			return i
		}
	}
	return -1
}

func (s *partyScreen) Key(m *Model, code rune) (bool, tea.Cmd) {
	snap := m.game.Snapshot
	index := s.selection(snap)
	switch code {
	case 'x', tea.KeyEscape:
		if s.mode == partyReorder {
			s.cursor, s.mode = s.source, partyBrowse
			break
		}
		return true, nil
	case 'r':
		switch s.mode {
		case partyBrowse:
			if !snap.Fighting() && snap.PartyCount() > 1 {
				s.source, s.mode = index, partyReorder
			}
		case partyReorder:
			if m.game.Reorder(s.source, index) {
				s.mode = partyBrowse
			}
		}
	case 'w', tea.KeyUp, 's', tea.KeyDown:
		step := 1
		if code == 'w' || code == tea.KeyUp {
			step = -1
		}
		for i := index + step; i >= 0 && i < len(snap.Party); i += step {
			if s.selectable(snap, i) {
				s.cursor = i
				break
			}
		}
	case 'z', tea.KeyEnter, tea.KeySpace, 'e':
		if index < 0 {
			break
		}
		switch s.mode {
		case partyBrowse:
			m.pushScreen(partyDetails{index})
		case partySwitch:
			return m.game.Switch(index), nil
		case partyItemUse:
			if s.item.Info().TargetsParty() {
				return m.game.UseItem(s.item, index), nil
			}
		}
	}
	return false, nil
}

type partyDetails struct{ index int }

func (partyDetails) Key(_ *Model, code rune) (bool, tea.Cmd) {
	switch code {
	case 'x', tea.KeyEscape, 'z', tea.KeyEnter, tea.KeySpace, 'e':
		return true, nil
	}
	return false, nil
}
