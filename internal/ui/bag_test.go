package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func TestBagPocketsScrollAndActions(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		m := newMenuModel(t, lang, 80, 24, "chars")
		before := m.game.Snapshot
		m.openScreen("bag")
		if _, ok := m.topScreen().(*bagScreen); !ok {
			t.Fatal("bag is not registered")
		}
		for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 40, Height: 14}} {
			m.Update(size)
			plain := checkViewBounds(t, m, size.Width, size.Height)
			if size.Width == 80 {
				for _, name := range []string{
					lang.Text(i18n.MenuBagItems), lang.Text(i18n.MenuBagKey), lang.Text(i18n.MenuBagBalls),
					lang.Text(i18n.MenuBagMoves), lang.Text(i18n.MenuBagBerries),
				} {
					lineContaining(t, plain, name)
				}
			}
			cursor := m.layout().Symbols.Cursor + " " + lang.Text(i18n.ItemPotion)
			lineContaining(t, plain, cursor)
			lineContaining(t, plain, lang.Format(i18n.MenuBagSummary, lang.Text(i18n.ItemPotion), lang.Text(i18n.ItemPotionDesc)))
			if strings.Contains(plain, "Give") || strings.Contains(plain, "携带") {
				t.Fatal("bag offered a held-item action")
			}
			if size.Width == 40 {
				lineContaining(t, plain, "‹ "+lang.Format(i18n.MenuBagPocketOf, lang.Text(i18n.MenuBagItems), 1, 5)+" ›")
				lineContaining(t, plain, m.layout().Symbols.More+" "+lang.Format(i18n.MenuBagMore, 2))
				if strings.Contains(plain, lang.Text(i18n.ItemEscapeRope)) || strings.Contains(plain, lang.Text(i18n.MenuBagPocket)) {
					t.Fatal("compact bag showed the hidden item or the pocket card")
				}
			} else {
				potion := lineContaining(t, plain, cursor)
				rope := lineContaining(t, plain, lang.Text(i18n.ItemEscapeRope))
				stackPotion := lang.Format(i18n.MenuBagStack, 5)
				stackRope := lang.Format(i18n.MenuBagStack, 2)
				column := func(line, stack string) int {
					i := strings.Index(line, stack)
					if i < 0 {
						return -1
					}
					return m.layout().StringWidth(line[:i])
				}
				if column(potion, stackPotion) != column(rope, stackRope) || !strings.Contains(rope, " "+stackRope) {
					t.Fatalf("item counts did not share a column: %q / %q", potion, rope)
				}
				lineContaining(t, plain, lang.Text(i18n.MenuBagPocket))
				if strings.Contains(plain, lang.Format(i18n.MenuBagMore, 2)) {
					t.Fatal("full bag showed a more-marker for six items")
				}
			}
		}
		m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
		for range 4 {
			pressRune(m, 's')
		}
		lineContaining(t, checkViewBounds(t, m, 40, 14), lang.Text(i18n.ItemEscapeRope))
		pressRune(m, 'l')
		pressRune(m, 'd')
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		m.SetFrame(FrameDouble)
		m.draw()
		plain := checkViewBounds(t, m, 80, 24)
		lineContaining(t, plain, "╔")
		lineContaining(t, plain, m.layout().Symbols.Cursor+" "+m.locale.Text(i18n.ItemLabKey))
		pressRune(m, 'z')
		popup := checkViewBounds(t, m, 80, 24)
		lineContaining(t, popup, m.locale.Text(i18n.MenuBagUse))
		lineContaining(t, popup, m.locale.Text(i18n.UICancel))
		if strings.Contains(popup, m.locale.Text(i18n.MenuBagToss)) {
			t.Fatal("key item offered toss")
		}
		item := lineContaining(t, popup, m.layout().Symbols.Cursor+" "+m.locale.Text(i18n.ItemLabKey))
		desc := lineContaining(t, popup, m.locale.Format(i18n.MenuBagSummary, m.locale.Text(i18n.ItemLabKey), m.locale.Text(i18n.ItemLabKeyDesc)))
		if strings.Contains(item, m.locale.Text(i18n.UICancel)) || strings.Contains(desc, m.locale.Text(i18n.UICancel)) {
			t.Fatal("popup covered the selected row or description")
		}
		pressRune(m, 'x')
		if m.game.Snapshot != before || strings.Contains(m.View().Content, "\x1b_G") {
			t.Fatal("browsing changed the bag or emitted graphics")
		}
	}
}

