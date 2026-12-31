package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

// TextSpeed selects the typewriter delay per character.
type TextSpeed int

const (
	TextSpeedSlow TextSpeed = iota
	TextSpeedMid
	TextSpeedFast
)

func (s TextSpeed) Milliseconds() int {
	switch s {
	case TextSpeedSlow:
		return 28
	case TextSpeedFast:
		return 4
	default:
		return 14
	}
}

func (s TextSpeed) Interval() time.Duration {
	return time.Duration(s.Milliseconds()) * time.Millisecond
}

func (s TextSpeed) String() string {
	switch s {
	case TextSpeedSlow:
		return "slow"
	case TextSpeedFast:
		return "fast"
	default:
		return "mid"
	}
}

// Speaker selects the title color used by a dialogue box.
type Speaker int

const (
	SpeakerNarrator Speaker = iota
	SpeakerMale
	SpeakerFemale
	SpeakerNeutral
)

func (s Speaker) titleToken() Token {
	switch s {
	case SpeakerMale:
		return TokenSpeakerMale
	case SpeakerFemale:
		return TokenSpeakerFemale
	case SpeakerNeutral:
		return TokenSpeakerNeutral
	default:
		return TokenAccentGold
	}
}

// ChoiceIntent maps a confirmation scenario to its safe default.
type ChoiceIntent int

const (
	ChoiceDestructive ChoiceIntent = iota
	ChoiceHealing
)

func (c ChoiceIntent) DefaultYes() bool { return c == ChoiceHealing }

// MultiItem is one row of a multi-select dialogue.
type MultiItem struct {
	Label      i18n.ID
	Args       []any
	Detail     i18n.ID
	DetailArgs []any
	Selected   bool
}

func (it MultiItem) label(l i18n.Locale) string {
	if it.Label == i18n.None {
		return ""
	}
	if len(it.Args) > 0 {
		return l.Format(it.Label, it.Args...)
	}
	return l.Text(it.Label)
}

func (it MultiItem) detail(l i18n.Locale) string {
	if it.Detail == i18n.None {
		return ""
	}
	if len(it.DetailArgs) > 0 {
		return l.Format(it.Detail, it.DetailArgs...)
	}
	return l.Text(it.Detail)
}

type dialogueKind int

const (
	dialogueMessage dialogueKind = iota
	dialogueSign
	dialogueYesNo
	dialogueMulti
)

type dialoguePhase int

const (
	phaseTyping dialoguePhase = iota
	phaseWaiting
	phaseChoice
	phaseMulti
)

type dialogueText struct {
	id   i18n.ID
	args []any
	raw  string
}

func (t dialogueText) text(l i18n.Locale) string {
	if t.raw != "" {
		return t.raw
	}
	if t.id == i18n.None {
		return ""
	}
	if len(t.args) > 0 {
		return l.Format(t.id, t.args...)
	}
	return l.Text(t.id)
}

type dialoguePage struct {
	lines    []string
	clusters int
}

type Dialogue struct {
	kind      dialogueKind
	phase     dialoguePhase
	speaker   Speaker
	title     i18n.ID
	fromGame  bool
	message   game.Message
	body      dialogueText
	page      int
	revealed  int
	pending   *dialogueTickMsg
	choiceYes bool
	onChoice  func(bool)
	items     []MultiItem
	selected  []bool
	cursor    int
	offset    int
	onMulti   func([]bool)
}

type dialogueTickMsg struct{ revealed int }

func newGameDialogue(msg game.Message) *Dialogue {
	d := &Dialogue{fromGame: true, message: msg, speaker: SpeakerNarrator, phase: phaseTyping}
	switch msg.ID {
	case i18n.Healed:
		d.speaker, d.title = SpeakerNeutral, i18n.DialogueSpeakerAhe
	case i18n.Villager:
		d.speaker, d.title = SpeakerFemale, i18n.DialogueSpeakerVillager
	case i18n.BridgeKeeper:
		d.speaker, d.title = SpeakerMale, i18n.DialogueSpeakerBridgeKeeper
	case i18n.Sign:
		d.kind, d.speaker, d.title, d.phase = dialogueSign, SpeakerNeutral, i18n.DialogueSpeakerSign, phaseWaiting
	}
	return d
}

// NewYesNoDialogue builds a Yes/No choice with the scenario default selected.
func NewYesNoDialogue(title, prompt i18n.ID, intent ChoiceIntent) *Dialogue {
	return &Dialogue{
		kind: dialogueYesNo, phase: phaseChoice, speaker: SpeakerNeutral, title: title,
		body: dialogueText{id: prompt}, choiceYes: intent.DefaultYes(),
	}
}

