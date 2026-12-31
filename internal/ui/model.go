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
	"github.com/kipyin/pokemaster/internal/config"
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
	game             *game.Game
	terminal         Terminal
	mode             string
	locale           i18n.Locale
	imageProtocol    tea.ImageProtocol
	width, height    int
	now              func() time.Time
	lastMove         time.Time
	view             tea.View
	textSpeed        TextSpeed
	frame            Frame
	dialogue         *Dialogue
	screens          []Screen
	screenFactories  map[string]func() Screen
	startProviders   []StartProvider
	configPath       string
	baseConfig       config.Config
	langOverride     bool
	rendererOverride bool
}

func New(seed int64, mode string, t Terminal, locale i18n.Locale) *Model {
	if mode == "auto" {
		mode = "halfblock"
		if t.Kitty {
			mode = "kitty"
		}
	}
	m := &Model{
		game: game.New(seed), terminal: t, mode: mode, locale: locale,
		now: time.Now, view: tea.View{AltScreen: true}, textSpeed: TextSpeedMid, frame: FrameClear,
		screenFactories: map[string]func() Screen{
			"options": func() Screen { return newOptionsScreen() },
		},
		startProviders: []StartProvider{screenStartProvider, coreStartProvider},
	}
	m.RegisterScreen("party", func() Screen { return &partyScreen{} })
	m.RegisterScreen("bag", func() Screen { return &bagScreen{} })
	return m
}

// SetTextSpeed selects the typewriter cadence used for the next page.
func (m *Model) SetTextSpeed(speed TextSpeed) {
	if speed < TextSpeedSlow || speed > TextSpeedFast {
		speed = TextSpeedMid
	}
	m.textSpeed = speed
}

func (m *Model) TextSpeed() TextSpeed { return m.textSpeed }

// SetFrame selects the border glyph set used by every interface panel.
func (m *Model) SetFrame(frame Frame) {
	if frame < FrameClear || frame > FrameRound {
		frame = FrameClear
	}
	m.frame = frame
}

// Frame returns the active border glyph set.
func (m *Model) Frame() Frame { return m.frame }

// SetConfig installs the config file path and the last persisted settings.
func (m *Model) SetConfig(path string, base config.Config) {
	m.configPath = path
	m.baseConfig = base
}

// SetConfigOverrides marks settings overridden for this session by CLI flags.
// Overridden fields are not written back until changed in Options.
func (m *Model) SetConfigOverrides(language, renderer bool) {
	m.langOverride = language
	m.rendererOverride = renderer
}

func (m *Model) persistConfig() error {
	if m.configPath == "" {
		return nil
	}
	cfg := m.baseConfig
	cfg.Version = config.Version
	cfg.TextSpeed = m.textSpeed.String()
	cfg.Frame = int(m.frame)
	if !m.langOverride {
		cfg.Language = string(m.locale)
	}
	if !m.rendererOverride {
		cfg.Renderer = m.rendererSetting()
	}
	if err := config.Save(m.configPath, cfg); err != nil {
		return err
	}
	m.baseConfig = cfg
	return nil
}

func (m *Model) chrome() Chrome {
	return NewChrome(m.frame, m.terminal.Profile, m.terminal.AmbiguousWide)
}

func (m *Model) rendererWarning() string {
	_, label, warning := m.rendererState()
	if !warning {
		return ""
	}
	return label
}

func (m *Model) rendererSetting() string {
	switch m.mode {
	case "kitty":
		return "kitty"
	case "chars":
		return "chars"
	default:
		return "half"
	}
}

// OpenYesNo starts a modal Yes/No choice outside the game message stream.
func (m *Model) OpenYesNo(title, prompt i18n.ID, intent ChoiceIntent, onChoice func(bool)) {
	d := NewYesNoDialogue(title, prompt, intent)
	d.onChoice = onChoice
	m.dialogue = d
	m.draw()
}

