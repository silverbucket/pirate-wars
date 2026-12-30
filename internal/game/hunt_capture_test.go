//go:build capture

package game

import rules "pirate-wars/internal/battle"

func huntShots(dir string) []shotSpec {
	open := func(gs *GameState) {
		gs.closeExamine()
		gs.saves.dir = dir
		if err := gs.openTrial("../../docs/plan/evidence/hunt.sav"); err != nil {
			panic(err)
		}
	}
	loot := func(gs *GameState) {
		open(gs)
		press(gs, "H", "Down", "Enter", "Down", "Enter")
		readScene(gs)
	}
	signal := func(gs *GameState) { open(gs); press(gs, "Space"); sailDays(gs, 12) }
	cover := func(gs *GameState, seconds float64) {
		signal(gs)
		sailPastCrane(gs, func(v rules.View) bool { return v.Seconds() >= seconds })
	}
	finish := func(gs *GameState) {
		for range 130 {
			if !gs.siegePending() {
				return
			}
			if gs.paused {
				press(gs, "Space")
			}
			sailTick(gs)
		}
	}
	return []shotSpec{
		{name: "hunt-helm", setup: open},
		{name: "hunt-glass", setup: func(gs *GameState) { open(gs); press(gs, "X", "Right") }},
		{name: "hunt-hail", setup: func(gs *GameState) { open(gs); press(gs, "H") }},
		{name: "hunt-refusal", setup: func(gs *GameState) { open(gs); press(gs, "H", "Down", "Down", "Enter") }},
		{name: "hunt-food", setup: func(gs *GameState) { loot(gs); press(gs, "2", "Right", "Right", "Right") }},
		{name: "hunt-powder", setup: func(gs *GameState) { loot(gs); press(gs, "1", "Right", "Right", "3", "Right") }},
		{name: "hunt-one", setup: func(gs *GameState) { loot(gs); press(gs, "Right") }},
		{name: "hunt-silver", setup: func(gs *GameState) { loot(gs); press(gs, "2", "Right", "Right", "3", "Right") }},
		{name: "hunt-signal", setup: signal},
		{name: "hunt-spare", setup: func(gs *GameState) {
			gs.closeExamine()
			gs.saves.dir = dir
			if err := gs.openTrial("../../docs/plan/evidence/hunt-spare.sav"); err != nil {
				panic(err)
			}
			press(gs, "Space")
			sailDays(gs, 3)
			press(gs, "H")
		}},
		{name: "hunt-cover", setup: func(gs *GameState) { cover(gs, 120) }},
		{name: "hunt-clear", setup: func(gs *GameState) { cover(gs, 300) }},
		{name: "hunt-held", setup: func(gs *GameState) { cover(gs, 300); press(gs, "Enter"); gs.spendRest(); finish(gs) }},
		{name: "hunt-fell", setup: func(gs *GameState) { open(gs); finish(gs) }},
		{name: "hunt-quay", setup: func(gs *GameState) {
			loot(gs)
			press(gs, "1", "Right", "Right", "3", "Right", "Enter")
			readScene(gs)
			press(gs, "Enter", "N")
			for range 105 {
				if gs.adjacentDockTown() == gs.markedPort() {
					break
				}
				if gs.paused {
					press(gs, "Space")
				}
				sailTick(gs)
			}
			press(gs, "Enter", "M", "Down", "3")
		}},
		{name: "hunt-return", setup: func(gs *GameState) { press(gs, "V", "Escape", "Escape"); finish(gs) }},
	}
}
