//go:build capture

package game

func pilotShots(dir string) []shotSpec {
	visit := func(sell bool, keys ...string) func(*GameState) {
		return func(gs *GameState) {
			gs.saves.dir = dir
			returnToGate(gs, sell)
			press(gs, keys...)
			if gs.inScene() {
				readScene(gs)
			}
		}
	}
	return []shotSpec{
		{name: "cf-2-quay", setup: visit(false)},
		{name: "cf-2-defence", setup: visit(true)},
		{name: "cf-2-rescue", setup: func(gs *GameState) {
			gs.saves.dir = dir
			returnAfterRescue(gs)
			readScene(gs)
		}},
		{name: "cf-2-english", setup: visit(false, "W")},
		{name: "cf-2-warrant", setup: func(gs *GameState) {
			press(gs, "Tab", "Enter")
			readScene(gs)
		}},
		{name: "cf-2-focused", setup: func(gs *GameState) { press(gs, "Tab", "Tab") }},
		{name: "cf-2-arrest", setup: func(gs *GameState) { press(gs, "Enter") }},
		{name: "cf-2-letter", setup: pilotSail},
		{name: "cf-2-warrant-log", setup: func(gs *GameState) { press(gs, "G") }},
		{name: "cf-2-leave", setup: visit(false, "J", "Escape")},
		{name: "cf-2-depart", setup: func(gs *GameState) { press(gs, "Tab", "Tab", "Enter") }},
		{name: "cf-2-absence", setup: pilotVoyage},
		{name: "cf-2-wait", setup: visit(true, "J", "Escape")},
		{name: "cf-2-night", setup: func(gs *GameState) {
			press(gs, "Tab", "Tab", "Enter")
			pilotVoyage(gs)
		}},
		{name: "cf-2-tide", setup: func(gs *GameState) {
			visit(true, "W")(gs)
			press(gs, "Tab", "Tab", "Enter")
		}},
		{name: "cf-2-wounded", setup: func(gs *GameState) {
			press(gs, "M", "B", "Escape")
			pilotSail(gs)
			press(gs, "T")
		}},
		{name: "cf-2-french", setup: visit(true, "W")},
		{name: "cf-2-escort", setup: func(gs *GameState) { press(gs, "Tab", "Enter") }},
		{name: "cf-2-bill", setup: pilotSail},
		{name: "cf-2-log", setup: func(gs *GameState) { press(gs, "G") }},
		{name: "cf-2-charter", setup: func(gs *GameState) {
			visit(false)(gs)
			gs.changeStanding("English", 30)
			press(gs, "W")
			readScene(gs)
		}},
		{name: "cf-2-chartered", setup: func(gs *GameState) { press(gs, "Tab", "Tab", "Tab", "Enter") }},
		{name: "cf-2-charter-letter", setup: pilotSail},
		{name: "cf-2-passage", setup: func(gs *GameState) {
			visit(false, "W")(gs)
			press(gs, "Tab", "Tab", "Enter")
		}},
		{name: "cf-2-market", setup: func(gs *GameState) { press(gs, "M") }},
		{name: "cf-2-loaded", setup: func(gs *GameState) { press(gs, "B") }},
		{name: "cf-2-arrival", setup: func(gs *GameState) {
			press(gs, "Escape")
			pilotSail(gs)
		}},
		{name: "cf-2-landing", setup: func(gs *GameState) { press(gs, "T") }},
		{name: "cf-2-sale", setup: func(gs *GameState) { press(gs, "Enter", "Escape") }},
		{name: "cf-2-farewell", setup: func(gs *GameState) { press(gs, "G") }},
	}
}
