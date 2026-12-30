//go:build capture

package game

import "pirate-wars/internal/economy"

func shipmentShots(dir string) []shotSpec {
	return []shotSpec{
		{name: "cf-6-hail", setup: func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial("../../docs/plan/evidence/cf-6-silver.sav"); err != nil {
				panic(err)
			}
			press(gs, "H")
		}},
		{name: "cf-6-choose", setup: func(gs *GameState) {
			press(gs, "D", "C")
			readScene(gs)
			press(gs, "Right")
			clickOn(gs, gs.sceneButtons()[5].rect)
		}},
		{name: "cf-6-receipt", setup: func(gs *GameState) {
			press(gs, "2", "Right")
			clickOn(gs, gs.sceneButtons()[7].rect)
			gs.sceneAge = 1000
		}},
		{name: "cf-6-sell", setup: func(gs *GameState) { press(gs, "Enter", "Enter", "M") }},
		{name: "cf-6-paid", setup: func(gs *GameState) { press(gs, "E") }},
		{name: "cf-6-board", setup: func(gs *GameState) {
			if err := gs.openTrial("../../docs/plan/evidence/cf-6-board.sav"); err != nil {
				panic(err)
			}
			readScene(gs)
			press(gs, "2", "Right", "Right", "Right", "Left", "Down", "Right", "Down", "Right")
		}},
		{name: "cf-6-convoy", setup: func(gs *GameState) {
			if err := gs.openTrial("../../docs/plan/evidence/cf-6-convoy.sav"); err != nil {
				panic(err)
			}
			press(gs, "H", "Down", "Enter", "Down", "Enter")
			readScene(gs)
			clickOn(gs, gs.sceneButtons()[7].rect)
			press(gs, "Right", "E", "3", "Right", "2", "Right")
		}},
		{name: "cf-6-roster", setup: func(gs *GameState) { press(gs, "F") }},
		{name: "cf-6-stow", setup: func(gs *GameState) {
			clickOn(gs, gs.sceneButtons()[2].rect)
			clickOn(gs, gs.sceneButtons()[8].rect)
			press(gs, "D", "2", "Right")
		}},
		{name: "cf-6-ships", setup: func(gs *GameState) {
			press(gs, "Enter", "Enter")
			readScene(gs)
			press(gs, "Enter", "Y")
		}},
		{name: "cf-6-holds", setup: func(gs *GameState) {
			press(gs, "M")
			readScene(gs)
			press(gs, "E", "D", "3", "Right")
		}},
		{name: "cf-6-watches", setup: func(gs *GameState) {
			press(gs, "Escape")
			clickFleet(gs, "All ships")
			readScene(gs)
		}},
		{name: "cf-6-refill", setup: func(gs *GameState) {
			clickFleet(gs, "Kestrel")
		}},
		{name: "cf-6-move", setup: func(gs *GameState) {
			clickFleet(gs, "Move 8 hands from your flagship to Kestrel")
		}},
		{name: "cf-6-send", setup: func(gs *GameState) {
			clickFleet(gs, "All ships")
		}},
		{name: "cf-6-crew", setup: func(gs *GameState) {
			clickFleet(gs, "Marigold")
			clickFleet(gs, "→")
			clickFleet(gs, "Take Crew")
			clickFleet(gs, "Take Crew")
		}},
		{name: "cf-6-balanced", setup: func(gs *GameState) {
			clickFleet(gs, "All ships")
			clickFleet(gs, "Balance crew")
		}},
		{name: "cf-6-freight", setup: func(gs *GameState) {
			clickFleet(gs, "Back to crew & cargo")
			clickFleet(gs, "Cancel (Esc)")
			for _, g := range economy.AllGoods {
				gs.prizes[0].Cargo[g]++
			}
			clickFleet(gs, "All ships")
			readScene(gs)
		}},
		{name: "cf-6-bulk", setup: func(gs *GameState) {
			clickFleet(gs, "Marigold")
			clickFleet(gs, "→")
			clickFleet(gs, "Take Timber")
			clickFleet(gs, "Take Medicine")
		}},
	}
}
