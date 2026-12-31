package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func seededEncounter(t *testing.T, lang i18n.Locale, width, height int, mode string) *Model {
	t.Helper()
	m := newMenuModel(t, lang, width, height, mode)
	now := time.Unix(0, 0)
	m.now = func() time.Time { return now }
	for range 3 {
		now = now.Add(time.Second)
		pressRune(m, 's')
	}
	if !m.game.Fighting() || m.battleScreen() == nil {
		t.Fatal("seeded encounter did not start")
	}
	return m
}

func TestBattleMovesGridNavigationAndReachability(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{80, 24}, {40, 14}} {
			t.Run(fmt.Sprintf("%s/%dx%d", lang, size[0], size[1]), func(t *testing.T) {
				m := battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
				pressRune(m, 'z')
				b := m.battleScreen()
				if b.state != battleMoves || b.moveCursor != 0 {
					t.Fatalf("moves did not open on the first usable slot: state=%v cursor=%d", b.state, b.moveCursor)
				}
				plain := checkViewBounds(t, m, size[0], size[1])
				names := []game.MoveID{game.MoveBump, game.MoveSpark, game.MoveFrost, game.MoveFlare}
				if size[0] < 80 {
					names = names[:3]
				}
				for _, name := range names {
					if !strings.Contains(plain, m.locale.Text(name.NameID())) {
						t.Fatalf("moves view missing %q", m.locale.Text(name.NameID()))
					}
				}
				if size[0] >= 80 {
					row0 := lineContaining(t, plain, m.locale.Text(game.MoveBump.NameID()))
					if !strings.Contains(row0, m.locale.Text(game.MoveSpark.NameID())) {
						t.Fatal("80x24 moves are not laid out as a 2x2 grid")
					}
					if !strings.Contains(row0, "["+m.locale.Text(game.TypeNormal.NameID())+"]") ||
						!strings.Contains(row0, m.locale.Format(i18n.BattlePP, 35, 35)) {
						t.Fatalf("move cell missing type or PP: %q", row0)
					}
					pressRune(m, 'd')
					if b.moveCursor != 1 {
						t.Fatalf("D should move to the right column: cursor %d", b.moveCursor)
					}
					pressRune(m, 's')
					if b.moveCursor != 3 {
						t.Fatalf("S should move down the same column: cursor %d", b.moveCursor)
					}
					pressRune(m, tea.KeyLeft)
					if b.moveCursor != 2 {
						t.Fatalf("Left should move to the left column: cursor %d", b.moveCursor)
					}
					pressRune(m, tea.KeyUp)
					if b.moveCursor != 0 {
						t.Fatalf("Up should move up the same column: cursor %d", b.moveCursor)
					}
				} else {
					if !strings.Contains(plain, m.layout().Symbols.More+" "+m.locale.Format(i18n.BattleMoreMoves, 1)) {
						t.Fatal("compact moves should mark the hidden fourth move")
					}
				}
			})
		}
	}
}

