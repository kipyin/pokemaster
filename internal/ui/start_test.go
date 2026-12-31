package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func newMenuModel(t *testing.T, lang i18n.Locale, width, height int, mode string) *Model {
	t.Helper()
	m := New(3, mode, terminal(t, "Apple_Terminal"), lang)
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return m
}

func pressKey(m *Model, msg tea.KeyPressMsg) tea.Cmd {
	_, cmd := m.Update(msg)
	return cmd
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func checkViewBounds(t *testing.T, m *Model, width, height int) string {
	t.Helper()
	plain := viewPlain(m)
	lines := strings.Split(plain, "\n")
	if len(lines) != height {
		t.Fatalf("%dx%d rows = %d", width, height, len(lines))
	}
	for _, line := range lines {
		if m.layout().StringWidth(line) != width {
			t.Fatalf("%dx%d row width %d: %q", width, height, m.layout().StringWidth(line), line)
		}
	}
	return plain
}

func startPanelWidth(plain string) (width, top, bottom int) {
	top, bottom = -1, -1
	for i, line := range strings.Split(plain, "\n") {
		for rest := line; ; {
			left := strings.Index(rest, "┌")
			if left < 0 {
				break
			}
			right := strings.Index(rest[left:], "┐")
			if right < 0 {
				break
			}
			right += left
			top = i
			width = ansi.StringWidth(rest[left : right+len("┐")])
			rest = rest[right+len("┐"):]
		}
		if strings.Contains(line, "└") {
			bottom = i
		}
	}
	return width, top, bottom
}

func TestStartMenuOpenCloseAndBlocking(t *testing.T) {
	cases := []struct {
		name       string
		open, shut tea.KeyPressMsg
	}{
		{"esc-esc", tea.KeyPressMsg{Code: tea.KeyEscape}, tea.KeyPressMsg{Code: tea.KeyEscape}},
		{"esc-x", tea.KeyPressMsg{Code: tea.KeyEscape}, tea.KeyPressMsg{Code: 'x'}},
		{"esc-m", tea.KeyPressMsg{Code: tea.KeyEscape}, tea.KeyPressMsg{Code: 'm'}},
		{"m-x", tea.KeyPressMsg{Code: 'm'}, tea.KeyPressMsg{Code: 'x'}},
		{"m-esc", tea.KeyPressMsg{Code: 'm'}, tea.KeyPressMsg{Code: tea.KeyEscape}},
		{"m-m", tea.KeyPressMsg{Code: 'm'}, tea.KeyPressMsg{Code: 'm'}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newMenuModel(t, i18n.ZH, 80, 24, "chars")
			before := m.game.Snapshot
			if cmd := pressKey(m, tc.open); cmd != nil {
				t.Fatal("opening Start returned a command")
			}
			if len(m.screens) != 1 {
				t.Fatalf("screens = %d, want 1", len(m.screens))
			}
			plain := checkViewBounds(t, m, 80, 24)
			for _, want := range []string{"暂停", "▸ 队伍", "背包", "设置", "退出", "训练家", "星团", "苔溪镇"} {
				if !strings.Contains(plain, want) {
					t.Fatalf("missing %q in %q", want, plain)
				}
			}
			for _, unwanted := range []string{"图鉴", "存档", "玩家卡", "徽章"} {
				if strings.Contains(plain, unwanted) {
					t.Fatalf("unexpected %q in %q", unwanted, plain)
				}
			}
			// Keys pressed inside the menu never move the player or reach map actions.
			for _, code := range []rune{'w', 'a', 's', 'd', 'z', 'e'} {
				pressKey(m, tea.KeyPressMsg{Code: code})
				if m.game.Snapshot != before {
					t.Fatalf("menu key %q changed the world", code)
				}
			}
			// Return to the root Start menu, then close it with the tested key.
			for len(m.screens) > 1 {
				pressKey(m, tea.KeyPressMsg{Code: tea.KeyEscape})
			}
			if cmd := pressKey(m, tc.shut); cmd != nil {
				t.Fatal("closing Start returned a command")
			}
			if len(m.screens) != 0 {
				t.Fatalf("screens after close = %d", len(m.screens))
			}
			if m.game.Snapshot != before {
				t.Fatal("closing Start changed the world")
			}
			if strings.Contains(viewPlain(m), "暂停") {
				t.Fatal("Start panel remained after close")
			}
		})
	}

	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	before := m.game.Snapshot
	pressKey(m, tea.KeyPressMsg{Code: 'x'})
	if len(m.screens) != 0 || m.game.Snapshot != before {
		t.Fatal("X on the map must stay inert")
	}
}

