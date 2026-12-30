package render

import (
	"image"

	"github.com/kipyin/pokemaster/internal/game"
)

type tileArt struct {
	bg, fg              byte
	glyph, mini, detail string
}

// Each tile has an ASCII glyph and patterns for the two pixel resolutions.
var tiles = map[game.Tile]tileArt{
	game.Grass: {'g', 'm', "  ", "", ""},
	game.Flowers: {'g', 'w', "* ", "....\n.w..\n..y.\n.m..",
		"........\n..w.....\n.wyw....\n..w..y..\n..m.yry.\n.....y..\n....mm..\n........"},
	game.Reeds: {'d', 'l', "vv", "lgml\nmdem\n.gl.\nemdm",
		"l..l..g.\ngglg.gl.\nmgmmglmg\n.mdem.me\n.g.l..g.\nlg.gllgm\nmgemgmdg\ned.dd.ed"},
	game.Tree: {'t', 'm', "/\\", "gmmg\nmggd\ndmme\nghtg", tree},
	game.Fence: {'u', 'Y', "|-", "fgff\nFFFF\nhuhh\nhgug",
		"Ff..Ff..\nFu..Fu..\nFFFFFFFF\nuuuuuuuu\nuhhhuhhh\nuh..uh..\nuh..uh..\nhh..hh.."},
	game.Water:  {'b', 'C', "~ ", "....\n.c..\n....\n...B", ""},
	game.Bridge: {'u', 's', "==", "hhhu\nfffu\nfffu\nuhhh", "FffuFffu\nuffhuffh\nuffhuffh\nuffhuffh\nuffhuffh\nuffhuffh\nuffhuffh\nFffuFffu"},
	game.Path:   {'P', 'q', "  ", "....\n.z..\n....\n....", ""},
	game.Roof:   {'R', 'r', "^^", "rrrR\nRRvR\nrrrR\nRRvR", "orrRorrR\nrrrRrrrR\nRRRrRRRr\nvvRRvvRR\nrRorrRor\nrRrrrRrr\nRrRRRrRR\nRRvvRRvv"},
	game.Slate:  {'i', 'p', "^^", "pppi\niini\npppi\niini", "pppipppi\niipiiipi\niiipiiip\nnniinnii\npipppipp\npiiipiii\nipiiipii\niinniinn"},
	game.Wall:   {'F', 'h', "  ", "ffff\n....\n....\nuuuu", "ffffffff\n........\n..f.....\n........\n......f.\n........\n........\nffffffff"},
	game.Window: {'F', 'B', "[]", "ffff\nfCCf\nfbbf\nuuuu", "ffffffff\n.hhhhhh.\n.hwChch.\n.hCchch.\n.hcbhbh.\n.hbbhbh.\n.uuuuuu.\nffffffff"},
	game.Door:   {'k', 'y', "[]", "ffff\nukku\nukyu\nuffu", "uuuuuuuu\nuhhhhhhu\nfhnnnnhf\nfhnnnnhf\nfhkkkyhf\nfhkkkkhf\nfhkkkkhf\nFffffffF"},
	game.Sign:   {'h', 'Y', "! ", "hhhh\nYhYY\nhhhh\ngugg", "........\nhhhhhhhh\nhYYYYYYh\nhYhhhhYh\nhYYYYYYh\nhhhhhhhh\n...uh...\n...uh..."},
	game.NPC:    {'i', 'w', "& ", ".ii.\n.FF.\npwwp\n.kn.", npc},
	game.Floor:  {'z', 'q', "  ", "....\n....\n....\n...P", "........\n........\n........\nPPPPPPPP\n........\n........\n........\nPPPPPPPP"},
	game.Rug:    {'R', 'r', "  ", "rrrr\nrrrr\nrrrr\nrrrr", "rrrrrrrr\nrrrrrrrr\nrrrrrrrr\nrrrRrrrr\nrrRrRrrr\nrrrRrrrr\nrrrrrrrr\nrrrrrrrr"},
	game.Bench:  {'h', 'F', "[]", "ssss\nsacs\nuuuu\nhhhh", "ssssssss\nsCCssBCs\nsaassbcs\nsddssBBs\nFFFFFFFF\nuuuhuuuh\nuyuhuyuh\nhhhhhhhh"},
	game.Exit:   {'n', 'Y', "vv", "yyyy\nykky\nyrry\n.rr.", "yyyyyyyy\nyyyyyyyy\nyyykkyyy\nykykkyky\nyykkkkyy\nyyykkyyy\nyyyyyyyy\nffffffff"},
}