func TestBattleMovesGridReachesDiagonalAndKeepsSelection(t *testing.T) {
	m := battleModel(t, i18n.EN, 80, 24, "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
	m.game.Party[0].Moves[1].PP = 0
	m.game.Party[0].Moves[2].PP = 0
	pressRune(m, 'z')
	b := m.battleScreen()
	if b.moveCursor != 0 {
		t.Fatalf("first usable move cursor = %d, want 0", b.moveCursor)
	}
	pressRune(m, 'd')
	if b.moveCursor != 3 {
		t.Fatalf("diagonal move with PP must stay reachable: cursor %d", b.moveCursor)
	}
	pressRune(m, 'w')
	if b.moveCursor != 0 {
		t.Fatalf("up should return to the reachable diagonal: cursor %d", b.moveCursor)
	}
	pressRune(m, 'd')
	for _, key := range []rune{'l', '2', '3', '1'} {
		pressRune(m, key)
		if b.moveCursor != 3 || b.state != battleMoves {
			t.Fatal("hot switch changed move selection")
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	if b.moveCursor != 3 || b.state != battleMoves {
		t.Fatal("resize changed move selection")
	}
	plain := checkViewBounds(t, m, 40, 14)
	if !strings.Contains(plain, m.locale.Text(game.MoveFlare.NameID())) || strings.Contains(plain, m.layout().Symbols.More) {
		t.Fatal("compact moves should keep the selected last move visible without a hidden marker")
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	checkViewBounds(t, m, 80, 24)
	if b.moveCursor != 3 {
		t.Fatal("restoring the viewport lost move selection")
	}
}

func endedReportHasNoStaleHUD(t *testing.T, m *Model, width, height int) string {
	t.Helper()
	plain := checkViewBounds(t, m, width, height)
	for _, bad := range []string{"Lv.0", "0/0"} {
		if strings.Contains(plain, bad) {
			t.Fatalf("ended report shows stale enemy HUD %q: %q", bad, plain)
		}
	}
	if !strings.Contains(plain, m.locale.Text(i18n.BattleReportTitle)) {
		t.Fatal("ended report lost its panel title")
	}
	return plain
}

func assertWrappedReport(t *testing.T, m *Model, plain, expected string, width int) {
	t.Helper()
	for _, line := range m.layout().Wrap(expected, width) {
		if !strings.Contains(plain, line) {
			t.Fatalf("ended report lost %q from %q: %q", line, expected, plain)
		}
	}
}

func TestBattleEndedReportOmitsStaleEnemyHUD(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{80, 24}, {40, 14}} {
			t.Run(fmt.Sprintf("%s/%dx%d", lang, size[0], size[1]), func(t *testing.T) {
				m := seededEncounter(t, lang, size[0], size[1], "chars")
				pressRune(m, 's')
				pressRune(m, 'd')
				pressRune(m, 'z')
				b := m.battleScreen()
				if b == nil || b.state != battleReport || m.game.Fighting() || m.game.Message.ID != i18n.Escaped {
					t.Fatal("run did not enter the ended report")
				}
				plain := endedReportHasNoStaleHUD(t, m, size[0], size[1])
				reportWidth := 74
				if size[0] < 80 {
					reportWidth = 34
				}
				assertWrappedReport(t, m, plain, m.locale.Text(i18n.Escaped), reportWidth)
				if !strings.Contains(plain, m.locale.Format(i18n.BattleLevel, m.game.Party[0].Level)) {
					t.Fatal("player HUD disappeared from the ended report")
				}
				pressRune(m, 'z')
				if m.battleScreen() != nil || m.game.Message.ID != i18n.None || m.game.Fighting() {
					t.Fatal("confirming the run report did not return to the map")
				}

				m = battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 1, MaxHP: 20, Level: 4})
				pressRune(m, 'z')
				pressRune(m, 'z')
				if m.battleScreen() == nil || m.battleScreen().state != battleReport || m.game.Fighting() || m.game.Message.ID != i18n.Victory {
					t.Fatal("knockout did not enter the ended report")
				}
				plain = endedReportHasNoStaleHUD(t, m, size[0], size[1])
				msg := m.game.Snapshot.Message
				assertWrappedReport(t, m, plain, m.locale.Format(i18n.Victory, m0Name(lang, msg.Lead), msg.Hit, m0Name(lang, msg.Wild)), reportWidth)

				m = battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 1, MaxHP: 20, Level: 4, Status: game.StatusPar})
				if !m.game.UseItem(game.ItemPokeBall, 0) {
					t.Fatal("capture setup failed")
				}
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				if m.battleScreen() == nil || m.battleScreen().state != battleReport || m.game.Fighting() || m.game.Message.ID != i18n.BattleCaught {
					t.Fatal("capture did not enter the ended report")
				}
				plain = endedReportHasNoStaleHUD(t, m, size[0], size[1])
				msg = m.game.Snapshot.Message
				assertWrappedReport(t, m, plain, m.locale.Format(i18n.BattleCaught, m0Name(lang, msg.Wild)), reportWidth)

				m = battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
				m.game.Party[0].HP = 1
				m.game.Party[0].Status = game.StatusPsn
				m.game.Party[1].HP = 0
				m.game.Party[2].HP = 0
				pressRune(m, 'z')
				pressRune(m, 'z')
				if m.battleScreen() == nil || m.battleScreen().state != battleReport || m.game.Fighting() || m.game.Message.ID != i18n.Defeat {
					t.Fatal("defeat did not enter the ended report")
				}
				plain = endedReportHasNoStaleHUD(t, m, size[0], size[1])
				msg = m.game.Snapshot.Message
				assertWrappedReport(t, m, plain, m.locale.Format(i18n.Defeat, m0Name(lang, msg.Lead)), reportWidth)
			})
		}
	}
}

