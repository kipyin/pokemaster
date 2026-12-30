package game

import "fmt"

type Species int

const (
	Bud Species = iota
	Moth
	Ray
	Star
)

func (s Species) String() string {
	return [...]string{"芽栗", "烛蛾", "泡鳐", "星团"}[s]
}

type Battle struct {
	Wild      Species
	HP, MaxHP int
	Flee      bool
	Log       string
}

func (s Snapshot) Fighting() bool { return s.Battle.HP > 0 }

func (g *Game) encounter() {
	if g.rng.Intn(100) >= 30 {
		return
	}
	wild := Species(g.rng.Intn(3))
	hp := 14 + g.rng.Intn(7)
	g.Battle = Battle{Wild: wild, HP: hp, MaxHP: hp, Log: fmt.Sprintf("草丛沙沙作响，野生的%s出现了！", wild)}
}

func (g *Game) turn() {
	b := &g.Battle
	if b.Flee {
		g.Message = "逃跑成功。你们悄悄绕开了高草。"
		g.Battle = Battle{}
		return
	}

	hit := 6 + g.rng.Intn(4)
	b.HP -= hit
	if b.HP <= 0 {
		g.Message = fmt.Sprintf("胜利！星团打出 %d 点伤害，%s溜走了。", hit, b.Wild)
		g.Battle = Battle{}
		return
	}

	counter := 3 + g.rng.Intn(4)
	g.HP -= counter
	if g.HP <= 0 {
		g.HP = 1
		g.Message = "落败了，星团只剩 1 HP。去红屋找阿禾吧。"
		g.Battle = Battle{}
		return
	}
	b.Log = fmt.Sprintf("星团造成 %d 点伤害，%s反击了 %d 点。", hit, b.Wild, counter)
}
