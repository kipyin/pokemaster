// Command pokemaster runs the Mossbrook Town terminal game.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/kipyin/pokemaster/internal/i18n"
	"github.com/kipyin/pokemaster/internal/ui"
)

func main() {
	mode := flag.String("renderer", "auto", "initial renderer (auto|kitty|halfblock|chars)")
	seed := flag.Int64("seed", time.Now().UnixNano(), "random seed for encounters and damage")
	lang := flag.String("lang", "auto", "game language (auto|en|zh)")
	flag.Parse()
	locale, err := i18n.ParseLocale(*lang)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	switch *mode {
	case "auto", "kitty", "halfblock", "chars":
	default:
		fmt.Fprintln(os.Stderr, "--renderer must be auto, kitty, halfblock or chars")
		os.Exit(2)
	}
	caps := ui.Detect(term.IsTerminal(os.Stdout.Fd()))
	model := ui.New(*seed, *mode, caps, locale)
	if _, err := tea.NewProgram(model, model.Protocol(), tea.WithColorProfile(caps.Profile)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
