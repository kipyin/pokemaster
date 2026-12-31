package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

// Frame selects one of the three border glyph sets. It changes border glyphs only.
type Frame int

const (
	FrameClear  Frame = 1
	FrameDouble Frame = 2
	FrameRound  Frame = 3
)

// Glyphs holds the eleven box-drawing characters of a frame.
type Glyphs struct {
	TopLeft, TopRight       string
	BottomLeft, BottomRight string
	Horizontal, Vertical    string
	TeeLeft, TeeRight       string
	TeeTop, TeeBottom       string
	Cross                   string
}

func (f Frame) Glyphs() Glyphs {
	switch f {
	case FrameDouble:
		return Glyphs{
			TopLeft: "╔", TopRight: "╗", BottomLeft: "╚", BottomRight: "╝",
			Horizontal: "═", Vertical: "║",
			TeeLeft: "╠", TeeRight: "╣", TeeTop: "╦", TeeBottom: "╩", Cross: "╬",
		}
	case FrameRound:
		return Glyphs{
			TopLeft: "╭", TopRight: "╮", BottomLeft: "╰", BottomRight: "╯",
			Horizontal: "─", Vertical: "│",
			TeeLeft: "├", TeeRight: "┤", TeeTop: "┬", TeeBottom: "┴", Cross: "┼",
		}
	default:
		return Glyphs{
			TopLeft: "┌", TopRight: "┐", BottomLeft: "└", BottomRight: "┘",
			Horizontal: "─", Vertical: "│",
			TeeLeft: "├", TeeRight: "┤", TeeTop: "┬", TeeBottom: "┴", Cross: "┼",
		}
	}
}

// Window describes a bordered text window. Width counts the outer columns and
// Height counts the outer rows; Height zero sizes the window to its lines.
type Window struct {
	Title      string
	Lines      []string
	Width      int
	Height     int
	Padding    int
	Focus      bool
	Alt        bool
	TitleToken Token
	LineTokens []Token
	LineBgs    []Token
}

// Chrome bundles the layout, theme, and frame used by interface components.
type Chrome struct {
	Frame  Frame
	Theme  Theme
	Layout Layout
}

func NewChrome(frame Frame, profile colorprofile.Profile, ambiguousWide bool) Chrome {
	return Chrome{Frame: frame, Theme: ThemeFor(profile), Layout: NewLayout(ambiguousWide)}
}

// Inline meters and sprites reset SGR. Restore the panel colors for the rest of the row.
func (c Chrome) panelLine(fg, bg Token, text string) string {
	style := c.Theme.Style(fg, bg)
	if strings.Contains(text, "\x1b[") {
		colors := ansi.Style{}.ForegroundColor(style.GetForeground()).BackgroundColor(style.GetBackground()).String()
		text = strings.ReplaceAll(text, ansi.ResetStyle, colors)
		text = strings.ReplaceAll(text, "\x1b[0m", colors)
	}
	return style.Render(text)
}

// Window renders a nine-slice character window. Border glyphs vary by frame;
// outer size, padding, and content columns do not.
func (c Chrome) Window(w Window) string {
	if w.Width < 2 {
		return ""
	}
	g := c.Frame.Glyphs()
	inner := w.Width - 2
	padding := w.Padding
	for padding > 0 && inner-2*padding < 1 {
		padding--
	}
	contentWidth := max(0, inner-2*padding)
	rows := len(w.Lines)
	if w.Height > 0 {
		rows = max(0, w.Height-2)
	}

	borderToken := TokenBorder
	if w.Focus {
		borderToken = TokenBorderFocus
	}
	surfaceToken := TokenPanel
	if w.Alt {
		surfaceToken = TokenPanelAlt
	}
	borderStyle := c.Theme.Style(borderToken, surfaceToken)
	titleToken := w.TitleToken
	if titleToken == "" {
		titleToken = TokenAccentGold
	}
	titleStyle := c.Theme.Style(titleToken, surfaceToken)

	var b strings.Builder
	b.WriteString(c.topBorder(g, w.Title, inner, borderStyle, titleStyle))
	b.WriteByte('\n')
	pad := strings.Repeat(" ", padding)
	for i := 0; i < rows; i++ {
		text := ""
		if i < len(w.Lines) {
			text = w.Lines[i]
		}
		text = c.Layout.Truncate(text, contentWidth, c.Layout.Symbols.Ellipsis)
		text += strings.Repeat(" ", contentWidth-c.Layout.StringWidth(text))
		fg, bg := TokenText, surfaceToken
		if i < len(w.LineTokens) && w.LineTokens[i] != "" {
			fg = w.LineTokens[i]
		}
		if i < len(w.LineBgs) && w.LineBgs[i] != "" {
			bg = w.LineBgs[i]
		}
		b.WriteString(borderStyle.Render(g.Vertical))
		b.WriteString(c.panelLine(fg, bg, pad+text+pad))
		b.WriteString(borderStyle.Render(g.Vertical))
		b.WriteByte('\n')
	}
	b.WriteString(borderStyle.Render(g.BottomLeft + strings.Repeat(g.Horizontal, inner) + g.BottomRight))
	return b.String()
}

