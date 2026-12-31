package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func TestPartyBrowseAndDetails(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		m := newMenuModel(t, lang, 80, 24, "chars")
		before := m.game.Snapshot
		m.openScreen("party")
		if m.topScreen() == nil {
			t.Fatal("party is not registered")
		}
		for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 40, Height: 14}} {
			m.Update(size)
			plain := checkViewBounds(t, m, size.Width, size.Height)
			rows := strings.Split(plain, "\n")
			compact := size.Width == 40
			width := 30
			if compact {
				width = 38
				if !strings.Contains(rows[4], "┘") || !strings.Contains(rows[10], "┌") || !strings.Contains(rows[12], "┘") {
					t.Fatal("expected a four-row lead card and three-row action panel")
				}
			} else {
				for i := range 5 {
					if !strings.HasSuffix(strings.TrimSpace(rows[1+4*i]), "┌"+strings.Repeat("─", 44)+"┐") {
						t.Fatal("expected five four-row reserve strips")
					}
				}
				for _, text := range []string{"▀", lang.Text(i18n.MoveSpark), lang.Text(i18n.MoveFlare), lang.Text(i18n.TypeFire)} {
					lineContaining(t, plain, text)
				}
			}
			if panelWidthAround(rows[1], lang.Text(i18n.MenuPartyLead), "┌", "┐") != width || strings.Count(plain, lang.Text(i18n.MenuPartyEmpty)) != 3 {
				t.Fatalf("unexpected lead or empty slots:\n%s", plain)
			}
			for _, text := range []string{"▸ " + lang.Text(i18n.Star), "32/32", "16/20", "22/28", lang.Text(i18n.MenuPartyEXP), "[" + lang.Text(game.StatusPsn.NameID(compact)) + "]"} {
				lineContaining(t, plain, text)
			}
			pressRune(m, tea.KeyDown)
			pressRune(m, 'z')
			detail := checkViewBounds(t, m, size.Width, size.Height)
			if strings.Contains(detail, lang.Text(i18n.MenuPartyBrowseKeys)) || strings.Contains(detail, lang.Text(i18n.MenuPartyPick)) {
				t.Fatal("details offered inactive browse controls")
			}
			line := lineContaining(t, detail, lang.Text(i18n.MoveSting))
			if !strings.Contains(line, lang.Format(i18n.BattlePP, 20, 20)) || !strings.Contains(line, lang.Text(i18n.TypePoison)) {
				t.Fatalf("missing move details: %q", line)
			}
			pressRune(m, 'x')
			lineContaining(t, viewPlain(m), "▸ "+lang.Text(i18n.Moth))
			pressRune(m, 'w')
		}
		pressRune(m, tea.KeyEscape)
		if m.topScreen() != nil || m.game.Snapshot != before {
			t.Fatal("browse did not return cleanly")
		}
	}
}

func TestPartyReorderCancelAndConfirm(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m.openScreen("party")
	before := m.game.Snapshot
	for _, key := range "rss" {
		pressRune(m, key)
	}
	lineContaining(t, viewPlain(m), "▸ "+m.locale.Text(i18n.Star))
	lineContaining(t, viewPlain(m), "* "+m.locale.Text(i18n.Bud))
	pressRune(m, 'x')
	lineContaining(t, viewPlain(m), "▸ "+m.locale.Text(i18n.Star))
	if m.game.Snapshot != before || strings.Contains(viewPlain(m), "* ") {
		t.Fatal("cancel should restore the source selection without swapping")
	}
	for _, key := range "srw" {
		pressRune(m, key)
	}
	m.Update(tea.WindowSizeMsg{Width: 39, Height: 14})
	pressRune(m, 'r')
	if m.View().Content != m.locale.Text(i18n.Resize) || m.game.Snapshot != before {
		t.Fatal("undersized terminal accepted a swap")
	}
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	for _, key := range "l123qx" {
		pressRune(m, key)
	}
	plain := checkViewBounds(t, m, 40, 14)
	lineContaining(t, plain, "▸ "+m.locale.Text(i18n.Moth))
	lineContaining(t, plain, "* "+m.locale.Text(i18n.Star))
	if m.game.Snapshot != before || strings.Contains(m.View().Content, "\x1b_G") || len(m.View().Images) > 0 {
		t.Fatal("view changes altered the party or emitted graphics")
	}
	pressRune(m, 'r')
	want := before
	want.Party[0], want.Party[1] = before.Party[1], before.Party[0]
	if m.game.Snapshot != want || !strings.Contains(viewPlain(m), "▸ "+m.locale.Text(i18n.Moth)) {
		t.Fatal("reorder did not move the entire member to the lead slot")
	}
}

