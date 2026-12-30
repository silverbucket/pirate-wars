//go:build capture

package game

import rules "pirate-wars/internal/battle"

func shoreShots(dir string) []shotSpec {
	start := func(gs *GameState) {
		gs.saves.dir = dir
		if err := gs.openTrial(assaultFile); err != nil {
			panic(err)
		}
	}
	until := func(gs *GameState, tick int) {
		for gs.clock.CurrentTick() < tick {
			if gs.paused {
				press(gs, "Space")
			}
			gs.processTick()
		}
	}
	quay := func(gs *GameState) { start(gs); until(gs, 16) }
	market := func(keys ...string) func(*GameState) {
		return func(gs *GameState) {
			quay(gs)
			press(gs, "Enter", "M", "Down")
			press(gs, keys...)
		}
	}
	fight := func(key string, east bool, frames int) func(*GameState) {
		return func(gs *GameState) {
			quay(gs)
			press(gs, key, key)
			if east {
				sailLanding(gs, 1800, false)
				gs.endLanding()
				until(gs, firstLanding)
				press(gs, "J")
				until(gs, 96)
				press(gs, key)
			}
			sailLanding(gs, frames, true)
		}
	}
	outcome := func(key string, east bool) func(*GameState) {
		return func(gs *GameState) {
			fight(key, east, 2000)(gs)
			gs.endLanding()
			until(gs, gs.siege.landingDue(gs.clock.CurrentTick()))
		}
	}
	return []shotSpec{
		{name: "shore-opening", setup: start},
		{name: "shore-sailing", setup: func(gs *GameState) { start(gs); until(gs, 5) }},
		{name: "shore-decision", setup: quay},
		{name: "shore-confirm", setup: func(gs *GameState) { quay(gs); press(gs, "Q") }},
		{name: "shore-helm", setup: fight("Q", false, 1)},
		{name: "shore-miss", setup: fight("Q", false, 77)},
		{name: "shore-shell", setup: fight("Q", false, 199)},
		{name: "shore-shot", setup: fight("Q", false, 318)},
		{name: "shore-turn", setup: fight("Q", false, 378)},
		{name: "shore-hit", setup: fight("Q", false, 497)},
		{name: "shore-exposed", setup: func(gs *GameState) {
			quay(gs)
			press(gs, "Q", "Q")
			for i := range 295 {
				gs.stepLanding(rules.LandingOrder{Fire: true, Side: rules.Battery(i % 2), Trim: -1})
			}
		}},
		{name: "shore-mixed", setup: func(gs *GameState) {
			fight("Q", false, 550)(gs)
			gs.endLanding()
		}},
		{name: "shore-defence", setup: outcome("Q", false)},
		{name: "shore-west", setup: func(gs *GameState) { start(gs); until(gs, firstLanding) }},
		{name: "shore-escort", setup: fight("Q", true, 132)},
		{name: "shore-pier", setup: fight("Q", true, 1020)},
		{name: "shore-english", setup: fight("E", false, 515)},
		{name: "shore-win", setup: outcome("Q", true)},
		{name: "shore-fall", setup: outcome("E", true)},
		{name: "shore-neutral", setup: func(gs *GameState) { start(gs); until(gs, lastLanding) }},
		{name: "shore-magazine", setup: market("3")},
		{name: "shore-oath", setup: market("3", "V")},
		{name: "shore-partial", setup: market("V", "V")},
		{name: "shore-full", setup: market("3", "V", "V")},
	}
}
