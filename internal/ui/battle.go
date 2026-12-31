package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

type battleState int

const (
	battleRoot battleState = iota
	battleMoves
	battleBag
	battleParty
	battleReport
)

type battleScreen struct {
	state         battleState
	col, row      int
	moveCursor    int
	entrySnapshot game.Snapshot
}

func newBattleScreen() *battleScreen {
	return &battleScreen{moveCursor: -1}
}

func (m *Model) battleScreen() *battleScreen {
	for i := len(m.screens) - 1; i >= 0; i-- {
		if b, ok := m.screens[i].(*battleScreen); ok {
			return b
		}
	}
	return nil
}

func (m *Model) battleActive() bool {
	return m.battleScreen() != nil || m.game.Fighting()
}

// syncBattle keeps the battle screen current after encounters, returns from
// the shared bag and party screens, and report dismissal.
func (m *Model) syncBattle() {
	b := m.battleScreen()
	if b == nil {
		if m.game.Fighting() && len(m.screens) == 0 {
			m.pushScreen(newBattleScreen())
		}
		return
	}
	top := m.topScreen()
	switch s := top.(type) {
	case *battleScreen:
		if s.state == battleBag || s.state == battleParty {
			if m.game.Snapshot != s.entrySnapshot {
				s.state = battleReport
			} else {
				s.state = battleRoot
			}
		} else if s.state != battleReport && !m.game.Fighting() {
			if m.game.Snapshot.Message.ID != i18n.None {
				s.state = battleReport
			} else if len(m.screens) > 0 && m.topScreen() == s {
				m.popScreen()
			}
		}
	case *bagScreen, *partyScreen:
		if (b.state == battleBag || b.state == battleParty) && m.game.Snapshot != b.entrySnapshot {
			for len(m.screens) > 0 && m.topScreen() != b {
				m.popScreen()
			}
			b.state = battleReport
		}
	}
}

func (s *battleScreen) Key(m *Model, code rune) (bool, tea.Cmd) {
	snap := m.game.Snapshot
	switch s.state {
	case battleMoves:
		return s.movesKey(m, snap, code)
	case battleReport:
		return s.reportKey(m, snap, code)
	default:
		s.state = battleRoot
		return s.rootKey(m, snap, code)
	}
}

func (s *battleScreen) rootKey(m *Model, snap game.Snapshot, code rune) (bool, tea.Cmd) {
	switch code {
	case 'w', tea.KeyUp:
		if s.row > 0 {
			s.row--
		}
	case 's', tea.KeyDown:
		if s.row < 1 {
			s.row = 1
		}
	case 'a', tea.KeyLeft:
		if s.col > 0 {
			s.col--
		}
	case 'd', tea.KeyRight:
		if s.col < 1 {
			s.col = 1
		}
	case 'z', tea.KeyEnter, tea.KeySpace, 'e':
		switch s.row*2 + s.col {
		case 0:
			s.state = battleMoves
			s.ensureMoveCursor(snap)
		case 1:
			s.state = battleBag
			s.entrySnapshot = snap
			m.pushScreen(newBattleBagScreen())
		case 2:
			s.state = battleParty
			s.entrySnapshot = snap
			m.pushScreen(newPartySwitchScreen())
		case 3:
			if m.game.Run() || !m.game.Snapshot.Fighting() {
				s.state = battleReport
			}
		}
	}
	return false, nil
}

func (s *battleScreen) ensureMoveCursor(snap game.Snapshot) {
	p := snap.Party[0]
	if s.moveSlotUsable(p, s.moveCursor) {
		return
	}
	s.moveCursor = -1
	for i, move := range p.Moves {
		if move.ID != 0 && move.Usable() {
			s.moveCursor = i
			return
		}
	}
}

func (s *battleScreen) moveSlotUsable(p game.PartySlot, slot int) bool {
	return slot >= 0 && slot < len(p.Moves) && p.Moves[slot].ID != 0 && p.Moves[slot].Usable()
}

func (s *battleScreen) movesKey(m *Model, snap game.Snapshot, code rune) (bool, tea.Cmd) {
	p := snap.Party[0]
	compact := m.width < 80 || m.height < 24
	switch code {
	case 'x', tea.KeyEscape:
		s.state = battleRoot
	case 'w', tea.KeyUp:
		if compact {
			s.moveCursor = s.stepMove(p, -1)
		} else {
			s.moveCursor = s.stepMoveGrid(p, 0, -1)
		}
	case 's', tea.KeyDown:
		if compact {
			s.moveCursor = s.stepMove(p, 1)
		} else {
			s.moveCursor = s.stepMoveGrid(p, 0, 1)
		}
	case 'a', tea.KeyLeft:
		if compact {
			s.moveCursor = s.stepMove(p, -1)
		} else {
			s.moveCursor = s.stepMoveGrid(p, -1, 0)
		}
	case 'd', tea.KeyRight:
		if compact {
			s.moveCursor = s.stepMove(p, 1)
		} else {
			s.moveCursor = s.stepMoveGrid(p, 1, 0)
		}
	case 'z', tea.KeyEnter, tea.KeySpace, 'e':
		if s.moveSlotUsable(p, s.moveCursor) && m.game.UseMove(s.moveCursor) {
			s.state = battleReport
		}
	}
	return false, nil
}

// stepMoveGrid moves by row or column in the 2x2 grid. When the adjacent cell
// is disabled it falls through to the next usable slot so a diagonal move with
// PP can never become unreachable.
func (s *battleScreen) stepMoveGrid(p game.PartySlot, dx, dy int) int {
	if !s.moveSlotUsable(p, s.moveCursor) {
		for i := range p.Moves {
			if s.moveSlotUsable(p, i) {
				return i
			}
		}
		return s.moveCursor
	}
	row, col := s.moveCursor/2, s.moveCursor%2
	if tr, tc := row+dy, col+dx; tr >= 0 && tr < 2 && tc >= 0 && tc < 2 {
		if target := tr*2 + tc; s.moveSlotUsable(p, target) {
			return target
		}
	}
	if dx+dy > 0 {
		for i := s.moveCursor + 1; i < len(p.Moves); i++ {
			if s.moveSlotUsable(p, i) {
				return i
			}
		}
		return s.moveCursor
	}
	for i := s.moveCursor - 1; i >= 0; i-- {
		if s.moveSlotUsable(p, i) {
			return i
		}
	}
	return s.moveCursor
}

func (s *battleScreen) stepMove(p game.PartySlot, delta int) int {
	if s.moveCursor >= 0 {
		for i := s.moveCursor + delta; i >= 0 && i < len(p.Moves); i += delta {
			if s.moveSlotUsable(p, i) {
				return i
			}
		}
		return s.moveCursor
	}
	start := 0
	if delta < 0 {
		start = len(p.Moves) - 1
	}
	for i := start; i >= 0 && i < len(p.Moves); i += delta {
		if s.moveSlotUsable(p, i) {
			return i
		}
	}
	return s.moveCursor
}

func (s *battleScreen) reportKey(m *Model, snap game.Snapshot, code rune) (bool, tea.Cmd) {
	switch code {
	case 'z', tea.KeyEnter, tea.KeySpace, 'e':
		if snap.Fighting() {
			s.state = battleRoot
			return false, nil
		}
		if snap.Message.ID != i18n.None {
			m.game.Confirm()
		}
		return true, nil
	}
	return false, nil
}
