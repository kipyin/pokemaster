package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/kipyin/pokemaster/internal/config"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func openOptions(t *testing.T, lang i18n.Locale, width, height int, mode string) *Model {
	t.Helper()
	m := newMenuModel(t, lang, width, height, mode)
	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	if len(m.screens) != 2 {
		t.Fatalf("screens after opening Options = %d, want 2", len(m.screens))
	}
	if _, ok := m.topScreen().(*optionsScreen); !ok {
		t.Fatalf("top screen = %T, want *optionsScreen", m.topScreen())
	}
	return m
}

func optionsScreenOf(t *testing.T, m *Model) *optionsScreen {
	t.Helper()
	s, ok := m.topScreen().(*optionsScreen)
	if !ok {
		t.Fatalf("top screen = %T, want *optionsScreen", m.topScreen())
	}
	return s
}

func attachConfig(t *testing.T, m *Model) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pokemaster", "config.json")
	base := config.Default()
	base.Language = string(m.locale)
	base.Renderer = m.rendererSetting()
	base.Frame = int(m.frame)
	base.TextSpeed = m.textSpeed.String()
	m.SetConfig(path, base)
	return path
}

func lineContaining(t *testing.T, plain, needle string) string {
	t.Helper()
	for _, line := range strings.Split(plain, "\n") {
		if strings.Contains(line, needle) {
			return line
		}
	}
	t.Fatalf("no line contains %q in %q", needle, plain)
	return ""
}

func TestOptionsContentAndNoFakeEntries(t *testing.T) {
	for _, tc := range []struct {
		lang   i18n.Locale
		labels []string
		absent []string
	}{
		{
			i18n.ZH,
			[]string{"设置", "选项", "文本速度", "边框", "语言", "渲染器", "CANCEL", "即时预览", "边框样例"},
			[]string{"音效", "按键模式", "战斗场景", "战斗方式", "存档", "Sound", "Button Mode", "Battle Scene", "Battle Style"},
		},
		{
			i18n.EN,
			[]string{"Options", "Settings", "Text Speed", "Frame", "Language", "Renderer", "CANCEL", "Live preview", "Frame samples"},
			[]string{"Sound", "Button Mode", "Battle Scene", "Battle Style", "Save", "音效", "存档"},
		},
	} {
		t.Run(string(tc.lang), func(t *testing.T) {
			m := openOptions(t, tc.lang, 80, 24, "chars")
			plain := checkViewBounds(t, m, 80, 24)
			for _, want := range tc.labels {
				if !strings.Contains(plain, want) {
					t.Fatalf("missing %q in %q", want, plain)
				}
			}
			for _, unwanted := range tc.absent {
				if strings.Contains(plain, unwanted) {
					t.Fatalf("unexpected %q in %q", unwanted, plain)
				}
			}
			s := optionsScreenOf(t, m)
			for i := 0; i < 10; i++ {
				pressKey(m, tea.KeyPressMsg{Code: 's'})
			}
			if s.cursor != optionsRowCount-1 {
				t.Fatalf("cursor = %d, want %d", s.cursor, optionsRowCount-1)
			}
			if optionsRowCount != 5 {
				t.Fatalf("row count = %d, want 4 settings plus CANCEL", optionsRowCount)
			}
		})
	}
}

