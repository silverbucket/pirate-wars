//go:build capture

package game

import (
	"path/filepath"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
)

// Start with the ordinary purse and berth on seed 42.
// Replay from the berth even if the runner selects only one frame.
func cargoShots(base func() *GameState, dir string) []shotSpec {
	trial := filepath.Join(dir, "career-hold.sav")
	ready := false
	market := func(gs *GameState) {
		if !ready {
			*gs = *base()

			press(gs, "Enter", "M", "Down", "B", "P", "Right", "B")
			if err := gs.saveVoyage(trial); err != nil {
				panic(err)
			}
			ready = true
		}
		gs.saves.dir = filepath.Join(dir, "trial-saves")
		if err := gs.openTrial(trial); err != nil {
			panic(err)
		}
		press(gs, "Enter", "M", "P", "Down", "A")
	}
	packed := func(gs *GameState) {
		market(gs)
		_, buttons := gs.overlayLayout(gs.dockOverlayScreen())
		clickOn(gs, buttons[len(buttons)-4].rect)
	}
	return []shotSpec{
		{name: "career-hold-town", setup: func(gs *GameState) { market(gs); press(gs, "Escape", "Down", "Down") }},
		{name: "career-hold-market", setup: func(gs *GameState) { market(gs); press(gs, "1", "Right", "Right") }},
		{name: "career-hold-food", setup: func(gs *GameState) { market(gs); press(gs, "P", "Right") }},
		{name: "career-hold-orders", setup: func(gs *GameState) { market(gs); press(gs, "U") }},
		{name: "career-hold-rum", setup: func(gs *GameState) { market(gs); press(gs, "Up", "Up", "Up", "Up") }},
		{name: "career-hold-purchase", setup: packed},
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
