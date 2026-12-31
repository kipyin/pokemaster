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
		startProviders: []StartProvider{coreStartProvider},
	}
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
	if m.mode != "kitty" {
		return ""
	}
	_, label := m.renderer()
	if label == m.locale.Text(i18n.Kitty) {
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
	m.view = m.draw()
}

// OpenMultiSelect starts a modal multi-select list outside the game message stream.
func (m *Model) OpenMultiSelect(title, prompt i18n.ID, items []MultiItem, onConfirm func([]bool)) {
	d := NewMultiDialogue(title, prompt, items)
	d.onMulti = onConfirm
	m.dialogue = d
	m.normalizeDialogue()
	m.view = m.draw()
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
		m.normalizeDialogue()
		cmd := m.syncDialogue()
		m.view = m.draw()
		return m, cmd
	case tea.ImageSupportMsg:
		m.imageProtocol = msg.Protocol
		m.view = m.draw()
		return m, nil
	case tea.ColorProfileMsg:
		if msg.Profile == m.terminal.Profile {
			return m, nil
		}
		m.terminal.Profile = msg.Profile
		m.view = m.draw()
		return m, nil
	case dialogueTickMsg:
		cmd := m.handleDialogueTick(msg)
		m.view = m.draw()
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
			m.normalizeDialogue()
			m.view = m.draw()
			return m, nil
		case '1':
			m.mode = "kitty"
			m.view = m.draw()
			return m, nil
		case '2':
			m.mode = "halfblock"
			m.view = m.draw()
			return m, nil
		case '3':
			m.mode = "chars"
			m.view = m.draw()
			return m, nil
		}
		if code == 'q' {
			if len(m.screens) == 0 && m.dialogue == nil {
				return m, tea.Quit
			}
			if !m.confirmOpen() {
				m.pushExitConfirm()
			}
			m.view = m.draw()
			return m, nil
		}
		if len(m.screens) > 0 {
			pop, cmd := m.topScreen().Key(m, code)
			if pop {
				m.popScreen()
			}
			m.view = m.draw()
			return m, cmd
		}
		if m.dialogue != nil {
			cmd := m.handleDialogueKey(code)
			m.normalizeDialogue()
			m.view = m.draw()
			return m, cmd
		}
		switch code {
		case tea.KeyEscape, 'm':
			if !m.game.Fighting() && m.width >= 40 && m.height >= 14 {
				m.pushScreen(newStartMenu())
			}
		case 'z', tea.KeyEnter, tea.KeySpace, 'e':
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
		cmd := m.syncDialogue()
		m.view = m.draw()
		return m, cmd
	default:
		return m, nil
	}
}

func (m *Model) syncDialogue() tea.Cmd {
	msg := m.game.Snapshot.Message
	if msg.ID == i18n.None {
		if m.dialogue != nil && m.dialogue.fromGame {
			m.dialogue = nil
		}
		return nil
	}
	if m.dialogue != nil && m.dialogue.fromGame && m.dialogue.message == msg {
		return nil
	}
	if m.dialogue != nil && !m.dialogue.fromGame {
		return nil
	}
	d := newGameDialogue(msg)
	m.dialogue = d
	m.normalizeDialogue()
	if m.dialogue == d && d.phase == phaseTyping {
		return m.tickCmd()
	}
	return nil
}

func (m *Model) handleDialogueTick(msg dialogueTickMsg) tea.Cmd {
	d := m.dialogue
	if d == nil || d.gen != msg.gen || d.phase != phaseTyping {
		return nil
	}
	pages := m.dialoguePages(d, m.layout())
	idx := min(d.page, len(pages)-1)
	total := 0
	if idx >= 0 {
		total = pages[idx].clusters
	}
	if d.revealed < total {
		d.revealed++
	}
	if d.revealed >= total {
		d.phase = phaseWaiting
		d.gen++
		return nil
	}
	return m.tickCmd()
}

func (m *Model) effectivePhase(d *Dialogue) dialoguePhase {
	if d.phase == phaseTyping {
		pages := m.dialoguePages(d, m.layout())
		idx := min(d.page, len(pages)-1)
		if idx >= 0 && d.revealed >= pages[idx].clusters {
			return phaseWaiting
		}
	}
	return d.phase
}

func (m *Model) closeGameDialogue() tea.Cmd {
	m.game.Confirm()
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
		return nil
	case dialogueMulti:
		switch code {
		case 'w', tea.KeyUp:
			if d.cursor > 0 {
				d.cursor--
			}
			m.normalizeDialogue()
		case 's', tea.KeyDown:
			if d.cursor < len(d.items)-1 {
				d.cursor++
			}
			m.normalizeDialogue()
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
		return nil
	default:
		if d.fromGame && m.game.Fighting() {
			switch code {
			case 'w', tea.KeyUp:
				m.move(game.Up)
				return nil
			case 's', tea.KeyDown:
				m.move(game.Down)
				return nil
			case 'a', tea.KeyLeft:
				m.move(game.Left)
				return nil
			case 'd', tea.KeyRight:
				m.move(game.Right)
				return nil
			}
		}
		phase := m.effectivePhase(d)
		switch code {
		case 'z', tea.KeyEnter, tea.KeySpace, 'e':
			if phase == phaseTyping {
				pages := m.dialoguePages(d, m.layout())
				idx := min(d.page, len(pages)-1)
				if idx >= 0 {
					d.revealed = pages[idx].clusters
				}
				d.phase = phaseWaiting
				d.gen++
				return nil
			}
			pages := m.dialoguePages(d, m.layout())
			idx := min(d.page, len(pages)-1)
			if idx < len(pages)-1 {
				d.page = idx + 1
				d.revealed = 0
				d.gen++
				if d.kind == dialogueSign {
					d.phase = phaseWaiting
					return nil
				}
				d.phase = phaseTyping
				return m.tickCmd()
			}
			return m.closeGameDialogue()
		case 'x', tea.KeyEscape:
			if d.fromGame && m.game.Fighting() {
				return nil
			}
			if d.fromGame {
				m.game.Confirm()
				return m.syncDialogue()
			}
			m.dialogue = nil
			return nil
		}
		return nil
	}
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
