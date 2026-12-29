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
		{name: "cf-2-english", setup: visit(false, "M", "Down", "Down", "B", "Escape", "W")},
		{name: "cf-2-french", setup: visit(true, "M", "Down", "B", "Escape", "W")},
		{name: "cf-2-passage", setup: func(gs *GameState) {
			visit(false, "M", "Down", "Down", "B", "B", "B", "B", "Escape", "W")(gs)
			press(gs, "Tab", "Tab", "Enter")
		}},
		{name: "cf-2-landing", setup: func(gs *GameState) {
			pilotSail(gs)
			press(gs, "T", "Left")
		}},
	}
}