func TestOptionsLayoutAtBothViewports(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.ZH, i18n.EN} {
		for _, size := range [][2]int{{80, 24}, {40, 14}} {
			m := openOptions(t, lang, size[0], size[1], "chars")
			plain := checkViewBounds(t, m, size[0], size[1])
			for _, line := range strings.Split(plain, "\n") {
				if ansi.StringWidth(line) != size[0] {
					t.Fatalf("%s %dx%d line width = %d: %q", lang, size[0], size[1], ansi.StringWidth(line), line)
				}
			}
			if size[0] == 80 {
				panelTitle := "Settings"
				previewTitle := "Live preview"
				samplesTitle := "Frame samples"
				if lang == i18n.ZH {
					panelTitle, previewTitle, samplesTitle = "选项", "即时预览", "边框样例"
				}
				panelLine := lineContaining(t, plain, " "+panelTitle+" ")
				if width := panelWidthAround(panelLine, panelTitle, "┌", "┐"); width != 46 {
					t.Fatalf("%s 80x24 options panel width = %d, want 46", lang, width)
				}
				previewLine := lineContaining(t, plain, " "+previewTitle+" ")
				if width := panelWidthAround(previewLine, previewTitle, "┌", "┐"); width != 30 {
					t.Fatalf("%s 80x24 preview panel width = %d, want 30", lang, width)
				}
				if !strings.Contains(plain, samplesTitle) {
					t.Fatalf("%s 80x24 missing frame samples strip", lang)
				}
				for _, frame := range []Frame{FrameClear, FrameDouble, FrameRound} {
					label := m.locale.Text(frameKey(frame))
					if !strings.Contains(plain, label) {
						t.Fatalf("%s 80x24 missing frame sample %q", lang, label)
					}
				}
			} else {
				samplesTitle := "Frame samples"
				previewTitle := "Live preview"
				if lang == i18n.ZH {
					samplesTitle, previewTitle = "边框样例", "即时预览"
				}
				if strings.Contains(plain, samplesTitle) {
					t.Fatalf("%s 40x14 should hide the frame sample strip", lang)
				}
				if !strings.Contains(plain, previewTitle) {
					t.Fatalf("%s 40x14 missing one-line preview panel", lang)
				}
				previewLine := lineContaining(t, plain, " "+previewTitle+" ")
				if width := panelWidthAround(previewLine, previewTitle, "┌", "┐"); width != 38 {
					t.Fatalf("%s 40x14 preview panel width = %d, want 38", lang, width)
				}
			}
		}
	}
}

func panelWidthAround(line, needle, open, close string) int {
	idx := strings.Index(line, needle)
	if idx < 0 {
		return 0
	}
	left := strings.LastIndex(line[:idx], open)
	if left < 0 {
		return 0
	}
	offset := strings.Index(line[idx:], close)
	if offset < 0 {
		return 0
	}
	right := idx + offset + len(close)
	return ansi.StringWidth(line[left:right])
}

func TestOptionsIntermediateViewportsFit(t *testing.T) {
	for _, size := range [][2]int{{41, 15}, {60, 20}, {80, 20}, {40, 24}, {100, 30}} {
		for _, lang := range []i18n.Locale{i18n.ZH, i18n.EN} {
			m := openOptions(t, lang, size[0], size[1], "chars")
			checkViewBounds(t, m, size[0], size[1])
		}
	}
}

