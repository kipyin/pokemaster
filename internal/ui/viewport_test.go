package ui

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func TestOverlayViewports(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, wide := range []bool{false, true} {
			for _, frame := range []Frame{FrameClear, FrameDouble, FrameRound} {
				for _, mode := range []string{"chars", "halfblock", "kitty", "fallback"} {
					name := fmt.Sprintf("%s/wide=%t/frame=%d/%s", lang, wide, frame, mode)
					t.Run(name, func(t *testing.T) {
						program := "Apple_Terminal"
						if mode == "kitty" {
							program = "ghostty"
						} else if mode == "fallback" {
							mode = "kitty"
						}
						caps := terminal(t, program)
						caps.AmbiguousWide = wide
						m := New(3, mode, caps, lang)
						m.SetFrame(frame)
						m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
						checkOverlayFlow(t, m)
					})
				}
			}
		}
	}
}

func checkOverlayFlow(t *testing.T, m *Model) {
	t.Helper()
	l := m.locale
	g := m.Frame().Glyphs()
	cursor, more := "▸ ", "▼"
	if m.terminal.AmbiguousWide {
		cursor, more = "* ", "v"
	}
	full := tea.WindowSizeMsg{Width: 80, Height: 24}
	compact := tea.WindowSizeMsg{Width: 40, Height: 14}
	keys := make(map[int]string)
	for _, size := range []tea.WindowSizeMsg{compact, full} {
		m.Update(size)
		if m.terminal.Kitty {
			if images := m.View().Images; len(images) != 1 || images[0].Key == "" {
				t.Fatal("missing map image")
			}
			keys[size.Width] = m.View().Images[0].Key
		}
	}
	m.game.HP = 27
	check := func(name string, title i18n.ID, fullWidth, compactWidth int, want ...string) {
		t.Run(name, func(t *testing.T) {
			before, depth := m.game.Snapshot, len(m.screens)
			for _, size := range []tea.WindowSizeMsg{full, {Width: 39, Height: 14}, compact, {Width: 40, Height: 13}, full} {
				m.Update(size)
				v := m.View()
				if m.game.Snapshot != before || len(m.screens) != depth {
					t.Fatalf("%v changed world or screen stack", size)
				}
				if strings.Contains(v.Content, "\x1b_G") || !utf8.ValidString(v.Content) || strings.ContainsRune(v.Content, utf8.RuneError) {
					t.Fatalf("%v leaked graphics bytes or broke a character", size)
				}
				if size.Width < 40 || size.Height < 14 {
					if v.Content != l.Text(i18n.Resize) || len(v.Images) != 0 {
						t.Fatalf("%v expected only the resize prompt", size)
					}
					continue
				}
				if key := keys[size.Width]; key != "" {
					checkMapKey(t, v, key)
				} else if len(v.Images) != 0 {
					t.Fatalf("%v unexpected image on a text terminal", size)
				}
				plain := checkViewBounds(t, m, size.Width, size.Height)
				expected := want
				switch title {
				case i18n.MenuOptionsPanelTitle:
					if size == full {
						expected = append(expected, "27/32", l.Format(i18n.MenuOptionsMilliseconds, 14))
					}
				case i18n.DialogueChoose:
					remaining := 2
					if size == compact {
						remaining = 3
					}
					expected = append(expected, more+" "+l.Format(i18n.DialogueMoreItems, remaining))
				case i18n.DialogueSpeakerSign:
					action := i18n.UIClose
					if l == i18n.EN && size == compact {
						action = i18n.DialogueContinue
						expected = append(expected, more+" "+g.Vertical)
					}
					expected = append(expected, "Z "+l.Text(action))
				}
				for _, text := range expected {
					if !strings.Contains(plain, text) {
						t.Errorf("%v missing %q", size, text)
					}
				}
				label := " " + l.Text(title) + " "
				line := lineContaining(t, plain, label)
				width := fullWidth
				if size == compact {
					width = compactWidth
				}
				if got := panelWidthAround(line, label, g.TopLeft, g.TopRight); got != width {
					t.Errorf("%v panel width = %d, want %d in %q", size, got, width, line)
				}
			}
		})
	}

	pressRune(m, 'm')
	check("start", i18n.MenuStartTitle, 26, 18, cursor+l.Text(i18n.MenuStartOptions), l.Text(i18n.MenuStartExit), "27/32", "W/S", "Z", "X", "Q")
	pressRune(m, 'z')
	pressRune(m, 's')
	check("options", i18n.MenuOptionsPanelTitle, 46, 38, cursor+l.Text(i18n.MenuOptionsFrame), l.Text(frameKey(m.Frame())), l.Text(i18n.MenuOptionsPreview), "A/D", "Esc/X")
	pressRune(m, 'q')
	check("exit", i18n.MenuStartTitle, 80, 40, l.Text(i18n.MenuStartExitPrompt), cursor+l.Text(i18n.DialogueNo), "Z "+l.Text(i18n.UIConfirm), "X "+l.Text(i18n.UICancel))
	for range 3 {
		pressRune(m, 'x')
	}

	m.game.Message = game.Message{ID: i18n.Villager}
	m.Update(full)
	check("typing", i18n.DialogueSpeakerVillager, 80, 40, "▌", "Z "+l.Text(i18n.DialogueComplete))
	pressRune(m, 'z')
	check("message", i18n.DialogueSpeakerVillager, 80, 40, "Z "+l.Text(i18n.DialogueContinue))
	pressRune(m, 'z')
	m.game.Message = game.Message{ID: i18n.Sign}
	m.Update(full)
	check("sign", i18n.DialogueSpeakerSign, 60, 36, "27/32")
	pressRune(m, 'x')

	m.dialogue = newMessageDialogue(SpeakerNarrator, i18n.DialogueSpeakerNarrator, dialogueText{raw: strings.Repeat(l.Text(i18n.DialogueBodyVillager)+"\n", 6)})
	pressRune(m, 'z')
	check("paged", i18n.DialogueSpeakerNarrator, 80, 40, more+" "+g.Vertical, "Z "+l.Text(i18n.DialogueContinue))
	pressRune(m, 'x')
	m.OpenYesNo(i18n.DialogueSpeakerAhe, i18n.DialogueChoose, ChoiceHealing, nil)
	check("choice", i18n.DialogueSpeakerAhe, 80, 40, cursor+l.Text(i18n.DialogueYes), "X "+l.Text(i18n.UICancel))
	pressRune(m, 'x')
	m.OpenMultiSelect(i18n.DialogueChoose, i18n.DialogueChoose, []MultiItem{
		{Label: i18n.DialogueBodyVillager, Detail: i18n.DialogueMemberDetail, DetailArgs: []any{l.Text(i18n.Star), 12, 27, 32}},
		{Label: i18n.Bud}, {Label: i18n.Moth}, {Label: i18n.Ray}, {Label: i18n.Star},
	}, nil)
	pressRune(m, 'z')
	check("multi", i18n.DialogueChoose, 80, 40, cursor+"[x]", "27/32", "Z "+l.Text(i18n.DialogueToggle), "Enter "+l.Text(i18n.UIConfirm), "X "+l.Text(i18n.UICancel))
}

