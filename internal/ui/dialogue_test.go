package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func newMessageDialogue(speaker Speaker, title i18n.ID, body dialogueText) *Dialogue {
	return &Dialogue{kind: dialogueMessage, phase: phaseTyping, speaker: speaker, title: title, body: body}
}

func newDialogueModel(t *testing.T, lang i18n.Locale, width, height int, mode string) *Model {
	t.Helper()
	m := New(3, mode, terminal(t, "Apple_Terminal"), lang)
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return m
}

func pressRune(m *Model, code rune) tea.Cmd {
	_, cmd := m.Update(tea.KeyPressMsg{Code: code})
	return cmd
}

func viewPlain(m *Model) string {
	return ansi.Strip(m.View().Content)
}

func TestTextSpeedIntervals(t *testing.T) {
	for _, tc := range []struct {
		speed TextSpeed
		ms    int
	}{
		{TextSpeedSlow, 28}, {TextSpeedMid, 14}, {TextSpeedFast, 4},
	} {
		if tc.speed.Milliseconds() != tc.ms || tc.speed.Interval().Milliseconds() != int64(tc.ms) {
			t.Errorf("speed %v = %d ms, want %d", tc.speed, tc.speed.Milliseconds(), tc.ms)
		}
	}
	m := newDialogueModel(t, i18n.EN, 80, 24, "chars")
	if m.TextSpeed() != TextSpeedMid {
		t.Fatalf("default speed = %v, want Mid", m.TextSpeed())
	}
	m.SetTextSpeed(TextSpeedSlow)
	if m.TextSpeed() != TextSpeedSlow {
		t.Fatal("SetTextSpeed did not apply")
	}
	m.SetTextSpeed(TextSpeed(99))
	if m.TextSpeed() != TextSpeedMid {
		t.Fatal("invalid speed should fall back to Mid")
	}
}

func TestDialogueTypewriterTickStops(t *testing.T) {
	m := newDialogueModel(t, i18n.EN, 80, 24, "chars")
	m.SetTextSpeed(TextSpeedFast)
	m.game.Message = game.Message{ID: i18n.Villager}
	_, cmd := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.dialogue == nil || m.dialogue.phase != phaseTyping || cmd == nil {
		t.Fatal("opening a message should start the typewriter tick")
	}
	var last tea.Msg
	for steps := 0; m.dialogue != nil && m.dialogue.phase == phaseTyping; steps++ {
		if steps > 500 {
			t.Fatal("typewriter did not finish")
		}
		last = cmd()
		_, cmd = m.Update(last)
		if m.dialogue.phase == phaseTyping && cmd == nil {
			t.Fatal("typewriter tick stopped before the page completed")
		}
		if m.dialogue.phase == phaseWaiting && cmd != nil {
			t.Fatal("typewriter tick kept running after completion")
		}
	}
	if cmd != nil {
		t.Fatal("finished page returned a tick command")
	}
	if _, stale := m.Update(last); stale != nil {
		t.Fatal("stale tick should not schedule another tick")
	}
}

func TestDialogueConfirmCompletesThenAdvances(t *testing.T) {
	m := newDialogueModel(t, i18n.EN, 80, 24, "chars")
	m.game.Message = game.Message{ID: i18n.Villager}
	_, cmd := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if cmd == nil || m.dialogue == nil {
		t.Fatal("missing dialogue")
	}
	if got := pressRune(m, 'z'); got != nil {
		t.Fatal("fill should stop the tick")
	}
	if m.dialogue == nil || m.dialogue.phase != phaseWaiting || m.dialogue.page != 0 {
		t.Fatalf("first confirm should only complete page: %+v", m.dialogue)
	}
	if m.game.Message.ID == i18n.None {
		t.Fatal("first confirm closed the message")
	}
	if got := pressRune(m, tea.KeyEnter); got != nil {
		t.Fatal("closing message should not schedule a tick")
	}
	if m.dialogue != nil || m.game.Message.ID != i18n.None {
		t.Fatal("second confirm should close the last page")
	}
}

