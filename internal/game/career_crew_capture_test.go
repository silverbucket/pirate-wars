//go:build capture

package game

import (
	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
)

func careerCrewShots() []shotSpec {
	keys := func(gs *GameState, seq ...string) {
		for _, key := range seq {
			gs.handleKeyPress(key)
		}
	}
	steps := []shotSpec{
		{name: "career-crew-board", setup: func(gs *GameState) { keys(gs, "K") }},
		{name: "career-crew-post", setup: func(gs *GameState) { keys(gs, "P") }},
		{name: "career-crew-sails", setup: func(gs *GameState) { keys(gs, "Escape", "N") }},
		{name: "career-crew-focus", setup: func(gs *GameState) { gs.refreshActionBar(); keys(gs, "Tab") }},
		{name: "career-crew-guns", setup: func(gs *GameState) { keys(gs, "8") }},
		{name: "career-crew-hire", setup: func(gs *GameState) { keys(gs, "7", "K", "Enter", "H") }},
		{name: "career-crew-stores", setup: func(gs *GameState) { keys(gs, "A", "U") }},
		{name: "career-crew-review", setup: func(gs *GameState) { keys(gs, "4") }},
		{name: "career-crew-stocked", setup: func(gs *GameState) { keys(gs, "B", "U") }},
		{name: "career-crew-offer", setup: func(gs *GameState) {
			if err := gs.openTrial("../../docs/plan/evidence/career-crew.sav"); err != nil {
				panic(err)
			}
			keys(gs, "Y")
		}},
		{name: "career-crew-hover", hover: "Appoint Hailey", setup: func(*GameState) {}},
		{name: "career-crew-captain", setup: func(gs *GameState) { keys(gs, "O") }},
		{name: "career-crew-roster", setup: func(gs *GameState) { keys(gs, "F"); readScene(gs) }},
		{name: "career-crew-posts", setup: func(gs *GameState) { keys(gs, "Escape", "K") }},
		{name: "career-crew-prize", setup: func(gs *GameState) { keys(gs, "K", "O", "1") }},
		{name: "career-crew-speed", setup: func(gs *GameState) { keys(gs, "2") }},
		{name: "career-crew-command", setup: func(gs *GameState) { keys(gs, "C", "K") }},
		{name: "career-crew-swapped", setup: func(gs *GameState) { keys(gs, "K") }},
		{name: "career-crew-frigate", setup: func(gs *GameState) {
			keys(gs, "C", "Enter")
			gs.flagship = ship.New(ship.Frigate)
			gs.stowHold()
			gs.company.Hands = 90 + gs.company.prizeHands
			keys(gs, "K", "N")
		}},
		{name: "career-crew-appointed", setup: func(gs *GameState) {
			if err := gs.openTrial("../../docs/plan/evidence/career-crew.sav"); err != nil {
				panic(err)
			}
			// Stage a trusted navigator and two recruits, then buy and
			// dispatch a trading sloop using the usual shipwright orders.
			c := &gs.company
			c.Officers = append(c.Officers, gs.recruits[:2]...)
			c.Officers[1].Post = gunner
			setTrust(c, &c.Officers[0], 3)
			gs.hold.Cargo.Add(economy.GoodRum, 5)
			keys(gs, "Enter", "S", "L", "N", "B")
			gs.openFirstShip()
		}},
		{name: "career-crew-dispatched", setup: func(gs *GameState) {
			keys(gs, "Enter", "O", "Left", "D")
			gs.openFirstShip()
		}},
	}

	// The runner filters frames by name. Replay any skipped inputs before
	// drawing the next selected frame, including a standalone capture.
	frames := make([]shotSpec, len(steps))
	next := 0
	for i, step := range steps {
		frames[i] = shotSpec{name: step.name, hover: step.hover, setup: func(gs *GameState) {
			for next <= i {
				steps[next].setup(gs)
				next++
			}
		}}
	}
	return frames
}