// OpenMultiSelect starts a modal multi-select list outside the game message stream.
func (m *Model) OpenMultiSelect(title, prompt i18n.ID, items []MultiItem, onConfirm func([]bool)) {
	d := NewMultiDialogue(title, prompt, items)
	d.onMulti = onConfirm
	m.dialogue = d
	m.draw()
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

func (m *Model) viewportReady() bool {
	return m.width >= 40 && m.height >= 14
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.syncBattle()
		cmd := m.syncDialogue()
		m.draw()
		return m, cmd
	case tea.ImageSupportMsg:
		m.imageProtocol = msg.Protocol
		m.draw()
		return m, nil
	case tea.ColorProfileMsg:
		if msg.Profile == m.terminal.Profile {
			return m, nil
		}
		m.terminal.Profile = msg.Profile
		m.draw()
		return m, nil
	case *dialogueTickMsg:
		cmd := m.handleDialogueTick(msg)
		m.draw()
		return m, cmd
	case tea.KeyPressMsg:
		code := unicode.ToLower(msg.Code)
		if code == 'c' && msg.Mod&tea.ModCtrl != 0 && msg.Mod&tea.ModAlt == 0 {
			return m, tea.Quit
		}
		if msg.Mod&(tea.ModCtrl|tea.ModAlt) != 0 {
			return m, nil
		}
		switch code {
		case 'l':
			m.locale = m.locale.Toggle()
			m.draw()
			return m, m.tickCmd()
		case '1':
			m.mode = "kitty"
			m.draw()
			return m, nil
		case '2':
			m.mode = "halfblock"
			m.draw()
			return m, nil
		case '3':
			m.mode = "chars"
			m.draw()
			return m, nil
		}
		if code == 'q' && len(m.screens) == 0 && m.dialogue == nil {
			return m, tea.Quit
		}
		if !m.viewportReady() {
			return m, nil
		}
		m.syncBattle()
		if code == 'q' {
			if !m.confirmOpen() {
				m.pushExitConfirm()
			}
			m.draw()
			return m, nil
		}
		if len(m.screens) > 0 {
			pop, cmd := m.topScreen().Key(m, code)
			if pop {
				m.popScreen()
			}
			m.syncBattle()
			if cmd == nil {
				cmd = m.syncDialogue()
			}
			m.draw()
			return m, cmd
		}
		if m.dialogue != nil {
			cmd := m.handleDialogueKey(code)
			m.draw()
			return m, cmd
		}
		switch code {
		case tea.KeyEscape, 'm':
			if !m.game.Fighting() {
				m.pushScreen(newStartMenu())
			}
		case 'z', tea.KeyEnter, tea.KeySpace, 'e':
			m.confirm()
		case 'w', tea.KeyUp:
			m.move(game.Up)
		case 's', tea.KeyDown:
			m.move(game.Down)
		case 'a', tea.KeyLeft:
			m.move(game.Left)
		case 'd', tea.KeyRight:
			m.move(game.Right)
		}
		m.syncBattle()
		cmd := m.syncDialogue()
		m.draw()
		return m, cmd
	default:
		return m, nil
	}
}

func (m *Model) syncDialogue() tea.Cmd {
	if m.battleActive() {
		if m.dialogue != nil && m.dialogue.fromGame {
			m.dialogue = nil
		}
		return nil
	}
	msg := m.game.Snapshot.Message
	if m.dialogue == nil || m.dialogue.fromGame {
		if msg.ID == i18n.None {
			m.dialogue = nil
		} else if m.dialogue == nil || m.dialogue.message != msg {
			m.dialogue = newGameDialogue(msg)
		}
	}
	return m.tickCmd()
}