func TestDialoguePagingLimits(t *testing.T) {
	long := strings.Repeat("你好，世界。这是很长的对话文本，用来测试分页与换行。", 10)
	for _, tc := range []struct {
		width, height int
		lines         int
		content       int
	}{
		{80, 24, 2, 76},
		{40, 14, 4, 36},
	} {
		m := newDialogueModel(t, i18n.ZH, tc.width, tc.height, "chars")
		contentWidth, maxLines, _ := m.dialogueMetrics()
		if contentWidth != tc.content || maxLines != tc.lines {
			t.Fatalf("%dx%d metrics = %d/%d, want %d/%d", tc.width, tc.height, contentWidth, maxLines, tc.content, tc.lines)
		}
		m.dialogue = newMessageDialogue(SpeakerNarrator, i18n.None, dialogueText{raw: long})
		pages := m.dialoguePages(m.dialogue, m.layout())
		if len(pages) < 2 {
			t.Fatalf("%dx%d should paginate long text, got %d page(s)", tc.width, tc.height, len(pages))
		}
		for _, page := range pages {
			if len(page.lines) > tc.lines {
				t.Fatalf("%dx%d page has %d lines, want <= %d", tc.width, tc.height, len(page.lines), tc.lines)
			}
			for _, line := range page.lines {
				if m.layout().StringWidth(line) > tc.content {
					t.Fatalf("%dx%d line width %d > %d: %q", tc.width, tc.height, m.layout().StringWidth(line), tc.content, line)
				}
				if line == "" {
					continue
				}
				first, _ := firstRune(line)
				last, _ := lastRune(line)
				if lineStartForbidden[first] || lineEndForbidden[last] {
					t.Fatalf("%dx%d kinsoku violation: %q", tc.width, tc.height, line)
				}
			}
		}
		m.dialogue.phase = phaseWaiting
		m.draw()
		firstPage := viewPlain(m)
		if !strings.Contains(firstPage, "▼") {
			t.Fatalf("%dx%d first page missing continuation marker", tc.width, tc.height)
		}
		m.dialogue.page = len(pages) - 1
		m.draw()
		lastPage := viewPlain(m)
		if strings.Contains(lastPage, "▼") {
			t.Fatalf("%dx%d last page must not show continuation marker", tc.width, tc.height)
		}
	}
}

func TestYesNoDefaultsAndKeys(t *testing.T) {
	if ChoiceDestructive.DefaultYes() {
		t.Fatal("destructive choices must default to No")
	}
	if !ChoiceHealing.DefaultYes() {
		t.Fatal("healing choices must default to Yes")
	}
	m := newDialogueModel(t, i18n.EN, 80, 24, "chars")
	var results []bool
	m.OpenYesNo(i18n.DialogueSpeakerAhe, i18n.DialogueYes, ChoiceDestructive, func(v bool) {
		results = append(results, v)
	})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.dialogue == nil || m.dialogue.choiceYes {
		t.Fatal("destructive Yes/No should start on No")
	}
	if plain := viewPlain(m); !strings.Contains(plain, "Yes") || !strings.Contains(plain, "No") || !strings.Contains(plain, "Z Confirm") {
		t.Fatalf("missing Yes/No labels: %q", plain)
	}
	pressRune(m, 'w')
	if !m.dialogue.choiceYes {
		t.Fatal("W should move to Yes")
	}
	pressRune(m, 'd')
	if m.dialogue.choiceYes {
		t.Fatal("D should move to No")
	}
	pressRune(m, 'a')
	if !m.dialogue.choiceYes {
		t.Fatal("A should move to Yes")
	}
	pressRune(m, 's')
	if m.dialogue.choiceYes {
		t.Fatal("S should move to No")
	}
	pressRune(m, 'z')
	if m.dialogue != nil || len(results) != 1 || results[0] {
		t.Fatalf("confirm results = %v, dialogue = %v", results, m.dialogue)
	}

	m.OpenYesNo(i18n.DialogueSpeakerAhe, i18n.DialogueYes, ChoiceHealing, func(v bool) {
		results = append(results, v)
	})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.dialogue == nil || !m.dialogue.choiceYes {
		t.Fatal("healing Yes/No should start on Yes")
	}
	pressRune(m, 'x')
	if m.dialogue != nil || len(results) != 2 || results[1] {
		t.Fatalf("cancel results = %v", results)
	}
	m.OpenYesNo(i18n.DialogueSpeakerAhe, i18n.DialogueYes, ChoiceHealing, func(v bool) {
		results = append(results, v)
	})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	pressRune(m, tea.KeyEnter)
	if len(results) != 3 || !results[2] {
		t.Fatalf("Enter confirm results = %v", results)
	}
}

