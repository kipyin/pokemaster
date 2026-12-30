// Package render draws a game snapshot as a pixel image or a grid of terminal cells.
package render

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/kipyin/pokemaster/internal/game"
)

type Renderer func(game.Snapshot, int, int) Frame

type Frame struct {
	Cols, Rows int
	Text       string
	Image      *image.RGBA
}

// Each byte in a sprite or tile pattern selects a palette color.
var palette = map[byte]uint32{
	'k': 0x17233d, 'n': 0x2b3960, 'i': 0x64589d, 'p': 0xb894df,
	'w': 0xfffdf0, 's': 0xf7edc8, 'Y': 0xffe991, 'y': 0xffc344, 'o': 0xee8738,
	'r': 0xf15f52, 'R': 0xba4048, 'v': 0x7a3244,
	'h': 0x764538, 'u': 0xbd7543, 'f': 0xe5a967, 'F': 0xffd594,
	'q': 0xc69b6a, 'P': 0xeac78b, 'z': 0xf4d79d,
	't': 0x154b46, 'd': 0x197154, 'e': 0x25946b, 'm': 0x52b364,
	'g': 0x8acb6a, 'l': 0xb8e576,
	'B': 0x216298, 'b': 0x3599c2, 'c': 0x5fcdd7, 'a': 0x4ddec0, 'C': 0xabf4e1,
}

type paint struct {
	rgba   color.RGBA
	fg, bg string
}

var paints = func() [128]paint {
	var p [128]paint
	for code, rgb := range palette {
		r, g, b := byte(rgb>>16), byte(rgb>>8), byte(rgb)
		p[code] = paint{color.RGBA{r, g, b, 255}, fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b), fmt.Sprintf("\x1b[48;2;%d;%d;%dm", r, g, b)}
	}
	return p
}()

type canvas struct {
	width, height int
	pixels        []byte
}

func newCanvas(w, h int) canvas { return canvas{w, h, make([]byte, w*h)} }

func (c canvas) rect(x, y, w, h int, ink byte) {
	for row := max(y, 0); row < min(c.height, y+h); row++ {
		for col := max(x, 0); col < min(c.width, x+w); col++ {
			c.pixels[row*c.width+col] = ink
		}
	}
}

// A dot lets the terrain show through the sprite.
func (c canvas) stamp(x, y, scale int, pattern string) {
	origin := x
	for j := 0; j < len(pattern); j++ {
		switch pattern[j] {
		case '\n':
			x = origin
			y += scale
			continue
		case '.':
		default:
			c.rect(x, y, scale, scale, pattern[j])
		}
		x += scale
	}
}

func Kitty(s game.Snapshot, cols, rows int) Frame {
	if cols < 4 || rows < 2 {
		return Frame{}
	}
	c := playfield(s, cols, rows, 16)
	// Double each pixel in both dimensions before handing the frame to Bubble Tea.
	const scale = 2
	img := image.NewRGBA(image.Rect(0, 0, c.width*scale, c.height*scale))
	for y := range img.Rect.Dy() {
		line := c.pixels[y/scale*c.width:]
		for x := range img.Rect.Dx() {
			img.SetRGBA(x, y, paints[line[x/scale]].rgba)
		}
	}
	return Frame{Cols: img.Rect.Dx() / 8, Rows: img.Rect.Dy() / 16, Image: img}
}

// Cache the active colors to avoid redundant SGR sequences. A space filled
// with the background color avoids seams between matching half blocks.
type textGrid struct {
	strings.Builder
	fg, bg byte
}

func (g *textGrid) cell(fg, bg byte, glyph string) {
	if g.bg != bg {
		g.WriteString(paints[bg].bg)
		g.bg = bg
	}
	if fg != bg && fg != g.fg {
		g.WriteString(paints[fg].fg)
		g.fg = fg
	}
	g.WriteString(glyph)
}

func (g *textGrid) endRow(last bool) {
	g.WriteString("\x1b[0m")
	if !last {
		g.WriteByte('\n')
	}
	g.fg, g.bg = 0, 0
}

func HalfBlock(s game.Snapshot, cols, rows int) Frame {
	if cols < 4 || rows < 2 {
		return Frame{}
	}
	return playfield(s, cols, rows, 4).text(true)
}

func (c canvas) text(half bool) Frame {
	var out textGrid
	for y := 0; y < c.height; y += 2 {
		for x := range c.width {
			i := y*c.width + x
			top, bottom := c.pixels[i], c.pixels[i+c.width]
			switch {
			case half && top != bottom:
				out.cell(top, bottom, "▀")
			case !half && bottom == 'k':
				out.cell('i', 'k', "#")
			case !half && top == 'k':
				out.cell('k', bottom, "-")
			case !half && (top == 's' || bottom == 's'):
				out.cell('s', 'n', "*")
			case !half && bottom == 'b':
				out.cell('c', 'B', "~")
			default:
				out.cell(bottom, bottom, " ")
			}
		}
		out.endRow(y+2 == c.height)
	}
	return Frame{Cols: c.width, Rows: c.height / 2, Text: out.String()}
}

func Chars(s game.Snapshot, cols, rows int) Frame {
	if cols < 2 || rows < 1 {
		return Frame{}
	}
	if s.Fighting() {
		return arena(s, cols, rows, 1).text(false)
	}
	view := s.Camera(cols/2, rows)
	var out textGrid
	for y := view.Min.Y; y < view.Max.Y; y++ {
		for x := view.Min.X; x < view.Max.X; x++ {
			pos := image.Pt(x, y)
			tile := tiles[s.Scene.Tile(pos)]
			if pos == s.Pos {
				out.cell('k', 'y', []string{"@^", "@>", "@v", "<@"}[s.Facing])
			} else {
				out.cell(tile.fg, tile.bg, tile.glyph)
			}
		}
		out.endRow(y+1 == view.Max.Y)
	}
	return Frame{Cols: view.Dx() * 2, Rows: view.Dy(), Text: out.String()}
}

func playfield(s game.Snapshot, cols, rows, size int) canvas {
	if s.Fighting() {
		return arena(s, cols, rows, size/4)
	}
	view := s.Camera(cols/4, rows/2)
	c := newCanvas(view.Dx()*size, view.Dy()*size)
	for row := range view.Dy() {
		for col := range view.Dx() {
			p := view.Min.Add(image.Pt(col, row))
			x, y := col*size, row*size
			c.terrain(s.Scene, p, x, y, size)
			if p == s.Pos {
				c.explorer(x, y, size, s.Facing)
			}
		}
	}
	return c
}