func TestBattleEndedReportKeepsKittyCache(t *testing.T) {
	m := New(3, "kitty", terminal(t, "ghostty"), i18n.EN)
	now := time.Unix(0, 0)
	m.now = func() time.Time { return now }
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	for range 3 {
		now = now.Add(time.Second)
		pressRune(m, 's')
	}
	if !m.game.Fighting() {
		t.Fatal("seeded encounter did not start")
	}
	battleKey := battleImageKey(t, m)
	pressRune(m, 's')
	pressRune(m, 'd')
	pressRune(m, 'z')
	if m.battleScreen() == nil || m.battleScreen().state != battleReport || m.game.Fighting() {
		t.Fatal("run did not enter the ended report")
	}
	endedKey := battleImageKey(t, m)
	if endedKey == battleKey {
		t.Fatal("ended report kept the stale battle arena image key")
	}
	if strings.Contains(viewPlain(m), "Lv.0") {
		t.Fatal("ended report rendered a stale enemy HUD")
	}
	pressRune(m, 'z')
	if m.battleScreen() != nil || m.game.Message.ID != i18n.None {
		t.Fatal("confirming the ended report did not return to the map")
	}
	if battleImageKey(t, m) == battleKey {
		t.Fatal("returning from the ended report reused the stale battle arena image key")
	}
}

