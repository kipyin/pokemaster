package ui

import (
	"bytes"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func terminal(t *testing.T, name string) Terminal {
	t.Helper()
	for _, key := range []string{"TERM", "TMUX", "STY", "SSH_TTY", "SSH_CONNECTION", "COLORTERM"} {
		t.Setenv(key, "")
	}
	t.Setenv("TERM_PROGRAM", name)
	return Detect(true)
}

func TestAppleTerminalNoKittyBytes(t *testing.T) {
	for _, name := range []string{"Apple_Terminal", "unknown", ""} {
		t.Run(name, func(t *testing.T) {
			terminal(t, name)
			t.Setenv("TERM", "xterm-256color")
			caps := Detect(true)
			if caps.Kitty || caps.Profile != colorprofile.ANSI256 {
				t.Fatal(caps)
			}
			auto := New(3, "auto", caps)
			auto.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
			if auto.Init() != nil || !strings.Contains(auto.View().Content, "2 Half-Block") || strings.Contains(auto.View().Content, "不支持") {
				t.Fatal("auto should start in Half-Block without probing")
			}
			m := New(3, "kitty", caps)
			m.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
			for _, code := range []rune{'1', '3', '1'} {
				m.Update(tea.KeyPressMsg{Code: code})
				v := m.View()
				if len(v.Images) != 0 || strings.Contains(v.Content, "\x1b_G") {
					t.Fatal("unsafe view")
				}
				if code == '1' && (!strings.Contains(v.Content, "不支持") || !strings.Contains(v.Content, "Half-Block")) {
					t.Fatal("missing fallback warning")
				}
			}
			var output bytes.Buffer
			p := tea.NewProgram(m, m.Protocol(), tea.WithColorProfile(caps.Profile),
				tea.WithWindowSize(60, 20), tea.WithInput(strings.NewReader("31q")),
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

func TestSwitchResizeAndBattle(t *testing.T) {
	m := New(3, "auto", terminal(t, "ghostty"))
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
	for _, size := range [][2]int{{60, 20}, {310, 100}, {2, 2}, {0, 0}, {80, 24}} {
		w, h := size[0], size[1]
		m.Update(tea.WindowSizeMsg{Width: w, Height: h})
		for _, code := range []rune{'2', '3', '1'} {
			press(code)
			v := m.View()
			if !v.AltScreen || m.game.Snapshot != before {
				t.Fatal("changed world")
			}
			if v.Content != "" && strings.Count(v.Content, "\n") >= h {
				t.Fatal("overflow")
			}
			for _, line := range strings.Split(v.Content, "\n") {
				if ansi.StringWidth(line) > w {
					t.Fatal("row overflow")
				}
			}
			if w >= 60 && !strings.Contains(v.Content, "Q 退出") {
				t.Errorf("cut off quit hint at %dx%d", w, h)
			}
			if w >= 60 && ((len(v.Images) > 0) != (code == '1') || strings.Contains(v.Content, "▀") != (code == '2') || !strings.Contains(v.Content, "攻击") || !strings.Contains(v.Content, "逃跑")) {
				t.Fatal("wrong battle view")
			}
		}
	}
	key := m.View().Images[0].Key
	press('d')
	if key == "" || m.View().Images[0].Key != key {
		t.Fatal("menu change should reuse Kitty image")
	}
	press(tea.KeySpace)
	if m.game.Fighting() || m.game.Pos != before.Pos {
		t.Fatal(m.game.Snapshot)
	}
	press(tea.KeyEnter)
	if m.game.Message != "" {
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
