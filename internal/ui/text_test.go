package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func TestThemeTokensTrueColorAndANSI256(t *testing.T) {
	want := map[Token][2]string{
		TokenBgBase: {"#0E1A2B", "234"}, TokenPanel: {"#17233D", "235"},
		TokenPanelAlt: {"#1E2F4F", "236"}, TokenPanelSel: {"#2E4268", "238"},
		TokenPanelHUD: {"#243453", "237"}, TokenBorder: {"#3E5C76", "60"},
		TokenBorderFocus: {"#7AE0BE", "115"}, TokenBorderDim: {"#33485F", "239"},
		TokenText: {"#FFFAE8", "230"}, TokenTextMuted: {"#A7C9DE", "152"},
		TokenTextDim: {"#7C8AA0", "103"}, TokenAccentGold: {"#FFDF8E", "222"},
		TokenAccentMint: {"#7AE0BE", "115"}, TokenAccentBlue: {"#4DA3FF", "75"},
		TokenStatusBg: {"#7AE0BE", "115"}, TokenStatusFg: {"#12263A", "235"},
		TokenSelectionBg: {"#FFD166", "221"}, TokenSelectionFg: {"#17233D", "235"},
		TokenHPGreen: {"#5BE37D", "78"}, TokenHPYellow: {"#FFD166", "221"},
		TokenHPRed: {"#FF6B6B", "203"}, TokenHPZero: {"#7C8AA0", "103"},
		TokenEXPBlue: {"#4DA3FF", "75"}, TokenStatusPsn: {"#B57BFF", "141"},
		TokenStatusPar: {"#FFD166", "221"}, TokenStatusSlp: {"#A7C9DE", "152"},
		TokenStatusBrn: {"#FF9F5A", "215"}, TokenStatusFrz: {"#7FE7F2", "117"},
		TokenSpeakerMale: {"#7FC8FF", "117"}, TokenSpeakerFemale: {"#FF9EC4", "218"},
		TokenSpeakerNeutral: {"#FFDF8E", "222"}, TokenDanger: {"#FF6B6B", "203"},
		TokenMapGrass: {"#3B7A5A", "65"}, TokenMapWater: {"#3599C2", "74"},
		TokenMapPath: {"#EAC78B", "222"}, TokenMapTall: {"#8ACB6A", "149"},
		TokenArenaSky: {"#2B3960", "17"}, TokenArenaPlatform: {"#197154", "29"},
	}
	if len(colorTokens) != len(want) {
		t.Fatalf("token count = %d, want %d", len(colorTokens), len(want))
	}
	trueColor := ThemeFor(colorprofile.TrueColor)
	ansi256 := ThemeFor(colorprofile.ANSI256)
	for token, pair := range want {
		if got := trueColor.Color(token); got != pair[0] {
			t.Errorf("token %s truecolor = %q, want %q", token, got, pair[0])
		}
		if got := ansi256.Color(token); got != pair[1] {
			t.Errorf("token %s ansi256 = %q, want %q", token, got, pair[1])
		}
	}
	if got := trueColor.Foreground(TokenBorder).Render("x"); !strings.Contains(got, "38;2;62;92;118") {
		t.Errorf("truecolor sequence = %q", got)
	}
	if got := ansi256.Foreground(TokenBorder).Render("x"); !strings.Contains(got, "38;5;60") {
		t.Errorf("ansi256 sequence = %q", got)
	}
}

func TestAmbiguousSymbolMeasurementAndFallback(t *testing.T) {
	narrow := NewLayout(false)
	wide := NewLayout(true)
	for _, symbol := range []string{"▼", "◆", "▸", "█", "░", "…", "⇄"} {
		if got := narrow.StringWidth(symbol); got != 1 {
			t.Errorf("narrow width(%q) = %d, want 1", symbol, got)
		}
		if got := wide.StringWidth(symbol); got != 2 {
			t.Errorf("wide width(%q) = %d, want 2", symbol, got)
		}
	}
	if narrow.Symbols.Cursor != "▸" || narrow.Symbols.More != "▼" || narrow.Symbols.Target != "*" || narrow.Symbols.Ellipsis != "…" {
		t.Fatalf("narrow symbols = %+v", narrow.Symbols)
	}
	if wide.Symbols.Cursor != "*" || wide.Symbols.More != "v" || wide.Symbols.Target != "*" {
		t.Fatalf("wide symbols = %+v", wide.Symbols)
	}
	line := wide.Symbols.Cursor + " 队伍 " + wide.Symbols.More
	if got := wide.StringWidth(line); got != 1+1+4+1+1 {
		t.Fatalf("wide line width = %d: %q", got, line)
	}
	for _, wrapped := range wide.Wrap("▼ ▼ ▼ ▼", 5) {
		if ansi.StringWidth(wrapped) > 5 {
			t.Fatalf("wide wrapped line exceeds budget: %q", wrapped)
		}
	}
}

