package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/kipyin/pokemaster/internal/game"
	"github.com/kipyin/pokemaster/internal/i18n"
)

func battleModel(t *testing.T, lang i18n.Locale, width, height int, mode string, battle game.Battle) *Model {
	t.Helper()
	m := newMenuModel(t, lang, width, height, mode)
	m.game.Battle = battle
	m.game.Message = game.Message{ID: i18n.Encounter, Wild: battle.Wild}
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	if m.battleScreen() == nil {
		t.Fatal("battle screen was not opened for a seeded battle")
	}
	return m
}

func boxWidth(t *testing.T, line, open, close string) int {
	t.Helper()
	left := strings.Index(line, open)
	right := strings.LastIndex(line, close)
	if left < 0 || right <= left {
		t.Fatalf("no %s..%s box in %q", open, close, line)
	}
	return ansi.StringWidth(line[left : right+len(close)])
}

func battleImageKey(t *testing.T, m *Model) string {
	t.Helper()
	images := m.View().Images
	if len(images) == 0 {
		t.Fatal("missing cached battle image")
	}
	key := images[0].Key
	for _, image := range images[1:] {
		if image.Key != key {
			t.Fatalf("battle image clips use different keys: %q vs %q", image.Key, key)
		}
	}
	return key
}

func rowIndexContaining(t *testing.T, lines []string, needles ...string) int {
	t.Helper()
	for i, line := range lines {
		match := true
		for _, needle := range needles {
			if !strings.Contains(line, needle) {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	t.Fatalf("no row contains %v", needles)
	return -1
}

func TestBattleHUDCardsAndViewports(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, tc := range []struct {
			width, height            int
			enemyW, enemyH           int
			playerW, playerH         int
			panelW, panelH           int
			enemyX, playerX, playerY int
		}{
			{80, 24, 34, 4, 35, 5, 78, 7, 2, 43, 10},
			{40, 14, 22, 4, 23, 4, 38, 5, 1, 16, 5},
		} {
			t.Run(fmt.Sprintf("%s/%dx%d", lang, tc.width, tc.height), func(t *testing.T) {
				m := newMenuModel(t, lang, tc.width, tc.height, "chars")
				m.game.Battle = game.Battle{Wild: game.Ray, HP: 16, MaxHP: 20, Level: 4, Status: game.StatusPar}
				m.game.Party[0].HP = 28
				m.game.Message = game.Message{ID: i18n.Encounter, Wild: game.Ray}
				m.Update(tea.WindowSizeMsg{Width: tc.width, Height: tc.height})
				plain := checkViewBounds(t, m, tc.width, tc.height)
				lines := strings.Split(plain, "\n")
				g := m.Frame().Glyphs()
				enemyName := m.locale.Text(game.Ray.NameID())
				enemyRow := rowIndexContaining(t, lines, enemyName, m.locale.Format(i18n.BattleLevel, 4))
				if enemyRow-1 != 1 {
					t.Fatalf("enemy HUD top row = %d, want 1", enemyRow-1)
				}
				if got := boxWidth(t, lines[enemyRow-1], g.TopLeft, g.TopRight); got != tc.enemyW {
					t.Fatalf("enemy HUD width = %d, want %d", got, tc.enemyW)
				}
				if !strings.Contains(lines[enemyRow+tc.enemyH-2], g.BottomLeft) {
					t.Fatal("enemy HUD bottom border missing")
				}
				playerName := m.locale.Text(game.Star.NameID())
				playerRow := rowIndexContaining(t, lines, playerName, m.locale.Format(i18n.BattleLevel, 12))
				if playerRow-1 != tc.playerY {
					t.Fatalf("player HUD top row = %d, want %d", playerRow-1, tc.playerY)
				}
				if got := boxWidth(t, lines[playerRow-1], g.TopLeft, g.TopRight); got != tc.playerW {
					t.Fatalf("player HUD width = %d, want %d", got, tc.playerW)
				}
				if !strings.Contains(lines[playerRow+tc.playerH-2], g.BottomLeft) {
					t.Fatal("player HUD bottom border missing")
				}
				enemyTop := lines[enemyRow-1]
				if col := strings.Index(enemyTop, g.TopLeft); col >= 0 && col != tc.enemyX {
					t.Fatalf("enemy HUD column = %d, want %d", col, tc.enemyX)
				}
				panelTitle := g.Horizontal + " " + m.locale.Text(i18n.BattleTitle) + " "
				panelRow := rowIndexContaining(t, lines, panelTitle)
				if panelRow != tc.height-tc.panelH {
					t.Fatalf("battle panel top row = %d, want %d", panelRow, tc.height-tc.panelH)
				}
				if got := boxWidth(t, lines[panelRow], g.TopLeft, g.TopRight); got != tc.panelW {
					t.Fatalf("battle panel width = %d, want %d", got, tc.panelW)
				}
				if !strings.Contains(lines[tc.height-1], g.BottomLeft) {
					t.Fatal("battle panel bottom border missing")
				}
				status := "[" + m.locale.Text(game.StatusPar.NameID(false)) + "]"
				if tc.width < 80 {
					status = "[" + m.locale.Text(game.StatusPar.NameID(true)) + "]"
				}
				if !strings.Contains(plain, status) {
					t.Fatalf("missing status capsule %q", status)
				}
				balls := strings.Repeat(m.layout().Symbols.Ball, 3)
				if !strings.Contains(plain, balls) {
					t.Fatalf("missing party balls %q", balls)
				}
				if strings.Contains(plain, strings.Repeat(m.layout().Symbols.Ball, 4)) {
					t.Fatal("party balls exceed party count")
				}
				if tc.width < 80 && strings.Contains(lines[0], "L ") && strings.Contains(lines[0], "Lang") {
					t.Fatalf("compact hint should shrink: %q", lines[0])
				}
			})
		}
	}
}

func TestBattleHUDStatusBallsAndBars(t *testing.T) {
	m := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m.terminal.Profile = colorprofile.ANSI256
	m.game.Battle = game.Battle{Wild: game.Ray, HP: 16, MaxHP: 20, Level: 4}
	m.game.Party[0].Status = game.StatusPsn
	m.game.Party[0].HP, m.game.Party[0].MaxHP = 28, 32
	m.game.Message = game.Message{ID: i18n.Encounter, Wild: game.Ray}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	plain := ansi.Strip(m.View().Content)
	if !strings.Contains(plain, "[PSN]") || !strings.Contains(plain, "28/32") {
		t.Fatalf("player status capsule or HP missing: %q", plain)
	}
	if !strings.Contains(m.View().Content, "38;5;75m█") {
		t.Fatal("EXP bar is not blue")
	}
	for _, tc := range []struct {
		hp, max int
		color   string
	}{
		{16, 20, "78"}, {8, 20, "221"}, {2, 20, "203"}, {0, 20, "103"},
		{25, 48, "78"}, {24, 48, "221"}, {9, 48, "203"}, {32, 32, "78"},
	} {
		m.game.Battle.HP, m.game.Battle.MaxHP = tc.hp, tc.max
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
		lines := strings.Split(m.View().Content, "\n")
		row := -1
		for i, line := range lines {
			if i > 0 && i < 5 && strings.Contains(ansi.Strip(line), m.locale.Text(i18n.BattleHP)) {
				row = i
				break
			}
		}
		if row < 0 {
			t.Fatal("enemy HP row not found")
		}
		if !strings.Contains(lines[row], "38;5;"+tc.color+"m") {
			t.Fatalf("HP %d/%d missing color %s in %q", tc.hp, tc.max, tc.color, ansi.Strip(lines[row]))
		}
	}
	m2 := newMenuModel(t, i18n.EN, 80, 24, "chars")
	m2.game.Battle = game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20}
	m2.game.Message = game.Message{ID: i18n.Encounter, Wild: game.Ray}
	m2.game.Party[3] = m2.game.Party[1]
	m2.game.Party[3].Occupied = true
	m2.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if got := strings.Count(ansi.Strip(m2.View().Content), m2.layout().Symbols.Ball); got < 4 {
		t.Fatalf("party ball count = %d, want 4", got)
	}
}

func TestBattleKeyMigrationAndRootGrid(t *testing.T) {
	m := battleModel(t, i18n.EN, 80, 24, "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
	b := m.battleScreen()
	before := m.game.Snapshot
	pressRune(m, 'd')
	if b.col != 1 || b.row != 0 || m.game.Snapshot != before || !m.game.Fighting() {
		t.Fatal("D should focus Bag without fleeing")
	}
	pressRune(m, 'w')
	if b.row != 0 || b.col != 1 {
		t.Fatal("W at the top row should clamp")
	}
	pressRune(m, 'a')
	pressRune(m, 's')
	if b.col != 0 || b.row != 1 || m.game.Snapshot != before || !m.game.Fighting() {
		t.Fatal("S should focus Party without fleeing")
	}
	pressRune(m, 'd')
	if b.col != 1 || b.row != 1 {
		t.Fatal("S then D should reach Run")
	}
	pressRune(m, 'x')
	if m.game.Snapshot != before || b.state != battleRoot {
		t.Fatal("X at root should be a no-op")
	}
	pressRune(m, 'w')
	pressRune(m, 'a')
	pressRune(m, 'z')
	if b.state != battleMoves {
		t.Fatal("Fight should open moves")
	}
	pressRune(m, 'x')
	if b.state != battleRoot {
		t.Fatal("X in moves should return to root")
	}
	pressRune(m, 'd')
	pressRune(m, 'z')
	if _, ok := m.topScreen().(*bagScreen); !ok {
		t.Fatal("Bag should reuse the battle bag screen")
	}
	pressRune(m, 'x')
	if m.topScreen() != b || b.state != battleRoot || m.game.Snapshot != before {
		t.Fatal("cancelling Bag should return to root without consuming a turn")
	}
	pressRune(m, 'a')
	pressRune(m, 's')
	pressRune(m, 'z')
	if _, ok := m.topScreen().(*partyScreen); !ok {
		t.Fatal("Party should reuse the battle switch screen")
	}
	pressRune(m, 'x')
	if m.topScreen() != b || b.state != battleRoot || m.game.Snapshot != before {
		t.Fatal("cancelling Party should return to root without consuming a turn")
	}
	pressRune(m, 'd')
	pressRune(m, 'z')
	if m.game.Fighting() || m.game.Message.ID != i18n.Escaped || b.state != battleReport {
		t.Fatal("Run should settle immediately into a report")
	}
	pressRune(m, 'x')
	if b.state != battleReport {
		t.Fatal("X must not skip the run report")
	}
	pressRune(m, 'z')
	if m.battleScreen() != nil || m.game.Message.ID != i18n.None {
		t.Fatal("confirming the run report should return to the map")
	}
}

func TestBattleMovesPPAndReport(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		t.Run(string(lang), func(t *testing.T) {
			m := battleModel(t, lang, 80, 24, "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
			m.game.Party[0].Moves[0].PP = 0
			m.game.Party[0].Moves[1].PP = 2
			m.game.Party[0].Moves[2].PP = 0
			m.game.Party[0].Moves[3].PP = 1
			m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			pressRune(m, 'z')
			b := m.battleScreen()
			if b.moveCursor != 1 {
				t.Fatalf("first usable move cursor = %d, want 1", b.moveCursor)
			}
			plain := checkViewBounds(t, m, 80, 24)
			if !strings.Contains(plain, "["+m.locale.Text(game.TypeElectric.NameID())+"]") ||
				!strings.Contains(plain, m.locale.Format(i18n.BattlePP, 2, 15)) {
				t.Fatal("moves panel missing type capsule or PP")
			}
			first := lineContaining(t, plain, m.locale.Text(game.MoveBump.NameID()))
			if strings.Contains(first, "▸ "+m.locale.Text(game.MoveBump.NameID())) {
				t.Fatal("zero PP move should not carry the cursor")
			}
			if !strings.Contains(first, "▸ "+m.locale.Text(game.MoveSpark.NameID())) {
				t.Fatal("usable move should carry the cursor")
			}
			pressRune(m, 'z')
			if b.state != battleReport || m.game.Party[0].Moves[1].PP != 1 {
				t.Fatal("move use did not spend one PP and enter report")
			}
			msg := m.game.Snapshot.Message
			report := checkViewBounds(t, m, 80, 24)
			wantAttack := m.locale.Format(i18n.BattleReportAttack, m.locale.Text(game.Star.NameID()),
				m.locale.Text(game.MoveSpark.NameID()), m.locale.Text(game.Ray.NameID()), msg.Hit)
			wantCounter := m.locale.Format(i18n.BattleReportCounter, m.locale.Text(game.Ray.NameID()), msg.Counter)
			if !strings.Contains(report, wantAttack) || (msg.Counter > 0 && !strings.Contains(report, wantCounter)) {
				t.Fatalf("report missing the last two lines: %q", report)
			}
			before := m.game.Snapshot
			pressRune(m, 'x')
			if m.game.Snapshot != before || b.state != battleReport {
				t.Fatal("X must not skip resolution")
			}
			pressRune(m, 'z')
			if b.state != battleRoot {
				t.Fatal("confirming report should return to root")
			}
			if b.moveCursor != 1 {
				t.Fatal("cursor should keep the last selected move")
			}
			pressRune(m, 'z')
			pressRune(m, 's')
			if b.moveCursor != 3 {
				t.Fatalf("down should skip zero PP slot 2: cursor %d", b.moveCursor)
			}
			pressRune(m, 'z')
			if m.game.Party[0].Moves[3].PP != 0 || b.state != battleReport {
				t.Fatal("second chosen move did not resolve")
			}
			pressRune(m, 'z')
			m.game.Party[0].Moves[3].PP = 0
			m.game.Party[0].Moves[1].PP = 0
			pressRune(m, 'z')
			if b.moveCursor != -1 {
				t.Fatalf("all-disabled moves should have no cursor, got %d", b.moveCursor)
			}
			plain = checkViewBounds(t, m, 80, 24)
			if strings.Contains(plain, "▸") {
				t.Fatal("all zero PP moves must be unselectable")
			}
			before = m.game.Snapshot
			pressRune(m, 'z')
			if m.game.Snapshot != before {
				t.Fatal("confirming a zero PP move changed the game")
			}
		})
	}
}

func TestBattleMovesCompactScroll(t *testing.T) {
	m := battleModel(t, i18n.EN, 40, 14, "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
	pressRune(m, 'z')
	plain := checkViewBounds(t, m, 40, 14)
	if !strings.Contains(plain, "▼ 1 more") || strings.Contains(plain, m.locale.Text(game.MoveFlare.NameID())) {
		t.Fatalf("compact moves should show three rows and a more marker: %q", plain)
	}
	pressRune(m, 's')
	pressRune(m, 's')
	pressRune(m, 's')
	plain = checkViewBounds(t, m, 40, 14)
	if !strings.Contains(plain, m.locale.Text(game.MoveFlare.NameID())) || strings.Contains(plain, "▼") {
		t.Fatal("scrolling compact moves should reveal the last move")
	}
}

func TestBattleReportEndsAndLanguageRendererStability(t *testing.T) {
	m := battleModel(t, i18n.EN, 80, 24, "chars", game.Battle{Wild: game.Ray, HP: 1, MaxHP: 20, Level: 4})
	m.game.Party[0].Moves[0].PP = 2
	pressRune(m, 'z')
	pressRune(m, 'z')
	b := m.battleScreen()
	if b == nil || b.state != battleReport || m.game.Fighting() {
		t.Fatal("knockout should enter a report and end battle")
	}
	before := m.game.Snapshot
	pressRune(m, 'x')
	if m.game.Snapshot != before || b.state != battleReport {
		t.Fatal("X must not dismiss the final report")
	}
	pressRune(m, 'z')
	if m.battleScreen() != nil || m.game.Message.ID != i18n.None || m.game.Fighting() {
		t.Fatal("final report should clear the battle and return to the map")
	}

	m2 := battleModel(t, i18n.EN, 80, 24, "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
	c := battleModel(t, i18n.EN, 80, 24, "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
	checkSame := func(stage string) {
		t.Helper()
		if m2.game.Snapshot != c.game.Snapshot || m2.battleScreen().state != c.battleScreen().state || m2.battleScreen().moveCursor != c.battleScreen().moveCursor {
			t.Fatalf("%s changed battle state or RNG", stage)
		}
	}
	pressRune(m2, 'z')
	pressRune(c, 'z')
	for _, key := range []rune{'l', '2', '3', '1', 'l'} {
		pressRune(m2, key)
		checkSame("view switch in moves")
	}
	pressRune(m2, 'z')
	pressRune(c, 'z')
	checkSame("move use")
	pressRune(m2, 'l')
	checkSame("language switch in report")
	m2.Update(tea.WindowSizeMsg{Width: 40, Height: 14})
	checkSame("resize in report")
	pressRune(m2, 'z')
	pressRune(c, 'z')
	checkSame("report confirmation")
}

func TestBattleReportCompactLines(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		m := battleModel(t, lang, 40, 14, "chars", game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4})
		pressRune(m, 'z')
		pressRune(m, 'z')
		if m.battleScreen().state != battleReport {
			t.Fatal("move did not enter report")
		}
		msg := m.game.Snapshot.Message
		plain := checkViewBounds(t, m, 40, 14)
		attack := m.locale.Format(i18n.BattleReportAttack, m.locale.Text(game.Star.NameID()),
			m.locale.Text(game.MoveBump.NameID()), m.locale.Text(game.Ray.NameID()), msg.Hit)
		counter := m.locale.Format(i18n.BattleReportCounter, m.locale.Text(game.Ray.NameID()), msg.Counter)
		if !strings.Contains(plain, attack) || (msg.Counter > 0 && !strings.Contains(plain, counter)) {
			t.Fatalf("compact report missing two lines: %q", plain)
		}
		if !strings.Contains(plain, m.locale.Text(i18n.BattleContinue)) {
			t.Fatal("compact report missing continue hint")
		}
	}
}

func TestRendererWarningUsesModeState(t *testing.T) {
	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		unsupported := New(3, "kitty", terminal(t, "Apple_Terminal"), lang)
		if got, want := unsupported.rendererWarning(), lang.Format(i18n.Unsupported, lang.Text(i18n.HalfBlock)); got != want {
			t.Fatalf("non-graphics warning = %q, want %q", got, want)
		}
	}
	g := New(3, "kitty", terminal(t, "ghostty"), i18n.EN)
	g.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	g.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolAuto})
	if got, want := g.rendererWarning(), g.locale.Format(i18n.Probing, g.locale.Text(i18n.HalfBlock)); got != want {
		t.Fatalf("probing warning = %q, want %q", got, want)
	}
	g.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	if got := g.rendererWarning(); got != "" {
		t.Fatalf("confirmed Kitty should have no warning: %q", got)
	}
	g.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks})
	if got := g.rendererWarning(); got == "" {
		t.Fatal("failed probe should warn")
	}
	pressRune(g, 'l')
	if got, want := g.rendererWarning(), g.locale.Format(i18n.Unsupported, g.locale.Text(i18n.HalfBlock)); got != want {
		t.Fatalf("localized warning after switch = %q, want %q", got, want)
	}
}

