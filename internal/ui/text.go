package ui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// Symbols are the interface markers that may need an ASCII fallback.
type Symbols struct {
	Cursor   string
	More     string
	Target   string
	Ellipsis string
	Ball     string
}

func SymbolsFor(ambiguousWide bool) Symbols {
	if ambiguousWide {
		return Symbols{Cursor: "*", More: "v", Target: "*", Ellipsis: "…", Ball: "o"}
	}
	return Symbols{Cursor: "▸", More: "▼", Target: "*", Ellipsis: "…", Ball: "●"}
}

var ambiguousSymbols = map[rune]bool{
	'▼': true, '◆': true, '▸': true, '█': true, '░': true, '…': true, '⇄': true, '●': true, '○': true,
}

var ansiAmbiguousWidth = ansi.StringWidth("▼")

// Layout measures and breaks plain text by terminal display columns.
type Layout struct {
	AmbiguousWide bool
	Symbols       Symbols
}

func NewLayout(ambiguousWide bool) Layout {
	return Layout{AmbiguousWide: ambiguousWide, Symbols: SymbolsFor(ambiguousWide)}
}

// StringWidth returns the display width in columns. ANSI escape sequences are
// ignored. Ambiguous symbols count as one column unless the terminal is in
// ambiguous-wide mode, where they count as two.
func (l Layout) StringWidth(s string) int {
	w := ansi.StringWidth(s)
	if l.AmbiguousWide && ansiAmbiguousWidth == 1 {
		for _, r := range ansi.Strip(s) {
			if ambiguousSymbols[r] {
				w++
			}
		}
	}
	return w
}

// Truncate cuts plain text to width columns and appends tail when it overflows.
// A double-width glyph is never split; the cut steps back before it.
func (l Layout) Truncate(s string, width int, tail string) string {
	if width <= 0 {
		return ""
	}
	if l.StringWidth(s) <= width {
		return s
	}
	tailWidth := l.StringWidth(tail)
	if tailWidth > width {
		return l.cut(s, width)
	}
	return l.cut(s, width-tailWidth) + tail
}

func (l Layout) cut(s string, width int) string {
	if width <= 0 {
		return ""
	}
	var b strings.Builder
	used := 0
	for _, cluster := range clusters(s) {
		w := l.StringWidth(cluster)
		if used+w > width {
			break
		}
		b.WriteString(cluster)
		used += w
	}
	return b.String()
}

// Spread places left and right on one row of width columns. The right value wins:
// left is truncated first and the gap absorbs any spare columns.
func (l Layout) Spread(left, right string, width int) string {
	if width <= 0 {
		return ""
	}
	if l.StringWidth(right) > width {
		right = l.Truncate(right, width, l.Symbols.Ellipsis)
	}
	space := width - l.StringWidth(right)
	if l.StringWidth(left) > space {
		left = l.Truncate(left, space, l.Symbols.Ellipsis)
	}
	gap := space - l.StringWidth(left)
	return left + strings.Repeat(" ", gap) + right
}

var (
	lineStartForbidden = map[rune]bool{
		'，': true, '。': true, '！': true, '？': true, '：': true, '；': true,
		'、': true, '）': true, '】': true, '」': true, '』': true,
	}
	lineEndForbidden = map[rune]bool{
		'（': true, '【': true, '「': true, '『': true,
	}
)

type wrapToken struct {
	text  string
	width int
	space bool
}

func (t wrapToken) startsForbidden() bool {
	r, _ := utf8.DecodeRuneInString(t.text)
	return lineStartForbidden[r]
}

func (t wrapToken) endsForbidden() bool {
	r, _ := utf8.DecodeLastRuneInString(t.text)
	return lineEndForbidden[r]
}

// Wrap breaks plain text into lines of at most width columns. CJK text breaks
// between glyphs, ASCII words stay whole when possible, and full-width
// punctuation obeys line-start and line-end prohibitions.
func (l Layout) Wrap(s string, width int) []string {
	if width <= 0 {
		return nil
	}
	var lines []string
	for _, paragraph := range strings.Split(s, "\n") {
		lines = append(lines, l.wrapParagraph(paragraph, width)...)
	}
	return lines
}