func TestStartEntriesAndOptionsSeam(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	entries := m.startEntries()
	if len(entries) != 4 || entries[0].ID != "party" || entries[1].ID != "bag" ||
		entries[2].ID != "options" || entries[3].ID != "exit" {
		t.Fatalf("default entries = %+v", entries)
	}
	wantLabels := []i18n.ID{i18n.MenuStartParty, i18n.MenuStartBag, i18n.MenuStartOptions, i18n.MenuStartExit}
	for i, want := range wantLabels {
		if entries[i].LabelKey != want {
			t.Fatalf("default entry %d label = %v, want %v", i, entries[i].LabelKey, want)
		}
	}

	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	start, ok := m.topScreen().(*startMenu)
	if !ok || start.cursor != 0 {
		t.Fatalf("Start cursor = %+v", m.topScreen())
	}
	pressKey(m, tea.KeyPressMsg{Code: 'w'})
	if start.cursor != 0 {
		t.Fatalf("cursor after W = %d, want 0", start.cursor)
	}
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	if start.cursor != 2 {
		t.Fatalf("cursor after S S = %d, want 2", start.cursor)
	}

	// The default options factory is a real returnable screen.
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	if len(m.screens) != 2 {
		t.Fatalf("screens after Options = %d, want 2", len(m.screens))
	}
	if plain := viewPlain(m); !strings.Contains(plain, "Options") || !strings.Contains(plain, "Back") {
		t.Fatalf("Options screen missing: %q", plain)
	}
	pressKey(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if len(m.screens) != 1 || m.topScreen() != start {
		t.Fatal("Esc should pop one level back to Start with its cursor intact")
	}
	if start.cursor != 2 {
		t.Fatalf("cursor changed after returning: %d", start.cursor)
	}

	// A registered screen replaces the factory without touching the Start renderer.
	custom := newStartMenu()
	m.RegisterScreen("options", func() Screen { return custom })
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	if m.topScreen() != custom {
		t.Fatal("registered Options screen was not opened")
	}
	pressKey(m, tea.KeyPressMsg{Code: 'x'})
	if len(m.screens) != 1 {
		t.Fatal("X should pop the registered screen")
	}
}

func TestStartExitConfirmation(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	for range 3 {
		pressKey(m, tea.KeyPressMsg{Code: 's'})
	}
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	if len(m.screens) != 2 {
		t.Fatalf("screens after Exit = %d, want 2", len(m.screens))
	}
	confirm, ok := m.topScreen().(*confirmScreen)
	if !ok {
		t.Fatalf("top screen = %T, want *confirmScreen", m.topScreen())
	}
	if confirm.dialogue.choiceYes {
		t.Fatal("exit confirmation must default to No")
	}
	plain := checkViewBounds(t, m, 80, 24)
	for _, want := range []string{"Quit the game?", "Yes", "No", "Z Confirm", "X Cancel"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing %q in %q", want, plain)
		}
	}

	// Confirming the default No returns to Start without quitting.
	if cmd := pressKey(m, tea.KeyPressMsg{Code: 'z'}); cmd != nil {
		t.Fatal("confirming No returned a command")
	}
	if len(m.screens) != 1 {
		t.Fatalf("screens after No = %d, want 1", len(m.screens))
	}

	// Cancel returns to Start.
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	if cmd := pressKey(m, tea.KeyPressMsg{Code: 'x'}); cmd != nil {
		t.Fatal("cancelling exit returned a command")
	}
	if len(m.screens) != 1 {
		t.Fatalf("screens after cancel = %d, want 1", len(m.screens))
	}

	// Selecting Yes and confirming quits.
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	pressKey(m, tea.KeyPressMsg{Code: 'w'})
	confirm = m.topScreen().(*confirmScreen)
	if !confirm.dialogue.choiceYes {
		t.Fatal("W should move the confirmation to Yes")
	}
	if cmd := pressKey(m, tea.KeyPressMsg{Code: 'z'}); !isQuit(cmd) {
		t.Fatal("confirming Yes did not quit")
	}

	// Enter, Space, and E all confirm; A/D and arrows select.
	for _, confirmKey := range []tea.KeyPressMsg{
		{Code: tea.KeyEnter}, {Code: tea.KeySpace}, {Code: 'e'},
	} {
		m := newMenuModel(t, i18n.ZH, 40, 14, "chars")
		pressKey(m, tea.KeyPressMsg{Code: 'm'})
		for range 3 {
			pressKey(m, tea.KeyPressMsg{Code: 's'})
		}
		pressKey(m, tea.KeyPressMsg{Code: 'z'})
		pressKey(m, tea.KeyPressMsg{Code: 'd'})
		if m.topScreen().(*confirmScreen).dialogue.choiceYes {
			t.Fatal("D should select No")
		}
		pressKey(m, tea.KeyPressMsg{Code: 'a'})
		if !m.topScreen().(*confirmScreen).dialogue.choiceYes {
			t.Fatal("A should select Yes")
		}
		if cmd := pressKey(m, confirmKey); !isQuit(cmd) {
			t.Fatalf("%v did not confirm Yes", confirmKey)
		}
	}
}