func TestOverlaySwitchesPreserveProgressAndRandomSequence(t *testing.T) {
	m := New(3, "auto", terminal(t, "ghostty"), i18n.EN)
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	full := tea.WindowSizeMsg{Width: 80, Height: 24}
	m.Update(full)
	control := newMenuModel(t, i18n.EN, 80, 24, "chars")
	now := time.Unix(10, 0)
	m.now = func() time.Time { return now }
	control.now = m.now
	play := func(keys string) {
		t.Helper()
		for _, key := range keys {
			now = now.Add(time.Second)
			pressRune(control, key)
			pressRune(m, key)
			if m.game.Snapshot != control.game.Snapshot {
				t.Fatalf("worlds diverged on %q: %+v vs %+v", key, m.game.Snapshot, control.game.Snapshot)
			}
		}
	}
	switchViews := func(depth int) {
		t.Helper()
		before := m.game.Snapshot
		for _, size := range []tea.WindowSizeMsg{{Width: 40, Height: 14}, {Width: 0, Height: 0}, full, {Width: 40, Height: 13}, full} {
			m.Update(size)
			for _, key := range "l231" {
				pressRune(m, key)
				if len(m.screens) != depth || m.game.Snapshot != before {
					t.Fatalf("switch %q at %v changed the screen stack or game", key, size)
				}
			}
		}
	}
	for _, key := range "mzsd" {
		pressRune(m, key)
	}
	switchViews(2)
	if m.Frame() != FrameDouble || optionsScreenOf(t, m).cursor != 1 {
		t.Fatal("lost the selected frame row")
	}
	for _, key := range "qwq" {
		pressRune(m, key)
	}
	switchViews(3)
	if !m.confirmOpen() || !strings.Contains(viewPlain(m), "▸ "+m.locale.Text(i18n.DialogueYes)) {
		t.Fatal("lost the exit selection")
	}
	pressRune(m, 'x')
	if optionsScreenOf(t, m).cursor != 1 {
		t.Fatal("exit cancellation lost the selected frame row")
	}
	pressRune(m, 'x')
	pressRune(m, 's')
	switchViews(1)
	if !strings.Contains(viewPlain(m), "▸ "+m.locale.Text(i18n.MenuStartExit)) {
		t.Fatal("lost the selected Start entry")
	}
	pressRune(m, 'm')

	play("aawe")
	if m.game.Message.ID != i18n.Villager {
		t.Fatal("expected to be talking to the villager")
	}
	pressRune(m, 'q')
	switchViews(1)
	pressRune(m, 'x')
	if m.dialogue == nil || m.dialogue.phase != phaseTyping || m.dialogue.revealed != 0 {
		t.Fatal("lost the underlying dialogue")
	}
	play("xddsss")
	if !m.game.Fighting() {
		t.Fatal("route did not exercise a seeded encounter")
	}
	play("zz")
	if m.game.Message.ID != i18n.Exchange {
		t.Fatal("expected a seeded damage exchange")
	}
}

