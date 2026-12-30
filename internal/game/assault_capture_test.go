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
			press(gs, key, "Enter")
			if east {
				sailLanding(gs, 1800, 2, false)
				gs.endLanding()
				until(gs, firstLanding)
				meetEastWave(gs)
				press(gs, key)
				if frames < 0 {
					return
				}
				press(gs, "Enter")
			}
			sailLanding(gs, frames, 2, true)
		}
	}
	outcome := func(key string, east bool) func(*GameState) {
		return func(gs *GameState) {
			fight(key, east, 2000)(gs)
			gs.endLanding()
			until(gs, gs.siege.landingDue(gs.clock.CurrentTick()))
		}
	}
	ending := func(key string, delay int) func(*GameState) {
		return func(gs *GameState) {
			fight(key, false, 2400)(gs)
			for range delay {
				gs.stepLanding(rules.LandingOrder{})
			}
		}
	}
	damaged := func(gs *GameState) {
		quay(gs)
		press(gs, "E", "Enter")
		for gs.harbourFight.Hull > 54 && !gs.harbourFight.Done() {
			gs.stepLanding(rules.LandingOrder{Trim: -1})
		}
		gs.endLanding()
	}
	return []shotSpec{
		{name: "shore-finish", setup: ending("Q", 0)},
		{name: "shore-burst", setup: ending("Q", 18)},
		{name: "shore-wake", setup: ending("Q", 75)},
		{name: "shore-battery", setup: ending("E", 19)},
		{name: "shore-damage", setup: damaged},
		{name: "shore-price", setup: func(gs *GameState) { damaged(gs); until(gs, firstLanding) }},
		{name: "shore-yard", setup: func(gs *GameState) { damaged(gs); press(gs, "Enter", "S") }},
		{name: "shore-repaired", setup: func(gs *GameState) { damaged(gs); press(gs, "Enter", "S", "R") }},
		{name: "shore-opening", setup: start},
		{name: "shore-early", setup: func(gs *GameState) { start(gs); press(gs, "Q", "Q") }},
		{name: "shore-early-guns", setup: func(gs *GameState) { start(gs); clickOn(gs, gs.assaultButton(false)) }},
		{name: "shore-approach", setup: func(gs *GameState) { start(gs); until(gs, 5); clickOn(gs, gs.assaultButton(true)) }},
		{name: "shore-pause", setup: func(gs *GameState) { fight("Q", false, 145)(gs); gs.harbourFight.paused = true }},
		{name: "shore-sailing", setup: func(gs *GameState) { start(gs); until(gs, 5) }},
		{name: "shore-decision", setup: quay},
		{name: "shore-confirm", setup: func(gs *GameState) { quay(gs); press(gs, "Q") }},
		{name: "shore-plan-east", setup: fight("Q", true, -1)},
		{name: "shore-plan-cover", setup: fight("E", true, -1)},
		{name: "shore-helm", setup: fight("Q", false, 1)},
		{name: "shore-miss", setup: fight("Q", false, 899)},
		{name: "shore-shell", setup: fight("Q", false, 199)},
		{name: "shore-shot", setup: fight("Q", false, 185)},
		{name: "shore-turn", setup: fight("Q", false, 250)},
		{name: "shore-hit", setup: fight("Q", false, 516)},
		{name: "shore-exposed", setup: func(gs *GameState) {
			quay(gs)
			press(gs, "Q", "Enter")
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
		{name: "shore-pier", setup: fight("Q", true, 805)},
		{name: "shore-english", setup: fight("E", false, 351)},
		{name: "shore-recover", setup: fight("Q", false, 1193)},
		{name: "shore-guard", setup: fight("E", true, 200)},
		{name: "shore-dodge", setup: fight("Q", false, 301)},
		{name: "shore-aim", setup: fight("Q", false, 145)},
		{name: "shore-cannon", setup: fight("Q", true, 435)},
		{name: "shore-english-hit", setup: fight("E", true, 615)},
		{name: "shore-english-miss", setup: fight("E", true, 1200)},
		{name: "shore-wounded", setup: fight("E", true, 935)},
		{name: "shore-rescue", setup: func(gs *GameState) { quay(gs); press(gs, "E") }},
		{name: "shore-partial-rescue", setup: func(gs *GameState) { fight("E", false, 700)(gs); gs.endLanding(); until(gs, firstLanding) }},
		{name: "shore-failed-rescue", setup: func(gs *GameState) {
			fight("E", false, 0)(gs)
			gs.endLanding()
			until(gs, firstLanding)
			press(gs, "J")
			until(gs, 96)
			press(gs, "E", "Enter")
			gs.endLanding()
			until(gs, gs.siege.Deadline)
		}},
		{name: "shore-win", setup: outcome("Q", true)},
		{name: "shore-fall", setup: outcome("E", true)},
		{name: "shore-neutral", setup: func(gs *GameState) { start(gs); until(gs, lastLanding) }},
		{name: "shore-magazine", setup: market("3")},
		{name: "shore-oath", setup: market("3", "V")},
		{name: "shore-partial", setup: market("V", "V")},
		{name: "shore-full", setup: market("3", "V", "V")},
	}
}
