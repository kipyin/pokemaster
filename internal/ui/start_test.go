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
		left := strings.Index(line, "┌")
		right := strings.Index(line, "┐")
		if left >= 0 && right > left {
			top = i
			width = ansi.StringWidth(line[left : right+len("┐")])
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
			for _, want := range []string{"暂停", "▸ 设置", "退出"} {
				if !strings.Contains(plain, want) {
					t.Fatalf("missing %q in %q", want, plain)
				}
			}
			for _, unwanted := range []string{"队伍", "背包", "训练家", "地点"} {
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
	if len(entries) != 2 || entries[0].ID != "options" || entries[1].ID != "exit" {
		t.Fatalf("default entries = %+v", entries)
	}
	if entries[0].LabelKey != i18n.MenuStartOptions || entries[1].LabelKey != i18n.MenuStartExit {
		t.Fatalf("default entry labels = %+v", entries)
	}

	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	start, ok := m.topScreen().(*startMenu)
	if !ok || start.cursor != 1 {
		t.Fatalf("Start cursor = %+v", m.topScreen())
	}
	pressKey(m, tea.KeyPressMsg{Code: 'w'})
	if start.cursor != 0 {
		t.Fatalf("cursor after W = %d, want 0", start.cursor)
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
	if start.cursor != 0 {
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
	pressKey(m, tea.KeyPressMsg{Code: 's'})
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
		pressKey(m, tea.KeyPressMsg{Code: 's'})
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
			if bottom-top+1 != 4 {
				t.Fatalf("%dx%d %s two-entry panel height = %d, want 4", tc.width, tc.height, lang, bottom-top+1)
			}
			lines := strings.Split(plain, "\n")
			left := ansi.StringWidth(lines[top][:strings.Index(lines[top], "┌")])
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
	if !strings.Contains(plain, "* Options") || strings.Contains(plain, "▸") {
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
				{ID: "hidden", LabelKey: i18n.MenuStartTrainer, Visible: false},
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
		if strings.Contains(plain, "Trainer") {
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

	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m.game.Battle = game.Battle{Wild: game.Bud, HP: 10, MaxHP: 10}
	before := m.game.Snapshot
	pressKey(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	if len(m.screens) != 0 || m.game.Snapshot != before {
		t.Fatal("Esc/M must not open Start during battle")
	}

	m2 := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m2.game.Battle = game.Battle{Wild: game.Bud, HP: 10, MaxHP: 10}
	m2.game.Message = game.Message{ID: i18n.Encounter, Wild: game.Bud}
	m2.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	pressKey(m2, tea.KeyPressMsg{Code: 'm'})
	pressKey(m2, tea.KeyPressMsg{Code: tea.KeyEscape})
	if len(m2.screens) != 0 {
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