// NewMultiDialogue builds a multi-select list with optional initial checks.
func NewMultiDialogue(title, prompt i18n.ID, items []MultiItem) *Dialogue {
	selected := make([]bool, len(items))
	for i, item := range items {
		selected[i] = item.Selected
	}
	return &Dialogue{
		kind: dialogueMulti, phase: phaseMulti, speaker: SpeakerNeutral, title: title,
		body: dialogueText{id: prompt}, items: append([]MultiItem(nil), items...), selected: selected,
	}
}

func (d *Dialogue) titleText(l i18n.Locale) string {
	if d.title == i18n.None {
		return ""
	}
	return l.Text(d.title)
}

func (d *Dialogue) titleToken() Token {
	if d.title == i18n.None {
		return ""
	}
	return d.speaker.titleToken()
}

func (d *Dialogue) bodyText(l i18n.Locale) string {
	if d.fromGame {
		return gameMessageBody(l, d.message)
	}
	return d.body.text(l)
}

func gameMessageBody(l i18n.Locale, msg game.Message) string {
	switch msg.ID {
	case i18n.Healed:
		return l.Text(i18n.DialogueBodyHealed)
	case i18n.Villager:
		return l.Text(i18n.DialogueBodyVillager)
	case i18n.BridgeKeeper:
		return l.Text(i18n.DialogueBodyBridgeKeeper)
	case i18n.Sign:
		return l.Text(i18n.DialogueBodySign)
	case i18n.BattleBlocked, i18n.BattleSwitch, i18n.BattleFainted:
		return l.Format(msg.ID, speciesName(l, msg.Lead))
	case i18n.BattleUsedItem:
		return l.Format(msg.ID, l.Text(msg.Item.Info().Name), speciesName(l, msg.Target))
	case i18n.BattlePoisonVictory, i18n.Encounter, i18n.BattleCaught, i18n.BattleBrokeFree:
		return l.Format(msg.ID, speciesName(l, msg.Wild))
	case i18n.Exchange:
		return l.Format(msg.ID, speciesName(l, msg.Lead), msg.Hit, speciesName(l, msg.Wild), msg.Counter)
	case i18n.BattleWildBlocked, i18n.Victory:
		return l.Format(msg.ID, speciesName(l, msg.Lead), msg.Hit, speciesName(l, msg.Wild))
	case i18n.Defeat:
		return l.Format(msg.ID, speciesName(l, msg.Lead))
	default:
		return l.Text(msg.ID)
	}
}

func (d *Dialogue) pages(l i18n.Locale, layout Layout, width, maxLines int) []dialoguePage {
	if maxLines < 1 {
		maxLines = 1
	}
	if width < 1 {
		width = 1
	}
	lines := layout.Wrap(d.bodyText(l), width)
	if len(lines) == 0 {
		lines = []string{""}
	}
	var pages []dialoguePage
	for i := 0; i < len(lines); i += maxLines {
		end := min(i+maxLines, len(lines))
		chunk := lines[i:end]
		total := 0
		for _, line := range chunk {
			total += len(clusters(line))
		}
		pages = append(pages, dialoguePage{lines: chunk, clusters: total})
	}
	if len(pages) == 0 {
		pages = append(pages, dialoguePage{lines: []string{""}})
	}
	return pages
}

// A shorter translation or a layout with fewer pages may already be complete.
// Keep the original page and reveal count until the player advances.
func (d *Dialogue) typing(pages []dialoguePage) bool {
	return d.phase == phaseTyping && d.page < len(pages) && d.revealed < pages[d.page].clusters
}

func (m *Model) tickCmd() tea.Cmd {
	d := m.dialogue
	if d == nil || d.pending != nil || !m.viewportReady() || len(m.screens) > 0 || d.phase != phaseTyping {
		return nil
	}
	if !d.typing(m.dialoguePages(d, m.layout())) {
		return nil
	}
	return d.scheduleTick(m.textSpeed)
}

func (d *Dialogue) scheduleTick(speed TextSpeed) tea.Cmd {
	// Only this tick may advance this page, even if a dialogue is closed and reopened.
	tick := &dialogueTickMsg{revealed: d.revealed + 1}
	d.pending = tick
	return tea.Tick(speed.Interval(), func(time.Time) tea.Msg {
		return tick
	})
}
