package game

import (
	"bytes"
	"image"
	"os/exec"
	"testing"

	"github.com/kipyin/pokemaster/internal/i18n"
)

func TestTownWalkAndLabRoundTrip(t *testing.T) {
	g := New(1)
	g.Move(Up)
	outside := g.Pos
	if outside != image.Pt(17, 12) || g.Scene != Town {
		t.Fatal(g.Snapshot)
	}
	g.Move(Up)
	if g.Scene != Lab || g.Pos != image.Pt(7, 9) || g.Facing != Up {
		t.Fatal(g.Snapshot)
	}
	g.Move(Down)
	if g.Scene != Town || g.Pos != outside || g.Facing != Down {
		t.Fatal(g.Snapshot)
	}
}

func TestCollisionAndInteraction(t *testing.T) {
	for _, tc := range []struct {
		at       image.Point
		obstacle Tile
	}{
		{image.Pt(22, 12), Water}, {image.Pt(13, 11), Wall}, {image.Pt(11, 9), Tree},
		{image.Pt(9, 15), Fence}, {image.Pt(14, 12), NPC}, {image.Pt(18, 12), Sign},
	} {
		g := New(1)
		g.Pos = tc.at
		if g.Scene.Tile(g.Pos.Add(image.Pt(1, 0))) != tc.obstacle {
			t.Fatalf("missing %c", tc.obstacle)
		}
		g.Move(Right)
		if g.Pos != tc.at || g.Facing != Right {
			t.Fatal(g.Snapshot)
		}
		if tc.obstacle == NPC || tc.obstacle == Sign {
			g.Confirm()
			if g.Message.ID == i18n.None {
				t.Fatalf("silent %c", tc.obstacle)
			}
			g.Move(Down)
			if g.Pos != tc.at {
				t.Fatal("moved during dialogue")
			}
			g.Confirm()
			if g.Message.ID != i18n.None {
				t.Fatal("dialogue still open")
			}
		}
	}
}

func TestCrossBothBanks(t *testing.T) {
	g := New(1)
	for range 10 {
		g.Move(Right)
	}
	if g.Pos != image.Pt(27, 13) {
		t.Fatal(g.Snapshot)
	}
	g.Move(Up)
	g.Move(Left)
	if g.Pos != image.Pt(27, 12) || g.Ahead() != Water {
		t.Fatal(g.Snapshot)
	}
}

func TestLabHeals(t *testing.T) {
	g := New(1)
	g.Party[0].HP = 2
	g.Party[0].Moves[0].PP = 0
	g.Party[1].HP = 0
	g.Party[1].Status, g.Party[1].StatusTurns = StatusSlp, 1
	for range 6 {
		g.Move(Up)
	}
	g.Confirm()
	for _, p := range g.Party {
		if p.HP != p.MaxHP || p.Status != StatusNone || p.StatusTurns != 0 {
			t.Fatal(p)
		}
		for _, move := range p.Moves {
			if move.PP != move.MaxPP {
				t.Fatal(move)
			}
		}
	}
	if g.Message.ID != i18n.Healed || g.Pos != image.Pt(7, 6) {
		t.Fatal(g.Snapshot)
	}
}

func TestCameraClamps(t *testing.T) {
	g := New(1)
	if got := g.Camera(20, 10); got != image.Rect(7, 8, 27, 18) {
		t.Fatal(got)
	}
	g.Pos = image.Pt(1, 1)
	if got := g.Camera(20, 10); got != image.Rect(0, 0, 20, 10) {
		t.Fatal(got)
	}
	g.Pos = image.Pt(38, 28)
	if got := g.Camera(20, 10); got != image.Rect(20, 20, 40, 30) {
		t.Fatal(got)
	}
	g.Scene = Lab
	if got := g.Camera(500, 120); got != image.Rect(0, 0, 14, 12) {
		t.Fatal(got)
	}
}

func TestGameAndI18nUseOnlyStandardLibrary(t *testing.T) {
	// Naming both packages makes every other transitive import a dependency.
	const unexpected = `{{if and .DepOnly (not .Standard)}}{{.ImportPath}}{{end}}`
	out, err := exec.Command("go", "list", "-deps", "-f", unexpected, ".", "../i18n").CombinedOutput()
	if err != nil || len(bytes.TrimSpace(out)) != 0 {
		t.Fatalf("game dependencies: %s %v", out, err)
	}
}

func TestSeededEncounterAndReturn(t *testing.T) {
	for name, outcome := range map[string]i18n.ID{"escape": i18n.Escaped, "victory": i18n.Victory, "defeat": i18n.Defeat} {
		t.Run(name, func(t *testing.T) {
			g := New(3)
			for range 3 {
				g.Move(Down)
			}
			if !g.Fighting() || g.Battle.Wild != Ray || g.Battle.HP != 16 || g.Pos != image.Pt(17, 16) {
				t.Fatal(g.Snapshot)
			}
			if g.Message != (Message{ID: i18n.Encounter, Wild: Ray}) {
				t.Fatal(g.Snapshot)
			}
			before := g.Snapshot
			switch outcome {
			case i18n.Escaped:
				g.Run()
				if g.Party[0].HP != before.Party[0].HP {
					t.Fatal("lost HP on escape")
				}
			case i18n.Victory:
				g.Confirm()
				if !g.Fighting() || g.Party[0].HP >= before.Party[0].HP || g.Battle.HP >= before.Battle.HP {
					t.Fatal(g.Snapshot)
				}
				want := Message{ID: i18n.Exchange, Lead: Star, Move: MoveBump, Wild: Ray, Hit: before.Battle.HP - g.Battle.HP, Counter: before.Party[0].HP - g.Party[0].HP}
				if g.Message != want {
					t.Fatalf("combat report = %+v, want %+v", g.Message, want)
				}
				g.Confirm()
				if g.Message != (Message{ID: i18n.Victory, Lead: Star, Move: MoveBump, Wild: Ray, Hit: 9}) {
					t.Fatal(g.Message)
				}
			case i18n.Defeat:
				for i := range g.Party {
					g.Party[i].HP = 0
				}
				g.Party[0].HP = 1
				g.Confirm()
			}
			if g.Fighting() || g.Message.ID != outcome || g.Pos != before.Pos || g.Scene != before.Scene || g.Facing != before.Facing || g.Party[0].HP < 1 {
				t.Fatal(g.Snapshot)
			}
			g.Confirm()
			g.Move(Up)
			if g.Pos != image.Pt(17, 15) {
				t.Fatal("unable to resume walking")
			}
		})
	}
	g := New(1)
	for range 3 {
		g.Move(Down)
	}
	if g.Fighting() {
		t.Fatal("seed 1 should allow safe passage")
	}
}
