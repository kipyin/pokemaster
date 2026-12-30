package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/kipyin/pokemaster/internal/game"
)

func TestSameSnapshotAllRenderers(t *testing.T) {
	g := game.New(3)
	for _, scene := range []string{"town", "lab", "battle"} {
		switch scene {
		case "lab":
			g.Move(game.Up)
			g.Move(game.Up)
		case "battle":
			for range 5 {
				g.Move(game.Down)
			}
		}
		if g.Fighting() != (scene == "battle") {
			t.Fatal(g.Snapshot)
		}
		for name, draw := range map[string]Renderer{"kitty": Kitty, "halfblock": HalfBlock, "chars": Chars} {
			t.Run(scene+"/"+name, func(t *testing.T) {
				for _, size := range [][2]int{{80, 20}, {60, 16}, {300, 100}, {1, 1}, {0, 0}} {
					w, h := size[0], size[1]
					f := draw(g.Snapshot, w, h)
					if f.Cols > w || f.Rows > h {
						t.Fatal("overflow")
					}
					if w < 60 {
						continue
					}
					if f.Cols <= 0 || f.Rows <= 0 {
						t.Fatal("empty frame")
					}
					if scene == "town" && w == 80 && (f.Cols != 80 || f.Rows != 20) {
						t.Fatal("expected full viewport")
					}
					if name == "kitty" {
						if f.Image == nil || f.Image.Bounds().Dx() < f.Cols*4 || !f.Image.Opaque() {
							t.Fatal("missing or incomplete image")
						}
						continue
					}
					if f.Image != nil || !strings.Contains(f.Text, "48;2;") || strings.Contains(f.Text, "\x1b_G") {
						t.Fatal("expected RGB text only")
					}
					lines := strings.Split(ansi.Strip(f.Text), "\n")
					if len(lines) != f.Rows {
						t.Fatal("incorrect height")
					}
					if scene == "battle" && name == "chars" && !strings.Contains(f.Text, "#") {
						t.Error("missing ASCII portrait outline")
					}
					if name == "halfblock" && !strings.Contains(f.Text, "▀") {
						t.Fatal("missing half blocks")
					}
					for _, line := range lines {
						if ansi.StringWidth(line) != f.Cols {
							t.Fatalf("incorrect width: %q", line)
						}
						for _, r := range line {
							if (r < ' ' || r > '~') && !(r == '▀' && name == "halfblock") {
								t.Fatalf("bad grid rune %q", r)
							}
						}
					}
				}
			})
		}
	}
}
