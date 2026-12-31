// Package i18n selects a language and formats text without terminal dependencies.
package i18n

import (
	"fmt"
	"os"
	"strings"
)

type Locale string

const (
	EN Locale = "en"
	ZH Locale = "zh"
)

func ParseLocale(value string) (Locale, error) {
	switch Locale(value) {
	case "auto":
		return DetectLocale(), nil
	case EN, ZH:
		return Locale(value), nil
	default:
		return "", fmt.Errorf("invalid --lang %q (expected auto, en or zh)", value)
	}
}

// DetectLocale uses the first nonempty locale variable, even when it is C.
func DetectLocale() Locale {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := os.Getenv(key); value != "" {
			if strings.HasPrefix(strings.ToLower(value), "zh") {
				return ZH
			}
			break
		}
	}
	return EN
}

func (l Locale) Toggle() Locale {
	if l == ZH {
		return EN
	}
	return ZH
}

type ID uint8

const (
	None ID = iota
	Town
	Lab
	Star
	Bud
	Moth
	Ray
	Welcome
	LabHint
	Talk
	Read
	EnterLab
	TallGrass
	Sign
	Healed
	BridgeKeeper
	Villager
	Encounter
	Exchange
	Victory
	Defeat
	Escaped
	Attack
	Run
	Kitty
	HalfBlock
	Chars
	Probing
	Unsupported
	Resize
	ExploreKeys
	DialogueKeys
	BattleKeys
	ExploreShort
	DialogueShort
	BattleShort

	UIConfirm
	UICancel
	UIBack
	UIQuit
	UIEmpty
	UIOn
	UIOff
	UIClose

	HUDHealth
	HUDColorRGB
	HUDColor256
	ExploreCompact
	DialogueCompact
	BattleCompact

	MenuStartTitle
	MenuStartParty
	MenuStartBag
	MenuStartOptions
	MenuStartExit
	MenuStartTrainer
	MenuStartLocation
	MenuStartPartyCount
	MenuStartItemCount
	MenuStartTrainerSummary
	MenuStartHint
	MenuStartKeys
	MenuStartShort
	MenuStartCompact
	MenuStartExitPrompt

	MenuOptionsTitle
	MenuOptionsPanelTitle
	MenuOptionsTextSpeed
	MenuOptionsFrame
	MenuOptionsLanguage
	MenuOptionsRenderer
	MenuOptionsCancel
	MenuOptionsCancelBack
	MenuOptionsSlow
	MenuOptionsMid
	MenuOptionsFast
	MenuOptionsFrameClear
	MenuOptionsFrameDouble
	MenuOptionsFrameRound
	MenuOptionsLanguageZH
	MenuOptionsLanguageEN
	MenuOptionsPreview
	MenuOptionsFrameSamples
	MenuOptionsFooter
	MenuOptionsHint
	MenuOptionsImmediate
	MenuOptionsMilliseconds
	MenuOptionsChangesApply
	MenuOptionsHintCompact
	MenuOptionsPreviewHint
	MenuOptionsRendererKitty
	MenuOptionsRendererHalf
	MenuOptionsRendererChars
	MenuOptionsLangShort
	MenuOptionsSampleText
	MenuOptionsFooterRight
	MenuOptionsBackKeys
	MenuOptionsPreviewHealth

	DialogueYes
	DialogueNo
	DialogueContinue
	DialogueComplete
	DialogueChoose
	DialogueSelectedCount
	DialogueSpeakerAhe
	DialogueSpeakerVillager
	DialogueSpeakerBridgeKeeper
	DialogueSpeakerSign
	DialogueSpeakerNarrator
	DialogueHint
	DialogueActionKey
	DialogueBattleKeys
	DialogueChoiceKeys
	DialogueMultiKeys
	DialogueBodyHealed
	DialogueBodyVillager
	DialogueBodyBridgeKeeper
	DialogueBodySign
	DialogueToggle
	DialogueMoreItems
	DialogueMemberDetail

	ErrorConfigRead
	ErrorConfigParse
	ErrorConfigField
	ErrorConfigVersion
	ErrorConfigWrite

	messageCount
)

func (l Locale) Text(id ID) string {
	if l == ZH {
		return chinese[id]
	}
	return english[id]
}

func (l Locale) Format(id ID, args ...any) string {
	return fmt.Sprintf(l.Text(id), args...)
}