func TestYesNoNarrowInlineFits(t *testing.T) {
	m := newDialogueModel(t, i18n.ZH, 40, 14, "chars")
	m.OpenYesNo(i18n.DialogueSpeakerAhe, i18n.DialogueYes, ChoiceHealing, nil)
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	plain := viewPlain(m)
	if !strings.Contains(plain, "▸ 是") || !strings.Contains(plain, "否") {
		t.Fatalf("narrow Yes/No should inline options: %q", plain)
	}
	lines := strings.Split(plain, "\n")
	if len(lines) != 14 {
		t.Fatalf("rows = %d, want 14", len(lines))
	}
	for _, line := range lines {
		if ansi.StringWidth(line) > 40 {
			t.Fatalf("row exceeds width: %q", line)
		}
	}
}

func TestMultiSelectToggleScrollConfirm(t *testing.T) {
	items := []MultiItem{
		{Label: i18n.Star, Selected: true},
		{Label: i18n.Bud},
		{Label: i18n.Moth},
		{Label: i18n.Ray},
	}
	m := newDialogueModel(t, i18n.ZH, 40, 14, "chars")
	var got []bool
	m.OpenMultiSelect(i18n.DialogueChoose, i18n.DialogueChoose, items, func(sel []bool) {
		got = append([]bool(nil), sel...)
	})
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	plain := viewPlain(m)
	if !strings.Contains(plain, "星团") || !strings.Contains(plain, "芽栗") {
		t.Fatalf("narrow multi missing first rows: %q", plain)
	}
	if strings.Contains(plain, "烛蛾") {
		t.Fatal("narrow multi should show only two items")
	}
	if !strings.Contains(plain, "▼") || !strings.Contains(plain, "还有 2 项") {
		t.Fatalf("narrow multi missing scroll marker: %q", plain)
	}
	pressRune(m, 's')
	pressRune(m, 's')
	plain = viewPlain(m)
	if !strings.Contains(plain, "烛蛾") {
		t.Fatalf("scrolling should reveal third item: %q", plain)
	}
	if m.dialogue.cursor != 2 || m.dialogue.offset != 1 {
		t.Fatalf("cursor/offset = %d/%d, want 2/1", m.dialogue.cursor, m.dialogue.offset)
	}
	pressRune(m, tea.KeySpace)
	if !m.dialogue.selected[2] {
		t.Fatal("Space should toggle on")
	}
	if !strings.Contains(viewPlain(m), "[x]") {
		t.Fatal("checked marker missing")
	}
	pressRune(m, 'z')
	if m.dialogue.selected[2] {
		t.Fatal("Z should toggle off")
	}
	pressRune(m, 'x')
	if m.dialogue != nil || got != nil {
		t.Fatal("cancel should close without confirming")
	}

	m.OpenMultiSelect(i18n.DialogueChoose, i18n.DialogueChoose, []MultiItem{
		{Label: i18n.Star}, {Label: i18n.Bud},
	}, func(sel []bool) {
		got = append([]bool(nil), sel...)
	})
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	pressRune(m, tea.KeyEnter)
	if m.dialogue != nil || len(got) != 2 || got[0] || got[1] {
		t.Fatalf("empty selection confirm = %v", got)
	}

	wideItems := []MultiItem{
		{Label: i18n.Star}, {Label: i18n.Bud}, {Label: i18n.Moth}, {Label: i18n.Ray}, {Label: i18n.Star},
	}
	mw := newDialogueModel(t, i18n.EN, 80, 24, "chars")
	mw.OpenMultiSelect(i18n.DialogueChoose, i18n.DialogueChoose, wideItems, nil)
	mw.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	plain = viewPlain(mw)
	if !strings.Contains(plain, "▼") {
		t.Fatalf("wide multi with overflow missing scroll marker: %q", plain)
	}
	for range 3 {
		pressRune(mw, 's')
	}
	if mw.dialogue.cursor != 3 {
		t.Fatalf("cursor = %d, want 3", mw.dialogue.cursor)
	}
	if plain = viewPlain(mw); !strings.Contains(plain, "1 more") {
		t.Fatalf("wide multi scrolled view missing tail: %q", plain)
	}
	pressRune(mw, 's')
	if mw.dialogue.cursor != 4 {
		t.Fatalf("cursor = %d, want 4", mw.dialogue.cursor)
	}
	for _, line := range strings.Split(viewPlain(mw), "\n") {
		if ansi.StringWidth(line) > 80 {
			t.Fatalf("wide multi row exceeds width: %q", line)
		}
	}
}

