//go:build capture

package game

import "github.com/hajimehoshi/ebiten/v2"

func lineShots(dir string) []shotSpec {
	// Orders use the live helm both at a pause and under way. Leave
	// the last frame open for the shot before sailing on.
	shot := func(trial string, ticks int, orders map[int][]string) func(*GameState) {
		return func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial("../../docs/plan/evidence/wp-8-" + trial + ".sav"); err != nil {
				panic(err)
			}
			for i := 0; i <= ticks; i++ {
				press(gs, orders[i]...)
				if i < ticks {
					if gs.paused {
						press(gs, "Space")
					}
					gs.processTick()
				}
			}
		}
	}
	runner := func(ticks int, order ...string) func(*GameState) {
		return shot("runner", ticks, map[int][]string{2: order})
	}
	patrol := func(ticks int, order ...string) func(*GameState) {
		return shot("patrol", ticks, map[int][]string{4: order})
	}
	wide := []string{"A", "Left", "Left", "Left", "Left", "Left", "Left", "Left", "Left"}
	swing := map[int][]string{2: {"A"}, 4: {"A", "Left", "Left", "Left", "Left", "Left", "Left", "Left", "Left", "Left"}}
	hold := map[int][]string{0: {"3"}}
	cover := map[int][]string{2: wide}
	late := map[int][]string{0: {"3"}, 2: {"1"}, 4: wide, 16: {"3"}}
	return []shotSpec{
		{name: "wp-8-flank", setup: shot("flank", 0, nil)},
		{name: "wp-8-flank-furled", setup: shot("flank", 0, hold)},
		{name: "wp-8-flank-decision", setup: shot("flank", 2, nil)},
		{name: "wp-8-flank-wheel", setup: func(gs *GameState) {
			shot("flank", 2, nil)(gs)
			frame := ebiten.NewImage(canvas.Width, canvas.Height)
			defer frame.Deallocate()
			gs.Draw(frame)
			target, turn := gs.escortTarget()
			if turn == 0 {
				panic("missing escape wheel")
			}
			gs.tap(target.X, target.Y)
		}},
		{name: "wp-8-flank-price", setup: func(gs *GameState) {
			shot("flank", 2, map[int][]string{2: {"3"}})(gs)
			for i := 0; i < 10 && gs.lineReport != lineLoss; i++ {
				if gs.paused {
					press(gs, "Space")
				}
				gs.processTick()
			}
		}},
		{name: "wp-8-flank-straight", setup: shot("flank", 5, nil)},
		{name: "wp-8-flank-straight-lost", setup: shot("flank", 6, nil)},
		{name: "wp-8-flank-amber", setup: shot("flank", 2, map[int][]string{2: {"A"}})},
		{name: "wp-8-flank-offer", setup: shot("flank", 2, map[int][]string{2: {"3"}})},
		{name: "wp-8-flank-reconsider", setup: shot("flank", 2, map[int][]string{2: {"3", "1"}})},
		{name: "wp-8-flank-chase", setup: shot("flank", 5, cover)},
		{name: "wp-8-flank-away", setup: shot("flank", 15, cover)},
		{name: "wp-8-flank-west", setup: shot("flank", 2, hold)},
		{name: "wp-8-flank-late", setup: shot("flank", 4, map[int][]string{0: {"3"}, 2: {"1"}})},
		{name: "wp-8-flank-late-turn", setup: shot("flank", 4, late)},
		{name: "wp-8-flank-late-gap", setup: shot("flank", 10, late)},
		{name: "wp-8-flank-late-clear", setup: shot("flank", 16, map[int][]string{0: {"3"}, 2: {"1"}, 4: wide})},
		{name: "wp-8-flank-late-wait", setup: shot("flank", 19, late)},
		{name: "wp-8-flank-late-quay", setup: shot("flank", 46, late)},
		{name: "wp-8-flank-late-landed", setup: shot("flank", 47, late)},
		{name: "wp-8-flank-cutoff", setup: shot("flank", 5, hold)},
		{name: "wp-8-flank-close", setup: shot("flank", 6, hold)},
		{name: "wp-8-flank-lost", setup: shot("flank", 7, hold)},
		{name: "wp-8-flank-turn", setup: shot("flank", 2, cover)},
		{name: "wp-8-flank-gap", setup: shot("flank", 8, cover)},
		{name: "wp-8-flank-quay", setup: shot("flank", 18, cover)},
		{name: "wp-8-flank-passage", setup: shot("flank", 11, map[int][]string{2: {"3"}})},
		{name: "wp-8-flank-unloaded", setup: shot("flank", 17, map[int][]string{2: {"3"}})},
		{name: "wp-8-flank-delivered", setup: shot("flank", 19, cover)},
		{name: "wp-8-before-swing", setup: runner(4, "A")},
		{name: "wp-8-swing", setup: shot("runner", 4, swing)},
		{name: "wp-8-swing-landed", setup: shot("runner", 12, swing)},
		{name: "wp-8-opening", setup: runner(8, wide...)},
		{name: "wp-8-diverted", setup: shot("runner", 43, map[int][]string{2: {"A"}, 9: {"1"}, 13: {"3"}})},
		{name: "wp-8-second", setup: shot("runner", 45, map[int][]string{2: {"A"}, 9: {"3"}, 13: {"3"}})},
		{name: "wp-8-back", setup: shot("runner", 42, map[int][]string{2: {"A"}, 9: {"1"}, 13: {"3"}})},
		{name: "wp-8-withdrawn", setup: shot("runner", 42, map[int][]string{2: {"A"}, 9: {"3"}, 13: {"3"}})},
		{name: "wp-8-runner", setup: runner(0)},
		{name: "wp-8-bearings", setup: shot("runner", 0, map[int][]string{0: {"M"}})},
		{name: "wp-8-turn", setup: runner(2)},
		{name: "wp-8-preview", setup: runner(2, "A")},
		{name: "wp-8-shallow", setup: runner(2, "Left", "Left")},
		{name: "wp-8-pursuit", setup: runner(5, "A")},
		{name: "wp-8-reversal", setup: runner(5)},
		{name: "wp-8-straight", setup: runner(6)},
		{name: "wp-8-taken", setup: shot("runner", 6, map[int][]string{0: {"3"}})},
		{name: "wp-8-gap", setup: runner(8, "A")},
		{name: "wp-8-hooks", setup: runner(9, "A")},
		{name: "wp-8-cut", setup: shot("runner", 9, map[int][]string{2: {"A"}, 9: {"1"}})},
		{name: "wp-8-landed", setup: shot("runner", 13, map[int][]string{2: {"A"}, 9: {"1"}})},
		{name: "wp-8-spared", setup: shot("runner", 13, map[int][]string{2: {"A"}, 9: {"3"}})},
		{name: "wp-8-wide", setup: runner(2, wide...)},
		{name: "wp-8-give", setup: shot("runner", 9, map[int][]string{2: {"A"}, 9: {"3"}})},
		{name: "wp-8-clear", setup: runner(12, wide...)},
		{name: "wp-8-offer", setup: runner(2, "3")},
		{name: "wp-8-sacrifice", setup: runner(11, "3")},
		{name: "wp-8-approach", setup: patrol(0)},
		{name: "wp-8-chart", setup: shot("patrol", 0, map[int][]string{0: {"M"}})},
		{name: "wp-8-warning", setup: patrol(2)},
		{name: "wp-8-search", setup: patrol(4)},
		{name: "wp-8-escape", setup: patrol(4, "A")},
		{name: "wp-8-confirm", setup: shot("patrol", 5, map[int][]string{5: {"3"}})},
		{name: "wp-8-yield", setup: patrol(5, "3")},
		{name: "wp-8-expired", setup: patrol(10)},
		{name: "wp-8-quay", setup: patrol(8, "A")},
		{name: "wp-8-safe", setup: patrol(9, "A", "2")},
		{name: "wp-8-sale", setup: shot("patrol", 8, map[int][]string{4: {"A"}, 8: {"Enter", "M", "Down", "A", "V"}})},
	}
}
