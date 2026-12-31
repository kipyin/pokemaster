// Command pokemaster runs the Mossbrook Town terminal game.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/kipyin/pokemaster/internal/config"
	"github.com/kipyin/pokemaster/internal/i18n"
	"github.com/kipyin/pokemaster/internal/ui"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("pokemaster", flag.ContinueOnError)
	fs.SetOutput(stderr)
	mode := fs.String("renderer", "auto", "initial renderer (auto|kitty|halfblock|chars)")
	seed := fs.Int64("seed", time.Now().UnixNano(), "random seed for encounters and damage")
	lang := fs.String("lang", "auto", "game language (auto|en|zh)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	explicit := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { explicit[f.Name] = true })

	path, err := config.Path()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	cfg, err := config.Load(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	session, err := resolveSession(cfg, explicit["lang"], *lang, explicit["renderer"], *mode)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	caps := ui.Detect(term.IsTerminal(os.Stdout.Fd()))
	model := ui.New(*seed, session.mode, caps, session.locale)
	model.SetTextSpeed(textSpeedFromConfig(cfg.TextSpeed))
	model.SetFrame(ui.Frame(cfg.Frame))
	model.SetConfig(path, session.baseConfig)
	model.SetConfigOverrides(session.langOverride, session.rendererOverride)
	if _, err := tea.NewProgram(model, model.Protocol(), tea.WithColorProfile(caps.Profile)).Run(); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

type sessionSettings struct {
	mode             string
	locale           i18n.Locale
	baseConfig       config.Config
	langOverride     bool
	rendererOverride bool
}

func resolveSession(cfg config.Config, explicitLang bool, lang string, explicitRenderer bool, renderer string) (sessionSettings, error) {
	baseLocale := i18n.DetectLocale()
	if cfg.Language != "" {
		baseLocale = i18n.Locale(cfg.Language)
	}
	baseConfig := cfg
	baseConfig.Language = string(baseLocale)
	session := sessionSettings{
		mode:       rendererModeFromConfig(cfg.Renderer),
		locale:     baseLocale,
		baseConfig: baseConfig,
	}
	if explicitLang {
		parsed, err := i18n.ParseLocale(lang)
		if err != nil {
			return sessionSettings{}, err
		}
		session.locale = parsed
		session.langOverride = true
	}
	if explicitRenderer {
		switch renderer {
		case "auto", "kitty", "halfblock", "chars":
		default:
			return sessionSettings{}, fmt.Errorf("--renderer must be auto, kitty, halfblock or chars")
		}
		session.mode = renderer
		session.rendererOverride = true
	}
	return session, nil
}

func rendererModeFromConfig(value string) string {
	switch value {
	case "kitty":
		return "kitty"
	case "chars":
		return "chars"
	default:
		return "halfblock"
	}
}

func textSpeedFromConfig(value string) ui.TextSpeed {
	switch value {
	case "slow":
		return ui.TextSpeedSlow
	case "fast":
		return ui.TextSpeedFast
	default:
		return ui.TextSpeedMid
	}
}
