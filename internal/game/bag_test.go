package game

import (
	"image"
	"testing"
)

func TestBagPocketsAndToss(t *testing.T) {
	g := New(3)
	if len(g.Bag) != 5 || [5]Pocket{PocketItems, PocketKey, PocketBalls, PocketMoves, PocketBerries} != [5]Pocket{0, 1, 2, 3, 4} {
		t.Fatal("unexpected pockets")
	}
	for pocket, slots := range g.Bag {
		for _, slot := range slots {
			if slot.Count == 0 && slot == (BagSlot{}) {
				continue
			}
			info := slot.ID.Info()
			if info.ID != slot.ID || slot.Count <= 0 || info.Pocket != Pocket(pocket) || slot.ID == 0 {
				t.Fatalf("slot %+v in pocket %d", slot, pocket)
			}
		}
	}
	key := ItemLabKey.Info()
	if !key.KeyItem || key.Tossable || g.Bag.Count(ItemLabKey) != 1 {
		t.Fatal(key)
	}
	n := g.Bag.Count(ItemPotion)
	before := g.Snapshot
	if n < 2 || g.Toss(ItemLabKey, 1) || g.Toss(ItemPotion, n+1) || g.Toss(ItemPotion, -1) || g.Toss(ItemPotion, 0) || g.Toss(255, 1) || before != g.Snapshot {
		t.Fatal("invalid toss changed inventory")
	}
	if !g.Toss(ItemPotion, n-1) || g.Bag.Count(ItemPotion) != 1 || g.Bag.Total() != before.Bag.Total()-n+1 || before == g.Snapshot {
		t.Fatal("partial toss failed")
	}
	if !g.Toss(ItemPotion, 1) || g.Bag.Count(ItemPotion) != 0 || g.Toss(ItemPotion, 1) {
		t.Fatal("toss did not empty the stack")
	}
}

func TestLabKeyOpensDoor(t *testing.T) {
	g := New(3)
	g.Move(Up)
	key := g.Bag[PocketKey]
	g.Bag[PocketKey] = [20]BagSlot{}
	g.Move(Up)
	if g.Scene != Town || g.Pos != image.Pt(17, 12) {
		t.Fatal("entered without a key")
	}
	g.Bag[PocketKey] = key
	g.Move(Up)
	if g.Scene != Lab || g.Bag.Count(ItemLabKey) != 1 {
		t.Fatal("lab key should unlock the door without being consumed")
	}
}

func TestPartyItemPreviewAndUse(t *testing.T) {
	for _, tc := range []struct {
		id         ItemID
		hp         int
		status     Status
		wantHP     int
		wantStatus Status
	}{
		{ItemPotion, 5, StatusPsn, 25, StatusPsn},
		{ItemPotion, 80, StatusNone, 81, StatusNone},
		{ItemSuperPotion, 2, StatusNone, 52, StatusNone},
		{ItemOranBerry, 9, StatusNone, 19, StatusNone},
		{ItemAntidote, 80, StatusPsn, 80, StatusNone},
		{ItemFullHeal, 5, StatusPsn, 5, StatusNone},
		{ItemFullHeal, 5, StatusPar, 5, StatusNone},
		{ItemFullHeal, 5, StatusSlp, 5, StatusNone},
		{ItemFullHeal, 5, StatusBrn, 5, StatusNone},
		{ItemFullHeal, 5, StatusFrz, 5, StatusNone},
		{ItemRevive, 0, StatusNone, 40, StatusNone},
	} {
		g := New(3)
		p := &g.Party[1]
		p.HP, p.MaxHP, p.Status = tc.hp, 81, tc.status
		if tc.status == StatusSlp {
			p.StatusTurns = 2
		}
		before := g.Snapshot
		preview, ok := g.PreviewItem(tc.id, 1)
		if !ok || before != g.Snapshot || preview.HP != tc.wantHP || preview.Status != tc.wantStatus || preview.StatusTurns != 0 {
			t.Fatalf("%+v: preview %+v, ok %t", tc, preview, ok)
		}
		if !g.UseItem(tc.id, 1) || *p != preview || g.Party[0] != before.Party[0] || g.Bag.Count(tc.id) != before.Bag.Count(tc.id)-1 {
			t.Fatalf("%+v: committed %+v", tc, *p)
		}
	}
}

func TestIneffectiveItemLeavesSnapshotUntouched(t *testing.T) {
	g := New(3)
	g.Party[1].Status = StatusBrn
	g.Party[2].HP = 0
	if !g.Toss(ItemSuperPotion, g.Bag.Count(ItemSuperPotion)) {
		t.Fatal("could not empty stack")
	}
	for _, tc := range []struct {
		id     ItemID
		target int
	}{
		{ItemPotion, 0}, {ItemFullHeal, 0}, {ItemRevive, 0}, {ItemAntidote, 1},
		{ItemSuperPotion, 1}, {ItemPotion, 2}, {ItemFullHeal, 2}, {ItemRevive, 3},
		{ItemPotion, -1}, {ItemPotion, 6}, {ItemPokeBall, 0}, {ItemLabKey, 0}, {0, 1}, {255, 1},
	} {
		before := g.Snapshot
		if _, ok := g.PreviewItem(tc.id, tc.target); ok || g.UseItem(tc.id, tc.target) || before != g.Snapshot {
			t.Errorf("accepted ineffective item %+v", tc)
		}
	}
}

func TestEscapeRopeReturnsToTownExit(t *testing.T) {
	g := New(3)
	g.Move(Up)
	exit := g.Pos
	g.Move(Up)
	left := g.Bag.Count(ItemEscapeRope)
	if !g.UseItem(ItemEscapeRope, -1) || g.Scene != Town || g.Pos != exit || g.Facing != Down || g.Bag.Count(ItemEscapeRope) != left-1 {
		t.Fatal("rope did not return to the lab exit")
	}
	before := g.Snapshot
	if g.UseItem(ItemEscapeRope, -1) || before != g.Snapshot {
		t.Fatal("used rope at destination")
	}
	g.Move(Down)
	if !g.UseItem(ItemEscapeRope, -1) || g.Pos != exit || g.Bag.Count(ItemEscapeRope) != 0 {
		t.Fatal("rope did not return from town")
	}
}
