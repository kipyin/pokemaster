package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func TestFrameGlyphs(t *testing.T) {
	want := map[Frame]Glyphs{
		FrameClear:  {TopLeft: "┌", TopRight: "┐", BottomLeft: "└", BottomRight: "┘", Horizontal: "─", Vertical: "│", TeeLeft: "├", TeeRight: "┤", TeeTop: "┬", TeeBottom: "┴", Cross: "┼"},
		FrameDouble: {TopLeft: "╔", TopRight: "╗", BottomLeft: "╚", BottomRight: "╝", Horizontal: "═", Vertical: "║", TeeLeft: "╠", TeeRight: "╣", TeeTop: "╦", TeeBottom: "╩", Cross: "╬"},
		FrameRound:  {TopLeft: "╭", TopRight: "╮", BottomLeft: "╰", BottomRight: "╯", Horizontal: "─", Vertical: "│", TeeLeft: "├", TeeRight: "┤", TeeTop: "┬", TeeBottom: "┴", Cross: "┼"},
	}
	for frame, glyphs := range want {
		if got := frame.Glyphs(); got != glyphs {
			t.Errorf("frame %d glyphs = %+v, want %+v", frame, got, glyphs)
		}
	}
}

func TestFrameChangesBorderGlyphsOnly(t *testing.T) {
	window := Window{
		Title:   "暂停",
		Lines:   []string{"▸ 队伍", "  背包", "你好，世界"},
		Width:   26,
		Padding: 1,
	}
	reference := strings.Split(ansi.Strip(NewChrome(FrameClear, colorprofile.ANSI256, false).Window(window)), "\n")
	if len(reference) != len(window.Lines)+2 {
		t.Fatalf("rows = %d", len(reference))
	}
	for _, line := range reference {
		if ansi.StringWidth(line) != window.Width {
			t.Fatalf("line width = %d, want %d: %q", ansi.StringWidth(line), window.Width, line)
		}
	}
	refGlyphs := FrameClear.Glyphs()
	for _, frame := range []Frame{FrameClear, FrameDouble, FrameRound} {
		glyphs := frame.Glyphs()
		lines := strings.Split(ansi.Strip(NewChrome(frame, colorprofile.ANSI256, false).Window(window)), "\n")
		if len(lines) != len(reference) {
			t.Fatalf("frame %d rows = %d", frame, len(lines))
		}
		for i, line := range lines {
			if ansi.StringWidth(line) != window.Width {
				t.Fatalf("frame %d row %d width = %d: %q", frame, i, ansi.StringWidth(line), line)
			}
			runes := []rune(line)
			if runes[0] != []rune(glyphs.Vertical)[0] && i != 0 && i != len(lines)-1 {
				t.Fatalf("frame %d row %d missing vertical border: %q", frame, i, line)
			}
		}
		top := []rune(lines[0])
		bottom := []rune(lines[len(lines)-1])
		if string(top[0]) != glyphs.TopLeft || string(top[len(top)-1]) != glyphs.TopRight {
			t.Fatalf("frame %d top corners = %q", frame, lines[0])
		}
		if string(bottom[0]) != glyphs.BottomLeft || string(bottom[len(bottom)-1]) != glyphs.BottomRight {
			t.Fatalf("frame %d bottom corners = %q", frame, lines[len(lines)-1])
		}
		if strings.Index(lines[0], window.Title) != strings.Index(reference[0], window.Title) {
			t.Fatalf("frame %d title column moved: %q", frame, lines[0])
		}
		normalized := strings.NewReplacer(
			glyphs.Horizontal, refGlyphs.Horizontal,
			glyphs.Vertical, refGlyphs.Vertical,
			glyphs.TopLeft, refGlyphs.TopLeft,
			glyphs.TopRight, refGlyphs.TopRight,
			glyphs.BottomLeft, refGlyphs.BottomLeft,
			glyphs.BottomRight, refGlyphs.BottomRight,
		).Replace(strings.Join(lines, "\n"))
		if normalized != strings.Join(reference, "\n") {
			t.Fatalf("frame %d content columns moved:\n%s\nwant:\n%s", frame, normalized, strings.Join(reference, "\n"))
		}
	}
}

