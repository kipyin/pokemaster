package game

type Species int

const (
	Bud Species = iota
	Moth
	Ray
	Star
)

type Status uint8

const (
	StatusNone Status = iota
	StatusPsn
	StatusPar
	StatusSlp
	StatusBrn
	StatusFrz
)

type Element uint8

const (
	TypeNormal Element = iota + 1
	TypeGrass
	TypeFire
	TypeWater
	TypeElectric
	TypeIce
	TypePoison
)

func (s Species) Type() Element {
	return [...]Element{Bud: TypeGrass, Moth: TypeFire, Ray: TypeWater, Star: TypeElectric}[s]
}

type MoveID uint8

const (
	MoveBump MoveID = iota + 1
	MoveSpark
	MoveFrost
	MoveFlare
	MoveSpore
	MoveSting
	MoveWave
)

type MoveSlot struct {
	ID               MoveID
	Type             Element
	Power, PP, MaxPP int
	Inflicts         Status
}

var moves = [...]MoveSlot{
	MoveBump:  {ID: MoveBump, Type: TypeNormal, Power: 6, MaxPP: 35},
	MoveSpark: {ID: MoveSpark, Inflicts: StatusPar, Type: TypeElectric, Power: 7, MaxPP: 15},
	MoveFrost: {ID: MoveFrost, Inflicts: StatusFrz, Type: TypeIce, Power: 5, MaxPP: 10},
	MoveFlare: {ID: MoveFlare, Inflicts: StatusBrn, Type: TypeFire, Power: 7, MaxPP: 15},
	MoveSpore: {ID: MoveSpore, Inflicts: StatusSlp, Type: TypeGrass, Power: 4, MaxPP: 10},
	MoveSting: {ID: MoveSting, Inflicts: StatusPsn, Type: TypePoison, Power: 5, MaxPP: 20},
	MoveWave:  {ID: MoveWave, Type: TypeWater, Power: 8, MaxPP: 10},
}

// Slot returns a fresh move at full PP.
func (id MoveID) Slot() MoveSlot {
	if int(id) >= len(moves) {
		return MoveSlot{}
	}
	move := moves[id]
	move.PP = move.MaxPP
	return move
}

type PartySlot struct {
	Occupied     bool
	Species      Species
	Level        int
	HP, MaxHP    int
	EXP, NextEXP int
	Status       Status
	StatusTurns  int
	Moves        [4]MoveSlot
	HeldItem     ItemID
}

func member(species Species, level, hp int) PartySlot {
	p := PartySlot{Occupied: true, Species: species, Level: level, HP: hp, MaxHP: hp, NextEXP: level * 10}
	ids := [...][4]MoveID{
		Star: {MoveBump, MoveSpark, MoveFrost, MoveFlare},
		Bud:  {MoveBump, MoveSpore, MoveSting},
		Moth: {MoveBump, MoveFlare, MoveSting},
		Ray:  {MoveBump, MoveWave, MoveFrost},
	}[species]
	for i, id := range ids {
		p.Moves[i] = id.Slot()
	}
	return p
}

func initialParty() [6]PartySlot {
	party := [6]PartySlot{member(Star, 12, 32), member(Moth, 8, 20), member(Bud, 10, 28)}
	party[0].EXP = 60
	party[1].HP, party[1].EXP = 16, 20
	party[2].HP, party[2].EXP, party[2].Status = 22, 25, StatusPsn
	return party
}

func (p PartySlot) EXPGrid() int {
	if p.NextEXP <= 0 {
		return 0
	}
	return 64 * min(max(p.EXP, 0), p.NextEXP) / p.NextEXP
}

func (s Snapshot) PartyCount() int {
	count := 0
	for _, p := range s.Party {
		if p.Occupied {
			count++
		}
	}
	return count
}

func (s Snapshot) occupied(i int) bool {
	return i >= 0 && i < len(s.Party) && s.Party[i].Occupied
}

func (g *Game) Reorder(from, to int) bool {
	if g.Fighting() || from == to || !g.occupied(from) || !g.occupied(to) {
		return false
	}
	g.Party[from], g.Party[to] = g.Party[to], g.Party[from]
	return true
}