func TestQQuitAndConfirmationRules(t *testing.T) {
	// No overlay: Q exits immediately.
	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	if cmd := pressKey(m, tea.KeyPressMsg{Code: 'q'}); !isQuit(cmd) {
		t.Fatal("Q with no overlay should quit immediately")
	}

	// Start open: Q opens exit confirmation instead of quitting.
	m = newMenuModel(t, i18n.EN, 80, 24, "chars")
	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	if cmd := pressKey(m, tea.KeyPressMsg{Code: 'q'}); cmd != nil {
		t.Fatal("Q with Start open must not quit")
	}
	if len(m.screens) != 2 || !m.confirmOpen() {
		t.Fatalf("Q with Start open did not open confirmation: %d screens", len(m.screens))
	}
	if m.topScreen().(*confirmScreen).dialogue.choiceYes {
		t.Fatal("Q confirmation must default to No")
	}
	// A second Q does not stack another confirmation.
	pressKey(m, tea.KeyPressMsg{Code: 'q'})
	if len(m.screens) != 2 {
		t.Fatalf("second Q stacked screens: %d", len(m.screens))
	}
	pressKey(m, tea.KeyPressMsg{Code: 'x'})
	if len(m.screens) != 1 {
		t.Fatalf("cancel from Q confirmation left %d screens", len(m.screens))
	}

	// Q from a sub-screen returns to that sub-screen on cancel.
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	pressKey(m, tea.KeyPressMsg{Code: 'q'})
	if len(m.screens) != 3 || !m.confirmOpen() {
		t.Fatalf("Q from Options left %d screens", len(m.screens))
	}
	pressKey(m, tea.KeyPressMsg{Code: 'x'})
	if len(m.screens) != 2 || m.confirmOpen() {
		t.Fatalf("cancel from Options confirmation left %d screens", len(m.screens))
	}

	// Q with an open dialogue opens confirmation and preserves the dialogue.
	md := newMenuModel(t, i18n.EN, 80, 24, "chars")
	md.game.Message = game.Message{ID: i18n.Villager}
	md.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	dialogue := md.dialogue
	if dialogue == nil {
		t.Fatal("game message dialogue did not open")
	}
	if cmd := pressKey(md, tea.KeyPressMsg{Code: 'q'}); cmd != nil {
		t.Fatal("Q with dialogue open must not quit")
	}
	if !md.confirmOpen() || md.dialogue != dialogue {
		t.Fatal("Q with dialogue open should overlay confirmation")
	}
	pressKey(md, tea.KeyPressMsg{Code: 'x'})
	if md.confirmOpen() || md.dialogue != dialogue || len(md.screens) != 0 {
		t.Fatal("cancelling Q confirmation lost the underlying dialogue")
	}

	// Ctrl+C always hard-exits.
	for _, setup := range []func(*Model){
		func(m *Model) {},
		func(m *Model) { pressKey(m, tea.KeyPressMsg{Code: 'm'}) },
		func(m *Model) {
			pressKey(m, tea.KeyPressMsg{Code: 'm'})
			pressKey(m, tea.KeyPressMsg{Code: 'q'})
		},
	} {
		mc := newMenuModel(t, i18n.EN, 80, 24, "chars")
		setup(mc)
		if cmd := pressKey(mc, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}); !isQuit(cmd) {
			t.Fatal("Ctrl+C must always quit")
		}
	}
}