func (l Layout) wrapParagraph(s string, width int) []string {
	pending := l.tokens(s)
	var lines []string
	var line []wrapToken
	lineWidth := 0

	lineText := func() string {
		var b strings.Builder
		for _, tok := range line {
			b.WriteString(tok.text)
		}
		return b.String()
	}
	trimRight := func() {
		for len(line) > 0 && line[len(line)-1].space {
			line = line[:len(line)-1]
		}
	}

	for len(pending) > 0 {
		tok := pending[0]
		pending = pending[1:]

		if tok.space {
			if len(line) == 0 {
				continue
			}
			if lineWidth+tok.width <= width {
				line = append(line, tok)
				lineWidth += tok.width
			} else {
				trimRight()
				if len(line) > 0 {
					lines = append(lines, lineText())
				}
				line = line[:0]
				lineWidth = 0
			}
			continue
		}

		if lineWidth+tok.width <= width {
			line = append(line, tok)
			lineWidth += tok.width
			continue
		}

		if len(line) > 0 {
			trimRight()
			var carry []wrapToken
			if len(line) > 1 && line[len(line)-1].endsForbidden() {
				carry = append(carry, line[len(line)-1])
				line = line[:len(line)-1]
			}
			if len(line) > 1 && tok.startsForbidden() {
				last := line[len(line)-1]
				line = line[:len(line)-1]
				carry = append([]wrapToken{last}, carry...)
			}
			if len(line) > 0 {
				lines = append(lines, lineText())
			}
			line = line[:0]
			lineWidth = 0
			next := make([]wrapToken, 0, len(carry)+1+len(pending))
			next = append(next, carry...)
			next = append(next, tok)
			pending = append(next, pending...)
			continue
		}

		if tok.width > width {
			parts := l.splitToken(tok.text, width)
			if len(parts) == 1 {
				line = append(line, tok)
				lineWidth += tok.width
				continue
			}
			lines = append(lines, parts[:len(parts)-1]...)
			last := parts[len(parts)-1]
			pending = append([]wrapToken{{text: last, width: l.StringWidth(last)}}, pending...)
			continue
		}

		line = append(line, tok)
		lineWidth += tok.width
	}
	trimRight()
	if len(line) > 0 {
		lines = append(lines, lineText())
	}
	if len(lines) == 0 {
		lines = append(lines, "")
	}
	return lines
}

func (l Layout) tokens(s string) []wrapToken {
	var out []wrapToken
	var word strings.Builder
	wordWidth := 0
	flushWord := func() {
		if word.Len() > 0 {
			out = append(out, wrapToken{text: word.String(), width: wordWidth})
			word.Reset()
			wordWidth = 0
		}
	}
	for _, cluster := range clusters(s) {
		r, _ := utf8.DecodeRuneInString(cluster)
		switch {
		case unicode.IsSpace(r):
			flushWord()
			out = append(out, wrapToken{text: cluster, width: l.StringWidth(cluster), space: true})
		case r >= 0x21 && r <= 0x7e:
			word.WriteString(cluster)
			wordWidth += l.StringWidth(cluster)
		default:
			flushWord()
			out = append(out, wrapToken{text: cluster, width: l.StringWidth(cluster)})
		}
	}
	flushWord()
	return out
}

func (l Layout) splitToken(s string, width int) []string {
	var parts []string
	var b strings.Builder
	used := 0
	for _, cluster := range clusters(s) {
		w := l.StringWidth(cluster)
		if used > 0 && used+w > width {
			parts = append(parts, b.String())
			b.Reset()
			used = 0
		}
		if used == 0 && w > width {
			parts = append(parts, cluster)
			continue
		}
		b.WriteString(cluster)
		used += w
	}
	if b.Len() > 0 {
		parts = append(parts, b.String())
	}
	if len(parts) == 0 {
		parts = append(parts, "")
	}
	return parts
}

func clusters(s string) []string {
	var out []string
	for len(s) > 0 {
		cluster, _ := ansi.FirstGraphemeCluster(s, ansi.GraphemeWidth)
		if cluster == "" {
			break
		}
		out = append(out, cluster)
		s = s[len(cluster):]
	}
	return out
}
