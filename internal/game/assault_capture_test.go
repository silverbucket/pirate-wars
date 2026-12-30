//go:build capture

package game

import "github.com/hajimehoshi/ebiten/v2"

func shoreShots(dir string) []shotSpec {
	run := func(ticks int, fire map[int]string) func(*GameState) {
		return func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial(assaultFile); err != nil {
				panic(err)
			}
			for i := range ticks {
				if gs.paused {
					press(gs, "Space")
				}
				if key := fire[i]; key != "" {
					if key == "east" {
						if gs.canRoundPier() {
							key = "J"
						} else {
							gs.addWaypoint(at(70, 20))
							key = "N"
						}
					}
					press(gs, key)
					if gs.paused && (key == "Q" || key == "E") {
						press(gs, key)
					}
				}
				gs.processTick()
			}
		}
	}
	market := func(keys ...string) func(*GameState) {
		return func(gs *GameState) {
			run(30, map[int]string{0: "N"})(gs)
			press(gs, "Enter", "M", "Down")
			press(gs, keys...)
		}
	}
	return []shotSpec{
		{name: "shore-silent", setup: run(firstLanding+3, map[int]string{31: "Q", 40: "Q"})},
		{name: "shore-loaded", setup: run(96, map[int]string{31: "Q", 40: "Q"})},
		{name: "shore-garrison", setup: func(gs *GameState) {
			run(96, map[int]string{0: "N", 30: "E", 39: "E"})(gs)
			press(gs, "Enter", "M")
			card := marketCard(1)
			gs.tap(card.Min.X+20, card.Min.Y+20)
		}},
		{name: "shore-lastgun", setup: run(lastLanding, map[int]string{firstLanding: "east", 96: "E"})},
		{name: "shore-opening", setup: run(0, nil)},
		{name: "shore-sailing", setup: run(5, nil)},
		{name: "shore-decision", setup: func(gs *GameState) {
			run(0, nil)(gs)
			clickOn(gs, gs.assaultButtons()[2].rect)
			for i := 0; i < firstLanding && !gs.paused; i++ {
				gs.processTick()
			}
			if !gs.paused || gs.shotBlocked(true) != "" || !gs.atWestBerth() {
				panic("no decision at the quay")
			}
		}},
		{name: "shore-decision-supply", setup: func(gs *GameState) {
			press(gs, "Enter", "M", "Down", "3", "V", "V", "Escape", "Escape")
		}},
		{name: "shore-attack", setup: run(34, nil)},
		{name: "shore-confirm", setup: func(gs *GameState) { run(34, nil)(gs); press(gs, "Q") }},
		{name: "shore-hit", setup: func(gs *GameState) {
			run(34, nil)(gs)
			// The camera is set by the first rendered frame.
			frame := ebiten.NewImage(canvas.Width, canvas.Height)
			defer frame.Deallocate()
			gs.Draw(frame)
			p := gs.shorePoint(gs.assaultTarget(true))
			gs.tap(p.X-18, p.Y-11)
			gs.tap(p.X-18, p.Y-11)
			if gs.siege.Assault.Shots[0] != 1 {
				panic("missed the English launch")
			}
			sailDays(gs, 3)
		}},
		{name: "shore-neutral", setup: run(lastLanding, nil)},
		{name: "shore-offshore", setup: run(firstLanding-6, nil)},
		{name: "shore-miss", setup: run(firstLanding, map[int]string{0: "N", firstLanding - 6: "Q"})},
		{name: "shore-reload", setup: run(39, map[int]string{31: "Q"})},
		{name: "shore-cover", setup: func(gs *GameState) { run(30, map[int]string{0: "N"})(gs); press(gs, "E") }},
		{name: "shore-safe", setup: market("3", "V", "V", "Escape", "Escape")},
		{name: "shore-warning", setup: func(gs *GameState) { run(firstLanding-6, nil)(gs); press(gs, "Q") }},
		{name: "shore-onegun", setup: run(firstLanding, map[int]string{0: "N", 39: "E"})},
		{name: "shore-eastmiss", setup: run(lastLanding, map[int]string{firstLanding: "east", lastLanding - 3: "Q"})},
		{name: "shore-reserve", setup: func(gs *GameState) {
			market("3", "V", "V", "Escape", "Escape", "Q")(gs)
			for i := 0; i < lastLanding+respite && gs.clock.CurrentTick() < gs.siege.Deadline; i++ {
				if gs.paused {
					press(gs, "Space")
				}
				gs.processTick()
			}
			if gs.siege.Assault.Shots[0] != 1 || gs.siege.Award != 3 || gs.siege.Assessed != 2 || gs.siege.held() {
				panic("west delivery counted twice")
			}
		}},
		{name: "shore-late", setup: func(gs *GameState) { run(firstLanding-6, map[int]string{0: "N"})(gs); press(gs, "Q") }},
		{name: "shore-mixed", setup: func(gs *GameState) {
			run(firstLanding-6, map[int]string{0: "N"})(gs)
			press(gs, "Q", "Q", "Enter", "M", "Down", "Right", "V", "Escape", "Escape")
			if gs.paused {
				press(gs, "Space")
			}
			sailDays(gs, 6)
			if gs.siege.Award != 3 || !gs.siege.Assault.Repelled {
				panic("mixed defence failed")
			}
		}},
		{name: "shore-west", setup: run(firstLanding, nil)},
		{name: "shore-defence", setup: run(firstLanding, map[int]string{31: "Q", 40: "Q"})},
		{name: "shore-breach", setup: run(65, nil)},
		{name: "shore-escape", setup: run(56, map[int]string{31: "Q", 40: "Q"})},
		{name: "shore-intercept", setup: run(89, map[int]string{firstLanding: "east"})},
		{name: "shore-english", setup: run(72, map[int]string{0: "N", 30: "E", 39: "E", firstLanding: "east", 68: "E"})},
		{name: "shore-magazine", setup: market("3")},
		{name: "shore-oath", setup: market("3", "V")},
		{name: "shore-partial", setup: market("V", "V")},
		{name: "shore-full", setup: market("3", "V", "V")},
		{name: "shore-shift", setup: run(firstLanding, map[int]string{0: "N", 30: "E", 39: "E"})},
		{name: "shore-lookout", setup: func(gs *GameState) {
			run(lastLanding+respite-3, map[int]string{31: "Q", 40: "Q", firstLanding: "east"})(gs)
			if gs.shotBlocked(true) != "" {
				panic("missed last shot")
			}
		}},
		{name: "shore-both", setup: run(lastLanding+respite, map[int]string{31: "Q", 40: "Q", firstLanding: "east", lastLanding + respite - 3: "Q"})},
		{name: "shore-win", setup: run(lastLanding, map[int]string{firstLanding: "east", 96: "Q", 105: "Q"})},
		{name: "shore-fall", setup: run(lastLanding, map[int]string{0: "N", 30: "E", 39: "E", firstLanding: "east", 68: "E", 80: "E"})},
	}
}