func TestWindowSizingAndTruncation(t *testing.T) {
	chrome := NewChrome(FrameClear, colorprofile.ANSI256, false)
	fixed := chrome.Window(Window{Title: "选项", Lines: []string{"短"}, Width: 12, Height: 5, Padding: 1})
	lines := strings.Split(ansi.Strip(fixed), "\n")
	if len(lines) != 5 {
		t.Fatalf("fixed height rows = %d", len(lines))
	}
	for _, line := range lines {
		if ansi.StringWidth(line) != 12 {
			t.Fatalf("fixed line width = %d: %q", ansi.StringWidth(line), line)
		}
	}
	narrow := chrome.Window(Window{Title: "非常长的标题名字", Lines: []string{"你好世界"}, Width: 10, Padding: 2})
	for _, line := range strings.Split(ansi.Strip(narrow), "\n") {
		if ansi.StringWidth(line) != 10 {
			t.Fatalf("narrow line width = %d: %q", ansi.StringWidth(line), line)
		}
	}
	if !strings.Contains(ansi.Strip(narrow), "…") {
		t.Fatalf("expected ellipsis in narrow window: %q", ansi.Strip(narrow))
	}
	if got := chrome.Window(Window{Width: 1}); got != "" {
		t.Fatalf("width 1 window = %q", got)
	}
}

func TestWindowFocusAndAlternateSurface(t *testing.T) {
	plain := NewChrome(FrameClear, colorprofile.ANSI256, false).Window(Window{Lines: []string{"x"}, Width: 8, Padding: 1})
	focused := NewChrome(FrameClear, colorprofile.ANSI256, false).Window(Window{Lines: []string{"x"}, Width: 8, Padding: 1, Focus: true})
	if !strings.Contains(plain, "38;5;60") || !strings.Contains(plain, "48;5;235") {
		t.Fatalf("plain window missing ANSI256 tokens: %q", plain)
	}
	if !strings.Contains(focused, "38;5;115") || strings.Contains(focused, "38;5;60") {
		t.Fatalf("focused window missing focus border: %q", focused)
	}
	alt := NewChrome(FrameClear, colorprofile.ANSI256, false).Window(Window{Lines: []string{"x"}, Width: 8, Padding: 1, Alt: true})
	if !strings.Contains(alt, "48;5;236") || strings.Contains(alt, "48;5;235") {
		t.Fatalf("alternate window missing panel.alt: %q", alt)
	}
	trueColor := NewChrome(FrameClear, colorprofile.TrueColor, false).Window(Window{Lines: []string{"x"}, Width: 8, Padding: 1})
	if !strings.Contains(trueColor, "38;2;62;92;118") || !strings.Contains(trueColor, "48;2;23;35;61") {
		t.Fatalf("truecolor window missing RGB tokens: %q", trueColor)
	}
}

func TestHintBarFooterAndRule(t *testing.T) {
	for _, frame := range []Frame{FrameClear, FrameDouble, FrameRound} {
		chrome := NewChrome(frame, colorprofile.ANSI256, false)
		glyphs := frame.Glyphs()
		for _, width := range []int{1, 20, 40, 80} {
			hint := ansi.Strip(chrome.HintBar("设置", "A/D 调整  Z 确认  X 返回  L 语言", width))
			if ansi.StringWidth(hint) != width {
				t.Fatalf("frame %d hint width = %d, want %d: %q", frame, ansi.StringWidth(hint), width, hint)
			}
			footer := ansi.Strip(chrome.Footer(strings.Repeat("长", 30), "Esc/X 返回", width))
			if ansi.StringWidth(footer) != width {
				t.Fatalf("frame %d footer width = %d, want %d: %q", frame, ansi.StringWidth(footer), width, footer)
			}
		}
		if got := ansi.Strip(chrome.HintBar("设置", "A/D 调整", 40)); !strings.HasPrefix(got, " 设置") || !strings.HasSuffix(got, "A/D 调整 ") {
			t.Fatalf("hint bar layout = %q", got)
		}
		rule := ansi.Strip(chrome.Rule(20, false))
		if ansi.StringWidth(rule) != 20 || !strings.HasPrefix(rule, glyphs.TeeLeft) || !strings.HasSuffix(rule, glyphs.TeeRight) {
			t.Fatalf("rule = %q", rule)
		}
	}
	if got := NewChrome(FrameClear, colorprofile.ANSI256, false).Footer("左", "右", 0); got != "" {
		t.Fatalf("zero width footer = %q", got)
	}
}

