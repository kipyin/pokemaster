package game

import (
	"bytes"
	"image"
	"os/exec"
	"strings"
	"testing"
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
			if g.Message == "" {
				t.Fatalf("silent %c", tc.obstacle)
			}
			g.Move(Down)
			if g.Pos != tc.at {
				t.Fatal("moved during dialogue")
			}
			g.Confirm()
			if g.Message != "" {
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
	g.HP = 2
	for range 6 {
		g.Move(Up)
	}
	g.Confirm()
	if g.Message == "" || g.HP != MaxHP || g.Pos != image.Pt(7, 6) {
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

func TestOnlyStandardLibraryDependencies(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", `{{if and .DepOnly (not .Standard)}}{{.ImportPath}}{{end}}`, ".").CombinedOutput()
	if err != nil || len(bytes.TrimSpace(out)) != 0 {
		t.Fatalf("game dependencies: %s %v", out, err)
	}
}

func TestSeededEncounterAndReturn(t *testing.T) {
	for _, outcome := range []string{"逃跑", "胜利", "落败"} {
		t.Run(outcome, func(t *testing.T) {
			g := New(3)
			for range 3 {
				g.Move(Down)
			}
			if !g.Fighting() || g.Battle.Wild != Ray || g.Battle.HP != 16 || g.Pos != image.Pt(17, 16) || g.Battle.Log == "" {
				t.Fatal(g.Snapshot)
			}
			before := g.Snapshot
			switch outcome {
			case "逃跑":
				g.Move(Right)
				g.Confirm()
				if g.HP != before.HP {
					t.Fatal("lost HP on escape")
				}
			case "胜利":
				g.Confirm()
				if !g.Fighting() || g.HP >= before.HP || g.Battle.HP >= before.Battle.HP || g.Battle.Log == before.Battle.Log {
					t.Fatal(g.Snapshot)
				}
				for range 6 {
					if g.Fighting() {
						g.Confirm()
					}
				}
			case "落败":
				g.HP = 1
				g.Confirm()
			}
			if g.Fighting() || !strings.Contains(g.Message, outcome) || g.Pos != before.Pos || g.Scene != before.Scene || g.Facing != before.Facing || g.HP < 1 {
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