func TestOptionsNavigationAndCancel(t *testing.T) {
	m := openOptions(t, i18n.EN, 80, 24, "chars")
	s := optionsScreenOf(t, m)
	for i := 0; i < optionsRowCount-1; i++ {
		pressKey(m, tea.KeyPressMsg{Code: 's'})
	}
	if s.cursor != optionsRowCount-1 {
		t.Fatalf("cursor after S = %d, want CANCEL row", s.cursor)
	}
	if plain := viewPlain(m); !strings.Contains(plain, "▸ CANCEL") {
		t.Fatalf("selected CANCEL row missing: %q", plain)
	}
	if cmd := pressKey(m, tea.KeyPressMsg{Code: 'z'}); cmd != nil {
		t.Fatal("CANCEL returned a command")
	}
	if len(m.screens) != 1 {
		t.Fatalf("screens after CANCEL = %d, want 1", len(m.screens))
	}
	if _, ok := m.topScreen().(*startMenu); !ok {
		t.Fatalf("top screen after CANCEL = %T, want *startMenu", m.topScreen())
	}

	// Enter also activates CANCEL; X and Esc return one level.
	for _, key := range []tea.KeyPressMsg{{Code: tea.KeyEnter}, {Code: 'x'}, {Code: tea.KeyEscape}} {
		m := openOptions(t, i18n.EN, 80, 24, "chars")
		s := optionsScreenOf(t, m)
		s.cursor = optionsRowCount - 1
		if key.Code != 'x' && key.Code != tea.KeyEscape {
			// move cursor to CANCEL with S
			s.cursor = 0
			for i := 0; i < optionsRowCount-1; i++ {
				pressKey(m, tea.KeyPressMsg{Code: 's'})
			}
		}
		if cmd := pressKey(m, key); cmd != nil {
			t.Fatalf("%v returned a command", key)
		}
		if len(m.screens) != 1 {
			t.Fatalf("%v left %d screens", key, len(m.screens))
		}
	}

	// Z on a setting row does not close Options.
	m = openOptions(t, i18n.EN, 80, 24, "chars")
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	if len(m.screens) != 2 {
		t.Fatal("Z on a setting row closed Options")
	}

	// Returning from Options preserves the Start cursor.
	m = newMenuModel(t, i18n.EN, 80, 24, "chars")
	m.SetStartProviders(
		func(m *Model) []StartEntry {
			return []StartEntry{{ID: "party", LabelKey: i18n.MenuStartParty, Visible: true}}
		},
		coreStartProvider,
	)
	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	start := m.topScreen().(*startMenu)
	if start.cursor != 1 {
		t.Fatalf("Start cursor = %d, want 1", start.cursor)
	}
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	if _, ok := m.topScreen().(*optionsScreen); !ok {
		t.Fatal("Start did not open Options")
	}
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	pressKey(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if len(m.screens) != 1 || m.topScreen() != start || start.cursor != 1 {
		t.Fatal("Esc did not return to Start with its state intact")
	}
}

func TestOptionsChangesApplyAndPersist(t *testing.T) {
	m := openOptions(t, i18n.EN, 80, 24, "chars")
	path := attachConfig(t, m)
	before := m.game.Snapshot

	// Text speed: A/D cycles slow, mid, fast.
	pressKey(m, tea.KeyPressMsg{Code: 'a'})
	if m.TextSpeed() != TextSpeedSlow || !strings.Contains(viewPlain(m), "[Slow]") {
		t.Fatalf("A did not select Slow: %v", m.TextSpeed())
	}
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if m.TextSpeed() != TextSpeedMid || !strings.Contains(viewPlain(m), "[Mid]") {
		t.Fatalf("D did not select Mid: %v", m.TextSpeed())
	}
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if m.TextSpeed() != TextSpeedFast {
		t.Fatalf("D did not select Fast: %v", m.TextSpeed())
	}
	if !strings.Contains(viewPlain(m), "4 ms") {
		t.Fatal("text speed milliseconds preview did not update")
	}
	if cfg, err := config.Load(path); err != nil || cfg.TextSpeed != "fast" {
		t.Fatalf("saved text_speed = %+v, %v", cfg, err)
	}

	// Frame: live border change with identical panel widths and columns.
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if m.Frame() != FrameDouble {
		t.Fatalf("frame = %d, want 2", m.Frame())
	}
	plain := checkViewBounds(t, m, 80, 24)
	if !strings.HasPrefix(lineContaining(t, plain, " Settings "), " ╔") {
		t.Fatal("options panel did not switch to double borders")
	}
	if !strings.HasPrefix(lineContaining(t, plain, " Ahe "), "║ ╔") && !strings.Contains(lineContaining(t, plain, " Ahe "), "╔═ Ahe") {
		t.Fatal("live preview box did not switch to double borders")
	}
	if !strings.Contains(plain, "[2 Night Ferry]") || strings.Contains(plain, "[1 Clear Stream]") {
		t.Fatal("frame samples did not track the active frame")
	}
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if m.Frame() != FrameRound || !strings.HasPrefix(lineContaining(t, checkViewBounds(t, m, 80, 24), " Settings "), " ╭") {
		t.Fatal("frame did not switch to round borders")
	}
	if cfg, err := config.Load(path); err != nil || cfg.Frame != 3 {
		t.Fatalf("saved frame = %+v, %v", cfg, err)
	}

	// Language: A/D hot switch preserves the cursor and re-renders immediately.
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	s := optionsScreenOf(t, m)
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if m.locale != i18n.ZH || s.cursor != 2 {
		t.Fatalf("language change = %q cursor %d", m.locale, s.cursor)
	}
	plain = checkViewBounds(t, m, 80, 24)
	if !strings.Contains(plain, "设置") || !strings.Contains(plain, "文本速度") || strings.Contains(plain, "Text Speed") {
		t.Fatalf("Options did not re-render in Chinese: %q", plain)
	}
	if cfg, err := config.Load(path); err != nil || cfg.Language != "zh" {
		t.Fatalf("saved language = %+v, %v", cfg, err)
	}
	pressKey(m, tea.KeyPressMsg{Code: 'a'})
	if m.locale != i18n.EN || s.cursor != 2 {
		t.Fatalf("language back = %q cursor %d", m.locale, s.cursor)
	}

	// Renderer: A/D hot switch through kitty, half, chars.
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if m.mode != "kitty" {
		t.Fatalf("renderer mode = %q, want kitty", m.mode)
	}
	if cfg, err := config.Load(path); err != nil || cfg.Renderer != "kitty" {
		t.Fatalf("saved renderer = %+v, %v", cfg, err)
	}
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if m.mode != "halfblock" {
		t.Fatalf("renderer mode = %q, want halfblock", m.mode)
	}
	if cfg, err := config.Load(path); err != nil || cfg.Renderer != "half" {
		t.Fatalf("saved renderer = %+v, %v", cfg, err)
	}
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if m.mode != "chars" {
		t.Fatalf("renderer mode = %q, want chars", m.mode)
	}
	if cfg, err := config.Load(path); err != nil || cfg.Renderer != "chars" {
		t.Fatalf("saved renderer = %+v, %v", cfg, err)
	}

	if m.game.Snapshot != before {
		t.Fatal("Options changes altered game state")
	}
}

func TestOptionsFrameKeepsColumnPositions(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {40, 14}} {
		m := openOptions(t, i18n.EN, size[0], size[1], "chars")
		pressKey(m, tea.KeyPressMsg{Code: 's'}) // Frame row
		var reference []string
		var referenceWidths []int
		for i, frame := range []Frame{FrameClear, FrameDouble, FrameRound} {
			if i > 0 {
				pressKey(m, tea.KeyPressMsg{Code: 'd'})
			}
			if m.Frame() != frame {
				t.Fatalf("%dx%d frame = %d, want %d", size[0], size[1], m.Frame(), frame)
			}
			lines := strings.Split(checkViewBounds(t, m, size[0], size[1]), "\n")
			if len(reference) == 0 {
				reference = lines
				for _, line := range lines {
					referenceWidths = append(referenceWidths, ansi.StringWidth(line))
				}
			} else {
				if len(lines) != len(reference) {
					t.Fatalf("%dx%d frame %d changed row count", size[0], size[1], frame)
				}
				for row := range lines {
					if ansi.StringWidth(lines[row]) != referenceWidths[row] {
						t.Fatalf("%dx%d frame %d changed row %d width", size[0], size[1], frame, row)
					}
					if strings.Index(lines[row], "Text Speed") != strings.Index(reference[row], "Text Speed") {
						t.Fatalf("%dx%d frame %d moved a text column", size[0], size[1], frame)
					}
					if strings.Index(lines[row], "CANCEL") != strings.Index(reference[row], "CANCEL") {
						t.Fatalf("%dx%d frame %d moved CANCEL", size[0], size[1], frame)
					}
				}
			}
		}
	}
}