func TestGlobalSwitchesPreserveMenuState(t *testing.T) {
	m := newMenuModel(t, i18n.ZH, 80, 24, "chars")
	before := m.game.Snapshot
	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	start := m.topScreen().(*startMenu)
	if start.cursor != 1 {
		t.Fatalf("cursor = %d, want 1", start.cursor)
	}

	pressKey(m, tea.KeyPressMsg{Code: 'l'})
	if m.locale != i18n.EN {
		t.Fatalf("locale = %q, want en", m.locale)
	}
	if start.cursor != 1 || len(m.screens) != 1 || m.game.Snapshot != before {
		t.Fatal("language switch lost menu or world state")
	}
	plain := viewPlain(m)
	if !strings.Contains(plain, "Pause") || !strings.Contains(plain, "Exit") || strings.Contains(plain, "设置") {
		t.Fatalf("menu did not re-render in English: %q", plain)
	}

	for _, code := range []rune{'2', '3', '1'} {
		pressKey(m, tea.KeyPressMsg{Code: code})
		if start.cursor != 1 || len(m.screens) != 1 || m.game.Snapshot != before {
			t.Fatalf("renderer switch %q lost menu state", code)
		}
	}

	// Global switches also keep confirmation state.
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	pressKey(m, tea.KeyPressMsg{Code: 'w'})
	confirm := m.topScreen().(*confirmScreen)
	pressKey(m, tea.KeyPressMsg{Code: 'l'})
	pressKey(m, tea.KeyPressMsg{Code: '3'})
	if !confirm.dialogue.choiceYes || len(m.screens) != 2 || m.game.Snapshot != before {
		t.Fatal("global switch changed confirmation state")
	}
}

func TestStartLayoutContract(t *testing.T) {
	for _, tc := range []struct {
		width, height int
		wantColumn    int
	}{
		{80, 24, 26},
		{40, 14, 18},
	} {
		for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
			m := newMenuModel(t, lang, tc.width, tc.height, "chars")
			if got := m.startColumnWidth(); got != tc.wantColumn {
				t.Fatalf("%dx%d column width = %d, want %d", tc.width, tc.height, got, tc.wantColumn)
			}
			pressKey(m, tea.KeyPressMsg{Code: 'm'})
			plain := checkViewBounds(t, m, tc.width, tc.height)
			panelWidth, top, bottom := startPanelWidth(plain)
			if panelWidth != tc.wantColumn {
				t.Fatalf("%dx%d %s panel width = %d, want %d", tc.width, tc.height, lang, panelWidth, tc.wantColumn)
			}
			if top < 0 || bottom <= top || bottom >= tc.height-hudRows {
				t.Fatalf("%dx%d %s panel rows = %d..%d, map limit %d", tc.width, tc.height, lang, top, bottom, tc.height-hudRows)
			}
			if bottom-top+1 != 6 {
				t.Fatalf("%dx%d %s four-entry panel height = %d, want 6", tc.width, tc.height, lang, bottom-top+1)
			}
			lines := strings.Split(plain, "\n")
			left := ansi.StringWidth(lines[top][:strings.LastIndex(lines[top], "┌")])
			if tc.width-left-panelWidth != startRightMargin(tc.width) {
				t.Fatalf("%dx%d right margin = %d, want %d", tc.width, tc.height, tc.width-left-panelWidth, startRightMargin(tc.width))
			}
		}
	}

	// Ambiguous-wide terminals fall back to ASCII cursor and keep the same size.
	m := newMenuModel(t, i18n.EN, 40, 14, "chars")
	m.terminal.AmbiguousWide = true
	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	plain := checkViewBounds(t, m, 40, 14)
	if !strings.Contains(plain, "* Party") || strings.Contains(plain, "▸") {
		t.Fatalf("ambiguous-wide cursor fallback missing: %q", plain)
	}
	if width, _, _ := startPanelWidth(plain); width != 18 {
		t.Fatalf("ambiguous-wide panel width = %d, want 18", width)
	}
}