func TestSpeakerColors(t *testing.T) {
	cases := []struct {
		id         i18n.ID
		titleColor string
		bodyColor  string
		ansiTitle  string
	}{
		{i18n.Villager, "255;158;196", "255;250;232", "38;5;218"},
		{i18n.BridgeKeeper, "127;200;255", "255;250;232", "38;5;117"},
		{i18n.Healed, "255;223;142", "255;250;232", "38;5;222"},
		{i18n.Encounter, "", "255;250;232", ""},
	}
	for _, tc := range cases {
		m := newDialogueModel(t, i18n.EN, 80, 24, "chars")
		m.terminal.Profile = colorprofile.TrueColor
		m.game.Message = game.Message{ID: tc.id, Wild: game.Ray, Hit: 1, Counter: 1}
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		pressRune(m, 'z')
		content := m.View().Content
		if tc.titleColor != "" && !strings.Contains(content, "38;2;"+tc.titleColor) {
			t.Errorf("%v missing truecolor title %s", tc.id, tc.titleColor)
		}
		if !strings.Contains(content, "38;2;"+tc.bodyColor) {
			t.Errorf("%v missing truecolor body %s", tc.id, tc.bodyColor)
		}
		if tc.ansiTitle != "" {
			ma := newDialogueModel(t, i18n.EN, 80, 24, "chars")
			ma.game.Message = game.Message{ID: tc.id, Wild: game.Ray, Hit: 1, Counter: 1}
			ma.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			pressRune(ma, 'z')
			if !strings.Contains(ma.View().Content, tc.ansiTitle) {
				t.Errorf("%v missing ANSI256 title %s", tc.id, tc.ansiTitle)
			}
		}
	}
}