func (m *Model) handleDialogueTick(msg *dialogueTickMsg) tea.Cmd {
	d := m.dialogue
	if d == nil || d.pending != msg {
		return nil
	}
	d.pending = nil
	if !m.viewportReady() || len(m.screens) > 0 {
		return nil
	}
	pages := m.dialoguePages(d, m.layout())
	if !d.typing(pages) {
		return nil
	}
	d.revealed = msg.revealed
	if !d.typing(pages) {
		d.phase = phaseWaiting
		return nil
	}
	return d.scheduleTick(m.textSpeed)
}

func (m *Model) confirm() {
	m.game.Confirm()
}

func (m *Model) closeGameDialogue() tea.Cmd {
	if m.dialogue.fromGame {
		m.confirm()
	}
	m.dialogue = nil
	return m.syncDialogue()
}

func (m *Model) handleDialogueKey(code rune) tea.Cmd {
	d := m.dialogue
	switch d.kind {
	case dialogueYesNo:
		switch code {
		case 'w', tea.KeyUp, 'a', tea.KeyLeft:
			d.choiceYes = true
		case 's', tea.KeyDown, 'd', tea.KeyRight:
			d.choiceYes = false
		case 'z', tea.KeyEnter, tea.KeySpace, 'e':
			yes, cb := d.choiceYes, d.onChoice
			m.dialogue = nil
			if cb != nil {
				cb(yes)
			}
		case 'x', tea.KeyEscape:
			cb := d.onChoice
			m.dialogue = nil
			if cb != nil {
				cb(false)
			}
		}
		return m.syncDialogue()
	case dialogueMulti:
		switch code {
		case 'w', tea.KeyUp:
			if d.cursor > 0 {
				d.cursor--
			}
			d.offset = d.multiOffset(m.multiVisible(len(d.items)))
		case 's', tea.KeyDown:
			if d.cursor < len(d.items)-1 {
				d.cursor++
			}
			d.offset = d.multiOffset(m.multiVisible(len(d.items)))
		case 'z', tea.KeySpace:
			if d.cursor >= 0 && d.cursor < len(d.selected) {
				d.selected[d.cursor] = !d.selected[d.cursor]
			}
		case tea.KeyEnter, 'e':
			selected, cb := append([]bool(nil), d.selected...), d.onMulti
			m.dialogue = nil
			if cb != nil {
				cb(selected)
			}
		case 'x', tea.KeyEscape:
			m.dialogue = nil
		}
		return m.syncDialogue()
	default:
		switch code {
		case 'z', tea.KeyEnter, tea.KeySpace, 'e':
			pages := m.dialoguePages(d, m.layout())
			if d.typing(pages) {
				d.revealed = pages[d.page].clusters
				d.phase = phaseWaiting
				d.pending = nil
				return nil
			}
			if d.page < len(pages)-1 {
				d.page++
				d.revealed = 0
				d.pending = nil
				if d.kind == dialogueSign {
					d.phase = phaseWaiting
					return nil
				}
				d.phase = phaseTyping
				return m.tickCmd()
			}
			return m.closeGameDialogue()
		case 'x', tea.KeyEscape:
			return m.closeGameDialogue()
		}
		return nil
	}
}

func (m *Model) move(d game.Direction) {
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

func (m *Model) rendererState() (render.Renderer, string, bool) {
	switch m.mode {
	case "kitty":
		if m.terminal.Kitty {
			switch m.imageProtocol {
			case tea.ImageProtocolAuto:
				return render.HalfBlock, m.locale.Format(i18n.Probing, m.locale.Text(i18n.HalfBlock)), true
			case tea.ImageProtocolKitty:
				return render.Kitty, m.locale.Text(i18n.Kitty), false
			}
		}
		return render.HalfBlock, m.locale.Format(i18n.Unsupported, m.locale.Text(i18n.HalfBlock)), true
	case "chars":
		return render.Chars, m.locale.Text(i18n.Chars), false
	default:
		return render.HalfBlock, m.locale.Text(i18n.HalfBlock), false
	}
}

func (m *Model) renderer() (render.Renderer, string) {
	draw, label, _ := m.rendererState()
	return draw, label
}