func TestStartProviderExtension(t *testing.T) {
	providers := []StartProvider{
		func(m *Model) []StartEntry {
			return []StartEntry{
				{ID: "party", LabelKey: i18n.MenuStartParty, Visible: true},
				{ID: "bag", LabelKey: i18n.MenuStartBag, Visible: true},
				{ID: "hidden", LabelKey: i18n.MenuStartLocation, Visible: false},
			}
		},
		coreStartProvider,
	}
	for _, tc := range []struct {
		width, height int
		wantColumn    int
	}{
		{80, 24, 26},
		{40, 14, 18},
	} {
		m := newMenuModel(t, i18n.EN, tc.width, tc.height, "chars")
		m.SetStartProviders(providers...)
		entries := m.startEntries()
		var ids []string
		for _, entry := range entries {
			ids = append(ids, entry.ID)
		}
		if got := strings.Join(ids, ","); got != "party,bag,options,exit" {
			t.Fatalf("provider order = %q", got)
		}
		pressKey(m, tea.KeyPressMsg{Code: 'm'})
		plain := checkViewBounds(t, m, tc.width, tc.height)
		for _, label := range []string{"Party", "Bag", "Options", "Exit"} {
			if !strings.Contains(plain, label) {
				t.Fatalf("%dx%d missing %q in %q", tc.width, tc.height, label, plain)
			}
		}
		if strings.Contains(plain, "Location") {
			t.Fatalf("%dx%d rendered an invisible entry", tc.width, tc.height)
		}
		if width, _, _ := startPanelWidth(plain); width != tc.wantColumn {
			t.Fatalf("%dx%d four-entry panel width = %d, want %d", tc.width, tc.height, width, tc.wantColumn)
		}
		for range 3 {
			pressKey(m, tea.KeyPressMsg{Code: 's'})
		}
		start := m.topScreen().(*startMenu)
		if start.cursor != 3 {
			t.Fatalf("%dx%d cursor = %d, want 3", tc.width, tc.height, start.cursor)
		}
		if plain := viewPlain(m); !strings.Contains(plain, "▸ Exit") {
			t.Fatalf("%dx%d selected Exit not visible: %q", tc.width, tc.height, plain)
		}
	}
}

