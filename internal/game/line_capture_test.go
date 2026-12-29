//go:build capture

package game

func lineShots(dir string) []shotSpec {
	shot := func(before, after []string, ticks int) func(*GameState) {
		return func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial("../../docs/plan/evidence/wp-8-patrol.sav"); err != nil {
				panic(err)
			}
			press(gs, before...)
			for range ticks {
				if gs.paused {
					press(gs, "Space")
				}
				gs.processTick()
			}
			press(gs, after...)
			if !gs.paused && gs.navy.Line.Inspection > 0 {
				gs.processTick()
			}
		}
	}
	runner := func(ticks int, keys ...string) func(*GameState) {
		return func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial("../../docs/plan/evidence/wp-8-runner.sav"); err != nil {
				panic(err)
			}
			press(gs, keys...)
			for range ticks {
				gs.processTick()
			}
		}
	}
	return []shotSpec{
		{name: "wp-8-runner", setup: runner(0)},
		{name: "wp-8-cutoff", setup: runner(5, "3", "Space")},
		{name: "wp-8-taken", setup: runner(6, "3", "Space")},
		{name: "wp-8-gap", setup: runner(8, "Space")},
		{name: "wp-8-landed", setup: runner(9, "Space")},
		{name: "wp-8-approach", setup: shot(nil, nil, 0)},
		{name: "wp-8-chart", setup: shot(nil, []string{"M"}, 0)},
		{name: "wp-8-search", setup: shot(nil, nil, 4)},
		{name: "wp-8-yield", setup: shot(nil, []string{"3", "Space"}, 4)},
		{name: "wp-8-quay", setup: shot([]string{"A"}, nil, 8)},
		{name: "wp-8-sale", setup: shot([]string{"A"}, []string{"Enter", "M", "Down", "3", "V"}, 8)},
	}
}
