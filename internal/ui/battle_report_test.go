package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func TestBattleReportResolutionOrder(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{80, 24}, {40, 14}} {
			t.Run(fmt.Sprintf("%s/%dx%d", lang, size[0], size[1]), func(t *testing.T) {
				checkTurnReports(t, lang, size[0], size[1])
			})
		}
	}
}

func checkTurnReports(t *testing.T, lang i18n.Locale, width, height int) {
	battle := func(t *testing.T) *Model {
		return battleModel(t, lang, width, height, "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
	}
	star, ray := lang.Text(i18n.Star), lang.Text(i18n.Ray)
	counter := lang.Format(i18n.BattleReportCounter, ray, 3)
	fainted := lang.Format(i18n.BattleFainted, star)
	poisonWin := lang.Format(i18n.BattlePoisonVictory, ray)

	t.Run("heal reserve", func(t *testing.T) {
		m := battle(t)
		m.game.Party[0].HP = 1
		rows := resolveReport(t, m, "dzzzsz", i18n.BattleFainted)
		if m.game.Party[0].HP != 20 || m.game.Party[1].HP != 0 || m.game.Bag.Count(game.ItemPotion) != 4 {
			t.Fatal("healed reserve did not replace the fainted lead")
		}
		requireReportText(t, rows[0], counter)
		requireReportText(t, rows[1], fainted)
	})
	t.Run("incoming ally faints", func(t *testing.T) {
		m := battle(t)
		m.game.Party[1].HP = 1
		rows := resolveReport(t, m, "szz", i18n.BattleFainted)
		requireReportText(t, rows[0], counter)
		requireReportText(t, rows[1], lang.Format(i18n.BattleFainted, lang.Text(i18n.Moth)))
	})
	t.Run("slower winning move", func(t *testing.T) {
		m := battle(t)
		m.game.Party[0].Status = game.StatusPar
		m.game.Battle.HP = 1
		rows := resolveReport(t, m, "zz", i18n.Victory)
		if m.game.Party[0].HP != 29 || m.game.Message.Hit != 6 {
			t.Fatalf("expected a wild attack before victory: %+v", m.game.Message)
		}
		requireReportText(t, rows[0], lang.Format(i18n.BattleReportFirstStrike, ray, 3))
		win := "You won!"
		if lang == i18n.ZH {
			win = "胜利！"
		}
		requireReportText(t, rows[1], win, star, "6")
	})
	t.Run("faint before poison victory", func(t *testing.T) {
		m := battle(t)
		m.game.Party[0].HP = 1
		m.game.Battle.Status, m.game.Battle.HP = game.StatusPsn, 1
		rows := resolveReport(t, m, "dzzzsz", i18n.BattlePoisonVictory)
		requireReportText(t, rows[0], fainted)
		requireReportText(t, rows[1], poisonWin)
	})
	t.Run("slower move before poison victory", func(t *testing.T) {
		m := battle(t)
		m.game.Party[0].Status = game.StatusPar
		m.game.Battle.Status, m.game.Battle.HP = game.StatusPsn, 7
		rows := resolveReport(t, m, "zz", i18n.BattlePoisonVictory)
		requireReportText(t, rows[0], lang.Format(i18n.BattleReportAttack, star, lang.Text(i18n.MoveBump), ray, 6))
		requireReportText(t, rows[1], poisonWin)
	})
	t.Run("same species both asleep", func(t *testing.T) {
		m := battle(t)
		m.game.Party[0].Species = game.Ray
		m.game.Battle.Status, m.game.Party[0].Status = game.StatusSlp, game.StatusSlp
		rows := resolveReport(t, m, "zz", i18n.BattleBlocked)
		requireReportText(t, rows[0], lang.Format(i18n.BattleBlocked, ray))
		requireReportText(t, rows[1], lang.Format(i18n.BattleReportWildBlocked, ray))
	})
	for _, lead := range []game.Species{game.Star, game.Ray} {
		t.Run("antidote before defeat/"+lang.Text(lead.NameID()), func(t *testing.T) {
			m := battle(t)
			m.game.Party[0].Species = lead
			m.game.Party[0].HP, m.game.Party[0].Status = 1, game.StatusPsn
			m.game.Party[1].HP, m.game.Party[2].HP = 0, 0
			rows := resolveReport(t, m, "dzsszzz", i18n.Defeat)
			if m.game.Message.Item != game.ItemAntidote || m.game.Fighting() {
				t.Fatalf("expected defeat after the antidote: %+v", m.game.Message)
			}
			lost, healer, place := "lost!", "Ahe", "red house"
			if lang == i18n.ZH {
				lost, healer, place = "落败", "阿禾", "红屋"
			}
			requireReportText(t, rows[0], counter)
			requireReportText(t, rows[1], lost, "1 HP", healer, place)
		})
	}
	t.Run("long attack with counter", func(t *testing.T) {
		m := battle(t)
		m.game.Party[0].Species = game.Ray
		m.game.Party[0].Moves = [4]game.MoveSlot{game.MoveFrost.Slot()}
		m.game.Battle.Status = game.StatusBrn
		rows := resolveReport(t, m, "zz", i18n.Exchange)
		requireReportText(t, rows[0], ray, lang.Text(i18n.MoveFrost), "5")
		requireReportText(t, rows[1], lang.Format(i18n.BattleReportCounter, ray, 2))
	})
}

func resolveReport(t *testing.T, m *Model, keys string, outcome i18n.ID) [2]string {
	t.Helper()
	for _, key := range keys {
		pressRune(m, key)
	}
	if m.game.Message.ID != outcome || m.battleScreen() == nil || m.battleScreen().state != battleReport {
		t.Fatalf("expected report %v after %q, got %+v", outcome, keys, m.game.Message)
	}
	plain := checkViewBounds(t, m, m.width, m.height)
	lines := strings.Split(plain, "\n")
	title := rowIndexContaining(t, lines, m.locale.Text(i18n.BattleReportTitle))
	return [2]string{lines[title+1], lines[title+2]}
}

func requireReportText(t *testing.T, row string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(row, part) || strings.Contains(row, "…") {
			t.Fatalf("report row %q should show %q without truncation", row, parts)
		}
	}
}
