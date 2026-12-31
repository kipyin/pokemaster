package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func battleBagItems(snap game.Snapshot) (items, slots int) {
	for _, slot := range snap.Bag[game.PocketItems] {
		if slot.Count > 0 && slot.ID.Info().InBattle {
			items += slot.Count
			slots++
		}
	}
	return items, slots
}

// assertBattleBar checks the shared 78x7 / 38x5 bottom bar, both HUD cards and
// that the battle arena stays clipped only where chrome covers it.
func assertBattleBar(t *testing.T, m *Model, width, height int, title string) string {
	t.Helper()
	plain := checkViewBounds(t, m, width, height)
	lines := strings.Split(plain, "\n")
	g := m.Frame().Glyphs()
	compact := width < 80 || height < 24
	panelW, panelH, enemyW, playerW := 78, 7, 34, 35
	if compact {
		panelW, panelH, enemyW, playerW = 38, 5, 22, 23
	}
	panelRow := height - panelH
	x0 := max(0, (width-panelW)/2)
	top := lines[panelRow]
	if got := boxWidth(t, top, g.TopLeft, g.TopRight); got != panelW {
		t.Fatalf("%dx%d bottom bar width = %d, want %d: %q", width, height, got, panelW, top)
	}
	if idx := strings.Index(top, g.TopLeft); idx < 0 || m.layout().StringWidth(top[:idx]) != x0 {
		t.Fatalf("%dx%d bottom bar column mismatch: %q", width, height, top)
	}
	if !strings.Contains(top, title) {
		t.Fatalf("%dx%d bottom bar title missing %q: %q", width, height, title, top)
	}
	wantBottom := g.BottomLeft + strings.Repeat(g.Horizontal, panelW-2) + g.BottomRight
	if !strings.Contains(lines[height-1], wantBottom) {
		t.Fatalf("%dx%d bottom bar border missing: %q", width, height, lines[height-1])
	}

	snap := m.game.Snapshot
	if got := boxWidth(t, lines[1], g.TopLeft, g.TopRight); got != enemyW {
		t.Fatalf("%dx%d enemy HUD width = %d, want %d: %q", width, height, got, enemyW, lines[1])
	}
	enemy := speciesName(m.locale, snap.Battle.Wild)
	enemyHP := fmt.Sprintf("%d/%d", snap.Battle.HP, snap.Battle.MaxHP)
	if row := rowIndexContaining(t, lines[:panelRow], enemy, m.locale.Format(i18n.BattleLevel, snap.Battle.Level)); !strings.Contains(lines[row+1], enemyHP) {
		t.Fatalf("%dx%d enemy HUD lost %s: %q", width, height, enemyHP, lines[row+1])
	}

	lead := snap.Party[0]
	playerRow := rowIndexContaining(t, lines[:panelRow], speciesName(m.locale, lead.Species), m.locale.Format(i18n.BattleLevel, lead.Level))
	if got := boxWidth(t, lines[playerRow-1], g.TopLeft, g.TopRight); got != playerW {
		t.Fatalf("%dx%d player HUD width = %d, want %d: %q", width, height, got, playerW, lines[playerRow-1])
	}
	if !strings.Contains(plain, fmt.Sprintf("%d/%d", lead.HP, lead.MaxHP)) {
		t.Fatalf("%dx%d player HUD lost HP numbers", width, height)
	}
	if playerRow-1 <= 1 {
		t.Fatalf("%dx%d player HUD overlaps enemy HUD", width, height)
	}
	return plain
}

