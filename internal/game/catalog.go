package game

import "github.com/kipyin/pokemaster/internal/i18n"

func (s Species) NameID() i18n.ID {
	return [...]i18n.ID{Bud: i18n.Bud, Moth: i18n.Moth, Ray: i18n.Ray, Star: i18n.Star}[s]
}

func (t Element) NameID() i18n.ID {
	return [...]i18n.ID{
		TypeNormal: i18n.TypeNormal, TypeGrass: i18n.TypeGrass, TypeFire: i18n.TypeFire,
		TypeWater: i18n.TypeWater, TypeElectric: i18n.TypeElectric,
		TypeIce: i18n.TypeIce, TypePoison: i18n.TypePoison,
	}[t]
}

func (id MoveID) NameID() i18n.ID {
	return [...]i18n.ID{
		MoveBump: i18n.MoveBump, MoveSpark: i18n.MoveSpark, MoveFrost: i18n.MoveFrost,
		MoveFlare: i18n.MoveFlare, MoveSpore: i18n.MoveSpore, MoveSting: i18n.MoveSting,
		MoveWave: i18n.MoveWave,
	}[id]
}

func (p Pocket) NameID() i18n.ID {
	return [PocketCount]i18n.ID{
		PocketItems: i18n.MenuBagItems, PocketKey: i18n.MenuBagKey, PocketBalls: i18n.MenuBagBalls,
		PocketMoves: i18n.MenuBagMoves, PocketBerries: i18n.MenuBagBerries,
	}[p]
}

func (s Status) NameID(compact bool) i18n.ID {
	if compact {
		return [...]i18n.ID{StatusPsn: i18n.StatusPsnShort, StatusPar: i18n.StatusParShort,
			StatusSlp: i18n.StatusSlpShort, StatusBrn: i18n.StatusBrnShort, StatusFrz: i18n.StatusFrzShort}[s]
	}
	return [...]i18n.ID{StatusPsn: i18n.StatusPsn, StatusPar: i18n.StatusPar,
		StatusSlp: i18n.StatusSlp, StatusBrn: i18n.StatusBrn, StatusFrz: i18n.StatusFrz}[s]
}

func (p PartySlot) StatusID(compact bool) i18n.ID {
	if !p.Occupied {
		return i18n.None
	}
	if p.HP == 0 {
		return i18n.StatusFainted
	}
	return p.Status.NameID(compact)
}