func TestStartResizeGuardAndBattle(t *testing.T) {
	for _, size := range [][2]int{{39, 13}, {2, 2}} {
		m := New(3, "chars", terminal(t, "Apple_Terminal"), i18n.EN)
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		pressKey(m, tea.KeyPressMsg{Code: tea.KeyEscape})
		pressKey(m, tea.KeyPressMsg{Code: 'm'})
		if len(m.screens) != 0 {
			t.Fatalf("%dx%d entered a menu below the size guard", size[0], size[1])
		}
		if viewPlain(m) == "" {
			t.Fatalf("%dx%d missing resize guard", size[0], size[1])
		}
		if size[0] >= 20 && !strings.Contains(viewPlain(m), "Resize the window") {
			t.Fatalf("%dx%d missing resize guard text", size[0], size[1])
		}
	}

	hasStart := func(m *Model) bool {
		for _, screen := range m.screens {
			if _, ok := screen.(*startMenu); ok {
				return true
			}
		}
		return false
	}

	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m.game.Battle = game.Battle{Wild: game.Bud, HP: 10, MaxHP: 10}
	before := m.game.Snapshot
	pressKey(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	if hasStart(m) || m.game.Snapshot != before || m.battleScreen() == nil {
		t.Fatal("Esc/M must not open Start during battle")
	}

	m2 := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m2.game.Battle = game.Battle{Wild: game.Bud, HP: 10, MaxHP: 10}
	m2.game.Message = game.Message{ID: i18n.Encounter, Wild: game.Bud}
	m2.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	pressKey(m2, tea.KeyPressMsg{Code: 'm'})
	pressKey(m2, tea.KeyPressMsg{Code: tea.KeyEscape})
	if hasStart(m2) {
		t.Fatal("Esc/M must not open Start during a battle message")
	}
}

func TestStartKittyCacheAndNoGraphics(t *testing.T) {
	m := New(3, "auto", terminal(t, "ghostty"), i18n.EN)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	if len(m.View().Images) != 1 {
		t.Fatal("expected a Kitty image")
	}
	key := m.View().Images[0].Key
	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'l'})
	checkMapKey(t, m.View(), key)
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	checkMapKey(t, m.View(), key)
	pressKey(m, tea.KeyPressMsg{Code: 'x'})
	checkMapKey(t, m.View(), key)

	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{80, 24}, {40, 14}} {
			a := New(3, "kitty", terminal(t, "Apple_Terminal"), lang)
			a.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			pressKey(a, tea.KeyPressMsg{Code: 'm'})
			for _, code := range []rune{'s', 'w', 'l', '1', '2', '3', 'q', 'x', 'm'} {
				pressKey(a, tea.KeyPressMsg{Code: code})
				v := a.View()
				if len(v.Images) != 0 || strings.Contains(v.Content, "\x1b_G") {
					t.Fatalf("%dx%d %s non-graphics terminal received graphics output", size[0], size[1], lang)
				}
			}
		}
	}
}

func TestResizeGuardBlocksHiddenActions(t *testing.T) {
	for _, path := range []string{"", "m", "mzs", "mzqw"} {
		t.Run("keys_"+path, func(t *testing.T) {
			m := newMenuModel(t, i18n.EN, 40, 14, "chars")
			for _, key := range path {
				pressRune(m, key)
			}
			before, depth := m.game.Snapshot, len(m.screens)
			m.Update(tea.WindowSizeMsg{Width: 40, Height: 13})
			for _, key := range "zdsmx" {
				if pressRune(m, key) != nil || len(m.screens) != depth || m.game.Snapshot != before || m.Frame() != FrameClear {
					t.Fatalf("guard let %q act on hidden content", key)
				}
			}
			if !isQuit(pressKey(m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})) {
				t.Fatal("guard blocked the emergency exit")
			}
		})
	}
}

func TestStartTrainerCardTracksSnapshot(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{80, 24}, {40, 14}} {
			m := newMenuModel(t, lang, size[0], size[1], "chars")
			m.game.Party[0].HP = 27
			pressKey(m, tea.KeyPressMsg{Code: 'm'})
			plain := checkViewBounds(t, m, size[0], size[1])
			lineContaining(t, plain, lang.Text(i18n.MenuStartTrainer))
			if size[0] == 80 {
				lineContaining(t, plain, lang.Format(i18n.MenuStartTrainerSummary, lang.Text(i18n.Star), 12, 27, 32))
				lineContaining(t, plain, lang.Text(i18n.Town))
				lineContaining(t, plain, lang.Format(i18n.MenuStartPartyCount, 3, 6))
				lineContaining(t, plain, lang.Format(i18n.MenuStartItemCount, m.game.Snapshot.Bag.Total()))
			} else {
				lineContaining(t, plain, lang.Text(i18n.Star)+" "+lang.Format(i18n.MenuPartyLevel, 12))
				lineContaining(t, plain, lang.Text(i18n.MenuPartyHP)+" "+lang.Format(i18n.MenuPartyHealth, 27, 32))
			}

			m.game.Scene = game.Lab
			m.game.Party[0].HP = 10
			m.game.Party[1].Occupied = false
			m.game.Party[2].Occupied = false
			m.game.Bag[game.PocketItems][0].Count = 0
			items := m.game.Snapshot.Bag.Total()
			m.draw()
			plain = checkViewBounds(t, m, size[0], size[1])
			if size[0] == 80 {
				lineContaining(t, plain, lang.Format(i18n.MenuStartTrainerSummary, lang.Text(i18n.Star), 12, 10, 32))
				lineContaining(t, plain, lang.Text(i18n.Lab))
				lineContaining(t, plain, lang.Format(i18n.MenuStartPartyCount, 1, 6))
				lineContaining(t, plain, lang.Format(i18n.MenuStartItemCount, items))
			} else {
				lineContaining(t, plain, lang.Text(i18n.MenuPartyHP)+" "+lang.Format(i18n.MenuPartyHealth, 10, 32))
			}

			m.game.Party = [6]game.PartySlot{}
			m.game.Bag = game.Bag{}
			m.draw()
			plain = checkViewBounds(t, m, size[0], size[1])
			lineContaining(t, plain, lang.Text(i18n.MenuPartyEmpty))
			if size[0] == 80 {
				lineContaining(t, plain, lang.Format(i18n.MenuStartPartyCount, 0, 6))
				lineContaining(t, plain, lang.Format(i18n.MenuStartItemCount, 0))
			}
		}
	}
}

