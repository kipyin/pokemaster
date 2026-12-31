package game

import (
	"testing"

	"github.com/kipyin/pokemaster/internal/i18n"
)

func encounterGame(t *testing.T) *Game {
	t.Helper()
	g := New(3)
	for range 3 {
		g.Move(Down)
	}
	if !g.Fighting() || g.Battle.Level <= 0 {
		t.Fatal("expected seeded encounter")
	}
	return g
}

func TestUseMoveSpendsOnlySelectedPP(t *testing.T) {
	g, control := encounterGame(t), encounterGame(t)
	for _, game := range []*Game{g, control} {
		game.Party[0].Moves[0].PP = 0
		game.Party[0].Moves[3] = MoveSlot{}
	}
	before := g.Snapshot
	if g.Party[0].Moves[0].Usable() || g.UseMove(0) || g.UseMove(-1) || g.UseMove(4) || g.UseMove(3) || g.Snapshot != before {
		t.Fatal("invalid selection consumed a turn")
	}
	if !g.UseMove(1) || !control.UseMove(1) || g.Snapshot != control.Snapshot {
		t.Fatal("invalid selection changed the random sequence")
	}
	want := before.Party[0].Moves
	want[1].PP--
	if g.Party[0].Moves != want || g.Battle.HP >= before.Battle.HP || g.Message.Move != want[1].ID {
		t.Fatal(g.Party[0], g.Message)
	}
	if !g.Run() || g.Message.ID != i18n.Escaped || g.Fighting() {
		t.Fatal("run did not end combat")
	}
	before = g.Snapshot
	if g.UseMove(1) || g.Run() || before != g.Snapshot {
		t.Fatal("accepted battle command outside combat")
	}
}

func TestVictoryAdvancesLevelProgress(t *testing.T) {
	g := encounterGame(t)
	p := &g.Party[0]
	p.EXP = p.NextEXP - 1
	level := p.Level
	g.Battle.HP = 1
	if !g.UseMove(0) || g.Fighting() || p.Level != level+1 || p.EXP <= 0 || p.EXP >= p.NextEXP {
		t.Fatal(*p)
	}
}

func TestBattleSwitchAndItemConsumeOneTurn(t *testing.T) {
	g := encounterGame(t)
	g.Party[2].HP = 0
	before := g.Snapshot
	if g.Switch(0) || g.Switch(2) || g.Switch(3) || g.Switch(-1) || g.Switch(6) || g.Reorder(0, 1) || g.Toss(ItemPotion, 1) ||
		g.UseItem(ItemEscapeRope, 0) || g.UseItem(ItemPotion, 0) || g.Snapshot != before {
		t.Fatal("illegal battle action changed state")
	}
	if !g.CanSwitch(1) || !g.Switch(1) || g.Party[1] != before.Party[0] || g.Message.ID != i18n.BattleSwitch || g.Message.Counter <= 0 {
		t.Fatal(g.Message)
	}
	want := before.Party[1]
	want.HP -= g.Message.Counter
	if g.Party[0] != want || g.Battle != before.Battle {
		t.Fatal("counterattack did not hit the incoming ally")
	}
	if !g.UseItem(ItemRevive, 2) || g.Party[2].HP != 14 || g.Bag.Count(ItemRevive) != 0 || g.Message.ID != i18n.BattleUsedItem || g.Message.Counter <= 0 || g.Party[0].HP != want.HP-g.Message.Counter {
		t.Fatal(g.Message, g.Party)
	}
	g.Run()
	if g.CanSwitch(1) || g.Switch(1) {
		t.Fatal("switched outside battle")
	}
}

func TestFaintedLeadReplacedAndRevived(t *testing.T) {
	g := encounterGame(t)
	g.Party[0].HP = 1
	reserve := g.Party[1]
	if !g.UseMove(0) || !g.Fighting() || g.Party[0] != reserve || g.Party[1].HP != 0 || g.Message.ID != i18n.BattleFainted {
		t.Fatal(g.Message, g.Party)
	}
	if !g.UseItem(ItemRevive, 1) || g.Party[1].HP != 16 || !g.CanSwitch(1) {
		t.Fatal(g.Party)
	}
}

func TestCaptureAndFailedThrow(t *testing.T) {
	for _, seed := range []int64{1, 3} {
		g := New(seed)
		g.Battle = Battle{Wild: Ray, Level: 8, MaxHP: 16, HP: 16}
		if seed == 3 {
			g.Battle.HP, g.Battle.Status = 2, StatusBrn
		}
		before := g.Snapshot
		if !g.UseItem(ItemPokeBall, -1) || g.Bag.Count(ItemPokeBall) != before.Bag.Count(ItemPokeBall)-1 {
			t.Fatal("throw did not spend one ball")
		}
		if seed == 1 {
			if g.Message.ID != i18n.BattleBrokeFree || !g.Fighting() || g.PartyCount() != 3 || g.Party[0].HP >= before.Party[0].HP {
				t.Fatal(g.Message, g.Party)
			}
		} else {
			p := g.Party[3]
			if g.Message.ID != i18n.BattleCaught || g.Fighting() || g.PartyCount() != 4 || g.Party[0] != before.Party[0] ||
				p.Species != Ray || p.Level != 8 || p.HP != 2 || p.MaxHP != 16 || p.Status != StatusBrn || !p.Moves[0].Usable() {
				t.Fatal(g.Message, p)
			}
		}
	}
}