func TestOptionsGlobalShortcutsPreserveCursorAndSkipWrite(t *testing.T) {
	m := openOptions(t, i18n.EN, 80, 24, "chars")
	path := filepath.Join(t.TempDir(), "pokemaster", "config.json")
	base := config.Default()
	base.Language = "en"
	base.Renderer = "chars"
	m.SetConfig(path, base)
	s := optionsScreenOf(t, m)
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	if s.cursor != 2 {
		t.Fatalf("cursor = %d, want 2", s.cursor)
	}

	pressKey(m, tea.KeyPressMsg{Code: 'l'})
	if m.locale != i18n.ZH || s.cursor != 2 {
		t.Fatalf("L switch lost cursor: %q/%d", m.locale, s.cursor)
	}
	if !strings.Contains(viewPlain(m), "语言") {
		t.Fatal("L did not redraw Options")
	}
	pressKey(m, tea.KeyPressMsg{Code: 'l'})
	if m.locale != i18n.EN || s.cursor != 2 {
		t.Fatalf("second L switch lost cursor: %q/%d", m.locale, s.cursor)
	}

	for _, code := range []rune{'1', '2', '3'} {
		pressKey(m, tea.KeyPressMsg{Code: code})
		if s.cursor != 2 || m.Frame() != FrameClear || m.TextSpeed() != TextSpeedMid || m.locale != i18n.EN {
			t.Fatalf("global key %q changed option state", code)
		}
	}
	if m.mode != "chars" {
		t.Fatalf("mode after 1/2/3 = %q, want chars", m.mode)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("global shortcuts wrote the config file: %v", err)
	}
}