func TestStartTrainerCardBubblerayValuesFit(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{80, 24}, {40, 14}} {
			m := newMenuModel(t, lang, size[0], size[1], "chars")
			m.game.Party[0].Species = game.Ray
			m.game.Party[0].Level = 10
			m.game.Party[0].HP = 16
			m.game.Party[0].MaxHP = 16
			m.draw()
			pressKey(m, tea.KeyPressMsg{Code: 'm'})
			plain := checkViewBounds(t, m, size[0], size[1])
			if size[0] == 80 {
				lineContaining(t, plain, lang.Format(i18n.MenuStartTrainerSummary, lang.Text(i18n.Ray), 10, 16, 16))
			} else {
				lineContaining(t, plain, lang.Format(i18n.MenuPartyLevel, 10))
				lineContaining(t, plain, lang.Format(i18n.MenuPartyHealth, 16, 16))
			}

			// Three-digit level and HP keep their values; only the name may trim.
			m.game.Party[0].Level = 100
			m.game.Party[0].HP = 100
			m.game.Party[0].MaxHP = 100
			m.draw()
			plain = checkViewBounds(t, m, size[0], size[1])
			lineContaining(t, plain, lang.Format(i18n.MenuPartyLevel, 100))
			lineContaining(t, plain, lang.Format(i18n.MenuPartyHealth, 100, 100))

			// Returning from a sub-screen keeps the same values on the card.
			pressKey(m, tea.KeyPressMsg{Code: 'z'})
			if len(m.screens) != 2 {
				t.Fatalf("%dx%d Start did not open Party", size[0], size[1])
			}
			checkViewBounds(t, m, size[0], size[1])
			pressKey(m, tea.KeyPressMsg{Code: 'x'})
			if len(m.screens) != 1 {
				t.Fatalf("%dx%d Party did not return to Start", size[0], size[1])
			}
			plain = checkViewBounds(t, m, size[0], size[1])
			lineContaining(t, plain, lang.Format(i18n.MenuPartyLevel, 100))
			lineContaining(t, plain, lang.Format(i18n.MenuPartyHealth, 100, 100))
		}
	}
}