func TestBagUseTossAndReject(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m.openScreen("bag")
	pressRune(m, 'z')
	pressRune(m, 's')
	pressRune(m, 'z')
	_, bagOpen := m.topScreen().(*bagScreen)
	if m.game.Bag.Count(game.ItemPotion) != 4 || !bagOpen {
		t.Fatal("toss did not remove one potion and return to the list")
	}
	lineContaining(t, viewPlain(m), m.locale.Format(i18n.MenuBagStack, 4))
	m.game.Bag[game.PocketItems][0].Count = 1
	pressRune(m, 'z')
	pressRune(m, 's')
	pressRune(m, 'z')
	plain := viewPlain(m)
	if m.game.Bag.Count(game.ItemPotion) != 0 {
		t.Fatalf("toss left %d potions", m.game.Bag.Count(game.ItemPotion))
	}
	for _, line := range strings.Split(plain, "\n") {
		if strings.Contains(line, m.locale.Text(i18n.ItemPotion)) && !strings.Contains(line, m.locale.Text(i18n.ItemSuperPotion)) {
			t.Fatalf("empty stack stayed visible: %q", line)
		}
	}
	lineContaining(t, viewPlain(m), m.layout().Symbols.Cursor+" "+m.locale.Text(i18n.ItemSuperPotion))

	m.game.Bag = game.New(3).Bag
	m.screens = nil
	m.openScreen("bag")
	for range 2 {
		pressRune(m, 'd')
	}
	pressRune(m, 'z')
	pressRune(m, 'z')
	if m.game.Bag.Count(game.ItemPokeBall) != 5 || !strings.Contains(viewPlain(m), m.locale.Text(i18n.MenuPartyNoEffect)) {
		t.Fatal("a field ball was consumed or the rejection was hidden")
	}
	for range 2 {
		pressRune(m, 'a')
	}
	for range 5 {
		pressRune(m, 's')
	}
	before := m.game.Snapshot
	pressRune(m, 'z')
	pressRune(m, 'z')
	if m.game.Pos == before.Pos || m.game.Bag.Count(game.ItemEscapeRope) != 1 || m.topScreen() == nil {
		t.Fatal("escape rope did not return to town and stay on the bag")
	}

	m.screens = nil
	m.openScreen("bag")
	pressRune(m, 'z')
	pressRune(m, 'z')
	if _, ok := m.topScreen().(*partyScreen); !ok || m.game.Bag.Count(game.ItemPotion) != 5 {
		t.Fatal("use did not ask for a target")
	}
	pressRune(m, 'z')
	if _, ok := m.topScreen().(*partyScreen); !ok || m.game.Party[0].HP != 32 {
		t.Fatal("potion changed a healthy lead")
	}
	pressRune(m, 's')
	pressRune(m, 'z')
	if _, ok := m.topScreen().(*bagScreen); !ok || m.game.Party[1].HP != 20 || m.game.Bag.Count(game.ItemPotion) != 4 {
		t.Fatal("confirming the target did not heal and return to the bag")
	}

	m.Update(tea.WindowSizeMsg{Width: 39, Height: 13})
	snap := m.game.Snapshot
	for _, key := range "zsdx" {
		pressRune(m, key)
	}
	if m.View().Content != m.locale.Text(i18n.Resize) || m.game.Snapshot != snap {
		t.Fatal("undersized terminal changed the bag")
	}
}