func TestBattleViewportsAmbiguousAndIntermediate(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {40, 14}, {41, 15}, {60, 20}, {80, 20}, {100, 30}} {
		for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
			for _, wide := range []bool{false, true} {
				m := newMenuModel(t, lang, size[0], size[1], "chars")
				m.terminal.AmbiguousWide = wide
				m.game.Battle = game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4, Status: game.StatusPar}
				m.game.Message = game.Message{ID: i18n.Encounter, Wild: game.Ray}
				m.game.Party[0].Status = game.StatusPsn
				m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
				checkViewBounds(t, m, size[0], size[1])
				pressRune(m, 'z')
				plain := checkViewBounds(t, m, size[0], size[1])
				if size[0] < 80 && wide {
					marker := m.layout().Symbols.More + " " + m.locale.Format(i18n.BattleMoreMoves, 1)
					if !strings.Contains(plain, marker) {
						t.Fatalf("ambiguous-wide compact moves marker %q missing at %v %s", marker, size, lang)
					}
				}
				pressRune(m, 'z')
				checkViewBounds(t, m, size[0], size[1])
				pressRune(m, 'z')
				pressRune(m, 'd')
				pressRune(m, 'z')
				if _, ok := m.topScreen().(*bagScreen); !ok {
					t.Fatal("battle bag did not open")
				}
				checkViewBounds(t, m, size[0], size[1])
				pressRune(m, 'x')
				pressRune(m, 'a')
				pressRune(m, 's')
				pressRune(m, 'z')
				if _, ok := m.topScreen().(*partyScreen); !ok {
					t.Fatal("battle party did not open")
				}
				checkViewBounds(t, m, size[0], size[1])
				pressRune(m, 'x')
			}
		}
	}
}

