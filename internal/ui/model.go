package ui

import (
	"os"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/render"
)

type Terminal struct {
	Kitty   bool
	Profile colorprofile.Profile
}

func Detect(tty bool) Terminal {
	program := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	term := os.Getenv("TERM")
	mux := os.Getenv("TMUX") != "" || os.Getenv("STY") != "" || strings.HasPrefix(term, "screen") || strings.HasPrefix(term, "tmux")
	direct := tty && term != "dumb" && !mux && os.Getenv("SSH_TTY") == "" && os.Getenv("SSH_CONNECTION") == ""
	known := program == "ghostty" || program == "kitty" || (program == "" && (term == "xterm-kitty" || term == "xterm-ghostty"))
	t := Terminal{Kitty: direct && known, Profile: colorprofile.ANSI256}
	color := strings.ToLower(os.Getenv("COLORTERM"))
	if color == "truecolor" || color == "24bit" || t.Kitty {
		t.Profile = colorprofile.TrueColor
	}
	return t
}

type Model struct {
	game          *game.Game
	terminal      Terminal
	mode          string
	imageReady    bool
	width, height int
	now           func() time.Time
	lastMove      time.Time
	view          tea.View
}

func New(seed int64, mode string, t Terminal) *Model {
	if mode == "auto" {
		mode = "halfblock"
		if t.Kitty {
			mode = "kitty"
		}
	}
	return &Model{game: game.New(seed), terminal: t, mode: mode, now: time.Now, view: tea.View{AltScreen: true}}
}

// Forcing a text protocol also prevents an automatic Kitty query on unsupported terminals.
func (m *Model) Protocol() tea.ProgramOption {
	if m.terminal.Kitty {
		return tea.WithImageProtocol(tea.ImageProtocolKitty)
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

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.ImageSupportMsg:
		m.imageReady = msg.Protocol == tea.ImageProtocolKitty
		if !m.imageReady {
			m.terminal.Kitty = false
		}
	case tea.ColorProfileMsg:
		if msg.Profile == m.terminal.Profile {
			return m, nil
		}
		m.terminal.Profile = msg.Profile
	case tea.KeyPressMsg:
		before, mode := m.game.Snapshot, m.mode
		switch unicode.ToLower(msg.Code) {
		case 'q':
			return m, tea.Quit
		case 'c':
			if msg.Mod&tea.ModCtrl != 0 {
				return m, tea.Quit
			}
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
		if mode == m.mode && before == m.game.Snapshot {
			return m, nil
		}
	default:
		return m, nil
	}
	m.view = m.draw()
	return m, nil
}

func (m *Model) move(d game.Direction) {
	if !m.game.Fighting() {
		now := m.now()
		if now.Sub(m.lastMove) < 95*time.Millisecond {
			return
		}
		m.lastMove = now
	}
	m.game.Move(d)
}

func (m *Model) renderer() (render.Renderer, string) {
	switch m.mode {
	case "kitty":
		if m.terminal.Kitty {
			if !m.imageReady {
				return render.HalfBlock, "Kitty 准备中 > 2 Half-Block"
			}
			return render.Kitty, "1 Kitty"
		}
		return render.HalfBlock, "Kitty 不支持 > 2 Half-Block"
	case "chars":
		return render.Chars, "3 Chars"
	default:
		return render.HalfBlock, "2 Half-Block"
	}
}