func TestOptionsWriteFailureIsNonFatal(t *testing.T) {
	m := openOptions(t, i18n.EN, 80, 24, "chars")
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(blocker, "config.json")
	m.SetConfig(path, config.Default())
	s := optionsScreenOf(t, m)

	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if m.TextSpeed() != TextSpeedFast {
		t.Fatalf("in-memory speed = %v, want Fast", m.TextSpeed())
	}
	if s.writeErr == nil {
		t.Fatal("expected a write error")
	}
	plain := checkViewBounds(t, m, 80, 24)
	if !strings.Contains(plain, "Could not save settings") {
		t.Fatalf("missing localized write error: %q", plain)
	}
	if len(m.screens) != 2 {
		t.Fatal("write failure closed Options")
	}

	// The in-memory value keeps working and the error re-localizes on switch.
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if m.Frame() != FrameDouble {
		t.Fatalf("frame = %d after write failure", m.Frame())
	}
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if m.locale != i18n.ZH {
		t.Fatalf("locale = %q after write failure", m.locale)
	}
	plain = checkViewBounds(t, m, 80, 24)
	if !strings.Contains(plain, "无法保存设置") || strings.Contains(plain, "cannot write") {
		t.Fatalf("write error not localized: %q", plain)
	}
}

func TestOptionsWriteErrorClearsAfterSuccess(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := openOptions(t, i18n.EN, 80, 24, "chars")
	m.SetConfig(filepath.Join(blocker, "config.json"), config.Default())
	s := optionsScreenOf(t, m)
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if s.writeErr == nil {
		t.Fatal("expected a write error")
	}
	m.SetConfig(filepath.Join(dir, "config.json"), config.Default())
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if s.writeErr != nil {
		t.Fatalf("write error did not clear: %v", s.writeErr)
	}
	if strings.Contains(viewPlain(m), "Could not save settings") {
		t.Fatal("stale write error remained in the view")
	}
}

func TestOptionsSessionOverridesAreNotWritten(t *testing.T) {
	m := openOptions(t, i18n.EN, 80, 24, "chars")
	path := attachConfig(t, m)
	// Simulate CLI --lang en over a stored zh config and --renderer chars over half.
	base := config.Config{Version: 1, TextSpeed: "mid", Frame: 1, Language: "zh", Renderer: "half"}
	if err := config.Save(path, base); err != nil {
		t.Fatal(err)
	}
	m.SetConfig(path, base)
	m.SetConfigOverrides(true, true)
	m.locale = i18n.EN
	m.mode = "chars"

	// Editing an unrelated setting keeps the stored values for overridden fields.
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Language != "zh" || cfg.Renderer != "half" || cfg.TextSpeed != "fast" {
		t.Fatalf("CLI override leaked into config: %+v", cfg)
	}

	// Editing the language in Options takes ownership and persists it.
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	cfg, err = config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Language != "zh" {
		t.Fatalf("language edit not persisted: %+v", cfg)
	}
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	cfg, err = config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Language != "en" {
		t.Fatalf("language edit not persisted: %+v", cfg)
	}
	if cfg.Renderer != "half" {
		t.Fatalf("renderer override leaked: %+v", cfg)
	}
}