func TestBattleKittyCacheAndNoGraphics(t *testing.T) {
	m := New(3, "kitty", terminal(t, "ghostty"), i18n.EN)
	m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.game.Battle = game.Battle{Wild: game.Ray, HP: 20, MaxHP: 20, Level: 4}
	m.game.Message = game.Message{ID: i18n.Encounter, Wild: game.Ray}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	key := battleImageKey(t, m)
	pressRune(m, 'd')
	if battleImageKey(t, m) != key {
		t.Fatal("command focus changed the image cache key")
	}
	pressRune(m, 'l')
	if battleImageKey(t, m) != key {
		t.Fatal("language switch changed the image cache key")
	}
	pressRune(m, 'z')
	if _, ok := m.topScreen().(*bagScreen); !ok {
		t.Fatal("Bag did not open")
	}
	if battleImageKey(t, m) != key {
		t.Fatal("menu overlay changed the image cache key")
	}
	pressRune(m, 'x')
	pressRune(m, 'a')
	pressRune(m, 'w')
	pressRune(m, 'z')
	if m.battleScreen().state != battleMoves || battleImageKey(t, m) != key {
		t.Fatal("moves state changed the image cache key or did not open")
	}
	pressRune(m, 'z')
	if m.battleScreen().state != battleReport || battleImageKey(t, m) != key {
		t.Fatal("report state changed the image cache key")
	}

	for _, lang := range []i18n.Locale{i18n.EN, i18n.ZH} {
		for _, size := range [][2]int{{80, 24}, {40, 14}} {
			a := New(3, "kitty", terminal(t, "Apple_Terminal"), lang)
			a.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			a.game.Battle = game.Battle{Wild: game.Bud, HP: 12, MaxHP: 16, Level: 4}
			a.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
			for _, code := range []rune{'d', 's', 'z', 'x', 'w', 'a', 'l', '1', '2', '3', 'q', 'x'} {
				pressRune(a, code)
				v := a.View()
				if len(v.Images) != 0 || strings.Contains(v.Content, "\x1b_G") {
					t.Fatalf("%dx%d %s non-graphics terminal received graphics output", size[0], size[1], lang)
				}
			}
		}
	}
}
