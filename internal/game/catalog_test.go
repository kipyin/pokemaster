package game

import (
	"testing"

	"github.com/kipyin/pokemaster/internal/i18n"
)

func TestCatalogEntriesHaveBilingualLabels(t *testing.T) {
	check := func(id i18n.ID) {
		t.Helper()
		if id == i18n.None || i18n.EN.Text(id) == "" || i18n.ZH.Text(id) == "" {
			t.Errorf("missing catalog ID %v", id)
		}
	}
	for pocket := range PocketCount {
		check(pocket.NameID())
	}
	for _, pocket := range New(3).Bag {
		for _, slot := range pocket {
			if slot.Count > 0 {
				check(slot.ID.Info().Name)
				check(slot.ID.Info().Description)
			}
		}
	}
	for species := Bud; species <= Star; species++ {
		check(species.NameID())
		check(species.Type().NameID())
	}
	for move := MoveBump; move <= MoveWave; move++ {
		check(move.NameID())
		check(move.Slot().Type.NameID())
	}
	for status := StatusPsn; status <= StatusFrz; status++ {
		check(status.NameID(false))
		check(status.NameID(true))
	}
	if (PartySlot{Occupied: true, Status: StatusPsn}).StatusID(false) != i18n.StatusFainted ||
		(PartySlot{}).StatusID(false) != i18n.None || StatusNone.NameID(false) != i18n.None {
		t.Fatal("empty, fainted and healthy slots must be distinct")
	}
}
