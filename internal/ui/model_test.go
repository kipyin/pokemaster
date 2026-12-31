package ui

import (
	"bytes"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func terminal(t *testing.T, name string) Terminal {
	t.Helper()
	for _, key := range []string{"TERM", "TMUX", "STY", "SSH_TTY", "SSH_CONNECTION", "COLORTERM", "RUNEWIDTH_EASTASIAN"} {
		t.Setenv(key, "")
	}
	t.Setenv("TERM_PROGRAM", name)
	return Detect(true)
}

func TestAppleTerminalNoKittyBytes(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		half, warning := "2 Half-Block", "No Kitty"
		if lang == i18n.ZH {
			half, warning = "2 半块", "不支持"
		}
		for _, name := range []string{"Apple_Terminal", "unknown", "", "ghostty/tmux", "kitty/screen"} {
			t.Run(string(lang)+"/"+name, func(t *testing.T) {
				program, mux, _ := strings.Cut(name, "/")
				terminal(t, program)
				t.Setenv("TERM", "xterm-256color")
				if mux != "" {
					t.Setenv("TERM", mux+"-256color")
				}
				caps := Detect(true)
				if caps.Kitty || caps.Profile != colorprofile.ANSI256 {
					t.Fatal(caps)
				}
				auto := New(3, "auto", caps, lang)
				auto.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
				if auto.Init() != nil || !strings.Contains(auto.View().Content, half) || strings.Contains(auto.View().Content, warning) {
					t.Fatal("auto should start in Half-Block without probing")
				}
				m := New(3, "kitty", caps, lang)
				m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
				for _, code := range []rune{'1', '3', '1'} {
					m.Update(tea.KeyPressMsg{Code: code})
					v := m.View()
					if len(v.Images) != 0 || strings.Contains(v.Content, "\x1b_G") {
						t.Fatal("unsafe view")
					}
					if code == '1' && (!strings.Contains(v.Content, warning) || !strings.Contains(v.Content, half)) {
						t.Fatal("missing fallback warning")
					}
				}
				var output bytes.Buffer
				p := tea.NewProgram(m, m.Protocol(), tea.WithColorProfile(caps.Profile),
					tea.WithWindowSize(60, 20), tea.WithInput(strings.NewReader("mzsdl13qzxx3l1Lq")),
					tea.WithOutput(&output), tea.WithoutSignalHandler())
				if _, err := p.Run(); err != nil {
					t.Fatal(err)
				}
				if output.Len() == 0 || bytes.Contains(output.Bytes(), []byte("\x1b_G")) {
					t.Fatal("unsafe terminal stream")
				}
			})
		}
	}
}

func TestCapabilityPrecedence(t *testing.T) {
	terminal(t, "Apple_Terminal")
	t.Setenv("TERM", "xterm-kitty")
	t.Setenv("COLORTERM", "truecolor")
	if c := Detect(true); c.Kitty || c.Profile != colorprofile.TrueColor {
		t.Fatal(c)
	}
	terminal(t, "ghostty")
	if !Detect(true).Kitty || Detect(false).Kitty {
		t.Fatal("TTY check")
	}
	t.Setenv("TMUX", "session")
	if Detect(true).Kitty {
		t.Fatal("multiplexer should disable images")
	}
}

func TestBattleDialogueKeepsHUDVisible(t *testing.T) {
	for _, l := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 40, Height: 14}} {
			m := New(3, "chars", terminal(t, "Apple_Terminal"), l)
			for range 3 {
				m.game.Move(game.Down)
			}
			m.Update(size)
			check := func(selected, action i18n.ID, player, wild string) {
				t.Helper()
				plain := checkViewBounds(t, m, size.Width, size.Height)
				for _, want := range []string{player, wild, "[" + l.Text(selected) + "]", "A/D", "Space", l.Text(action)} {
					if !strings.Contains(plain, want) {
						t.Fatalf("%s %v missing %q:\n%s", l, size, want, plain)
					}
				}
			}
			check(i18n.Attack, i18n.DialogueComplete, "32/32", "16/16")
			pressRune(m, 'z')
			check(i18n.Attack, i18n.UIConfirm, "32/32", "16/16")
			pressRune(m, 'z')
			check(i18n.Attack, i18n.DialogueComplete, "28/32", "8/16")
			pressRune(m, 'd')
			check(i18n.Run, i18n.DialogueComplete, "28/32", "8/16")
			pressRune(m, 'z')
			check(i18n.Run, i18n.UIConfirm, "28/32", "8/16")
			pressRune(m, 'z')
			if m.game.Message.ID != i18n.Escaped || strings.Contains(viewPlain(m), "A/D") {
				t.Fatal("confirming Run should leave battle and hide its controls")
			}
		}
	}
}