func TestStringWidthAndTruncate(t *testing.T) {
	layout := NewLayout(false)
	cases := []struct {
		text string
		want int
	}{
		{"你好ab", 6},
		{"e\u0301", 1},
		{"星团HP 28/32", 2 + 2 + 1 + 1 + 1 + 2 + 1 + 2},
		{"", 0},
	}
	for _, tc := range cases {
		if got := layout.StringWidth(tc.text); got != tc.want {
			t.Errorf("width(%q) = %d, want %d", tc.text, got, tc.want)
		}
	}
	truncated := []struct {
		text  string
		width int
		tail  string
		want  string
	}{
		{"你好世界", 5, "…", "你好…"},
		{"你好世界", 4, "…", "你…"},
		{"你好世界", 2, "…", "…"},
		{"abc", 2, "…", "a…"},
		{"abc", 1, "…", "…"},
		{"abc", 0, "…", ""},
		{"你好", 10, "…", "你好"},
		{"星团HP 28/32", 8, "…", "星团HP …"},
		{"abcdef", 5, "...", "ab..."},
	}
	for _, tc := range truncated {
		got := layout.Truncate(tc.text, tc.width, tc.tail)
		if got != tc.want {
			t.Errorf("Truncate(%q, %d, %q) = %q, want %q", tc.text, tc.width, tc.tail, got, tc.want)
		}
		if layout.StringWidth(got) > tc.width {
			t.Errorf("Truncate(%q, %d) width = %d", tc.text, tc.width, layout.StringWidth(got))
		}
	}
}

func TestSpreadKeepsRightValue(t *testing.T) {
	layout := NewLayout(false)
	got := layout.Spread("文本速度 慢", "14 ms/字", 20)
	if layout.StringWidth(got) != 20 || !strings.HasSuffix(got, "14 ms/字") {
		t.Fatalf("Spread = %q (width %d)", got, layout.StringWidth(got))
	}
	got = layout.Spread("很长的左侧说明文字", "HP 28/32", 12)
	if layout.StringWidth(got) != 12 || !strings.HasSuffix(got, "HP 28/32") || !strings.Contains(got, "…") {
		t.Fatalf("Spread right win = %q (width %d)", got, layout.StringWidth(got))
	}
	got = layout.Spread("左", "右", 0)
	if got != "" {
		t.Fatalf("zero width Spread = %q", got)
	}
}

func TestWrapKinsokuAndWords(t *testing.T) {
	layout := NewLayout(false)
	checkLines := func(t *testing.T, text string, width int, lines []string) {
		t.Helper()
		if len(lines) == 0 {
			t.Fatal("no lines")
		}
		for _, line := range lines {
			if layout.StringWidth(line) > width {
				t.Errorf("line %q width %d > %d", line, layout.StringWidth(line), width)
			}
			if line == "" {
				continue
			}
			first, _ := firstRune(line)
			last, _ := lastRune(line)
			if lineStartForbidden[first] {
				t.Errorf("line starts with prohibited punctuation: %q", line)
			}
			if lineEndForbidden[last] {
				t.Errorf("line ends with prohibited punctuation: %q", line)
			}
		}
		joined := strings.Join(lines, "")
		if strings.ReplaceAll(joined, " ", "") != strings.ReplaceAll(text, " ", "") {
			t.Errorf("wrapped text lost content: %q vs %q", joined, text)
		}
	}

	lines := layout.Wrap("你好，世界。", 4)
	checkLines(t, "你好，世界。", 4, lines)

	lines = layout.Wrap("测试（括号）", 6)
	checkLines(t, "测试（括号）", 6, lines)

	lines = layout.Wrap("The quick brown fox", 10)
	checkLines(t, "The quick brown fox", 10, lines)
	if lines[0] != "The quick" || lines[1] != "brown fox" {
		t.Fatalf("ASCII word wrap = %q", lines)
	}

	long := "supercalifragilistic"
	lines = layout.Wrap(long, 6)
	checkLines(t, long, 6, lines)
	if strings.Join(lines, "") != long {
		t.Fatalf("hard cut changed token: %q", lines)
	}

	lines = layout.Wrap("HP 28/32 已恢复", 8)
	checkLines(t, "HP 28/32 已恢复", 8, lines)

	lines = layout.Wrap("a\nb", 10)
	if len(lines) != 2 || lines[0] != "a" || lines[1] != "b" {
		t.Fatalf("newline wrap = %q", lines)
	}

	lines = layout.Wrap("e\u0301e\u0301", 1)
	if len(lines) != 2 || lines[0] != "e\u0301" || lines[1] != "e\u0301" {
		t.Fatalf("combining wrap = %q", lines)
	}
}

func TestWrapAmbiguousWideFitsBudget(t *testing.T) {
	layout := NewLayout(true)
	lines := layout.Wrap("▼ 你好，世界。", 6)
	if len(lines) == 0 {
		t.Fatal("no lines")
	}
	for _, line := range lines {
		if got := layout.StringWidth(line); got > 6 {
			t.Fatalf("wide wrap line %q width %d > 6", line, got)
		}
	}
}

func firstRune(s string) (rune, int) {
	for _, r := range s {
		return r, 1
	}
	return 0, 0
}

func lastRune(s string) (rune, int) {
	var last rune
	for _, r := range s {
		last = r
	}
	return last, 1
}
