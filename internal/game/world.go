// Package game owns the world, combat rules and seeded random sequence.
package game

import (
	"image"
	"math/rand"

	"github.com/kipyin/pokemaster/internal/i18n"
)

type Tile byte

const (
	Grass   Tile = '.'
	Flowers Tile = ','
	Reeds   Tile = '*'
	Tree    Tile = '#'
	Fence   Tile = 'f'
	Water   Tile = '~'
	Bridge  Tile = '='
	Path    Tile = ':'
	Roof    Tile = 'r'
	Slate   Tile = '^'
	Wall    Tile = 'W'
	Window  Tile = 'w'
	Door    Tile = 'D'
	Sign    Tile = 'S'
	NPC     Tile = 'N'
	Floor   Tile = '_'
	Rug     Tile = '+'
	Bench   Tile = 'B'
	Exit    Tile = 'X'
)

type Scene int

const (
	Town Scene = iota
	Lab
)

var maps = [...][]string{
	Town: {
		"########################################",
		"###...##...,..####.....~~~~...####.....#",
		"##..,.....**...##....,.~~~~..,.....,.,.#",
		"#..*****..***......#...~~~~...****.....#",
		"#..*****..***....,.#..~~~~....*****..,.#",
		"#..*****....,......#..~~~~....*****....#",
		"#.,..^^^^^.....##.....~~~~.....,.......#",
		"#....^^^^^..,..##.....~~~~.##....####..#",
		"##...WwWwW....rrrrrrr..~~~~....,.####..#",
		"##...WwWwW..#.rrrrrrr..~~~~.....,..##..#",
		"#..,....:..,#.WwWWWwW,.~~~~..fffff.,...#",
		"#..fff..:.....WwWDWwW..~~~~........N...#",
		"#...,...:...,..N.:.S.,.~~~~.,.....::...#",
		"#..::::::::::::::::::::====:::::::::...#",
		"#..::::::::::::::::::::====:::::::::..,#",
		"#...:...,.ffff..,:...,.~~~~...,..::....#",
		"#...:..#.....,.*****...~~~~.###..::..,.#",
		"##..:.##.***...******..~~~~.###..::....#",
		"##..:..,.***...******..~~~~..,..,::..#.#",
		"#...:....***..,.......~~~~....,..::..###",
		"#.,.:.........###....~~~~~..***..::..###",
		"#...:::::::::::::...~~~~~...***..::...,#",
		"#..,:...........:...~~~~....***..::....#",
		"#...:..fffff....:..~~~~~.........::..,.#",
		"##..:....,..,...:..~~~~~...#.....::..###",
		"#...:::::::::::::::=====:::::::::::..###",
		"#....,.............~~~~~.........,....##",
		"#.,.##.,...##.###..~~~~~..##..,....##..#",
		"#..####...###.####.~~~~~..###..ff.####.#",
		"########################################",
	},
	Lab: {
		"WWWWWWWWWWWWWW",
		"WwwWWWWWWWWwwW",
		"W_BBB____BBB_W",
		"W____________W",
		"W_BBB___BBBB_W",
		"W______N_____W",
		"W____+++++___W",
		"W_BB_+++++___W",
		"W____+++++___W",
		"W______+_____W",
		"W______X_____W",
		"WWWWWWWWWWWWWW",
	},
}

func (s Scene) Tile(p image.Point) Tile {
	if !p.In(s.bounds()) {
		return Wall
	}
	return Tile(maps[s][p.Y][p.X])
}

func (s Scene) bounds() image.Rectangle {
	return image.Rect(0, 0, len(maps[s][0]), len(maps[s]))
}

func (s Snapshot) Camera(cols, rows int) image.Rectangle {
	size := s.Scene.bounds().Size()
	w, h := min(max(0, cols), size.X), min(max(0, rows), size.Y)
	x := min(max(0, s.Pos.X-w/2), size.X-w)
	y := min(max(0, s.Pos.Y-h/2), size.Y-h)
	return image.Rect(x, y, x+w, y+h)
}

type Direction int

const (
	Up Direction = iota
	Right
	Down
	Left
)

func (d Direction) offset() image.Point {
	return [...]image.Point{Up: {Y: -1}, Right: {X: 1}, Down: {Y: 1}, Left: {X: -1}}[d]
}

const MaxHP = 32

// Message keeps the current dialogue or combat report comparable and
// translatable, even after a finishing blow clears the battle.
type Message struct {
	ID           i18n.ID
	Wild         Species
	Hit, Counter int
}

type Snapshot struct {
	Battle  Battle
	HP      int
	Message Message
	Scene   Scene
	Pos     image.Point
	Facing  Direction
}

type Game struct {
	rng *rand.Rand
	Snapshot
}

func New(seed int64) *Game {
	return &Game{
		rng:      rand.New(rand.NewSource(seed)),
		Snapshot: Snapshot{HP: MaxHP, Scene: Town, Pos: image.Pt(17, 13), Facing: Up},
	}
}

func (g *Game) Move(d Direction) {
	if g.Fighting() {
		g.Battle.Flee = d == Right || d == Down
		return
	}
	if g.Message.ID != i18n.None {
		return
	}
	g.Facing = d
	next := g.Pos.Add(d.offset())
	switch g.Scene.Tile(next) {
	case Door:
		g.Scene, g.Pos, g.Facing = Lab, image.Pt(7, 9), Up
	case Exit:
		g.Scene, g.Pos, g.Facing = Town, image.Pt(17, 12), Down
	case Reeds:
		g.Pos = next
		g.encounter()
	case Grass, Flowers, Bridge, Path, Floor, Rug:
		g.Pos = next
	}
}

func (s Snapshot) Ahead() Tile { return s.Scene.Tile(s.Pos.Add(s.Facing.offset())) }

func (g *Game) Confirm() {
	if g.Fighting() {
		g.turn()
		return
	}
	if g.Message.ID != i18n.None {
		g.Message = Message{}
		return
	}
	switch g.Ahead() {
	case Sign:
		g.Message = Message{ID: i18n.Sign}
	case NPC:
		if g.Scene == Lab {
			g.HP = MaxHP
			g.Message = Message{ID: i18n.Healed}
		} else if g.Pos.X > 25 {
			g.Message = Message{ID: i18n.BridgeKeeper}
		} else {
			g.Message = Message{ID: i18n.Villager}
		}
	}
}