func TestSignBoardCenteredAndBounds(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {40, 14}} {
		m := New(3, "kitty", terminal(t, "Apple_Terminal"), i18n.ZH)
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m.game.Message = game.Message{ID: i18n.Sign}
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		if m.dialogue == nil || m.dialogue.kind != dialogueSign {
			t.Fatal("sign message did not open a sign dialogue")
		}
		v := m.View()
		if len(v.Images) != 0 || strings.Contains(v.Content, "\x1b_G") {
			t.Fatal("non-graphics terminal received graphics output")
		}
		lines := strings.Split(viewPlain(m), "\n")
		if len(lines) != size[1] {
			t.Fatalf("%dx%d rows = %d", size[0], size[1], len(lines))
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > size[0] {
				t.Fatalf("%dx%d row exceeds width: %q", size[0], size[1], line)
			}
		}
		plain := strings.Join(lines, "\n")
		if !strings.Contains(plain, "告示牌") || !strings.Contains(plain, "苔溪研究所") {
			t.Fatalf("sign text missing: %q", plain)
		}
		top, bottom := -1, -1
		for i, line := range lines {
			if top < 0 && strings.Contains(line, "┌") {
				top = i
			}
			if strings.Contains(line, "└") {
				bottom = i
			}
		}
		if top < 0 || bottom < 0 {
			t.Fatal("sign box borders missing")
		}
		_, _, dialogueBox := m.dialogueMetrics()
		if bottom >= size[1]-dialogueBox {
			t.Fatalf("%dx%d sign overlaps bottom dialogue box: bottom=%d limit=%d", size[0], size[1], bottom, size[1]-dialogueBox)
		}
		boxLine := lines[top]
		left := strings.Index(boxLine, "┌")
		right := strings.Index(boxLine, "┐")
		if left >= 0 && right > left {
			leftMargin := ansi.StringWidth(boxLine[:left])
			boxWidth := ansi.StringWidth(boxLine[left : right+len("┐")])
			rightMargin := size[0] - leftMargin - boxWidth
			if leftMargin-rightMargin > 1 || rightMargin-leftMargin > 1 {
				t.Fatalf("%dx%d sign not centered: margins %d/%d", size[0], size[1], leftMargin, rightMargin)
			}
		}
	}
}

func TestLanguageSwitchPreservesDialogueProgress(t *testing.T) {
	m := newDialogueModel(t, i18n.ZH, 80, 24, "chars")
	m.dialogue = newMessageDialogue(SpeakerNarrator, i18n.None, dialogueText{raw: "第一行内容\n第二行内容\n第三行内容\n第四行内容"})
	pressRune(m, 'z')
	if m.dialogue.page != 0 || m.dialogue.phase != phaseWaiting {
		t.Fatal("first page should be waiting")
	}
	pressRune(m, 'z')
	if m.dialogue.page != 1 || m.dialogue.phase != phaseTyping {
		t.Fatal("second page should be typing")
	}
	m.dialogue.revealed = 3
	before := m.game.Snapshot
	pressRune(m, 'l')
	if m.dialogue == nil || m.dialogue.page != 1 || m.dialogue.phase != phaseTyping || m.dialogue.revealed != 3 {
		t.Fatalf("language switch reset dialogue: %+v", m.dialogue)
	}
	if m.game.Snapshot != before {
		t.Fatal("language switch changed game state")
	}

	mg := newDialogueModel(t, i18n.ZH, 80, 24, "chars")
	mg.game.Message = game.Message{ID: i18n.Healed}
	mg.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	pressRune(mg, 'z')
	if plain := viewPlain(mg); !strings.Contains(plain, "HP 已回满") {
		t.Fatalf("missing Chinese body: %q", plain)
	}
	pressRune(mg, 'l')
	if plain := viewPlain(mg); !strings.Contains(plain, "full HP") || !strings.Contains(plain, "Ahe") {
		t.Fatalf("missing English body after switch: %q", plain)
	}
	if mg.dialogue == nil || mg.dialogue.phase != phaseWaiting || mg.dialogue.page != 0 {
		t.Fatal("language switch changed page progress")
	}
}