func TestBagCompactPopupKeepsName(t *testing.T) {
	m := newMenuModel(t, i18n.ZH, 40, 14, "chars")
	m.terminal.AmbiguousWide = true
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	m.openScreen("bag")
	pressRune(m, 'z')
	plain := checkViewBounds(t, m, 40, 14)
	name := m.locale.Text(i18n.ItemPotion)
	row := lineContaining(t, plain, name)
	use := m.locale.Text(i18n.MenuBagUse)
	if strings.Contains(row, use) && strings.Index(row, name) > strings.Index(row, use) {
		t.Fatal("popup covered the item name")
	}
	lineContaining(t, plain, "< "+m.locale.Format(i18n.MenuBagPocketOf, m.locale.Text(i18n.MenuBagItems), 1, 5)+" >")
	desc := lineContaining(t, plain, m.locale.Text(i18n.ItemPotionDesc))
	if strings.Contains(desc, m.locale.Text(i18n.MenuBagToss)) {
		t.Fatal("popup covered the description")
	}
}

func TestBattleBagFiltersUseAndSyncsMessage(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m.game.Party[1].HP = 10
	m.game.Battle = game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 8}
	m.game.Message = game.Message{ID: i18n.Encounter, Wild: game.Ray}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	pressRune(m, 'd')
	pressRune(m, 'z')
	if _, ok := m.topScreen().(*bagScreen); !ok {
		t.Fatal("Bag command did not open the battle bag")
	}
	plain := checkViewBounds(t, m, 80, 24)
	if strings.Contains(plain, m.locale.Text(i18n.ItemEscapeRope)) || strings.Contains(plain, m.locale.Text(i18n.ItemLabKey)) {
		t.Fatal("battle bag showed a field-only item")
	}
	pressRune(m, 'd')
	pressRune(m, 'd')
	ball := lineContaining(t, checkViewBounds(t, m, 80, 24), m.locale.Text(i18n.ItemPokeBall))
	stack := m.locale.Format(i18n.MenuBagStack, 5)
	if strings.Index(ball, m.locale.Text(i18n.ItemPokeBall)) > strings.Index(ball, stack) || !strings.Contains(ball, " "+stack+" ") {
		t.Fatalf("ball row collapsed: %q", ball)
	}
	pressRune(m, 'a')
	pressRune(m, 'a')
	pressRune(m, 'z')
	popup := viewPlain(m)
	if strings.Contains(popup, m.locale.Text(i18n.MenuBagToss)) || !strings.Contains(popup, m.locale.Text(i18n.MenuBagUse)) {
		t.Fatal("battle actions were not limited to use and cancel")
	}
	pressRune(m, 'z')
	if _, ok := m.topScreen().(*partyScreen); !ok {
		t.Fatal("battle use did not open party targeting")
	}
	pressRune(m, 's')
	pressRune(m, 'z')
	b := m.battleScreen()
	if b == nil || b.state != battleReport || m.topScreen() != b {
		t.Fatal("battle item use did not return to a battle report")
	}
	if m.game.Message.ID != i18n.BattleUsedItem || m.game.Bag.Count(game.ItemPotion) != 4 || m.game.Party[1].HP != 20 {
		t.Fatal("battle item use did not heal, spend and consume the turn")
	}
	want := m.locale.Format(i18n.BattleUsedItem, m.locale.Text(i18n.ItemPotion), m.locale.Text(i18n.Moth))
	if !strings.Contains(viewPlain(m), want) || !strings.Contains(viewPlain(m), m.locale.Text(i18n.BattleContinue)) {
		t.Fatal("battle item use did not enter the report")
	}
	pressRune(m, 'z')
	if m.battleScreen().state != battleRoot || !m.game.Fighting() {
		t.Fatal("confirming the report did not return to battle commands")
	}

	m = newMenuModel(t, i18n.EN, 40, 14, "chars")
	m.game.Battle = game.Battle{Wild: game.Bud, HP: 12, MaxHP: 16, Level: 6}
	m.game.Message = game.Message{ID: i18n.Encounter, Wild: game.Bud}
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	before := m.game.Bag.Count(game.ItemPokeBall)
	pressRune(m, 'd')
	pressRune(m, 'z')
	pressRune(m, 'd')
	pressRune(m, 'd')
	compact := checkViewBounds(t, m, 40, 14)
	lineContaining(t, compact, m.locale.Text(i18n.ItemPokeBall))
	lineContaining(t, compact, m.locale.Format(i18n.MenuBagCompactStatus, m.locale.Text(i18n.MenuBagBalls), 3, 5, 1, 20))
	lineContaining(t, compact, m.locale.Text(i18n.MenuBagKeysShort))
	pressRune(m, 'z')
	pressRune(m, 'z')
	b = m.battleScreen()
	if b == nil || b.state != battleReport || m.topScreen() != b || m.game.Bag.Count(game.ItemPokeBall) != before-1 || m.game.Message.ID == i18n.None {
		t.Fatal("battle ball did not leave the bag after the throw")
	}
	if !strings.Contains(viewPlain(m), m.locale.Text(i18n.Bud)) {
		t.Fatal("ball result was not shown in the report")
	}
	pressRune(m, 'z')
	if m.game.Fighting() {
		if m.battleScreen() == nil || m.battleScreen().state != battleRoot {
			t.Fatal("failed throw did not return to battle commands")
		}
	} else if m.battleScreen() != nil || m.game.Message.ID != i18n.None {
		t.Fatal("caught wild did not return to the map")
	}
}