func TestBattleBottomBarBagKeepsHUDsAcrossViewports(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{80, 24}, {40, 14}} {
			t.Run(fmt.Sprintf("%s/%dx%d", lang, size[0], size[1]), func(t *testing.T) {
				m := battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 16, MaxHP: 20, Level: 4})
				m.game.Party[0].HP = 28
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				pressRune(m, 'd')
				pressRune(m, 'z')
				if _, ok := m.topScreen().(*bagScreen); !ok {
					t.Fatal("battle bag did not open")
				}
				snap := m.game.Snapshot
				_, slots := battleBagItems(snap)
				title := lang.Text(i18n.MenuBagItems)
				if size[0] >= 80 && size[1] >= 24 {
					title = lang.Text(i18n.MenuStartBag) + " · " + title
				} else {
					title = lang.Format(i18n.MenuBagCompactStatus, title, 1, 5, slots, len(snap.Bag[game.PocketItems]))
				}
				plain := assertBattleBar(t, m, size[0], size[1], title)
				top := strings.Split(plain, "\n")[0]
				if size[0] >= 80 && size[1] >= 24 {
					if !strings.Contains(top, lang.Text(i18n.MenuBagBattleKeys)) {
						t.Fatalf("bag hint should show battle bag keys: %q", top)
					}
				} else if !strings.Contains(top, lang.Text(i18n.MenuBagKeysShort)) {
					t.Fatalf("compact bag hint should stay short: %q", top)
				}
				lineContaining(t, plain, m.layout().Symbols.Cursor+" "+lang.Text(i18n.ItemPotion))
				lineContaining(t, plain, lang.Format(i18n.MenuBagStack, 5))
				if size[0] < 80 || size[1] < 24 {
					lineContaining(t, plain, "▼ "+lang.Format(i18n.MenuBagMore, 2))
				}

				pressRune(m, 'z')
				popup := assertBattleBar(t, m, size[0], size[1], title)
				lineContaining(t, popup, m.layout().Symbols.Cursor+" "+lang.Text(i18n.MenuBagUse))
				lineContaining(t, popup, lang.Text(i18n.UICancel))
				if strings.Contains(popup, lang.Text(i18n.MenuBagToss)) {
					t.Fatal("battle bag popup offered Toss")
				}
				pressRune(m, 'x')

				pressRune(m, 'd')
				pressRune(m, 'd')
				ballSnap := m.game.Snapshot
				ballTitle := lang.Text(i18n.MenuBagBalls)
				if size[0] >= 80 && size[1] >= 24 {
					ballTitle = lang.Text(i18n.MenuStartBag) + " · " + ballTitle
				} else {
					ballTitle = lang.Format(i18n.MenuBagCompactStatus, ballTitle, 3, 5, 1, len(ballSnap.Bag[game.PocketBalls]))
				}
				ballView := assertBattleBar(t, m, size[0], size[1], ballTitle)
				lineContaining(t, ballView, lang.Text(i18n.ItemPokeBall))
				for range 3 {
					pressRune(m, 'x')
				}
				if m.topScreen() != m.battleScreen() || m.battleScreen().state != battleRoot || m.game.Snapshot != snap {
					t.Fatal("cancelling the battle bag consumed a turn or left the screen")
				}
			})
		}
	}
}

func TestBattleBottomBarItemUseAndSwitchKeepHUDs(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{80, 24}, {40, 14}} {
			t.Run(fmt.Sprintf("%s/%dx%d", lang, size[0], size[1]), func(t *testing.T) {
				m := battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 16, MaxHP: 20, Level: 4})
				m.game.Party[0].HP = 28
				m.game.Party[1].HP = 10
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				compact := size[0] < 80 || size[1] < 24

				// Bag -> actions -> Use opens the battle item target and keeps both HUDs.
				pressRune(m, 'd')
				pressRune(m, 'z')
				pressRune(m, 'z')
				pressRune(m, 'z')
				if _, ok := m.topScreen().(*partyScreen); !ok {
					t.Fatal("battle item use did not open party targeting")
				}
				partyTitle := lang.Text(i18n.MenuStartParty)
				plain := assertBattleBar(t, m, size[0], size[1], partyTitle)
				top := strings.Split(plain, "\n")[0]
				if compact && !strings.Contains(top, lang.Text(i18n.MenuPartyUseKeys)) {
					t.Fatalf("compact item targeting hint lost use keys: %q", top)
				}
				if !compact {
					if !strings.Contains(top, lang.Text(i18n.MenuPartyPick)) || !strings.Contains(plain, lang.Text(i18n.MenuPartyUseKeys)) {
						t.Fatalf("full item targeting lost pick or use keys: %q", plain)
					}
				}
				pressRune(m, 's')
				plain = assertBattleBar(t, m, size[0], size[1], partyTitle)
				moth := speciesName(lang, m.game.Party[1].Species)
				if compact {
					row := lineContaining(t, plain, m.layout().Symbols.Cursor+" "+moth)
					if !strings.Contains(row, lang.Format(i18n.MenuPartyChangeShort, "10", "20")) {
						t.Fatalf("compact item targeting lost inline HP preview: %q", row)
					}
				} else {
					want := lang.Format(i18n.MenuPartyUse, lang.Text(i18n.ItemPotion), moth) + "  " +
						lang.Text(i18n.MenuPartyHP) + " " + lang.Format(i18n.MenuPartyChange, "10", "20")
					lineContaining(t, plain, want)
					lineContaining(t, plain, lang.Text(i18n.MenuPartyUseKeys))
				}
				pressRune(m, 'z')
				b := m.battleScreen()
				if b == nil || m.topScreen() != b || b.state != battleReport || m.game.Message.ID != i18n.BattleUsedItem ||
					m.game.Party[1].HP != 20 || m.game.Bag.Count(game.ItemPotion) != 4 {
					t.Fatal("confirming the target did not use the item exactly once")
				}
				report := assertBattleBar(t, m, size[0], size[1], lang.Text(i18n.BattleReportTitle))
				used := lang.Format(i18n.BattleUsedItem, lang.Text(i18n.ItemPotion), moth)
				lineContaining(t, report, used)
				lineContaining(t, report, lang.Text(i18n.BattleContinue))
				pressRune(m, 'z')
				if b.state != battleRoot {
					t.Fatal("confirming the item report did not return to commands")
				}

				// The switch list is also a bottom bar; cancelling restores root without a turn.
				before := m.game.Snapshot
				pressRune(m, 'a')
				pressRune(m, 's')
				pressRune(m, 'z')
				if _, ok := m.topScreen().(*partyScreen); !ok {
					t.Fatal("battle switch did not open")
				}
				switchTitle := lang.Text(i18n.MenuStartParty) + " · " + lang.Text(i18n.MenuPartySwitch)
				plain = assertBattleBar(t, m, size[0], size[1], switchTitle)
				top = strings.Split(plain, "\n")[0]
				if compact {
					if !strings.Contains(top, lang.Text(i18n.MenuPartySwitchKeys)) {
						t.Fatalf("compact switch hint lost switch keys: %q", top)
					}
				} else if !strings.Contains(top, lang.Text(i18n.MenuPartyPick)) || !strings.Contains(plain, lang.Text(i18n.MenuPartySwitchKeys)) {
					t.Fatalf("full switch lost pick or switch keys: %q", plain)
				}
				pressRune(m, 'x')
				if m.topScreen() != b || b.state != battleRoot || m.game.Snapshot != before {
					t.Fatal("cancelling the switch consumed a turn")
				}
				pressRune(m, 'z')
				pressRune(m, 's')
				assertBattleBar(t, m, size[0], size[1], switchTitle)
				pressRune(m, 'z')
				if m.topScreen() != b || b.state != battleReport || m.game.Message.ID != i18n.BattleSwitch {
					t.Fatal("confirming the switch did not resolve one turn")
				}
				assertBattleBar(t, m, size[0], size[1], lang.Text(i18n.BattleReportTitle))
			})
		}
	}
}