func TestFullPartyRejectsCaptureWithoutRolling(t *testing.T) {
	g, control := encounterGame(t), encounterGame(t)
	for i := 3; i < 6; i++ {
		g.Party[i] = g.Party[0]
	}
	before := g.Snapshot
	if g.UseItem(ItemPokeBall, 0) || before != g.Snapshot {
		t.Fatal("threw a ball with no space")
	}
	g.Party = control.Party
	g.UseItem(ItemPokeBall, 0)
	control.UseItem(ItemPokeBall, 0)
	if g.Snapshot != control.Snapshot {
		t.Fatal("rejected throw changed random sequence")
	}
}

func statusBattle(seed int64, status Status) *Game {
	g := New(seed)
	g.Battle = Battle{Wild: Ray, Level: 10, HP: 80, MaxHP: 80}
	g.Party[0].Status = status
	return g
}

func TestStatusDamage(t *testing.T) {
	normal := statusBattle(3, StatusNone)
	normal.UseMove(0)
	poisoned := statusBattle(3, StatusPsn)
	poisoned.UseMove(0)
	if poisoned.Party[0].HP != normal.Party[0].HP-4 || poisoned.Battle != normal.Battle {
		t.Fatal("poison should drain one eighth of max HP")
	}
	burned := statusBattle(3, StatusBrn)
	burned.UseMove(0)
	if burned.Message.Hit != normal.Message.Hit/2 || burned.Party[0].HP != normal.Party[0].HP {
		t.Fatal("burn did not halve damage")
	}
	wild := statusBattle(3, StatusNone)
	wild.Battle.Status = StatusBrn
	wild.UseMove(0)
	if wild.Message.Counter != normal.Message.Counter/2 {
		t.Fatal("burn did not weaken the wild attack")
	}
	wild.Battle.Status, wild.Battle.HP = StatusPsn, 1
	if !wild.Switch(1) || wild.Fighting() || wild.Message.ID != i18n.BattlePoisonVictory {
		t.Fatal("wild poison did not resolve after a switch")
	}
}

func TestStatusSkipsAreSeededAndExpire(t *testing.T) {
	for _, status := range []Status{StatusSlp, StatusFrz} {
		g, replay := statusBattle(3, status), statusBattle(3, status)
		before := g.Snapshot
		for i := 0; i < 3 && g.Party[0].Status != StatusNone; i++ {
			if !g.UseMove(0) || !replay.UseMove(0) || g.Snapshot != replay.Snapshot || g.Party[0].Moves != before.Party[0].Moves || g.Battle.HP != before.Battle.HP || g.Message.Counter <= 0 || g.Message.Blocked != status {
				t.Fatalf("status %v turn %d: %+v", status, i, g.Message)
			}
		}
		if g.Party[0].Status != StatusNone || !g.UseMove(0) || g.Battle.HP >= before.Battle.HP {
			t.Fatalf("status %v did not expire", status)
		}
	}
	g := statusBattle(3, StatusNone)
	g.Battle.Status = StatusSlp
	if !g.UseMove(0) || g.Message.Counter != 0 || g.Party[0].HP != 32 {
		t.Fatal("sleeping opponent counterattacked")
	}
}

func TestParalysisCanBlockOrDelayMove(t *testing.T) {
	var acted, blocked bool
	for seed := int64(1); seed <= 16; seed++ {
		g, replay := statusBattle(seed, StatusPar), statusBattle(seed, StatusPar)
		g.UseMove(0)
		replay.UseMove(0)
		if g.Snapshot != replay.Snapshot || g.Message.Counter == 0 {
			t.Fatal("paralysis did not replay")
		}
		acted = acted || g.Message.Hit > 0
		blocked = blocked || g.Message.Blocked == StatusPar && g.Message.Hit == 0
	}
	if !acted || !blocked {
		t.Fatal("paralysis should sometimes prevent an attack")
	}
	g := statusBattle(3, StatusPar)
	g.Party[0].HP = 1
	g.Battle.HP = 1
	g.UseMove(0)
	if !g.Fighting() || g.Message.ID != i18n.BattleFainted || g.Battle.HP != 1 {
		t.Fatal("slower ally attacked before being knocked out")
	}
}

func TestMovesInflictStatus(t *testing.T) {
	for _, tc := range []struct {
		slot, move int
		status     Status
	}{{0, 1, StatusPar}, {0, 2, StatusFrz}, {0, 3, StatusBrn}, {2, 1, StatusSlp}, {2, 2, StatusPsn}} {
		g := New(3)
		if tc.slot != 0 {
			g.Reorder(0, tc.slot)
		}
		g.Battle = Battle{Wild: Ray, Level: 10, HP: 80, MaxHP: 80}
		if !g.UseMove(tc.move) || g.Battle.Status != tc.status {
			t.Errorf("%+v: got status %v", tc, g.Battle.Status)
		}
	}
}

func TestPoisonKnockoutCannotAwardExperienceOnDefeat(t *testing.T) {
	g := statusBattle(3, StatusPsn)
	g.Party[0].HP = 1
	g.Party[1].HP, g.Party[2].HP = 0, 0
	g.Battle.Status, g.Battle.HP = StatusPsn, 1
	exp := g.Party[0].EXP
	if !g.UseItem(ItemAntidote, 0) || g.Message.ID != i18n.Defeat || g.Party[0].EXP != exp || g.Fighting() {
		t.Fatal(g.Message, g.Party[0])
	}
}