func TestBattleReportFollowUpEvents(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{80, 24}, {40, 14}} {
			t.Run(fmt.Sprintf("%s/%dx%d", lang, size[0], size[1]), func(t *testing.T) {
				star := m0Name(lang, game.Star)
				ray := m0Name(lang, game.Ray)
				bump := lang.Text(game.MoveBump.NameID())

				m := battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
				m.game.Party[0].Status = game.StatusSlp
				pressRune(m, 'z')
				pressRune(m, 'z')
				msg := m.game.Snapshot.Message
				if msg.ID != i18n.BattleBlocked || msg.Blocked != game.StatusSlp || msg.Counter <= 0 {
					t.Fatalf("expected a blocked move with a counterattack, got %+v", msg)
				}
				plain := checkViewBounds(t, m, size[0], size[1])
				blocked := lang.Format(i18n.BattleBlocked, star)
				counter := lang.Format(i18n.BattleReportCounter, ray, msg.Counter)
				if !strings.Contains(plain, blocked) || !strings.Contains(plain, counter) || strings.Count(plain, blocked) != 1 {
					t.Fatalf("blocked report missing status block or counter: %q", plain)
				}

				m = battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
				m.game.Party[0].HP = 1
				m.game.Party[0].Status = game.StatusPsn
				pressRune(m, 'z')
				pressRune(m, 'z')
				msg = m.game.Snapshot.Message
				if msg.ID != i18n.BattleFainted || msg.Counter <= 0 {
					t.Fatalf("expected a fainted lead after a counterattack, got %+v", msg)
				}
				plain = checkViewBounds(t, m, size[0], size[1])
				counter = lang.Format(i18n.BattleReportCounter, ray, msg.Counter)
				fainted := lang.Format(i18n.BattleFainted, star)
				if !strings.Contains(plain, counter) || !strings.Contains(plain, fainted) || strings.Count(plain, fainted) != 1 {
					t.Fatalf("fainted report missing counter or faint line: %q", plain)
				}

				m = battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
				m.game.Battle.Status = game.StatusSlp
				if !m.game.Switch(1) {
					t.Fatal("switch failed")
				}
				m.battleScreen().state = battleReport
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				msg = m.game.Snapshot.Message
				if msg.ID != i18n.BattleSwitch || msg.WildBlocked != game.StatusSlp || msg.Counter != 0 {
					t.Fatalf("expected a switch with a blocked wild attack, got %+v", msg)
				}
				plain = checkViewBounds(t, m, size[0], size[1])
				switched := lang.Format(i18n.BattleSwitch, m0Name(lang, game.Moth))
				wildBlocked := lang.Format(i18n.BattleBlocked, ray)
				if !strings.Contains(plain, switched) || !strings.Contains(plain, wildBlocked) || strings.Count(plain, wildBlocked) != 1 {
					t.Fatalf("switch report missing blocked wild follow-up: %q", plain)
				}

				m = battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
				m.game.Battle.Status = game.StatusSlp
				pressRune(m, 'z')
				pressRune(m, 'z')
				msg = m.game.Snapshot.Message
				if msg.ID != i18n.BattleWildBlocked || msg.Hit <= 0 || msg.WildBlocked != game.StatusSlp || msg.Counter != 0 {
					t.Fatalf("expected a wild-blocked exchange, got %+v", msg)
				}
				plain = checkViewBounds(t, m, size[0], size[1])
				attack := lang.Format(i18n.BattleReportAttack, star, bump, ray, msg.Hit)
				wildBlocked = lang.Format(i18n.BattleBlocked, ray)
				if !strings.Contains(plain, attack) || !strings.Contains(plain, wildBlocked) || strings.Count(plain, wildBlocked) != 1 {
					t.Fatalf("wild-blocked report split lines are incomplete: %q", plain)
				}

				m = battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
				if !m.game.UseItem(game.ItemPotion, 1) {
					t.Fatal("battle item use failed")
				}
				m.battleScreen().state = battleReport
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				msg = m.game.Snapshot.Message
				if msg.ID != i18n.BattleUsedItem || msg.Counter <= 0 {
					t.Fatalf("expected an item use with a counterattack, got %+v", msg)
				}
				plain = checkViewBounds(t, m, size[0], size[1])
				used := lang.Format(i18n.BattleUsedItem, lang.Text(i18n.ItemPotion), m0Name(lang, game.Moth))
				counter = lang.Format(i18n.BattleReportCounter, ray, msg.Counter)
				if !strings.Contains(plain, used) || !strings.Contains(plain, counter) {
					t.Fatalf("item report missing use or counter line: %q", plain)
				}

				m = battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
				m.game.Message = game.Message{ID: i18n.BattleBrokeFree, Lead: game.Star, Wild: game.Ray, Item: game.ItemPokeBall, WildBlocked: game.StatusSlp}
				m.battleScreen().state = battleReport
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				plain = checkViewBounds(t, m, size[0], size[1])
				broke := lang.Format(i18n.BattleBrokeFree, ray)
				wildBlocked = lang.Format(i18n.BattleBlocked, ray)
				if !strings.Contains(plain, broke) || !strings.Contains(plain, wildBlocked) {
					t.Fatalf("break-free report missing blocked wild follow-up: %q", plain)
				}

				m = battleModel(t, lang, size[0], size[1], "chars", game.Battle{Wild: game.Bud, HP: 20, MaxHP: 20, Level: 4})
				m.game.Message = game.Message{ID: i18n.BattleBlocked, Lead: game.Bud, Wild: game.Bud, Move: game.MoveSpore, Blocked: game.StatusPar, WildBlocked: game.StatusPar}
				m.battleScreen().state = battleReport
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				plain = checkViewBounds(t, m, size[0], size[1])
				budBlocked := lang.Format(i18n.BattleBlocked, m0Name(lang, game.Bud))
				if strings.Count(plain, budBlocked) != 1 {
					t.Fatalf("identical blocked lines should not repeat: %q", plain)
				}
			})
		}
	}
}

func m0Name(lang i18n.Locale, species game.Species) string {
	return lang.Text(species.NameID())
}

func TestBattleCompactEscapeReportIsComplete(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		t.Run(string(lang), func(t *testing.T) {
			m := seededEncounter(t, lang, 40, 14, "chars")
			pressRune(m, 's')
			pressRune(m, 'd')
			pressRune(m, 'z')
			if m.battleScreen() == nil || m.battleScreen().state != battleReport || m.game.Message.ID != i18n.Escaped {
				t.Fatal("run did not enter the escape report")
			}
			plain := checkViewBounds(t, m, 40, 14)
			escaped := m.locale.Text(i18n.Escaped)
			wrapped := m.layout().Wrap(escaped, 34)
			for _, line := range wrapped {
				if !strings.Contains(plain, line) {
					t.Fatalf("compact escape report lost %q from %q: %q", line, escaped, plain)
				}
			}
			if strings.Contains(plain, m.layout().Symbols.Ellipsis) {
				t.Fatalf("compact escape report should not truncate: %q", plain)
			}
		})
	}
}
