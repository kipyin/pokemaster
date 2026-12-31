package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func TestCompactBattlePartyPagination(t *testing.T) {
	const empty = -1
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		// The bottom bar shows three rows. Switch lists the five reserves; item
		// targeting lists all six members, so its initial hidden count is larger.
		for _, tc := range []struct {
			name                     string
			extraHP                  []int
			switchHidden, itemHidden []int
			itemMore                 int
		}{
			{"starter", nil, nil, nil, 0},
			{"five", []int{13, 14}, []int{14}, []int{14}, 2},
			{"full", []int{13, 14, 15}, []int{14, 15}, []int{14, 15}, 3},
			{"visible gap", []int{empty, 14, 15}, []int{14, 15}, []int{14, 15}, 2},
			{"hidden gap", []int{13, empty, 15}, []int{15}, []int{15}, 2},
			{"fainted", []int{13, 0, 15}, []int{15}, []int{0, 15}, 3},
			{"fainted last", []int{13, 14, 0}, []int{14}, []int{14, 0}, 3},
		} {
			run := func(open, toBud string, initialMore int, hiddenHP []int) {
				t.Run(string(lang)+"/"+tc.name+"/"+open, func(t *testing.T) {
					m := seededEncounter(t, lang, 40, 14, "chars")
					for i, hp := range tc.extraHP {
						if hp != empty {
							m.game.Party[3+i] = m.game.Party[1]
							m.game.Party[3+i].HP = hp
						}
					}
					for _, key := range open {
						pressRune(m, key)
					}
					checkBattlePartyPage(t, m, initialMore)
					for _, key := range toBud {
						pressRune(m, key)
					}
					lineContaining(t, viewPlain(m), "▸ "+lang.Text(i18n.Bud))
					if len(tc.extraHP) > 0 && tc.extraHP[0] != empty {
						pressRune(m, 's')
					}
					for i, hp := range hiddenHP {
						pressRune(m, 's')
						plain := checkBattlePartyPage(t, m, len(hiddenHP)-i-1)
						rowIndexContaining(t, strings.Split(plain, "\n"), "▸ ", lang.Format(i18n.MenuPartyHealth, hp, 20))
					}
					last := checkBattlePartyPage(t, m, 0)
					pressRune(m, 's')
					if viewPlain(m) != last {
						t.Fatal("selection moved past the last reachable member")
					}
				})
			}
			run("sz", "s", len(tc.switchHidden), tc.switchHidden)
			run("dzzz", "ss", tc.itemMore, tc.itemHidden)
		}
	}
}

func checkBattlePartyPage(t *testing.T, m *Model, more int) string {
	t.Helper()
	plain := checkViewBounds(t, m, 40, 14)
	if more > 0 {
		lineContaining(t, plain, "▼ "+m.locale.Format(i18n.MenuBagMore, more))
	} else if strings.Contains(plain, "▼") {
		t.Errorf("unexpected page marker\n%s", plain)
	}
	return plain
}

func TestBattlePartyScrollAndResolve(t *testing.T) {
	compact := tea.WindowSizeMsg{Width: 40, Height: 14}
	full := tea.WindowSizeMsg{Width: 80, Height: 24}
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, useItem := range []bool{false, true} {
			m := seededEncounter(t, lang, 40, 14, "chars")
			control := seededEncounter(t, lang, 40, 14, "chars")
			for i := 1; i < len(m.game.Party); i++ {
				m.game.Party[i] = m.game.Party[1]
				m.game.Party[i].HP = 10 + i
			}
			control.game.Party = m.game.Party
			before := m.game.Snapshot
			open := "z"
			if useItem {
				pressRune(m, 'd')
				open = "zzz"
			} else {
				pressRune(m, 's')
			}
			for _, key := range open {
				pressRune(m, key)
			}
			plain := checkViewBounds(t, m, 40, 14)
			initialMore := 2
			if useItem {
				initialMore = 3
			}
			lineContaining(t, plain, "▼ "+lang.Format(i18n.MenuBagMore, initialMore))
			if useItem {
				lineContaining(t, plain, "▸ "+lang.Text(i18n.Star))
			}
			for i := 1; i <= 5; i++ {
				if i > 1 || useItem {
					pressRune(m, 's')
				}
				plain = checkViewBounds(t, m, 40, 14)
				// Three bar rows are visible; item targeting can keep the lead's
				// 32/32 in the window while the cursor is still on a reserve.
				want := 3
				if useItem && i <= 2 {
					want = 2
				}
				if strings.Count(plain, "/20") != want {
					t.Fatalf("%s useItem=%t: expected %d rows with /20\n%s", lang, useItem, want, plain)
				}
				rowIndexContaining(t, strings.Split(plain, "\n"), "▸ "+lang.Text(i18n.Moth), lang.Format(i18n.MenuPartyHealth, 10+i, 20))
			}
			for _, size := range []tea.WindowSizeMsg{full, compact} {
				m.Update(size)
				pressRune(m, 'l')
				plain = checkViewBounds(t, m, size.Width, size.Height)
				rowIndexContaining(t, strings.Split(plain, "\n"), "▸ "+m.locale.Text(i18n.Moth), "15/20")
				if size == full && strings.Count(plain, "/20") != 5 {
					t.Fatal("full party hid reserves")
				}
			}
			pressRune(m, 'x')
			if useItem {
				lineContaining(t, viewPlain(m), "▸ "+lang.Text(i18n.ItemPotion))
				pressRune(m, 'x')
			}
			if m.game.Snapshot != before || m.topScreen() != m.battleScreen() || m.battleScreen().state != battleRoot {
				t.Fatal("cancelling a scrolled selection changed the encounter")
			}
			for _, key := range open {
				pressRune(m, key)
			}
			if useItem {
				pressRune(m, 's')
				control.game.UseItem(game.ItemPotion, 5)
			} else {
				control.game.Switch(5)
			}
			for range 4 {
				pressRune(m, 's')
			}
			pressRune(m, 'z')
			if m.game.Snapshot != control.game.Snapshot || m.topScreen() != m.battleScreen() || m.battleScreen().state != battleReport {
				t.Fatal("confirming the last reserve did not resolve exactly one turn")
			}
		}
	}
}
