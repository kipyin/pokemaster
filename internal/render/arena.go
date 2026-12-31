package render

import "github.com/kipyin/pokemaster/internal/game"

var portraits = [...]string{
	game.Star: `................
.......kk.......
......kYYk......
.....kYwYyk.....
.kkkkYwwYYykkkk.
kYYYYYYYYyyyyyok
.kYyyyyyyyyyyok.
..kyykkyyykkyk..
...kykwyyykwk...
...kykkyyykkk...
..kyryyvvyyrok..
..kyyyyyyyyook..
..kyyookkooyok..
.kyookk..kkookk.
.kkkk......kkk..
................`,
	game.Bud: `...........kkkk.
...kkk...kkllgk.
..klggk.klggmk..
..kgmmkkggmek...
...kddmgmekk....
....kkdhkk......
...ktdddddkk....
..kdmmgggmmdk...
.kllggmmmggmdk..
.kmmkkkkkkkkmk..
..kFkFfFFkFFk...
..kFkFFFFkFFk...
..kuFrFhFFruk...
...kuuffffuuk...
..kddkkkkkddk...
..kkk....kkk....`,
	game.Moth: `....y......y....
...k.ky..yk.k...
..krok.kk.kork..
.kryyrk..kryyrk.
.koYYorkkroYYok.
.koYwrRyyRrwYok.
..krrkoFFokrrk..
...kkkFkkFkkk...
..krrkFwwFkrrk..
.krYrokrrkorYrk.
.kYwokoyyokowYk.
.krok.kyyk.kork.
..kk..krrk..kk..
.......kk.......
.......y........
................`,
	game.Ray: `................
.............kk.
............kck.
.....kkkk...kbk.
....kCccck.kkbk.
k..kCccccckbcbk.
kckcccccccccbk..
kbcCccacacccbk..
.kbckcccckcbck..
.kbCkCCCCkCbbck.
..kCCCrCrCCkkbk.
...kwwwwwwk..kk.
....kkCCkk......
......kk........
................
................`,
}

// Portrait draws the arena sprite in text cells, without a graphics protocol.
func Portrait(species game.Species) Frame {
	c := newCanvas(16, 16)
	c.rect(0, 0, 16, 16, 'k')
	c.stamp(0, 0, 1, portraits[species])
	return c.text(true)
}

func arena(s game.Snapshot, cols, rows, density int) canvas {
	w, h := min(cols, 120)*density, min(rows, 32)*2*density
	c := newCanvas(w, h)
	// Layer the dusk sky and creek behind the two islands.
	c.rect(0, 0, w, h, 'n')
	c.rect(0, h/3, w, h, 'i')
	c.rect(0, h/2, w, h, 'p')
	c.rect(0, h*2/3, w, h, 'B')
	for x := 2; x < w; x += 9 {
		y := 1 + (x*7)%max(1, h/3)
		c.rect(x, y, 1, 1, 's')
		c.rect(x-2, h-2-(x*5)%max(1, h/4), 4, 1, 'b')
	}
	if density > 1 {
		c.horizon()
	}
	scale := max(1, min(w/36, h/19))
	stand := func(cx, base int, who game.Species) {
		// Keep each vertical pixel pair in one terminal row in Chars mode.
		base -= base % 2
		c.rect(cx-8*scale, base, 16*scale, 2*scale, 't')
		c.rect(cx-9*scale, base, 18*scale, scale, 'm')
		c.rect(cx-7*scale, base-scale, 14*scale, scale, 'l')
		c.rect(cx-5*scale, base-scale, 10*scale, scale, 'd')
		c.stamp(cx-8*scale, base-16*scale, scale, portraits[who])
	}
	stand(w/4, h-2*scale, s.Party[0].Species)
	stand(3*w/4, 16*scale+(h-18*scale)/3, s.Battle.Wild)
	return c
}

// Only the high-resolution backdrop has room for the moon and distant shore.
func (c canvas) horizon() {
	water := c.height * 2 / 3
	for x := 0; x < c.width; x += 2 {
		hill := x % 46
		ridge := min(hill, 46-hill)/2 + 3
		c.rect(x, water-ridge, 2, ridge, 'i')
		c.rect(x, water-ridge/2, 2, ridge/2, 'n')
	}
	c.rect(0, water, c.width, 1, 'c')
	for x := 9; x < c.width; x += 37 {
		c.stamp(x, 3+x%(c.height/4), 1, "..s..\n..s..\nsswss\n..s..\n..s..")
		c.rect(x-4, water+3+x%13, 11, 1, 'b')
	}
	c.stamp(c.width/2-10, 4, 2, `...YYY....
..YY......
.YY.......
.YY.......
.YY.......
.YY......Y
..YY....YY
...YYYYYY.
....YYYY..`)
}