func TestResizePreservesDialogueProgress(t *testing.T) {
	m := newDialogueModel(t, i18n.ZH, 80, 24, "chars")
	m.dialogue = newMessageDialogue(SpeakerNarrator, i18n.None, dialogueText{raw: strings.Repeat("你好，世界。", 40)})
	pressRune(m, 'z')
	pressRune(m, 'z')
	m.dialogue.revealed = 3
	before := m.game.Snapshot
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	if m.dialogue == nil {
		t.Fatal("resize closed the dialogue")
	}
	if m.game.Snapshot != before {
		t.Fatal("resize changed game state")
	}
	plain := viewPlain(m)
	lines := strings.Split(plain, "\n")
	if len(lines) > 14 {
		t.Fatalf("rows after resize = %d", len(lines))
	}
	for _, line := range lines {
		if ansi.StringWidth(line) > 40 {
			t.Fatalf("row exceeds width after resize: %q", line)
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.dialogue == nil || m.game.Snapshot != before {
		t.Fatal("resize back lost dialogue or state")
	}
}

func TestKittyKeyStableAcrossDialogue(t *testing.T) {
	m := New(3, "auto", terminal(t, "ghostty"), i18n.EN)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	if len(m.View().Images) != 1 {
		t.Fatal("expected Kitty image")
	}
	key := m.View().Images[0].Key
	m.game.Message = game.Message{ID: i18n.Villager}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if len(m.View().Images) != 1 || m.View().Images[0].Key != key {
		t.Fatal("opening dialogue changed the Kitty image key")
	}
	pressRune(m, 'z')
	if m.View().Images[0].Key != key {
		t.Fatal("completing page changed the Kitty image key")
	}
	pressRune(m, 'l')
	if m.View().Images[0].Key != key {
		t.Fatal("language switch during dialogue changed the Kitty image key")
	}
}

func TestDialogueProgressSurvivesReflow(t *testing.T) {
	m := newDialogueModel(t, i18n.EN, 80, 24, "chars")
	m.dialogue = newMessageDialogue(SpeakerNarrator, i18n.None, dialogueText{raw: "First\nSecond\nThird\nFourth"})
	pressRune(m, 'z')
	tick := pressRune(m, 'z')
	if tick == nil {
		t.Fatal("second page did not start typing")
	}
	_, tick = m.Update(tick())
	for _, size := range []tea.WindowSizeMsg{{Width: 40, Height: 14}, {Width: 1, Height: 1}, {Width: 80, Height: 24}} {
		_, resumed := m.Update(size)
		if size.Width == 40 {
			if _, next := m.Update(tick()); next != nil || strings.Contains(viewPlain(m), "▌") {
				t.Fatal("reflow restarted typing on an earlier page")
			}
		}
		if size.Width == 80 && resumed == nil {
			t.Fatal("returning to the second page did not resume typing")
		}
		d := m.dialogue
		if d == nil || d.page != 1 || d.revealed != 1 || d.phase != phaseTyping {
			t.Fatalf("%dx%d lost second page progress: %+v", size.Width, size.Height, d)
		}
	}
	if !strings.Contains(viewPlain(m), "T▌") {
		t.Fatal("second page did not restore the partially revealed line")
	}
}

func TestDialogueLanguageRoundTripKeepsReveal(t *testing.T) {
	m := newDialogueModel(t, i18n.EN, 40, 14, "chars")
	m.SetTextSpeed(TextSpeedFast)
	m.game.Message = game.Message{ID: i18n.Villager}
	_, tick := m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	for range 18 {
		_, tick = m.Update(tick())
	}
	if tick == nil || m.dialogue.revealed != 18 {
		t.Fatal("expected partial English message")
	}
	pressRune(m, 'l')
	if !strings.Contains(viewPlain(m), i18n.ZH.Text(i18n.DialogueContinue)) {
		t.Fatal("shorter translation should already be complete")
	}
	if _, next := m.Update(tick()); next != nil {
		t.Fatal("completed translation kept ticking")
	}
	if pressRune(m, 'l') == nil || m.dialogue.revealed != 18 || m.dialogue.phase != phaseTyping {
		t.Fatalf("English progress lost: %+v", m.dialogue)
	}
}

func TestMultiSelectRestoresScrollAfterResize(t *testing.T) {
	m := newDialogueModel(t, i18n.EN, 40, 14, "chars")
	m.OpenMultiSelect(i18n.DialogueChoose, i18n.DialogueChoose, []MultiItem{
		{Label: i18n.Star}, {Label: i18n.Bud}, {Label: i18n.Moth}, {Label: i18n.Ray},
	}, nil)
	for _, key := range "ssswz" {
		pressRune(m, key)
	}
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 39, Height: 14}, {Width: 40, Height: 14}} {
		m.Update(size)
	}
	d := m.dialogue
	if d == nil || d.cursor != 2 || d.offset != 2 || !d.selected[2] || !strings.Contains(viewPlain(m), i18n.EN.Text(i18n.Ray)) {
		t.Fatalf("lost scrolled selection: %+v", d)
	}
}