func TestOverlayCenteredPopup(t *testing.T) {
	chrome := NewChrome(FrameRound, colorprofile.ANSI256, false)
	baseLines := make([]string, 5)
	for i := range baseLines {
		baseLines[i] = strings.Repeat(".", 20)
	}
	base := strings.Join(baseLines, "\n")
	popup := "┌────┐\n│你好│\n└────┘"
	out := ansi.Strip(chrome.Overlay(base, 20, popup, 7, 1))
	lines := strings.Split(out, "\n")
	if len(lines) != 5 {
		t.Fatalf("overlay rows = %d", len(lines))
	}
	if lines[1] != ".......┌────┐......." || lines[2] != ".......│你好│......." || lines[3] != ".......└────┘......." {
		t.Fatalf("overlay rows wrong:\n%s", out)
	}
	for _, line := range lines {
		if ansi.StringWidth(line) != 20 {
			t.Fatalf("overlay line width = %d: %q", ansi.StringWidth(line), line)
		}
	}
}

func TestDetectAmbiguousWide(t *testing.T) {
	for _, key := range []string{"TERM", "TMUX", "STY", "SSH_TTY", "SSH_CONNECTION", "COLORTERM", "TERM_PROGRAM"} {
		t.Setenv(key, "")
	}
	t.Setenv("RUNEWIDTH_EASTASIAN", "")
	if Detect(true).AmbiguousWide {
		t.Fatal("ambiguous wide should be off by default")
	}
	t.Setenv("RUNEWIDTH_EASTASIAN", "1")
	if !Detect(true).AmbiguousWide {
		t.Fatal("ambiguous wide should follow RUNEWIDTH_EASTASIAN")
	}
}

func TestOverlayPreservesColumnsAcrossWideGlyphs(t *testing.T) {
	for _, tc := range []struct {
		wide          bool
		base, aligned string
	}{
		{false, "A界XY好B", "A界----B"}, {true, "A█XY░B", "A█----B"},
	} {
		c := NewChrome(FrameClear, colorprofile.ANSI256, tc.wide)
		base := c.Theme.Foreground(TokenText).Render(tc.base)
		for _, test := range []struct {
			column int
			want   string
		}{
			{2, "A ---- B"},
			{3, tc.aligned},
		} {
			if got := ansi.Strip(c.Overlay(base, 8, "----", test.column, 0)); got != test.want {
				t.Errorf("%s at %d: got %q, want %q", tc.base, test.column, got, test.want)
			}
		}
	}
}

func TestOverlayWideAmbiguousAlignment(t *testing.T) {
	c := NewChrome(FrameClear, colorprofile.ANSI256, true)
	for _, plain := range []string{"界█好░A", "A█界░B", "░界█好", "界……好", "A你▼B界░"} {
		w := c.Layout.StringWidth(plain)
		base := c.Theme.Foreground(TokenText).Render(plain)
		for start := 0; start <= w; start++ {
			for end := start + 1; end <= w; end++ {
				got := ansi.Strip(c.Overlay(base, w, strings.Repeat("-", end-start), start, 0))
				labels := make([]string, w)
				col := 0
				for _, cluster := range clusters(plain) {
					cw := c.Layout.StringWidth(cluster)
					lo, hi := col, col+cw
					col = hi
					if hi <= start || lo >= end {
						labels[lo] = cluster
						continue
					}
					for i := lo; i < hi; i++ {
						if i < start || i >= end {
							labels[i] = " "
						}
					}
				}
				for i := start; i < end; i++ {
					labels[i] = "-"
				}
				if want := strings.Join(labels, ""); got != want {
					t.Fatalf("%q [%d,%d): got %q, want %q", plain, start, end, got, want)
				}
			}
		}
	}
}

func TestWindowTitleAndBorderHavePanelBackground(t *testing.T) {
	c := NewChrome(FrameClear, colorprofile.ANSI256, false)
	for _, tc := range []struct {
		alt bool
		bg  Token
	}{{false, TokenPanel}, {true, TokenPanelAlt}} {
		window := c.Window(Window{Width: 20, Title: "Title", Alt: tc.alt})
		for _, part := range []string{
			c.Theme.Style(TokenAccentGold, tc.bg).Render("Title"),
			c.Theme.Style(TokenBorder, tc.bg).Render("┌─ "),
		} {
			if !strings.Contains(window, part) {
				t.Errorf("title or border depends on the terminal background: %q", window)
			}
		}
	}
}
