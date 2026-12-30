//go:build capture

package game

func settlementShots(dir string) []shotSpec {
	visit := func(trial string, keys ...string) func(*GameState) {
		return func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial("../../docs/plan/evidence/cf-8-" + trial + ".sav"); err != nil {
				panic(err)
			}
			press(gs, keys...)
		}
	}
	return []shotSpec{
		{name: "cf-8-shore", setup: visit("sable-cove")},
		{name: "cf-8-quay", setup: func(gs *GameState) { press(gs, "Enter") }},
		{name: "cf-8-terms", setup: func(gs *GameState) { press(gs, "F") }},
		{name: "cf-8-market", setup: func(gs *GameState) { press(gs, "Tab", "Enter") }},
		{name: "cf-8-stock", setup: func(gs *GameState) { press(gs, "V") }},
		{name: "cf-8-thanks", setup: func(gs *GameState) { press(gs, "Escape", "F") }},
		{name: "cf-8-held", setup: func(gs *GameState) {
			press(gs, "Escape", "Escape")
			for range reliefWatch {
				if gs.paused {
					press(gs, "Space")
				}
				sailTick(gs)
			}
		}},
		{name: "cf-8-customs", setup: visit("sable-cove", "Enter", "F", "Tab", "Tab", "Enter")},
		{name: "cf-8-inspectors", setup: func(gs *GameState) { press(gs, "F") }},
		{name: "cf-8-loss", setup: func(gs *GameState) {
			visit("sable-cove", "Space")(gs)
			for range 2 * reliefWatch {
				if gs.paused {
					press(gs, "Space")
				}
				sailTick(gs)
			}
		}},
		{name: "cf-8-surrender", setup: func(gs *GameState) { press(gs, "Enter") }},
		{name: "cf-8-governor", setup: func(gs *GameState) { press(gs, "F") }},
		{name: "cf-8-return", setup: visit("restoration", "Enter", "F")},
		{name: "cf-8-restored", setup: func(gs *GameState) { press(gs, "Tab", "Enter") }},
		{name: "cf-8-home", setup: func(gs *GameState) { press(gs, "F") }},
	}
}
