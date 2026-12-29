//go:build capture

package game

import (
	"path/filepath"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
)

// Start at the normal berth on chart 42, with enough cash to compare loads.
// Replay from the berth even if the runner selects only one frame.
func cargoShots(base func() *GameState, dir string) []shotSpec {
	trial := filepath.Join(dir, "career-hold.sav")
	ready := false
	market := func(gs *GameState) {
		if !ready {
			*gs = *base()
			gs.hold.Gold = 120
			press(gs, "Enter", "M", "Down", "2", "B", "Down", "Down", "B")
			if err := gs.saveVoyage(trial); err != nil {
				panic(err)
			}
			ready = true
		}
		gs.saves.dir = filepath.Join(dir, "trial-saves")
		if err := gs.openTrial(trial); err != nil {
			panic(err)
		}
		press(gs, "Enter", "M", "Down", "Down", "Down", "Down", "3")
	}
	packed := func(gs *GameState) {
		market(gs)
		_, buttons := gs.overlayLayout(gs.dockOverlayScreen())
		clickOn(gs, buttons[2*economy.GoodTimber].rect)
	}
	return []shotSpec{
		{name: "career-hold-market", setup: market},
		{name: "career-hold-packed", setup: packed},
		{name: "career-hold-news", setup: func(gs *GameState) {
			packed(gs)
			press(gs, "1", "V", "D")
		}},
		{name: "career-hold-warehouse", setup: func(gs *GameState) {
			packed(gs)
			press(gs, "1", "V", "S", "O", "B", "8")
		}},
		{name: "career-hold-prize", hover: "Take 4", setup: func(gs *GameState) {
			*gs = *base()
			gs.hold.Cargo.Add(economy.GoodProvisions, 13)
			p := &prizeShip{ID: "cargo-prize", Vessel: ship.New(ship.Sloop), Cargo: economy.Manifest{economy.GoodTimber: 4, economy.GoodMedicine: 4}}
			p.Stolen = p.Cargo
			gs.manPrize(p, "a merchant")
			gs.openShips(p)
		}},
	}
}
