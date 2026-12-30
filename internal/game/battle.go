package game

import "github.com/kipyin/pokemaster/internal/i18n"

type Species int

const (
	Bud Species = iota
	Moth
	Ray
	Star
)

type Battle struct {
	Wild      Species
	HP, MaxHP int
	Flee      bool
}

func (s Snapshot) Fighting() bool { return s.Battle.HP > 0 }

func (g *Game) encounter() {
	if g.rng.Intn(100) >= 30 {
		return
	}
	wild := Species(g.rng.Intn(3))
	hp := 14 + g.rng.Intn(7)
	g.Battle = Battle{Wild: wild, HP: hp, MaxHP: hp}
	g.Message = Message{ID: i18n.Encounter, Wild: wild}
}

func (g *Game) turn() {
	b := &g.Battle
	if b.Flee {
		g.Message = Message{ID: i18n.Escaped}
		g.Battle = Battle{}
		return
	}

	hit := 6 + g.rng.Intn(4)
	b.HP -= hit
	if b.HP <= 0 {
		g.Message = Message{ID: i18n.Victory, Wild: b.Wild, Hit: hit}
		g.Battle = Battle{}
		return
	}

	counter := 3 + g.rng.Intn(4)
	g.HP -= counter
	if g.HP <= 0 {
		g.HP = 1
		g.Message = Message{ID: i18n.Defeat}
		g.Battle = Battle{}
		return
	}
	g.Message = Message{ID: i18n.Exchange, Wild: b.Wild, Hit: hit, Counter: counter}
}