func TestSwitchResizeAndBattle(t *testing.T) {
	m := New(3, "auto", terminal(t, "ghostty"), i18n.ZH)
	now := time.Unix(10, 0)
	m.now = func() time.Time { return now }
	press := func(key rune) { m.Update(tea.KeyPressMsg{Code: key}) }
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.Init() == nil || len(m.View().Images) != 0 || !strings.Contains(m.View().Content, "▀") {
		t.Error("keep map playable while waiting for image geometry")
	}
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty, CellWidth: 10, CellHeight: 20})
	if len(m.View().Images) != 1 {
		t.Fatal("expected Kitty on Ghostty")
	}
	checkLayouts(t, m, "WASD")
	press('s')
	press(tea.KeyDown)
	if m.game.Pos.Y != 14 {
		t.Fatal("missed throttle")
	}
	for range 2 {
		now = now.Add(110 * time.Millisecond)
		press(tea.KeyDown)
	}
	if !m.game.Fighting() {
		t.Fatal(m.game.Snapshot)
	}
	before := m.game.Snapshot
	checkLayouts(t, m, "A/D")
	key := m.View().Images[0].Key
	press('d')
	if key == "" || m.View().Images[0].Key != key {
		t.Fatal("menu change should reuse Kitty image")
	}
	press(tea.KeySpace)
	press(tea.KeySpace)
	if m.game.Fighting() || m.game.Pos != before.Pos {
		t.Fatal(m.game.Snapshot)
	}
	checkLayouts(t, m)
	press(tea.KeyEnter)
	press(tea.KeyEnter)
	if m.game.Message.ID != i18n.None {
		t.Fatal("did not close")
	}
	for _, k := range []tea.KeyPressMsg{{Code: 'q'}, {Code: 'c', Mod: tea.ModCtrl}} {
		_, cmd := m.Update(k)
		if cmd == nil {
			t.Fatal("missing quit")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatal("wrong command")
		}
	}
}

// Cycle through every renderer and language, leaving the model in Kitty mode.
func checkLayouts(t *testing.T, m *Model, actions ...string) {
	t.Helper()
	before := m.game.Snapshot
	required := append(actions, "Space", "1/2/3", "L", "Q")
	for _, size := range [][2]int{{60, 20}, {310, 100}, {2, 2}, {0, 0}, {40, 14}, {80, 24}} {
		w, h := size[0], size[1]
		m.Update(tea.WindowSizeMsg{Width: w, Height: h})
		for _, code := range []rune{'2', '3', '1'} {
			m.Update(tea.KeyPressMsg{Code: code})
			for _, quit := range []string{"Q Quit", "Q 退出"} {
				m.Update(tea.KeyPressMsg{Code: 'l'})
				v := m.View()
				if !v.AltScreen || m.game.Snapshot != before {
					t.Fatal("view change altered the world")
				}
				if v.Content != "" && strings.Count(v.Content, "\n") >= h {
					t.Fatalf("too many rows at %dx%d", w, h)
				}
				for line := range strings.SplitSeq(v.Content, "\n") {
					if ansi.StringWidth(line) > w {
						t.Fatalf("row exceeds %d columns: %q", w, ansi.Strip(line))
					}
				}
				if w < 40 {
					continue
				}
				if (len(v.Images) > 0) != (code == '1') || strings.Contains(v.Content, "▀") != (code == '2') {
					t.Fatalf("wrong renderer for key %c", code)
				}
				if m.dialogue == nil {
					controls := ansi.Strip(v.Content[strings.LastIndexByte(v.Content, '\n')+1:])
					for _, key := range required {
						if !strings.Contains(controls, key) {
							t.Fatalf("missing %q at width %d in %q", key, w, controls)
						}
					}
					if w >= 60 && !strings.Contains(controls, quit) {
						t.Fatalf("missing %q at width %d in %q", quit, w, controls)
					}
				}
			}
		}
	}
}

func TestModifiedKeysDoNotAct(t *testing.T) {
	for _, mod := range []tea.KeyMod{tea.ModCtrl, tea.ModAlt} {
		for _, code := range []rune{'d', tea.KeyDown, 'e', '3', 'q', 'l'} {
			m := New(3, "auto", terminal(t, "Apple_Terminal"), i18n.EN)
			for range 5 {
				m.game.Move(game.Up)
			}
			m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
			before := m.View().Content
			_, cmd := m.Update(tea.KeyPressMsg{Code: code, Mod: mod})
			if cmd != nil || m.View().Content != before {
				t.Errorf("modified key %v/%v acted", mod, code)
			}
		}
	}
}