func TestPartyItemPreviewAndUse(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m.openScreen("options")
	parent := m.topScreen()
	m.game.Party[1].HP, m.game.Party[1].MaxHP = 18, 19
	before := m.game.Snapshot
	m.pushScreen(newPartyItemUseScreen(game.ItemPotion))
	pressRune(m, 'z')
	if m.game.Snapshot != before || m.topScreen() == parent {
		t.Fatal("full health should reject the item and keep targeting")
	}
	pressRune(m, 's')
	lineContaining(t, viewPlain(m), "Use Potion → Wickmoth  HP 18 → 19")
	pressRune(m, 'r')
	pressRune(m, 'l')
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	preview := checkViewBounds(t, m, 40, 14)
	lineContaining(t, preview, m.locale.Text(i18n.ItemPotion)+" → "+m.locale.Text(i18n.Moth)+"  HP 18→19")
	if m.game.Snapshot != before {
		t.Fatal("preview changed the game")
	}
	pressRune(m, tea.KeyEnter)
	if m.topScreen() != parent || m.game.Party[1].HP != 19 || m.game.Bag.Count(game.ItemPotion) != 4 {
		t.Fatal("confirmation should heal, use one potion and return to the caller")
	}
	before = m.game.Snapshot
	m.pushScreen(newPartyItemUseScreen(game.ItemAntidote))
	for _, key := range "sss" {
		pressRune(m, key)
	}
	lineContaining(t, viewPlain(m), "["+m.locale.Text(i18n.StatusPsnShort)+"]→"+m.locale.Text(i18n.MenuPartyHealthy))
	pressRune(m, 'x')
	if m.topScreen() != parent || m.game.Snapshot != before {
		t.Fatal("cancelling an antidote changed the game or lost the caller")
	}
}

func TestPartyBattleSwitchSkipsIneligibleAndUsesOneTurn(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m.game.Battle = game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20}
	m.game.Message = game.Message{ID: i18n.Encounter, Wild: game.Ray}
	m.game.Party[1].HP = 0
	m.game.Party[4] = m.game.Party[1]
	m.game.Party[4].HP = 16
	before := m.game.Snapshot
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	pressRune(m, 's')
	pressRune(m, 'z')
	if _, ok := m.topScreen().(*partyScreen); !ok {
		t.Fatal("Party command did not open the switch screen")
	}
	pressRune(m, 'w')
	lineContaining(t, viewPlain(m), "▸ "+m.locale.Text(i18n.Bud))
	lineContaining(t, viewPlain(m), m.locale.Text(i18n.StatusFainted))
	pressRune(m, 's')
	pressRune(m, 'r')
	lineContaining(t, viewPlain(m), "▸ "+m.locale.Text(i18n.Moth))
	pressRune(m, 'x')
	b := m.battleScreen()
	if b == nil || m.topScreen() != b || b.state != battleRoot || m.game.Snapshot != before {
		t.Fatal("cancelling a switch used a turn")
	}
	pressRune(m, 'z')
	pressRune(m, tea.KeyDown)
	pressRune(m, 'l')
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	lineContaining(t, checkViewBounds(t, m, 40, 14), "▸ "+m.locale.Text(i18n.Moth))
	pressRune(m, tea.KeySpace)
	b = m.battleScreen()
	if b == nil || m.topScreen() != b || b.state != battleReport || m.game.Message.ID != i18n.BattleSwitch || m.game.Message.Counter <= 0 ||
		m.game.Party[0].HP != 16-m.game.Message.Counter || m.game.Party[4] != before.Party[0] {
		t.Fatal("switch did not consume one turn and return to a battle report")
	}
	wantSwitch := m.locale.Format(i18n.BattleSwitch, m.locale.Text(i18n.Moth))
	if !strings.Contains(viewPlain(m), wantSwitch) || !strings.Contains(viewPlain(m), m.locale.Text(i18n.BattleContinue)) {
		t.Fatal("switch report did not show the new lead")
	}
	after := m.game.Snapshot
	pressRune(m, 'z')
	if m.game.Snapshot != after || b.state != battleRoot {
		t.Fatal("confirming the switch report changed the turn result")
	}
}

func TestPartyBattleSwitchWithoutEligibleAlly(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 40, 14, "chars")
	m.game.Battle = game.Battle{Wild: game.Bud, HP: 12, MaxHP: 12}
	m.game.Party[1].HP, m.game.Party[2].HP = 0, 0
	before := m.game.Snapshot
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	pressRune(m, 's')
	pressRune(m, 'z')
	for _, key := range "wsrz" {
		pressRune(m, key)
	}
	if _, ok := m.topScreen().(*partyScreen); !ok || m.game.Snapshot != before || strings.Contains(viewPlain(m), "▸") {
		t.Fatal("cannot switch to a fainted ally or the active lead")
	}
	pressRune(m, tea.KeyEscape)
	b := m.battleScreen()
	if b == nil || m.topScreen() != b || b.state != battleRoot {
		t.Fatal("could not cancel switch")
	}
}

