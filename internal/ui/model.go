// Package ui connects Bubble Tea input and terminal capabilities to the game.
package ui

import (
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
	"github.com/kipyin/pokemaster/internal/render"
)

type Terminal struct {
	Kitty         bool
	Profile       colorprofile.Profile
	AmbiguousWide bool
}

func Detect(tty bool) Terminal {
	program := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	term := os.Getenv("TERM")
	mux := os.Getenv("TMUX") != "" || os.Getenv("STY") != "" || strings.HasPrefix(term, "screen") || strings.HasPrefix(term, "tmux")
	direct := tty && term != "dumb" && !mux && os.Getenv("SSH_TTY") == "" && os.Getenv("SSH_CONNECTION") == ""
	known := program == "ghostty" || program == "kitty" || (program == "" && (term == "xterm-kitty" || term == "xterm-ghostty"))
	t := Terminal{
		Kitty:         direct && known,
		Profile:       colorprofile.ANSI256,
		AmbiguousWide: envFlag("RUNEWIDTH_EASTASIAN"),
	}
	color := strings.ToLower(os.Getenv("COLORTERM"))
	if color == "truecolor" || color == "24bit" || t.Kitty {
		t.Profile = colorprofile.TrueColor
	}
	return t
}

func envFlag(key string) bool {
	value, err := strconv.ParseBool(os.Getenv(key))
	return err == nil && value
}

type Model struct {
	game          *game.Game
	terminal      Terminal
	mode          string
	locale        i18n.Locale
	imageProtocol tea.ImageProtocol
	width, height int
	now           func() time.Time
	lastMove      time.Time
	view          tea.View
}

func New(seed int64, mode string, t Terminal, locale i18n.Locale) *Model {
	if mode == "auto" {
		mode = "halfblock"
		if t.Kitty {
			mode = "kitty"
		}
	}
	return &Model{
		game: game.New(seed), terminal: t, mode: mode, locale: locale,
		now: time.Now, view: tea.View{AltScreen: true},
	}
}

// Protocol lets Bubble Tea verify direct Kitty and Ghostty connections.
// Other terminals must never receive a Kitty probe.
func (m *Model) Protocol() tea.ProgramOption {
	if m.terminal.Kitty {
		return tea.WithImageProtocol(tea.ImageProtocolAuto)
	}
	return tea.WithImageProtocol(tea.ImageProtocolHalfBlocks)
}

func (m *Model) Init() tea.Cmd {
	if m.terminal.Kitty {
		return tea.RequestImageSupport
	}
	return nil
}

func (m *Model) View() tea.View { return m.view }

func (m *Model) layout() Layout {
	return NewLayout(m.terminal.AmbiguousWide)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.ImageSupportMsg:
		m.imageProtocol = msg.Protocol
	case tea.ColorProfileMsg:
		if msg.Profile == m.terminal.Profile {
			return m, nil
		}
		m.terminal.Profile = msg.Profile
	case tea.KeyPressMsg:
		code := unicode.ToLower(msg.Code)
		if code == 'c' && msg.Mod&tea.ModCtrl != 0 && msg.Mod&tea.ModAlt == 0 {
			return m, tea.Quit
		}
		if msg.Mod&(tea.ModCtrl|tea.ModAlt) != 0 {
			return m, nil
		}
		before, mode, locale := m.game.Snapshot, m.mode, m.locale
		switch code {
		case 'q':
			return m, tea.Quit
		case 'l':
			m.locale = m.locale.Toggle()
		case '1':
			m.mode = "kitty"
		case '2':
			m.mode = "halfblock"
		case '3':
			m.mode = "chars"
		case tea.KeyEnter, tea.KeySpace, 'e':
			m.game.Confirm()
		case 'w', tea.KeyUp:
			m.move(game.Up)
		case 's', tea.KeyDown:
			m.move(game.Down)
		case 'a', tea.KeyLeft:
			m.move(game.Left)
		case 'd', tea.KeyRight:
			m.move(game.Right)
		}
		if mode == m.mode && locale == m.locale && before == m.game.Snapshot {
			return m, nil
		}
	default:
		return m, nil
	}
	m.view = m.draw()
	return m, nil
}

func (m *Model) move(d game.Direction) {
	if m.game.Fighting() {
		m.game.Move(d)
		return
	}
	now := m.now()
	if now.Sub(m.lastMove) < 95*time.Millisecond {
		return
	}
	pos, facing := m.game.Pos, m.game.Facing
	m.game.Move(d)
	if m.game.Pos != pos || m.game.Facing != facing {
		m.lastMove = now
	}
}

func (m *Model) renderer() (render.Renderer, string) {
	switch m.mode {
	case "kitty":
		if m.terminal.Kitty {
			switch m.imageProtocol {
			case tea.ImageProtocolAuto:
				return render.HalfBlock, m.locale.Format(i18n.Probing, m.locale.Text(i18n.HalfBlock))
			case tea.ImageProtocolKitty:
				return render.Kitty, m.locale.Text(i18n.Kitty)
			}
		}
		return render.HalfBlock, m.locale.Format(i18n.Unsupported, m.locale.Text(i18n.HalfBlock))
	case "chars":
		return render.Chars, m.locale.Text(i18n.Chars)
	default:
		return render.HalfBlock, m.locale.Text(i18n.HalfBlock)
	}
}