func TestBlockedInputDoesNotThrottle(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 40, 14, "chars")
	now := time.Unix(10, 0)
	m.now = func() time.Time { return now }
	press := func(key rune) { m.Update(tea.KeyPressMsg{Code: key}) }
	for range 5 {
		press('w')
		now = now.Add(time.Second)
	}
	press('w') // Already facing the lab attendant.
	press('a')
	if m.game.Pos.X != 6 {
		t.Fatal("bumping into the attendant delayed a valid move")
	}
}

func TestLongHUDLabel(t *testing.T) {
	m := New(3, "chars", terminal(t, "Apple_Terminal"), i18n.EN)
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	for line := range strings.SplitSeq(m.hud(strings.Repeat("界", 40)), "\n") {
		if ansi.StringWidth(line) != 40 {
			t.Fatalf("incorrect HUD width: %q", line)
		}
	}
}

func TestLanguageSwitchPreservesState(t *testing.T) {
	m := New(3, "auto", terminal(t, "Apple_Terminal"), i18n.ZH)
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	now := time.Unix(10, 0)
	m.now = func() time.Time { return now }
	press := func(keys string) {
		for _, key := range keys {
			now = now.Add(time.Second)
			m.Update(tea.KeyPressMsg{Code: key})
		}
	}
	check := func(want ...string) {
		t.Helper()
		content := ansi.Strip(m.View().Content)
		for _, s := range want {
			if !strings.Contains(content, s) {
				t.Fatalf("missing %q in %q", s, content)
			}
		}
	}
	toggle := func(key string, want ...string) {
		t.Helper()
		before := m.game.Snapshot
		press(key)
		if m.game.Snapshot != before {
			t.Fatalf("language switch changed %+v to %+v", before, m.game.Snapshot)
		}
		check(want...)
	}

	toggle("l", "Mossbrook Town", "Twinkle", "2 Half-Block", "Tall grass", "Q Quit")
	press("wwwwwe")
	press("e")
	check("Ahe", "full HP", "Continue")
	toggle("L", "阿禾", "HP 已回满", "继续")
	toggle("l", "Ahe", "full HP", "Continue")
	press("e")
	check("Research Lab", "Twinkle")
	press("ssssssss")
	press("e")
	check("wild Bubbleray", "appears")
	toggle("L", "泡鳐", "出现了")
	press("e")
	press("e")
	check("星团造成", "泡鳐反击")
	toggle("l", "Twinkle dealt", "Bubbleray hit back")
	press("de")
	press("e")
	check("slipped away")
	toggle("L", "逃跑成功")
	press("e")
	check("17,16")
}

func TestKittyProbeFallback(t *testing.T) {
	m := New(3, "auto", terminal(t, "ghostty"), i18n.EN)
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	if !strings.Contains(m.View().Content, "Checking Kitty") {
		t.Fatal("missing probe status")
	}
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks})
	if len(m.View().Images) != 0 || !strings.Contains(m.View().Content, "No Kitty > 2 Half-Block") {
		t.Fatal("failed probe should leave the map playable in Half-Block")
	}
	m.Update(tea.KeyPressMsg{Code: 'L'})
	if !strings.Contains(m.View().Content, "Kitty 不支持 > 2 半块") {
		t.Fatal("fallback status did not change language")
	}
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	if len(m.View().Images) != 1 {
		t.Fatal("ignored a late Kitty confirmation on a direct Ghostty connection")
	}
}

func TestDialogueMessagesFitNarrowView(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, id := range []i18n.ID{
			i18n.Healed, i18n.Villager, i18n.BridgeKeeper, i18n.Sign,
			i18n.Encounter, i18n.Exchange, i18n.Victory, i18n.Defeat, i18n.Escaped,
		} {
			for _, width := range []int{40, 60, 80, 100} {
				m := New(3, "chars", terminal(t, "Apple_Terminal"), lang)
				m.Update(tea.WindowSizeMsg{Width: width, Height: 20})
				m.game.Message = game.Message{ID: id, Wild: game.Ray, Hit: 9, Counter: 6}
				m.Update(tea.WindowSizeMsg{Width: width, Height: 20})
				m.Update(tea.KeyPressMsg{Code: 'z'})
				content := m.View().Content
				if strings.Contains(content, "%!") {
					t.Errorf("%s message %d at width %d has format error", lang, id, width)
				}
				if strings.Count(content, "\n") >= 20 {
					t.Errorf("%s message %d at width %d exceeds rows", lang, id, width)
				}
				for _, line := range strings.Split(ansi.Strip(content), "\n") {
					if ansi.StringWidth(line) > width {
						t.Fatalf("%s message %d at width %d row width %d: %q", lang, id, width, ansi.StringWidth(line), line)
					}
				}
			}
		}
	}
}