func TestStartCrossMenuRoutes(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {40, 14}} {
		m := newMenuModel(t, i18n.EN, size[0], size[1], "chars")
		before := m.game.Snapshot
		pressKey(m, tea.KeyPressMsg{Code: 'm'})
		start := m.topScreen().(*startMenu)

		// Start -> Party -> back to Start with the cursor restored.
		pressKey(m, tea.KeyPressMsg{Code: 'z'})
		if _, ok := m.topScreen().(*partyScreen); !ok || len(m.screens) != 2 {
			t.Fatalf("%dx%d Start did not open Party", size[0], size[1])
		}
		checkViewBounds(t, m, size[0], size[1])
		pressKey(m, tea.KeyPressMsg{Code: 'x'})
		if len(m.screens) != 1 || m.topScreen() != start || start.cursor != 0 {
			t.Fatalf("%dx%d Party did not return to Start", size[0], size[1])
		}

		// Start -> Bag -> Use Potion -> Party targeting -> back to Bag.
		pressKey(m, tea.KeyPressMsg{Code: 's'})
		pressKey(m, tea.KeyPressMsg{Code: 'z'})
		if _, ok := m.topScreen().(*bagScreen); !ok || len(m.screens) != 2 {
			t.Fatalf("%dx%d Start did not open Bag", size[0], size[1])
		}
		pressKey(m, tea.KeyPressMsg{Code: 'z'})
		pressKey(m, tea.KeyPressMsg{Code: 'z'})
		target, ok := m.topScreen().(*partyScreen)
		if !ok || target.mode != partyItemUse || len(m.screens) != 3 {
			t.Fatalf("%dx%d Bag Use did not open Party targeting", size[0], size[1])
		}
		checkViewBounds(t, m, size[0], size[1])
		pressKey(m, tea.KeyPressMsg{Code: 's'})
		pressKey(m, tea.KeyPressMsg{Code: 'z'})
		if len(m.screens) != 2 || m.game.Bag.Count(game.ItemPotion) != 4 || m.game.Party[1].HP != 20 {
			t.Fatalf("%dx%d item use did not return to Bag", size[0], size[1])
		}
		if _, ok := m.topScreen().(*bagScreen); !ok {
			t.Fatalf("%dx%d origin screen lost after item use", size[0], size[1])
		}
		pressKey(m, tea.KeyPressMsg{Code: 'x'})
		if len(m.screens) != 1 || m.topScreen() != start || start.cursor != 1 {
			t.Fatalf("%dx%d Bag did not return to Start", size[0], size[1])
		}

		// Start -> Options -> back; closing Start returns to the map.
		pressKey(m, tea.KeyPressMsg{Code: 's'})
		pressKey(m, tea.KeyPressMsg{Code: 'z'})
		if _, ok := m.topScreen().(*optionsScreen); !ok || len(m.screens) != 2 {
			t.Fatalf("%dx%d Start did not open Options", size[0], size[1])
		}
		pressKey(m, tea.KeyPressMsg{Code: 'x'})
		pressKey(m, tea.KeyPressMsg{Code: 'x'})
		if len(m.screens) != 0 {
			t.Fatalf("%dx%d Start did not close to the map", size[0], size[1])
		}
		if m.game.Snapshot == before {
			t.Fatal("item use did not change the snapshot")
		}
	}
}

func TestStartHotSwitchesPreserveSubScreens(t *testing.T) {
	m := newMenuModel(t, i18n.ZH, 80, 24, "chars")
	m.game.Party[0].HP = 27
	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	bag, ok := m.topScreen().(*bagScreen)
	if !ok {
		t.Fatal("Bag did not open")
	}
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	before := m.game.Snapshot
	for _, code := range []rune{'l', '1', '2', '3', 'l'} {
		pressKey(m, tea.KeyPressMsg{Code: code})
		if len(m.screens) != 2 || m.topScreen() != bag || bag.pocket != game.PocketKey || m.game.Snapshot != before {
			t.Fatalf("switch %q lost Bag state", code)
		}
		plain := checkViewBounds(t, m, 80, 24)
		lineContaining(t, plain, m.layout().Symbols.Cursor+" "+m.locale.Text(i18n.ItemLabKey))
	}
	pressKey(m, tea.KeyPressMsg{Code: 'x'})
	plain := checkViewBounds(t, m, 80, 24)
	lineContaining(t, plain, m.locale.Text(i18n.MenuStartTrainer))
	pressKey(m, tea.KeyPressMsg{Code: 'l'})
	lineContaining(t, checkViewBounds(t, m, 80, 24), "Trainer")
}

func TestStartCardSlotOverride(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	start := m.topScreen().(*startMenu)
	start.card = nil
	m.draw()
	plain := checkViewBounds(t, m, 80, 24)
	if strings.Contains(plain, "Trainer") {
		t.Fatal("nil card slot still rendered the trainer card")
	}
	start.card = func(*Model, Chrome, Layout) (string, int, int, int, int) {
		return "SLOT", 4, 4, 4, 1
	}
	m.draw()
	plain = checkViewBounds(t, m, 80, 24)
	lineContaining(t, plain, "SLOT")
}
