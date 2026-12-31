package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func TestBagStackVisibleThroughPopupAndToss(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range []tea.WindowSizeMsg{{Width: 40, Height: 14}, {Width: 80, Height: 24}} {
			m := newMenuModel(t, lang, size.Width, size.Height, "chars")
			for _, key := range "mszz" {
				pressRune(m, key)
			}
			popup := checkViewBounds(t, m, size.Width, size.Height)
			pressRune(m, 's')
			pressRune(m, 'z')
			list := checkViewBounds(t, m, size.Width, size.Height)
			if m.game.Bag.Count(game.ItemPotion) != 4 {
				t.Fatal("toss should spend one potion")
			}
			selected := "▸ " + lang.Text(i18n.ItemPotion)
			rowIndexContaining(t, strings.Split(list, "\n"), selected, lang.Format(i18n.MenuBagStack, 4))
			rowIndexContaining(t, strings.Split(popup, "\n"), selected, lang.Format(i18n.MenuBagStack, 5))
			if size.Width == 40 {
				lineContaining(t, popup, "▼ "+lang.Format(i18n.MenuBagMore, 2))
				if strings.Count(popup, "×") != 4 || strings.Count(list, "×") != 4 {
					t.Fatal("field bag must fit four stacks and the page marker")
				}
			}
		}
	}
}

func TestBattleBagScrollAndCancel(t *testing.T) {
	items := []i18n.ID{i18n.ItemPotion, i18n.ItemSuperPotion, i18n.ItemAntidote, i18n.ItemFullHeal, i18n.ItemRevive}
	compact := tea.WindowSizeMsg{Width: 40, Height: 14}
	full := tea.WindowSizeMsg{Width: 80, Height: 24}
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		m := seededEncounter(t, lang, 40, 14, "chars")
		before := m.game.Snapshot
		pressRune(m, 'd')
		pressRune(m, 'z')
		pressRune(m, 'z')
		popup := checkViewBounds(t, m, 40, 14)
		rowIndexContaining(t, strings.Split(popup, "\n"), "▸ "+lang.Text(i18n.ItemPotion), lang.Format(i18n.MenuBagStack, 5))
		lineContaining(t, popup, "▼ "+lang.Format(i18n.MenuBagMore, 2))
		pressRune(m, 'x')
		for i, item := range items {
			if i > 0 {
				pressRune(m, 's')
			}
			plain := checkViewBounds(t, m, 40, 14)
			if strings.Count(plain, "×") != 3 {
				t.Fatalf("%s: expected three item stacks\n%s", lang, plain)
			}
			lineContaining(t, plain, "▸ "+lang.Text(item))
			if i == 0 {
				lineContaining(t, plain, "▼ "+lang.Format(i18n.MenuBagMore, 2))
			}
		}
		pressRune(m, 'z')
		for _, size := range []tea.WindowSizeMsg{full, compact} {
			m.Update(size)
			plain := checkViewBounds(t, m, size.Width, size.Height)
			rowIndexContaining(t, strings.Split(plain, "\n"), "▸ "+lang.Text(i18n.ItemRevive), lang.Format(i18n.MenuBagStack, 1))
			lineContaining(t, plain, "▸ "+lang.Text(i18n.MenuBagUse))
			if size == full && strings.Count(plain, "×") != 5 {
				t.Fatal("full battle bag hid usable items")
			}
		}
		pressRune(m, 'x')
		for range 4 {
			pressRune(m, 'w')
		}
		lineContaining(t, viewPlain(m), "▸ "+lang.Text(i18n.ItemPotion))
		pressRune(m, 'x')
		if m.topScreen() != m.battleScreen() || m.battleScreen().state != battleRoot || m.game.Snapshot != before {
			t.Fatal("cancelling the scrolled bag changed the encounter")
		}
	}
}
