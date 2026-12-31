package game

import "github.com/kipyin/pokemaster/internal/i18n"

type Pocket uint8

const (
	PocketItems Pocket = iota
	PocketKey
	PocketBalls
	PocketMoves
	PocketBerries
	PocketCount
)

type ItemID uint8

const (
	ItemPotion ItemID = iota + 1
	ItemSuperPotion
	ItemAntidote
	ItemFullHeal
	ItemRevive
	ItemEscapeRope
	ItemLabKey
	ItemPokeBall
	ItemOranBerry
)

type ItemEffect uint8

const (
	HealHP ItemEffect = iota + 1
	CurePoison
	CureStatus
	Revive
	Escape
	UnlockLab
	Capture
)

type ItemInfo struct {
	Name, Description i18n.ID
	ID                ItemID
	Pocket            Pocket
	Effect            ItemEffect
	HP                int
	InBattle, InField bool
	KeyItem, Tossable bool
}

var items = [...]ItemInfo{
	ItemPotion: {
		ID: ItemPotion, Name: i18n.ItemPotion, Description: i18n.ItemPotionDesc,
		Pocket: PocketItems, Effect: HealHP, HP: 20, InBattle: true, InField: true, Tossable: true,
	},
	ItemSuperPotion: {
		ID: ItemSuperPotion, Name: i18n.ItemSuperPotion, Description: i18n.ItemSuperPotionDesc,
		Pocket: PocketItems, Effect: HealHP, HP: 50, InBattle: true, InField: true, Tossable: true,
	},
	ItemAntidote: {
		ID: ItemAntidote, Name: i18n.ItemAntidote, Description: i18n.ItemAntidoteDesc,
		Pocket: PocketItems, Effect: CurePoison, InBattle: true, InField: true, Tossable: true,
	},
	ItemFullHeal: {
		ID: ItemFullHeal, Name: i18n.ItemFullHeal, Description: i18n.ItemFullHealDesc,
		Pocket: PocketItems, Effect: CureStatus, InBattle: true, InField: true, Tossable: true,
	},
	ItemRevive: {
		ID: ItemRevive, Name: i18n.ItemRevive, Description: i18n.ItemReviveDesc,
		Pocket: PocketItems, Effect: Revive, InBattle: true, InField: true, Tossable: true,
	},
	ItemEscapeRope: {
		ID: ItemEscapeRope, Name: i18n.ItemEscapeRope, Description: i18n.ItemEscapeRopeDesc,
		Pocket: PocketItems, Effect: Escape, InField: true, Tossable: true,
	},
	ItemLabKey: {
		ID: ItemLabKey, Name: i18n.ItemLabKey, Description: i18n.ItemLabKeyDesc,
		Pocket: PocketKey, Effect: UnlockLab, KeyItem: true,
	},
	ItemPokeBall: {
		ID: ItemPokeBall, Name: i18n.ItemPokeBall, Description: i18n.ItemPokeBallDesc,
		Pocket: PocketBalls, Effect: Capture, InBattle: true, Tossable: true,
	},
	ItemOranBerry: {
		ID: ItemOranBerry, Name: i18n.ItemOranBerry, Description: i18n.ItemOranBerryDesc,
		Pocket: PocketBerries, Effect: HealHP, HP: 10, InBattle: true, InField: true, Tossable: true,
	},
}

func (id ItemID) Info() ItemInfo {
	if int(id) >= len(items) {
		return ItemInfo{}
	}
	return items[id]
}

type BagSlot struct {
	ID    ItemID
	Count int
}

type Bag [PocketCount][20]BagSlot

func initialBag() Bag {
	return Bag{
		PocketItems:   {{ItemPotion, 5}, {ItemSuperPotion, 2}, {ItemAntidote, 3}, {ItemFullHeal, 2}, {ItemRevive, 1}, {ItemEscapeRope, 2}},
		PocketKey:     {{ItemLabKey, 1}},
		PocketBalls:   {{ItemPokeBall, 5}},
		PocketBerries: {{ItemOranBerry, 4}},
	}
}

func (b Bag) Total() int {
	n := 0
	for _, pocket := range b {
		for _, slot := range pocket {
			n += slot.Count
		}
	}
	return n
}

func (b *Bag) stack(id ItemID) *BagSlot {
	pocket := id.Info().Pocket
	for i := range b[pocket] {
		slot := &b[pocket][i]
		if slot.ID == id && slot.Count > 0 {
			return slot
		}
	}
	return nil
}

func (b Bag) Count(id ItemID) int {
	if slot := b.stack(id); slot != nil {
		return slot.Count
	}
	return 0
}

func (s *BagSlot) remove(count int) {
	s.Count -= count
	if s.Count == 0 {
		*s = BagSlot{}
	}
}

func (g *Game) Toss(id ItemID, count int) bool {
	if g.Fighting() || !id.Info().Tossable || count <= 0 {
		return false
	}
	slot := g.Bag.stack(id)
	if slot == nil || slot.Count < count {
		return false
	}
	slot.remove(count)
	return true
}

func (item ItemInfo) TargetsParty() bool {
	switch item.Effect {
	case HealHP, CurePoison, CureStatus, Revive:
		return true
	}
	return false
}

func (item ItemInfo) usable(battle bool) bool {
	if battle {
		return item.InBattle
	}
	return item.InField
}

// PreviewItem returns the ally after use, before any enemy response.
func (s Snapshot) PreviewItem(id ItemID, target int) (PartySlot, bool) {
	item := id.Info()
	if !item.usable(s.Fighting()) || s.Bag.Count(id) == 0 || !s.occupied(target) {
		return PartySlot{}, false
	}
	p := s.Party[target]
	if (p.HP == 0) != (item.Effect == Revive) {
		return p, false
	}
	switch item.Effect {
	case HealHP:
		p.HP = min(p.HP+item.HP, p.MaxHP)
	case CurePoison, CureStatus:
		if item.Effect == CurePoison && p.Status != StatusPsn {
			return p, false
		}
		p.Status, p.StatusTurns = StatusNone, 0
	case Revive:
		p.HP = max(1, p.MaxHP/2)
		p.Status, p.StatusTurns = StatusNone, 0
	}
	return p, p != s.Party[target]
}

// UseItem ignores target for items that do not target a party member.
func (g *Game) UseItem(id ItemID, target int) bool {
	item := id.Info()
	stack := g.Bag.stack(id)
	if stack == nil || !item.usable(g.Fighting()) {
		return false
	}
	switch item.Effect {
	case Escape:
		if g.Scene == Town && g.Pos == townExit {
			return false
		}
		g.returnToTown()
	case Capture:
		if !g.throwBall() {
			return false
		}
	default:
		p, ok := g.PreviewItem(id, target)
		if !ok {
			return false
		}
		g.Party[target] = p
		if g.Fighting() {
			g.Message = Message{ID: i18n.BattleUsedItem, Target: p.Species, Lead: g.Party[0].Species, Wild: g.Battle.Wild, Item: id}
		}
	}
	stack.remove(1)
	if g.Fighting() {
		g.resolveTurn(nil)
	}
	return true
}