func TestOptionsKittyCacheAndNoGraphics(t *testing.T) {
	m := New(3, "auto", terminal(t, "ghostty"), i18n.EN)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	if len(m.View().Images) != 1 {
		t.Fatal("expected a Kitty image")
	}
	key := m.View().Images[0].Key
	pressKey(m, tea.KeyPressMsg{Code: 'm'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'z'})
	if len(m.View().Images) != 1 || m.View().Images[0].Key != key {
		t.Fatal("opening Options changed the Kitty image key")
	}
	// Text speed, frame, and language changes reuse the map image.
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if len(m.View().Images) != 1 || m.View().Images[0].Key != key {
		t.Fatal("setting changes changed the Kitty image key")
	}
	// Switching away from Kitty drops the image; switching back restores the same key.
	pressKey(m, tea.KeyPressMsg{Code: 's'})
	pressKey(m, tea.KeyPressMsg{Code: 'd'})
	if m.mode != "halfblock" || len(m.View().Images) != 0 {
		t.Fatal("renderer switch did not leave Kitty")
	}
	pressKey(m, tea.KeyPressMsg{Code: 'a'})
	if m.mode != "kitty" || len(m.View().Images) != 1 || m.View().Images[0].Key != key {
		t.Fatal("renderer switch back did not restore the Kitty image")
	}

	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{80, 24}, {40, 14}} {
			a := New(3, "chars", terminal(t, "Apple_Terminal"), lang)
			a.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			pressKey(a, tea.KeyPressMsg{Code: 'm'})
			pressKey(a, tea.KeyPressMsg{Code: 's'})
			pressKey(a, tea.KeyPressMsg{Code: 's'})
			pressKey(a, tea.KeyPressMsg{Code: 'z'})
			for _, code := range []rune{'w', 's', 'a', 'd', '1', '2', '3', 'l'} {
				pressKey(a, tea.KeyPressMsg{Code: code})
				v := a.View()
				if len(v.Images) != 0 || strings.Contains(v.Content, "\x1b_G") {
					t.Fatalf("%dx%d %s Options emitted graphics output", size[0], size[1], lang)
				}
				checkViewBounds(t, a, size[0], size[1])
			}
		}
	}
}

func TestOptionsTextSpeedAffectsNextDialogue(t *testing.T) {
	m := openOptions(t, i18n.EN, 80, 24, "chars")
	pressKey(m, tea.KeyPressMsg{Code: 'd'}) // Mid -> Fast
	if m.TextSpeed() != TextSpeedFast {
		t.Fatalf("speed = %v, want Fast", m.TextSpeed())
	}
	pressKey(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	pressKey(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if len(m.screens) != 0 {
		t.Fatal("did not return to the map")
	}
	m.game.Message = game.Message{ID: i18n.Villager}
	_, cmd := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.dialogue == nil || m.dialogue.phase != phaseTyping || cmd == nil {
		t.Fatal("next dialogue did not start typing")
	}
	if m.TextSpeed().Interval().Milliseconds() != 4 {
		t.Fatalf("next dialogue cadence = %d ms, want 4", m.TextSpeed().Interval().Milliseconds())
	}
}

func TestOptionsSwitchesDoNotChangeRandomSequence(t *testing.T) {
	plain := newMenuModel(t, i18n.EN, 80, 24, "chars")
	changed := newMenuModel(t, i18n.EN, 80, 24, "chars")
	now := time.Unix(10, 0)
	plain.now = func() time.Time { return now }
	changed.now = func() time.Time { return now }

	pressKey(changed, tea.KeyPressMsg{Code: 'm'})
	pressKey(changed, tea.KeyPressMsg{Code: 's'})
	pressKey(changed, tea.KeyPressMsg{Code: 's'})
	pressKey(changed, tea.KeyPressMsg{Code: 'z'})
	for _, code := range []rune{'d', 's', 'd', 's', 'd', 's', 'd'} {
		pressKey(changed, tea.KeyPressMsg{Code: code})
	}
	pressKey(changed, tea.KeyPressMsg{Code: tea.KeyEscape})
	pressKey(changed, tea.KeyPressMsg{Code: tea.KeyEscape})
	if changed.game.Snapshot != plain.game.Snapshot {
		t.Fatal("Options changes altered the snapshot")
	}
	if changed.frame == plain.frame || changed.locale == plain.locale || changed.mode == plain.mode || changed.textSpeed == plain.textSpeed {
		t.Fatal("test did not change every setting")
	}

	for i := 0; i < 14; i++ {
		now = now.Add(110 * time.Millisecond)
		pressKey(plain, tea.KeyPressMsg{Code: 's'})
		pressKey(changed, tea.KeyPressMsg{Code: 's'})
		if plain.game.Snapshot != changed.game.Snapshot {
			t.Fatalf("step %d diverged: %+v vs %+v", i, plain.game.Snapshot, changed.game.Snapshot)
		}
	}
}
