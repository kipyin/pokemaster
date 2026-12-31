package ui

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// Token names one interface color. Each token has a TrueColor and an ANSI256 value.
type Token string

const (
	TokenBgBase         Token = "bg.base"
	TokenPanel          Token = "panel"
	TokenPanelAlt       Token = "panel.alt"
	TokenPanelSel       Token = "panel.sel"
	TokenPanelHUD       Token = "panel.hud"
	TokenBorder         Token = "border"
	TokenBorderFocus    Token = "border.focus"
	TokenBorderDim      Token = "border.dim"
	TokenText           Token = "text"
	TokenTextMuted      Token = "text.muted"
	TokenTextDim        Token = "text.dim"
	TokenAccentGold     Token = "accent.gold"
	TokenAccentMint     Token = "accent.mint"
	TokenAccentBlue     Token = "accent.blue"
	TokenStatusBg       Token = "status.bg"
	TokenStatusFg       Token = "status.fg"
	TokenSelectionBg    Token = "selection.bg"
	TokenSelectionFg    Token = "selection.fg"
	TokenHPGreen        Token = "hp.green"
	TokenHPYellow       Token = "hp.yellow"
	TokenHPRed          Token = "hp.red"
	TokenHPZero         Token = "hp.zero"
	TokenEXPBlue        Token = "exp.blue"
	TokenStatusPsn      Token = "status.psn"
	TokenStatusPar      Token = "status.par"
	TokenStatusSlp      Token = "status.slp"
	TokenStatusBrn      Token = "status.brn"
	TokenStatusFrz      Token = "status.frz"
	TokenSpeakerMale    Token = "speaker.male"
	TokenSpeakerFemale  Token = "speaker.female"
	TokenSpeakerNeutral Token = "speaker.neutral"
	TokenDanger         Token = "danger"
	TokenMapGrass       Token = "map.grass"
	TokenMapWater       Token = "map.water"
	TokenMapPath        Token = "map.path"
	TokenMapTall        Token = "map.tall"
	TokenArenaSky       Token = "arena.sky"
	TokenArenaPlatform  Token = "arena.platform"
)

type colorPair struct {
	trueColor string
	ansi256   string
}

var colorTokens = map[Token]colorPair{
	TokenBgBase:         {"#0E1A2B", "234"},
	TokenPanel:          {"#17233D", "235"},
	TokenPanelAlt:       {"#1E2F4F", "236"},
	TokenPanelSel:       {"#2E4268", "238"},
	TokenPanelHUD:       {"#243453", "237"},
	TokenBorder:         {"#3E5C76", "60"},
	TokenBorderFocus:    {"#7AE0BE", "115"},
	TokenBorderDim:      {"#33485F", "239"},
	TokenText:           {"#FFFAE8", "230"},
	TokenTextMuted:      {"#A7C9DE", "152"},
	TokenTextDim:        {"#7C8AA0", "103"},
	TokenAccentGold:     {"#FFDF8E", "222"},
	TokenAccentMint:     {"#7AE0BE", "115"},
	TokenAccentBlue:     {"#4DA3FF", "75"},
	TokenStatusBg:       {"#7AE0BE", "115"},
	TokenStatusFg:       {"#12263A", "235"},
	TokenSelectionBg:    {"#FFD166", "221"},
	TokenSelectionFg:    {"#17233D", "235"},
	TokenHPGreen:        {"#5BE37D", "78"},
	TokenHPYellow:       {"#FFD166", "221"},
	TokenHPRed:          {"#FF6B6B", "203"},
	TokenHPZero:         {"#7C8AA0", "103"},
	TokenEXPBlue:        {"#4DA3FF", "75"},
	TokenStatusPsn:      {"#B57BFF", "141"},
	TokenStatusPar:      {"#FFD166", "221"},
	TokenStatusSlp:      {"#A7C9DE", "152"},
	TokenStatusBrn:      {"#FF9F5A", "215"},
	TokenStatusFrz:      {"#7FE7F2", "117"},
	TokenSpeakerMale:    {"#7FC8FF", "117"},
	TokenSpeakerFemale:  {"#FF9EC4", "218"},
	TokenSpeakerNeutral: {"#FFDF8E", "222"},
	TokenDanger:         {"#FF6B6B", "203"},
	TokenMapGrass:       {"#3B7A5A", "65"},
	TokenMapWater:       {"#3599C2", "74"},
	TokenMapPath:        {"#EAC78B", "222"},
	TokenMapTall:        {"#8ACB6A", "149"},
	TokenArenaSky:       {"#2B3960", "17"},
	TokenArenaPlatform:  {"#197154", "29"},
}

// Theme resolves tokens for the active terminal color profile.
type Theme struct {
	profile colorprofile.Profile
}

func ThemeFor(profile colorprofile.Profile) Theme {
	return Theme{profile: profile}
}

func (t Theme) Color(tok Token) string {
	pair, ok := colorTokens[tok]
	if !ok {
		panic("ui: unknown color token " + string(tok))
	}
	if t.profile == colorprofile.TrueColor {
		return pair.trueColor
	}
	return pair.ansi256
}

func (t Theme) Foreground(tok Token) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(t.Color(tok)))
}

func (t Theme) Background(tok Token) lipgloss.Style {
	return lipgloss.NewStyle().Background(lipgloss.Color(t.Color(tok)))
}

func (t Theme) Style(fg, bg Token) lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(t.Color(fg))).
		Background(lipgloss.Color(t.Color(bg)))
}