func (c canvas) terrain(scene game.Scene, p image.Point, x, y, size int) {
	kind := scene.Tile(p)
	art := tiles[kind]
	bg := art.bg
	switch kind {
	case game.Tree, game.Sign, game.Fence:
		bg = 'g'
	case game.NPC:
		bg = 'g'
		if scene == game.Lab {
			bg = 'z'
		}
	}
	c.rect(x, y, size, size, bg)
	if size == 4 {
		c.stamp(x, y, 1, art.mini)
	} else {
		scale := 2
		if kind == game.NPC || kind == game.Tree {
			scale = 1
		}
		c.stamp(x, y, scale, art.detail)
	}
	above := scene.Tile(p.Add(image.Pt(0, -1)))
	below := scene.Tile(p.Add(image.Pt(0, 1)))
	switch kind {
	case game.Grass:
		n := p.X*17 + p.Y*31 + p.X*p.Y
		if n%3 == 0 {
			c.rect(x+1+n%(size-2), y+1+(n/7)%(size-2), 1, 1, 'l')
			if size == 16 {
				c.stamp(x+5, y+8, 1, "m.m\n.m.")
			}
		}
	case game.Path:
		if size == 16 {
			c.rect(x, y+7, 16, 1, 'q')
			c.rect(x, y+15, 16, 1, 'q')
			c.rect(x+7, y, 1, 7, 'q')
			c.rect(x, y+8, 1, 7, 'q')
			c.rect(x+9, y+1, 5, 1, 'z')
			c.rect(x+1, y+9, 7, 1, 'z')
		}
	case game.Water:
		if size == 16 {
			offset := (p.X*5 + p.Y*3) % 8
			c.stamp(x+offset, y+3, 1, "...CC..\nccc..cc")
			c.rect(x+8-offset, y+11, 6, 1, 'B')
		}
		if scene.Tile(p.Add(image.Pt(-1, 0))) != kind {
			c.rect(x, y, 1, size, 'c')
		}
		if scene.Tile(p.Add(image.Pt(1, 0))) != kind {
			c.rect(x+size-1, y, 1, size, 'B')
		}
	case game.Roof, game.Slate:
		if above != kind {
			c.rect(x, y, size, size/8+1, 'F')
		}
		if below != kind {
			c.rect(x, y+size-1, size, 1, 'h')
		}
	case game.Bridge:
		if above != kind {
			c.rect(x, y, size, 1, 'h')
		}
		if below != kind {
			c.rect(x, y+size-1, size, 1, 'h')
		}
	case game.Rug:
		if above != kind {
			c.rect(x, y, size, 1, 'y')
		}
		if below != kind {
			c.rect(x, y+size-1, size, 1, 'y')
		}
	}
}

const tree = `......tttt......
.....tllllt.....
....tlggggmt....
...tlgggmmmet...
..tlgglmgmgmet..
..tggmgmgmmeet..
.tmmgmmemeeedet.
.tmeeeeeddddmet.
.tlggmgmmemmmet.
tlgmgmmmemeemeet
tmmmeeemeeeddddt
.ttedddedddedtt.
...ttthuuhttt...
..mmmdhuuhdmmm..
...dddhhhhddd...
.....dddddd.....`

const npc = `.....kkkkkk.....
....kpppppik....
...kppiipiiik...
...kiiippiiik...
..kikkFFFFkikk..
..kikFwFFwFkik..
..kikFkFFkFkik..
...kkFFffFFkk...
....nkiiiikn....
...kswppppwsk...
..kwswwwwwwswk..
..kFsiwwwwisFk..
...kkwwwwwwkk...
.....kinnik.....
....knnkknnk....
....kkk..kkk....`

func (c canvas) explorer(x, y, size int, dir game.Direction) {
	if size == 4 {
		c.stamp(x, y, 1, [...]string{
			"kyyk\nkook\n.rr.\nknnk", "kyyk\nkoFk\nrrr.\n.knk",
			"kyyk\nkFFk\n.rr.\nknnk", "kyyk\nkFok\n.rrr\nknk.",
		}[dir])
		return
	}
	c.stamp(x, y, 1, `.....kkkkkk.....
....kYYYYyyk....
...kYyyyyyyok...
...kyyyyyyyok...
..kkooooooookk..
.kYYYYyyyyyyyok.
..kkhhhhhhhhkk..
...khhhhhhhhk...
...kkhhhhhhkk...
..rRkrrrrrrk....
.rRknnnaannnk...
...kFnnaannFk...
....kkbbbbkk....
.....knnnnk.....
....khhkkhhk....
....kkk..kkk....`)
	switch dir {
	case game.Down:
		c.stamp(x+4, y+6, 1, "hFkFFkFh\nhFkFFkFh\nkFFFFFFk")
	case game.Up:
		c.stamp(x+5, y+10, 1, "hffffh\nhuyyuh\nhuuuuh")
	case game.Right:
		c.stamp(x+8, y+6, 1, "hFkF\nhFkFk\nFFFk")
		c.stamp(x+12, y+5, 1, "yyyk")
	case game.Left:
		c.stamp(x+3, y+6, 1, ".FkFh\nkFkFh\n.kFFF")
		c.stamp(x, y+5, 1, "kyyy")
	}
}
