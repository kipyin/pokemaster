package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func fullPartyBudLead(t *testing.T, m *Model) {
	t.Helper()
	for i := 3; i < 6; i++ {
		m.game.Party[i] = m.game.Party[1]
	}
	m.game.Party[0] = m.game.Party[2]
}

func TestBattleCompactHUDKeepsLeadNameAndNumbers(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, wide := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/ambiguous=%v", lang, wide), func(t *testing.T) {
				m := battleModel(t, lang, 40, 14, "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
				m.terminal.AmbiguousWide = wide
				fullPartyBudLead(t, m)
				m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
				plain := checkViewBounds(t, m, 40, 14)
				name := m.locale.Text(game.Bud.NameID())
				level := m.locale.Format(i18n.BattleLevel, 10)
				hp := "22/28"
				status := "[" + m.locale.Text(game.StatusPsn.NameID(true)) + "]"
				indicator := m.layout().Symbols.Ball + "6"
				row := lineContaining(t, plain, level)
				for _, want := range []string{name, hp, status, indicator} {
					if !strings.Contains(plain, want) {
						t.Fatalf("compact HUD missing %q: %q", want, plain)
					}
				}
				if !strings.Contains(row, name) || !strings.Contains(row, status) || !strings.Contains(row, indicator) {
					t.Fatalf("lead row lost name, status, or party count: %q", row)
				}
				if strings.Contains(row, m.layout().Symbols.Ellipsis) {
					t.Fatalf("lead name was truncated at 40x14: %q", row)
				}
				before := m.game.Snapshot
				pressRune(m, 'l')
				if m.game.Snapshot != before {
					t.Fatal("language switch changed battle state")
				}
				plain = checkViewBounds(t, m, 40, 14)
				name = m.locale.Text(game.Bud.NameID())
				status = "[" + m.locale.Text(game.StatusPsn.NameID(true)) + "]"
				if !strings.Contains(plain, name) || !strings.Contains(plain, status) ||
					!strings.Contains(plain, level) || !strings.Contains(plain, hp) {
					t.Fatalf("language switch lost compact HUD values: %q", plain)
				}
			})
		}
	}
}

func TestBattleCompactMovesUseListKeysAndSkipZeroPP(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		t.Run(string(lang), func(t *testing.T) {
			m := battleModel(t, lang, 40, 14, "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
			pressRune(m, 'z')
			b := m.battleScreen()
			if b.state != battleMoves || b.moveCursor != 0 {
				t.Fatalf("moves did not open on the first usable slot: state=%v cursor=%d", b.state, b.moveCursor)
			}
			plain := checkViewBounds(t, m, 40, 14)
			if !strings.Contains(plain, "A/D") {
				t.Fatalf("compact hint should advertise A/D: %q", plain)
			}
			pressRune(m, 'd')
			if b.moveCursor != 1 {
				t.Fatalf("D should advance the compact move list: cursor %d", b.moveCursor)
			}
			pressRune(m, 'a')
			if b.moveCursor != 0 {
				t.Fatalf("A should move back in the compact list: cursor %d", b.moveCursor)
			}
			pressRune(m, tea.KeyRight)
			if b.moveCursor != 1 {
				t.Fatalf("Right should advance the compact move list: cursor %d", b.moveCursor)
			}
			pressRune(m, tea.KeyLeft)
			if b.moveCursor != 0 {
				t.Fatalf("Left should move back in the compact list: cursor %d", b.moveCursor)
			}
			pressRune(m, tea.KeyDown)
			if b.moveCursor != 1 {
				t.Fatalf("Down should advance the compact move list: cursor %d", b.moveCursor)
			}
			pressRune(m, tea.KeyUp)
			if b.moveCursor != 0 {
				t.Fatalf("Up should move back in the compact list: cursor %d", b.moveCursor)
			}

			m.game.Party[0].Moves[1].PP = 0
			pressRune(m, 'd')
			if b.moveCursor != 2 {
				t.Fatalf("compact D should skip a zero PP move: cursor %d", b.moveCursor)
			}
			pressRune(m, 'a')
			if b.moveCursor != 0 {
				t.Fatalf("compact A should skip a zero PP move: cursor %d", b.moveCursor)
			}
			bumpPP := m.game.Party[0].Moves[0].PP
			pressRune(m, 'd')
			pressRune(m, 'z')
			if b.state != battleReport || m.game.Party[0].Moves[2].PP != 9 || m.game.Party[0].Moves[0].PP != bumpPP {
				t.Fatalf("D then Z should use the selected second usable move: state=%v moves=%+v", b.state, m.game.Party[0].Moves)
			}
		})
	}
}