func TestStaleTickCannotAdvanceReopenedDialogue(t *testing.T) {
	m := newDialogueModel(t, i18n.EN, 80, 24, "chars")
	open := func() tea.Cmd {
		m.game.Message = game.Message{ID: i18n.Villager}
		_, tick := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		return tick
	}
	old := open()
	pressRune(m, 'x')
	current := open()
	if _, next := m.Update(old()); next != nil || m.dialogue.revealed != 0 {
		t.Fatal("closed dialogue's tick started a second typewriter")
	}
	if _, next := m.Update(current()); next == nil || m.dialogue.revealed != 1 {
		t.Fatal("current dialogue did not advance exactly once")
	}
}

func TestHiddenDialoguePausesAndResumesOnce(t *testing.T) {
	for _, tc := range []struct {
		name       string
		hide, show tea.Msg
	}{
		{"guard", tea.WindowSizeMsg{Width: 39, Height: 14}, tea.WindowSizeMsg{Width: 40, Height: 14}},
		{"exit", tea.KeyPressMsg{Code: 'q'}, tea.KeyPressMsg{Code: 'x'}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newDialogueModel(t, i18n.EN, 80, 24, "chars")
			m.game.Message = game.Message{ID: i18n.Villager}
			_, tick := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			m.Update(tc.hide)
			if _, next := m.Update(tick()); next != nil || m.dialogue.revealed != 0 {
				t.Fatal("hidden text advanced or kept ticking")
			}
			_, resumed := m.Update(tc.show)
			if resumed == nil || pressRune(m, '2') != nil {
				t.Fatal("expected exactly one tick on return")
			}
			if _, next := m.Update(resumed()); next == nil || m.dialogue.revealed != 1 {
				t.Fatal("resumed typewriter did not advance")
			}
		})
	}
}

func TestClosingModalResumesGameMessageWithoutAdvancing(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  rune
	}{
		{"message", 'z'}, {"message", 'x'},
		{"choice", 'z'}, {"choice", 'x'},
		{"multi", tea.KeyEnter}, {"multi", tea.KeyEscape},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newDialogueModel(t, i18n.EN, 80, 24, "chars")
			m.game.Message = game.Message{ID: i18n.Villager}
			m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			before := m.game.Snapshot
			switch tc.name {
			case "message":
				m.dialogue = newMessageDialogue(SpeakerNarrator, i18n.None, dialogueText{id: i18n.DialogueChoose})
				pressRune(m, 'z')
			case "choice":
				m.OpenYesNo(i18n.None, i18n.DialogueChoose, ChoiceHealing, nil)
			case "multi":
				m.OpenMultiSelect(i18n.None, i18n.DialogueChoose, []MultiItem{{Label: i18n.Star}}, nil)
			}
			cmd := pressRune(m, tc.key)
			if m.game.Snapshot != before {
				t.Fatal("closing a modal confirmed the underlying game message")
			}
			if cmd == nil || !strings.Contains(viewPlain(m), m.locale.Text(i18n.DialogueSpeakerVillager)) {
				t.Fatal("game message did not resume typing")
			}
		})
	}
}
