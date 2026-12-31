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

// Message keeps the current dialogue or combat report comparable and
// translatable, even after a finishing blow clears the battle.
type Message struct {
	ID                   i18n.ID
	Wild, Lead           Species
	Move                 MoveID
	Item                 ItemID
	Target               Species
	Hit, Counter         int
	Blocked, WildBlocked Status
	WildFirst            bool
	LeadFainted          bool
}

type Snapshot struct {
	Battle  Battle
	Party   [6]PartySlot
	Bag     Bag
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
		Snapshot: Snapshot{Party: initialParty(), Bag: initialBag(), Scene: Town, Pos: image.Pt(17, 13), Facing: Up},
	}
}

var townExit = image.Pt(17, 12)

func (g *Game) returnToTown() {
	g.Scene, g.Pos, g.Facing = Town, townExit, Down
}

func (g *Game) Move(d Direction) {
	if g.Fighting() || g.Message.ID != i18n.None {
		return
	}
	g.Facing = d
	next := g.Pos.Add(d.offset())
	switch g.Scene.Tile(next) {
	case Door:
		if g.Bag.Count(ItemLabKey) == 0 {
			return
		}
		g.Scene, g.Pos, g.Facing = Lab, image.Pt(7, 9), Up
	case Exit:
		g.returnToTown()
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
		for i, move := range g.Party[0].Moves {
			if move.Usable() {
				g.UseMove(i)
				break
			}
		}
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
			for i := range g.Party {
				p := &g.Party[i]
				if !p.Occupied {
					continue
				}
				p.HP, p.Status, p.StatusTurns = p.MaxHP, StatusNone, 0
				for j := range p.Moves {
					p.Moves[j].PP = p.Moves[j].MaxPP
				}
			}
			g.Message = Message{ID: i18n.Healed}
		} else if g.Pos.X > 25 {
			g.Message = Message{ID: i18n.BridgeKeeper}
		} else {
			g.Message = Message{ID: i18n.Villager}
		}
	}
}