func TestBagPreservesCursorAndMap(t *testing.T) {
	m := New(3, "kitty", Terminal{Kitty: true, Profile: colorprofile.TrueColor}, i18n.EN)
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.openScreen("bag")
	pressRune(m, 's')
	snap := m.game.Snapshot
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 40, Height: 14}, {Width: 100, Height: 30}} {
		m.Update(size)
		key, before := m.View().Images[0].Key, snap
		for _, frame := range []Frame{FrameRound, FrameClear, FrameDouble} {
			m.SetFrame(frame)
			pressRune(m, 'l')
			view := m.View()
			checkMapKey(t, view, key)
			if view.Images[0].Clip == nil || !view.Images[0].Clip.Empty() || m.game.Snapshot != before || strings.Contains(view.Content, "\x1b_G") {
				t.Fatal("bag changed the world or the map image")
			}
			plain := checkViewBounds(t, m, size.Width, size.Height)
			lineContaining(t, plain, m.layout().Symbols.Cursor+" "+m.locale.Text(i18n.ItemSuperPotion))
		}
	}
	for _, key := range "123" {
		pressRune(m, key)
		lineContaining(t, viewPlain(m), m.layout().Symbols.Cursor+" "+m.locale.Text(i18n.ItemSuperPotion))
		if m.game.Snapshot != snap {
			t.Fatal("renderer switch changed the bag")
		}
	}
	pressRune(m, 'x')
	if m.topScreen() != nil || m.game.Snapshot != snap {
		t.Fatal("closing the bag changed the game")
	}
}

func TestStartBagRouteAndReturn(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {40, 14}} {
		m := newMenuModel(t, i18n.EN, size[0], size[1], "chars")
		pressRune(m, 'm')
		pressRune(m, 's')
		start := m.topScreen().(*startMenu)
		pressRune(m, 'z')
		if _, ok := m.topScreen().(*bagScreen); !ok || len(m.screens) != 2 {
			t.Fatalf("%dx%d Start did not open Bag", size[0], size[1])
		}
		lineContaining(t, checkViewBounds(t, m, size[0], size[1]), m.layout().Symbols.Cursor+" "+m.locale.Text(i18n.ItemPotion))
		pressRune(m, 'x')
		if len(m.screens) != 1 || m.topScreen() != start || start.cursor != 1 {
			t.Fatalf("%dx%d Bag did not return to Start with its cursor", size[0], size[1])
		}
	}
}
