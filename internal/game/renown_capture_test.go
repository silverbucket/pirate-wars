//go:build capture

package game

import "path/filepath"

// renownShots opens a career from before renown, one strongbox short of its
// first title. The same keys run on older builds.
func renownShots(dir string) []shotSpec {
	trial := func(keys ...string) func(*GameState) {
		return func(gs *GameState) {
			gs.saves.dir = filepath.Join(dir, "trial-saves")
			if err := gs.openTrial("../../docs/plan/evidence/ca-6-renown.sav"); err != nil {
				panic(err)
			}
			press(gs, keys...)
		}
	}
	return []shotSpec{
		{name: "renown-helm", setup: trial()},
		{name: "renown-quarters", setup: trial("V")},
		{name: "renown-career", setup: trial("V", "C")},
		{name: "renown-deeds", setup: trial("V", "C", "D")},
		{name: "renown-captain", setup: trial("K", "C")},
		{name: "renown-crew", setup: trial("K")},
		{name: "renown-strongbox", setup: trial("3", "Space", "Enter")},
		{name: "renown-title", setup: func(gs *GameState) {
			trial("3", "Space", "Enter")(gs)
			gs.processTick()
			gs.sceneAge = 900
		}},
		{name: "renown-log", setup: trial("3", "Space", "Enter", "G")},
	}
}
