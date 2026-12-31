package game

import "github.com/kipyin/pokemaster/internal/i18n"

type Battle struct {
	Wild        Species
	Level       int
	HP, MaxHP   int
	Status      Status
	StatusTurns int
}

func (s Snapshot) Fighting() bool { return s.Battle.HP > 0 }

func (g *Game) encounter() {
	if g.rng.Intn(100) >= 30 {
		return
	}
	wild := Species(g.rng.Intn(3))
	hp := 14 + g.rng.Intn(7)
	g.Battle = Battle{Wild: wild, Level: hp / 2, HP: hp, MaxHP: hp}
	g.selectLead()
	g.Message = Message{ID: i18n.Encounter, Wild: wild}
}

func (g *Game) Run() bool {
	if !g.Fighting() {
		return false
	}
	g.Message = Message{ID: i18n.Escaped}
	g.Battle = Battle{}
	return true
}

func (m MoveSlot) Usable() bool {
	return m.ID != 0 && m.PP > 0
}

func (g *Game) UseMove(index int) bool {
	p := &g.Party[0]
	if !g.Fighting() || !p.Occupied || p.HP <= 0 || index < 0 || index >= len(p.Moves) || !p.Moves[index].Usable() {
		return false
	}
	move := &p.Moves[index]
	g.Message = Message{ID: i18n.Exchange, Lead: p.Species, Wild: g.Battle.Wild, Move: move.ID}
	g.resolveTurn(move)
	return true
}

// Items and switches have already taken effect and leave only the wild action.
func (g *Game) resolveTurn(move *MoveSlot) {
	p, b := &g.Party[0], &g.Battle
	wildFirst := move != nil && p.Status == StatusPar && b.Status != StatusPar
	if wildFirst {
		g.Message.WildFirst = true
		g.wildAttack()
	}
	if move != nil && p.HP > 0 {
		g.playerAttack(move)
		if b.HP <= 0 {
			g.win(i18n.Victory)
			return
		}
	}
	if !wildFirst {
		g.wildAttack()
	}
	g.finishTurn()
}

func (g *Game) playerAttack(move *MoveSlot) {
	p, b := &g.Party[0], &g.Battle
	if blocked := g.blocked(&p.Status, &p.StatusTurns); blocked != StatusNone {
		g.Message.Blocked, g.Message.ID = blocked, i18n.BattleBlocked
		return
	}
	move.PP--
	g.Message.Hit = g.damage(move.Power, p.Status)
	b.HP -= g.Message.Hit
	if b.Status == StatusNone {
		b.Status = move.Inflicts
	}
}

func (g *Game) finishTurn() {
	p, b := &g.Party[0], &g.Battle
	if p.Status == StatusPsn {
		p.HP -= max(1, p.MaxHP/8)
	}
	if p.HP <= 0 {
		p.HP, p.Status, p.StatusTurns = 0, StatusNone, 0
		if !g.selectLead() {
			p.HP = 1
			g.Message.ID = i18n.Defeat
			g.Battle = Battle{}
			return
		}
		// Poison can end the battle after the lead has been replaced.
		g.Message.LeadFainted = true
		g.Message.ID = i18n.BattleFainted
	}
	if b.Status == StatusPsn {
		b.HP -= max(1, b.MaxHP/8)
		if b.HP <= 0 {
			g.win(i18n.BattlePoisonVictory)
		}
	}
}

func (g *Game) wildAttack() {
	b := &g.Battle
	if blocked := g.blocked(&b.Status, &b.StatusTurns); blocked != StatusNone {
		g.Message.WildBlocked = blocked
		if g.Message.ID == i18n.Exchange {
			g.Message.ID = i18n.BattleWildBlocked
		}
		return
	}
	g.Message.Counter = g.damage(3, b.Status)
	g.Party[0].HP -= g.Message.Counter
}

func (g *Game) damage(power int, status Status) int {
	hit := power + g.rng.Intn(4)
	if status == StatusBrn {
		return max(1, hit/2)
	}
	return hit
}

func (g *Game) blocked(status *Status, turns *int) Status {
	condition := *status
	switch condition {
	case StatusPar:
		if g.rng.Intn(4) == 0 {
			return condition
		}
	case StatusSlp, StatusFrz:
		if *turns == 0 {
			*turns = 2
			if condition == StatusFrz {
				*turns = 1 + g.rng.Intn(3)
			}
		}
		*turns--
		if *turns == 0 {
			*status = StatusNone
		}
		return condition
	}
	return StatusNone
}

func (g *Game) win(outcome i18n.ID) {
	p := &g.Party[0]
	p.EXP += g.Battle.Level
	if p.NextEXP > 0 && p.EXP >= p.NextEXP {
		p.EXP -= p.NextEXP
		p.Level++
		p.NextEXP = p.Level * 10
	}
	g.Message.ID = outcome
	g.Battle = Battle{}
}

func (s Snapshot) CanSwitch(index int) bool {
	return s.Fighting() && index > 0 && s.occupied(index) && s.Party[index].HP > 0
}

func (g *Game) selectLead() bool {
	if g.Party[0].HP > 0 {
		return true
	}
	for i := range g.Party {
		if g.CanSwitch(i) {
			g.Party[0], g.Party[i] = g.Party[i], g.Party[0]
			return true
		}
	}
	return false
}

func (g *Game) Switch(index int) bool {
	if !g.CanSwitch(index) {
		return false
	}
	g.Party[0], g.Party[index] = g.Party[index], g.Party[0]
	g.Message = Message{ID: i18n.BattleSwitch, Lead: g.Party[0].Species, Wild: g.Battle.Wild}
	g.resolveTurn(nil)
	return true
}

// A failed throw still uses the ball and turn. A full party prevents the throw.
func (g *Game) throwBall() bool {
	b := g.Battle
	for i, p := range g.Party {
		if p.Occupied {
			continue
		}
		chance := 30 + 60*(b.MaxHP-b.HP)/max(1, b.MaxHP)
		if b.Status != StatusNone {
			chance += 15
		}
		g.Message = Message{ID: i18n.BattleBrokeFree, Wild: b.Wild, Lead: g.Party[0].Species, Item: ItemPokeBall}
		if g.rng.Intn(100) < chance {
			caught := member(b.Wild, b.Level, b.MaxHP)
			caught.HP, caught.Status, caught.StatusTurns = b.HP, b.Status, b.StatusTurns
			g.Party[i] = caught
			g.Message.ID = i18n.BattleCaught
			g.Battle = Battle{}
		}
		return true
	}
	return false
}