func TestKittyMapLeavesOverlayCellsVisible(t *testing.T) {
	for _, tc := range []struct {
		width, height int
		start, sign   image.Rectangle
		dialogueTop   int
	}{
		{80, 24, image.Rect(52, 2, 78, 6), image.Rect(10, 3, 70, 13), 16},
		{40, 14, image.Rect(21, 1, 39, 5), image.Rect(2, 0, 38, 7), 7},
	} {
		t.Run(fmt.Sprintf("%dx%d", tc.width, tc.height), func(t *testing.T) {
			m := New(3, "kitty", terminal(t, "ghostty"), i18n.EN)
			size := tea.WindowSizeMsg{Width: tc.width, Height: tc.height}
			m.Update(size)
			m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
			mapArea := image.Rect(0, 0, tc.width, tc.height-hudRows)
			bottom := image.Rect(0, tc.dialogueTop, tc.width, tc.height)
			check := func(name string, panels ...image.Rectangle) {
				t.Helper()
				for y := range mapArea.Dy() {
					for x := range mapArea.Dx() {
						cell := image.Pt(x, y)
						want := 1
						for _, panel := range panels {
							if cell.In(panel) {
								want = 0
							}
						}
						got := 0
						for _, im := range m.View().Images {
							box := image.Rect(im.X, im.Y, im.X+im.Width, im.Y+im.Height)
							if cell.In(box) && (im.Clip == nil || cell.In(*im.Clip)) {
								got++
							}
						}
						if got != want {
							t.Errorf("%s cell %v covered by %d images, want %d", name, cell, got, want)
							return
						}
					}
				}
			}
			pressRune(m, 'm')
			check("start", tc.start)
			pressRune(m, 'q')
			check("exit", tc.start, bottom)
			pressRune(m, 'x')
			pressRune(m, 'z')
			check("options", mapArea)
			pressRune(m, 'x')
			pressRune(m, 'x')
			check("map")
			m.game.Message = game.Message{ID: i18n.Sign}
			m.Update(size)
			check("sign", tc.sign)
			pressRune(m, 'q')
			check("exit over sign", tc.sign, bottom)
			pressRune(m, 'x')
			pressRune(m, 'x')
			m.game.Message = game.Message{ID: i18n.Villager}
			m.Update(size)
			check("dialogue", bottom)
		})
	}
}

func checkMapKey(t *testing.T, v tea.View, key string) {
	t.Helper()
	if len(v.Images) == 0 {
		t.Fatal("lost the cached map")
	}
	for _, im := range v.Images {
		if im.Key != key {
			t.Fatalf("map image key = %q, want %q", im.Key, key)
		}
	}
}
