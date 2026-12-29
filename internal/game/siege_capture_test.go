//go:build capture

package game

import rules "pirate-wars/internal/battle"

func siegeShots(dir string) []shotSpec {
	open := func(gs *GameState) {
		gs.saves.dir = dir
		if err := gs.openTrial("../../docs/plan/evidence/cf-1-coral-gate.sav"); err != nil {
			panic(err)
		}
	}
	chase := func(seconds float64) func(*GameState) {
		return func(gs *GameState) {
			open(gs)
			sailPastCrane(gs, func(v rules.View) bool { return v.Seconds() >= seconds })
		}
	}
	land := func(gs *GameState) {
		press(gs, "Space")
		sailDays(gs, signalTicks)
		press(gs, "N")
		sailDays(gs, 100)
		press(gs, "Enter")
	}
	awaitDecision := func(gs *GameState) {
		press(gs, "Escape")
		if gs.paused {
			press(gs, "Space")
		}
		sailDays(gs, 160)
	}
	return []shotSpec{
		{name: "cf-1b-cover", setup: chase(95)},
		{name: "cf-1b-run", setup: chase(177)},
		{name: "cf-1b-saved", setup: chase(224)},
		{name: "cf-1b-commendation", setup: func(gs *GameState) {
			chase(224)(gs)
			press(gs, "Enter")
			gs.spendRest()
			if gs.paused {
				press(gs, "Space")
			}
			sailDays(gs, 160)
		}},
		{name: "cf-1b-quay", setup: func(gs *GameState) {
			chase(224)(gs)
			press(gs, "Enter")
			gs.spendRest()
			press(gs, "N", "Space")
			sailDays(gs, 108)
			press(gs, "Enter")
		}},
		{name: "cf-1a-chain", setup: chase(112.25)},
		{name: "cf-1a-hit", setup: chase(114)},
		{name: "cf-1a-adrift", setup: chase(137)},
		{name: "cf-1a-jury", setup: chase(152)},
		{name: "cf-1a-running", setup: chase(177)},
		{name: "cf-1a-clear", setup: chase(224)},
		{name: "cf-1-brief", setup: open},
		{name: "cf-1-retreat", setup: func(gs *GameState) {
			open(gs)
			press(gs, "H")
			runFromCrane(gs)
		}},
		{name: "cf-1-return", setup: func(gs *GameState) {
			open(gs)
			press(gs, "H")
			runFromCrane(gs)
			press(gs, "Enter")
			gs.spendRest()
		}},
		{name: "cf-1-port", setup: func(gs *GameState) {
			open(gs)
			land(gs)
		}},
		{name: "cf-1-falls", setup: awaitDecision},
		{name: "cf-1-office", setup: func(gs *GameState) { press(gs, "Enter", "F") }},
		{name: "cf-1-supplied", setup: func(gs *GameState) {
			open(gs)
			land(gs)
			press(gs, "M", "Down", "3", "V", "Escape")
		}},
		{name: "cf-1-holds", setup: func(gs *GameState) {
			open(gs)
			land(gs)
			press(gs, "M", "Down", "3", "V", "Escape")
			awaitDecision(gs)
		}},
	}
}
