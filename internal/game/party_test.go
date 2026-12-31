package game

import (
	"reflect"
	"testing"
)

func TestSnapshotIsComparableByValue(t *testing.T) {
	var check func(reflect.Type)
	check = func(typ reflect.Type) {
		switch typ.Kind() {
		case reflect.Struct:
			for field := range typ.Fields() {
				check(field.Type)
			}
		case reflect.Array:
			check(typ.Elem())
		case reflect.Pointer, reflect.UnsafePointer, reflect.Interface, reflect.Chan, reflect.Slice, reflect.Map, reflect.Func:
			t.Errorf("snapshot contains reference type %v", typ)
		}
	}
	check(reflect.TypeFor[Snapshot]())
	g := New(3)
	before := g.Snapshot
	if before != New(3).Snapshot {
		t.Fatal("same seed produced unequal snapshots")
	}
	g.Party[0].Moves[0].PP--
	if before == g.Snapshot {
		t.Fatal("changing PP did not distinguish the snapshots")
	}
}

func TestReorderParty(t *testing.T) {
	g := New(3)
	if len(g.Party) != 6 || g.PartyCount() != 3 || g.Party[0].Species != Star || g.Party[3] != (PartySlot{}) {
		t.Fatal(g.Party)
	}
	for _, slot := range g.Party {
		if !slot.Occupied {
			continue
		}
		if slot.HeldItem != 0 || slot.Level < 1 || slot.MaxHP < slot.HP || slot.HP < 1 || slot.EXPGrid() < 1 || slot.EXPGrid() > 64 || len(slot.Moves) != 4 || slot.Moves[0].ID == 0 {
			t.Fatal(slot)
		}
		for _, move := range slot.Moves {
			if move.ID == 0 {
				if move != (MoveSlot{}) {
					t.Fatal(move)
				}
			} else if move.PP != move.MaxPP || move.PP <= 0 || move.Power <= 0 || move.Type == 0 {
				t.Fatal(move)
			}
		}
	}
	g.Party[0].Moves[1].PP--
	g.Party[0].Status = StatusBrn
	before := g.Snapshot
	if g.Reorder(-1, 1) || g.Reorder(0, 6) || g.Reorder(0, 0) || g.Reorder(0, 3) || g.Snapshot != before {
		t.Fatal("invalid swap changed state")
	}
	if !g.Reorder(0, 1) || g.Party[0] != before.Party[1] || g.Party[1] != before.Party[0] {
		t.Fatal(g.Party)
	}
}
