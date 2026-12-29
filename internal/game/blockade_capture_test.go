//go:build capture

package game

import "time"

func blockadeShots(dir string) []shotSpec {
	shot := func(steps, turn int, shoot bool, keys ...string) func(*GameState) {
		return func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial("../../docs/plan/evidence/cf-1c-blockade.sav"); err != nil {
				panic(err)
			}
			gs.duel.land.Paint(time.Second)
			press(gs, keys...)
			crossChannel(gs, steps, turn, shoot)
		}
	}
	end := func(escort, dawn bool) func(*GameState) {
		return func(gs *GameState) {
			shot(0, 0, false)(gs)
			if escort {
				drawThorneOff(gs, 400)
			} else {
				press(gs, "Space")
				crossChannel(gs, 400, 0, false)
			}
			press(gs, "Enter")
			gs.advanceTravel(60)
			if dawn {
				for range 200 {
					if !gs.siegePending() {
						break
					}
					if gs.paused {
						press(gs, "Space")
					}
					gs.processTick()
				}
			}
		}
	}
	return []shotSpec{
		{name: "cf-1c-held", setup: end(true, true)},
		{name: "cf-1c-fell", setup: end(false, true)},
		{name: "cf-1c-helm", setup: end(true, false)},
		{name: "cf-1c-retry", setup: end(false, false)},
		{name: "cf-1c-opening", setup: shot(0, 0, false)},
		{name: "cf-1c-fire", setup: shot(6, 0, false, "Space")},
		{name: "cf-1c-guard", setup: shot(200, 0, false, "Space")},
		{name: "cf-1c-lure", setup: shot(80, 96, false, "A", "A", "Space")},
		{name: "cf-1c-relief", setup: func(gs *GameState) { shot(0, 0, false)(gs); drawThorneOff(gs, 208) }},
		{name: "cf-1c-escort", setup: func(gs *GameState) { shot(0, 0, false)(gs); drawThorneOff(gs, 400) }},
		{name: "cf-1c-run", setup: shot(600, 64, true, "A", "A", "A", "A", "Space")},
		{name: "cf-1c-sale", setup: func(gs *GameState) {
			shot(600, 64, false, "A", "A", "A", "A", "Space")(gs)
			press(gs, "Enter")
			gs.spendRest()
			press(gs, "Enter", "M", "Down", "3", "V", "Escape")
		}},
	}
}
