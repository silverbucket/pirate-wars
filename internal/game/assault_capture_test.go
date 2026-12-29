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
					press(gs, key)
				}
				gs.processTick()
			}
		}
	}
	return []shotSpec{
		{name: "shore-opening", setup: run(0, nil)},
		{name: "shore-attack", setup: run(34, nil)},
		{name: "shore-hit", setup: func(gs *GameState) {
			run(34, nil)(gs)
			// The camera is set by the first rendered frame.
			frame := ebiten.NewImage(canvas.Width, canvas.Height)
			defer frame.Deallocate()
			gs.Draw(frame)
			p := gs.shorePoint(gs.assaultTarget(true))
			gs.tap(p.X-18, p.Y-11)
			if gs.siege.Assault.Shots[0] != 1 {
				panic("missed the English launch")
			}
			sailDays(gs, 3)
		}},
		{name: "shore-breach", setup: run(65, nil)},
		{name: "shore-escape", setup: run(56, map[int]string{31: "Q", 40: "Q"})},
		{name: "shore-win", setup: run(lastLanding, map[int]string{96: "Q", 105: "Q"})},
		{name: "shore-fall", setup: run(lastLanding, map[int]string{5: "E", 15: "E", 68: "E", 80: "E"})},
	}
}