func TestBattleBottomBarFeedback(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{40, 14}, {80, 24}} {
			t.Run(fmt.Sprintf("%s/%dx%d", lang, size[0], size[1]), func(t *testing.T) {
				checkBattleFeedback(t, lang, size[0], size[1])
			})
		}
	}
}

func checkBattleFeedback(t *testing.T, lang i18n.Locale, w, h int) {
	for _, tc := range []struct {
		keys    string
		species game.Species
		maxHP   int
		item    i18n.ID
	}{
		{"dzzzss", game.Bud, 28, i18n.ItemPotion},
		{"dzszzss", game.Ray, 20, i18n.ItemSuperPotion},
	} {
		t.Run("fainted target/"+tc.keys, func(t *testing.T) {
			m := seededEncounter(t, lang, w, h, "chars")
			m.game.Party[2] = game.PartySlot{Occupied: true, Species: tc.species, Level: 10, MaxHP: tc.maxHP}
			m.game.Party[3] = m.game.Party[1]
			before := m.game.Snapshot
			for _, key := range tc.keys {
				pressRune(m, key)
			}
			plain := assertBattleBar(t, m, w, h, lang.Text(i18n.MenuStartParty))
			rowIndexContaining(t, strings.Split(plain, "\n"), "▸ "+lang.Text(tc.species.NameID()),
				lang.Format(i18n.MenuPartyHealth, 0, tc.maxHP), lang.Text(i18n.StatusFainted))
			lineContaining(t, plain, lang.Text(tc.item))
			lineContaining(t, plain, lang.Text(i18n.MenuPartyNoEffect))
			if w == 40 {
				lineContaining(t, plain, "▼ "+lang.Format(i18n.MenuBagMore, 1))
			}
			pressRune(m, 'z')
			lineContaining(t, viewPlain(m), lang.Text(i18n.MenuPartyNoEffect))
			if m.game.Snapshot != before {
				t.Fatal("an ineffective potion changed the encounter")
			}
		})
	}
	t.Run("rejected throw", func(t *testing.T) {
		m := seededEncounter(t, lang, w, h, "chars")
		for i := 3; i < len(m.game.Party); i++ {
			m.game.Party[i] = m.game.Party[1]
		}
		before := m.game.Snapshot
		for _, key := range "dzddzz" {
			pressRune(m, key)
		}
		plain := assertBattleBar(t, m, w, h, lang.Text(i18n.MenuBagBalls))
		rowIndexContaining(t, strings.Split(plain, "\n"), "▸ "+lang.Text(i18n.ItemPokeBall), lang.Format(i18n.MenuBagStack, 5))
		panelHeight := 7
		if w == 40 {
			panelHeight = 5
		}
		rowIndexContaining(t, strings.Split(plain, "\n")[h-panelHeight:], lang.Text(i18n.MenuPartyNoEffect))
		pressRune(m, 'l')
		lineContaining(t, viewPlain(m), m.locale.Text(i18n.MenuPartyNoEffect))
		pressRune(m, 'z')
		popup := viewPlain(m)
		lineContaining(t, popup, "▸ "+m.locale.Text(i18n.MenuBagUse))
		if strings.Contains(popup, m.locale.Text(i18n.MenuPartyNoEffect)) {
			t.Fatal("rejection persisted into the next action")
		}
		pressRune(m, 'z')
		pressRune(m, 'a')
		if strings.Contains(viewPlain(m), m.locale.Text(i18n.MenuPartyNoEffect)) {
			t.Fatal("rejection persisted into another pocket")
		}
		pressRune(m, 'x')
		if m.game.Snapshot != before || m.topScreen() != m.battleScreen() || m.battleScreen().state != battleRoot {
			t.Fatal("a rejected throw spent a ball or turn, or blocked returning to commands")
		}
	})
	change, poison := i18n.MenuPartyChange, i18n.StatusPsn
	if w == 40 {
		change, poison = i18n.MenuPartyChangeShort, i18n.StatusPsnShort
	}
	heal := lang.Format(change, "16", "20")
	cure := lang.Format(change, "["+lang.Text(poison)+"]", lang.Text(i18n.MenuPartyHealthy))
	for _, tc := range []struct {
		keys   string
		item   game.ItemID
		target i18n.ID
		effect string
	}{
		{"dzzzs", game.ItemPotion, i18n.Moth, heal},
		{"dzszzs", game.ItemSuperPotion, i18n.Moth, heal},
		{"dzsszzss", game.ItemAntidote, i18n.Bud, cure},
	} {
		t.Run(tc.keys, func(t *testing.T) {
			m := seededEncounter(t, lang, w, h, "chars")
			before := m.game.Snapshot
			for _, key := range tc.keys {
				pressRune(m, key)
			}
			plain := assertBattleBar(t, m, w, h, lang.Text(i18n.MenuStartParty))
			lineContaining(t, plain, "▸ "+lang.Text(tc.target))
			lineContaining(t, plain, tc.effect)
			lineContaining(t, plain, lang.Text(tc.item.Info().Name))
			if tc.item == game.ItemPotion && strings.Contains(plain, lang.Text(i18n.ItemSuperPotion)) {
				t.Fatal("potion preview showed the wrong item")
			}
			if m.game.Snapshot != before {
				t.Fatal("preview changed the encounter")
			}
			pressRune(m, 'z')
			if m.game.Message.Item != tc.item || m.game.Message.Target.NameID() != tc.target || m.game.Bag.Count(tc.item) != before.Bag.Count(tc.item)-1 {
				t.Fatal("confirmation did not use the previewed item")
			}
		})
	}
	t.Run("no switch", func(t *testing.T) {
		m := seededEncounter(t, lang, w, h, "chars")
		m.game.Party[1].HP, m.game.Party[2].HP, m.game.Party[2].Status = 0, 0, game.StatusNone
		before := m.game.Snapshot
		pressRune(m, 's')
		pressRune(m, 'z')
		plain := assertBattleBar(t, m, w, h, lang.Text(i18n.MenuStartParty))
		lineContaining(t, plain, lang.Text(i18n.MenuPartyNoSwitch))
		lineContaining(t, plain, lang.Text(i18n.MenuPartyCancelKeys))
		pressRune(m, 'z')
		pressRune(m, 'x')
		if m.game.Snapshot != before || m.topScreen() != m.battleScreen() || m.battleScreen().state != battleRoot {
			t.Fatal("switching without an eligible ally changed the encounter")
		}
	})
}

func TestBattleBottomBarIntermediateViewports(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{41, 15}, {60, 20}, {80, 20}, {100, 30}} {
			m := battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 16, MaxHP: 20, Level: 4})
			m.game.Party[0].HP = 28
			m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			pressRune(m, 'd')
			pressRune(m, 'z')
			assertBattleBar(t, m, size[0], size[1], lang.Text(i18n.MenuBagItems))
			pressRune(m, 'x')
			pressRune(m, 'a')
			pressRune(m, 's')
			pressRune(m, 'z')
			title := lang.Text(i18n.MenuStartParty) + " · " + lang.Text(i18n.MenuPartySwitch)
			assertBattleBar(t, m, size[0], size[1], title)
			pressRune(m, 'x')
		}
	}
}