func TestPartyBarColorsAcrossViewports(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m.terminal.Profile = colorprofile.ANSI256
	m.openScreen("party")
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 40, Height: 14}} {
		for _, tc := range []struct {
			hp, total int
			color     string
		}{
			{25, 48, "78"}, {24, 48, "221"}, {10, 48, "221"}, {9, 48, "203"}, {1, 48, "203"}, {0, 48, "103"},
			{28, 32, "78"}, {16, 32, "221"}, {10, 32, "221"}, {6, 32, "203"}, {1, 32, "203"}, {0, 32, "103"},
			{16, 20, "78"}, {8, 20, "221"}, {4, 20, "221"}, {2, 20, "203"}, {0, 20, "103"},
		} {
			m.game.Party[0].HP, m.game.Party[0].MaxHP = tc.hp, tc.total
			m.Update(size)
			content := m.View().Content
			bar := "█"
			if tc.hp == 0 {
				bar = "░"
				lineContaining(t, content, m.locale.Text(i18n.StatusFainted))
			}
			row := 11
			if size.Width == 40 {
				row = 2
			}
			line := strings.Split(content, "\n")[row]
			if !strings.Contains(line, "38;5;"+tc.color+"m"+bar) || !strings.Contains(content, "38;5;75m█") {
				t.Fatalf("%v HP %d/%d wrong bar color: %q", size, tc.hp, tc.total, line)
			}
		}
	}
}

func TestPartyModesPreserveRosterAndMap(t *testing.T) {
	for _, wide := range []bool{false, true} {
		m := New(3, "kitty", Terminal{Kitty: true, AmbiguousWide: wide, Profile: colorprofile.TrueColor}, i18n.EN)
		m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
		for i := 1; i < 6; i++ {
			m.game.Party[i] = m.game.Party[1]
			m.game.Party[i].Status = game.Status(i)
		}
		for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 40, Height: 14}, {Width: 80, Height: 20}, {Width: 101, Height: 29}} {
			for _, mode := range []string{"browse", "reorder", "use", "switch"} {
				m.game.Battle = game.Battle{}
				if mode == "switch" {
					m.game.Battle = game.Battle{Wild: game.Ray, HP: 12, MaxHP: 12}
				}
				m.Update(size)
				key, before := m.View().Images[0].Key, m.game.Snapshot
				switch mode {
				case "use":
					m.pushScreen(newPartyItemUseScreen(game.ItemSuperPotion))
				case "switch":
					m.pushScreen(newPartySwitchScreen())
				default:
					m.openScreen("party")
				}
				if mode == "reorder" {
					pressRune(m, 'r')
				}
				pressRune(m, 's')
				for _, frame := range []Frame{FrameDouble, FrameRound, FrameClear} {
					m.SetFrame(frame)
					pressRune(m, 'l')
					view := m.View()
					checkMapKey(t, view, key)
					clip := view.Images[0].Clip
					if mode == "switch" {
						// Battle switch is a bottom bar: the arena above the HUDs stays visible.
						if clip == nil || clip.Empty() {
							t.Fatalf("switch %v hid the battle arena", size)
						}
					} else if clip == nil || !clip.Empty() {
						t.Fatalf("%s %v changed world or map", mode, size)
					}
					if m.game.Snapshot != before || strings.Contains(view.Content, "\x1b_G") {
						t.Fatalf("%s %v changed world or emitted graphics", mode, size)
					}
					plain := checkViewBounds(t, m, size.Width, size.Height)
					compact := size.Width < 80 || size.Height < 24
					if mode == "switch" && compact {
						lineContaining(t, plain, m.layout().Symbols.More+" "+m.locale.Format(i18n.MenuBagMore, 2))
						for range 3 {
							pressRune(m, 's')
						}
						plain += "\n" + checkViewBounds(t, m, size.Width, size.Height)
						for range 3 {
							pressRune(m, 'w')
						}
					}
					for status := game.StatusPsn; status <= game.StatusFrz; status++ {
						id := status.NameID(compact)
						lineContaining(t, plain, "["+m.locale.Text(id)+"]")
					}
				}
				if mode == "reorder" {
					pressRune(m, 'x')
				}
				pressRune(m, 'x')
			}
		}
	}
}

func TestPartyCompactLongTargetPreservesEffect(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 40, 14, "chars")
	m.game.Party[0].Species = game.Ray
	m.game.Party[0].Status = game.StatusSlp
	m.pushScreen(newPartyItemUseScreen(game.ItemSuperPotion))
	pressRune(m, 'z')
	plain := checkViewBounds(t, m, 40, 14)
	lineContaining(t, plain, "▸ "+m.locale.Text(i18n.Ray))
	lineContaining(t, plain, m.locale.Text(i18n.MenuPartyNoEffect))
}

func TestPartyMetersAlignAndRestoreSelection(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m.terminal.Profile = colorprofile.ANSI256
	m.game.Party[2].HP = 8
	m.openScreen("party")
	pressRune(m, 's')
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 40, Height: 14}} {
		m.Update(size)
		plain := viewPlain(m)
		var columns []int
		for _, name := range []i18n.ID{i18n.Moth, i18n.Bud} {
			row := lineContaining(t, plain, m.locale.Text(name))
			left, _, ok := strings.Cut(row, "█")
			if !ok {
				t.Fatal("missing HP bar")
			}
			columns = append(columns, m.layout().StringWidth(left))
		}
		if columns[0] != columns[1] {
			t.Errorf("%v HP bars start at %v", size, columns)
		}
		row := lineContaining(t, m.View().Content, "16/20")
		if !strings.Contains(row, "48;5;238m 16/20") {
			t.Errorf("%v selection ends before HP numbers: %q", size, row)
		}
	}
}