func (c Chrome) topBorder(g Glyphs, title string, inner int, borderStyle, titleStyle lipgloss.Style) string {
	if title == "" || inner < 4 {
		return borderStyle.Render(g.TopLeft + strings.Repeat(g.Horizontal, inner) + g.TopRight)
	}
	title = c.Layout.Truncate(title, inner-3, c.Layout.Symbols.Ellipsis)
	titleWidth := c.Layout.StringWidth(title)
	fill := max(0, inner-titleWidth-3)
	var b strings.Builder
	b.WriteString(borderStyle.Render(g.TopLeft + g.Horizontal + " "))
	b.WriteString(titleStyle.Render(title))
	b.WriteString(borderStyle.Render(" " + strings.Repeat(g.Horizontal, fill) + g.TopRight))
	return b.String()
}

// Rule renders a horizontal tee rule across the full window width.
func (c Chrome) Rule(width int, focus bool) string {
	if width < 2 {
		return ""
	}
	g := c.Frame.Glyphs()
	token := TokenBorder
	if focus {
		token = TokenBorderFocus
	}
	return c.Theme.Foreground(token).Render(g.TeeLeft + strings.Repeat(g.Horizontal, width-2) + g.TeeRight)
}

// HintBar renders the top operation bar. Right-side key hints win when the row is narrow.
func (c Chrome) HintBar(left, right string, width int) string {
	style := c.Theme.Style(TokenStatusFg, TokenStatusBg).Bold(true)
	return c.bar(left, right, width, style)
}

// Footer renders a bottom key bar. Right-side labels win when the row is narrow.
func (c Chrome) Footer(left, right string, width int) string {
	style := c.Theme.Style(TokenTextMuted, TokenPanelHUD)
	return c.bar(left, right, width, style)
}

func (c Chrome) bar(left, right string, width int, style lipgloss.Style) string {
	if width <= 0 {
		return ""
	}
	if width == 1 {
		text := c.Layout.Truncate(left+right, 1, c.Layout.Symbols.Ellipsis)
		if c.Layout.StringWidth(text) < 1 {
			text = " "
		}
		return style.Render(text)
	}
	content := c.Layout.Spread(left, right, width-2)
	return style.Render(" " + content + " ")
}

// Overlay places a floating block over base at column x and row y.
func (c Chrome) Overlay(base string, baseWidth int, block string, x, y int) string {
	if baseWidth <= 0 || block == "" {
		return base
	}
	baseLines := strings.Split(base, "\n")
	blockLines := strings.Split(block, "\n")
	blockWidth := 0
	for _, line := range blockLines {
		blockWidth = max(blockWidth, c.Layout.StringWidth(line))
	}
	if blockWidth == 0 {
		return base
	}
	for len(baseLines) < y+len(blockLines) {
		baseLines = append(baseLines, strings.Repeat(" ", baseWidth))
	}
	for i, overlay := range blockLines {
		row := y + i
		if row < 0 {
			continue
		}
		if x == 0 && blockWidth >= baseWidth {
			baseLines[row] = overlay
			continue
		}
		left, right := c.overlayEdges(baseLines[row], x, x+blockWidth)
		baseLines[row] = left + overlay + right
	}
	return strings.Join(baseLines, "\n")
}

// Translate terminal columns to ANSI cut positions. A glyph straddling either
// edge is covered in full, with a space in its remaining cell.
func (c Chrome) overlayEdges(line string, start, end int) (string, string) {
	plain := ansi.Strip(line)
	left, right, leftCols, cols := 0, 0, 0, 0
	for plain != "" && cols < end {
		cluster, n := ansi.FirstGraphemeCluster(plain, ansi.GraphemeWidth)
		plain = plain[len(cluster):]
		right += n
		cols += c.Layout.StringWidth(cluster)
		if cols <= start {
			left, leftCols = right, cols
		}
	}
	// ansi.Cut counts ANSI cells, so its right bound comes from the same unadjusted width.
	total := ansi.StringWidth(ansi.Strip(line))
	prefix := ansi.Cut(line, 0, left) + strings.Repeat(" ", max(0, start-leftCols))
	suffix := strings.Repeat(" ", max(0, cols-end)) + ansi.Cut(line, right, total)
	return prefix, suffix
}