func TestBattleCompactMovesAllZeroPPUnselectable(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		t.Run(string(lang), func(t *testing.T) {
			m := battleModel(t, lang, 40, 14, "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
			for i := range m.game.Party[0].Moves {
				m.game.Party[0].Moves[i].PP = 0
			}
			pressRune(m, 'z')
			b := m.battleScreen()
			if b.moveCursor != -1 {
				t.Fatalf("all zero PP moves should start without a cursor: %d", b.moveCursor)
			}
			for _, key := range []rune{'d', 'a', 's', 'w', tea.KeyRight, tea.KeyLeft, tea.KeyDown, tea.KeyUp} {
				pressRune(m, key)
				if b.moveCursor != -1 {
					t.Fatalf("key %q selected a zero PP move: cursor %d", key, b.moveCursor)
				}
			}
			before := m.game.Snapshot
			pressRune(m, 'z')
			if m.game.Snapshot != before || b.state != battleMoves {
				t.Fatal("confirming a zero PP move changed the game")
			}
			plain := checkViewBounds(t, m, 40, 14)
			if strings.Contains(plain, m.layout().Symbols.Cursor) {
				t.Fatalf("zero PP list should not show a cursor: %q", plain)
			}
		})
	}
}

func TestBattleCompactMovesFrostRowKeepsPPTypeAndMore(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		t.Run(string(lang), func(t *testing.T) {
			m := battleModel(t, lang, 40, 14, "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
			pressRune(m, 'z')
			pressRune(m, 's')
			pressRune(m, 's')
			b := m.battleScreen()
			if b.state != battleMoves || b.moveCursor != 2 {
				t.Fatalf("S S should select Frost: state=%v cursor=%d", b.state, b.moveCursor)
			}
			checkFrostRow := func(stage string) string {
				t.Helper()
				plain := checkViewBounds(t, m, 40, 14)
				frost := m.locale.Text(game.MoveFrost.NameID())
				row := lineContaining(t, plain, frost)
				typeText := "[" + m.locale.Text(game.TypeIce.NameID()) + "]"
				pp := m.locale.Format(i18n.BattlePP, 10, 10)
				more := m.layout().Symbols.More + " " + m.locale.Format(i18n.BattleMoreMoves, 1)
				for _, want := range []string{frost, typeText, pp, more} {
					if !strings.Contains(row, want) {
						t.Fatalf("%s: Frost row missing %q: %q", stage, want, row)
					}
				}
				if strings.Contains(plain, m.locale.Text(game.MoveFlare.NameID())) {
					t.Fatalf("%s: compact moves should show at most three rows: %q", stage, plain)
				}
				for _, id := range []game.MoveID{game.MoveBump, game.MoveSpark} {
					line := lineContaining(t, plain, m.locale.Text(id.NameID()))
					if !strings.Contains(line, "["+m.locale.Text(id.Slot().Type.NameID())+"]") ||
						!strings.Contains(line, m.locale.Format(i18n.BattlePP, id.Slot().MaxPP, id.Slot().MaxPP)) {
						t.Fatalf("%s: row for %s lost type or PP: %q", stage, m.locale.Text(id.NameID()), line)
					}
				}
				return row
			}
			checkFrostRow("initial")

			pressRune(m, 'l')
			if b.state != battleMoves || b.moveCursor != 2 {
				t.Fatal("language switch changed compact move selection")
			}
			checkFrostRow("language switch")

			pressRune(m, 's')
			if b.moveCursor != 3 {
				t.Fatalf("S should reveal Flare: cursor %d", b.moveCursor)
			}
			plain := checkViewBounds(t, m, 40, 14)
			if !strings.Contains(plain, m.locale.Text(game.MoveFlare.NameID())) {
				t.Fatalf("scrolled compact list lost Flare: %q", plain)
			}
			if strings.Contains(plain, m.layout().Symbols.More) {
				t.Fatalf("last compact row should not keep a more marker: %q", plain)
			}
			flare := lineContaining(t, plain, m.locale.Text(game.MoveFlare.NameID()))
			if !strings.Contains(flare, m.locale.Format(i18n.BattlePP, 15, 15)) ||
				!strings.Contains(flare, "["+m.locale.Text(game.TypeFire.NameID())+"]") {
				t.Fatalf("Flare row lost PP or type: %q", flare)
			}
		})
	}
}
