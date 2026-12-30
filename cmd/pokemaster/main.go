package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/kipyin/pokemaster/internal/ui"
)

func main() {
	mode := flag.String("renderer", "auto", "渲染模式 (auto|kitty|halfblock|chars)")
	seed := flag.Int64("seed", time.Now().UnixNano(), "遇敌和战斗随机种子")
	flag.Parse()
	switch *mode {
	case "auto", "kitty", "halfblock", "chars":
	default:
		fmt.Fprintln(os.Stderr, "--renderer 仅接受 auto、kitty、halfblock 或 chars")
		os.Exit(2)
	}
	caps := ui.Detect(term.IsTerminal(os.Stdout.Fd()))
	model := ui.New(*seed, *mode, caps)
	if _, err := tea.NewProgram(model, model.Protocol(), tea.WithColorProfile(caps.Profile)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
