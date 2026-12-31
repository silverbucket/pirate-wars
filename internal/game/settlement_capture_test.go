//go:build capture

package game

func settlementShots(dir string) []shotSpec {
	visit := func(trial string, keys ...string) func(*GameState) {
		return func(gs *GameState) {
			gs.saves.dir = dir
			if err := gs.openTrial("../../docs/plan/evidence/cf-8-" + trial + ".sav"); err != nil {
				panic(err)
			}
			press(gs, keys...)
		}
	}
	sail := func(gs *GameState, ticks int) {
		for range ticks {
			if gs.paused {
				press(gs, "Space")
			}
			sailTick(gs)
		}
	}
	drawOff := func(gs *GameState) {
		at := gs.linePort().GetPos()
		at.Y -= lineRadius + 1
		gs.navy.SetPos(at)
		gs.navy.Line.DrewOff = true
		sail(gs, 1)
	}
	lastWatch := func(gs *GameState) {
		visit("sable-cove")(gs)
		sail(gs, reliefWatch)
	}
	return []shotSpec{
		{name: "cf-8-landing-orders", setup: visit("sable-cove")},
		{name: "cf-8-landing-plan", setup: visit("sable-cove", "Q")},
		{name: "cf-8-landing-return", setup: func(gs *GameState) {
			visit("sable-cove", "Q", "Enter")(gs)
			sailLanding(gs, 2000, 2, false)
			gs.endLanding()
		}},
		{name: "cf-8-landing-pier", setup: func(gs *GameState) {
			lastWatch(gs)
			press(gs, "E", "Enter")
			sailLanding(gs, 180, 2, false)
		}},
		{name: "cf-8-look-far", setup: approachFrame(dir, 14, 3)},
		{name: "cf-8-look-partial", setup: approachFrame(dir, 14, 1)},
		{name: "cf-8-look-turn", setup: func(g *GameState) {
			approachFrame(dir, 14, 3)(g)
			press(g, "A")
		}},
		{name: "cf-8-look-right", setup: func(g *GameState) {
			approachFrame(dir, 14, 3)(g)
			press(g, "D")
		}},
		{name: "cf-8-look-stocked", setup: func(g *GameState) {
			approachFrame(dir, 14, 0)(g)
			g.linePort().Market().SetStock(g.navy.Line.Good, reliefLot, g.economyCfg)
		}},
		{name: "cf-8-look-near", setup: approachFrame(dir, 9, 3)},
		{name: "cf-8-look-north", setup: func(g *GameState) {
			approachFrame(dir, 18, 3)(g)
			northernApproach(g)
			press(g, "R")
			for range 2000 {
				if g.paused {
					break
				}
				g.advanceTravel(60)
			}
		}},
		{name: "cf-8-look-arrived", setup: approachFrame(dir, 1, 3)},
		{name: "cf-8-look-furl", setup: func(g *GameState) {
			approachFrame(dir, 8, 3)(g)
			clickOn(g, g.lineButtons()[2].rect)
		}},
		{name: "cf-8-look-buoys", setup: approachFrame(dir, 4, 3)},
		{name: "cf-8-look-empty", setup: approachFrame(dir, 10, 0)},
		{name: "cf-8-watch-boats", setup: lastWatch},
		{name: "cf-8-watch-close", setup: func(gs *GameState) { sail(gs, reliefWatch-4) }},
		{name: "cf-8-watch-fall", setup: func(gs *GameState) { sail(gs, 4) }},
		{name: "cf-8-watch-quay", setup: func(gs *GameState) {
			lastWatch(gs)
			press(gs, "Enter")
		}},
		{name: "cf-8-watch-terms", setup: func(gs *GameState) { press(gs, "F") }},
		{name: "cf-8-watch-armed", setup: func(gs *GameState) {
			press(gs, "Tab", "Enter", "V", "Escape", "Escape")
			sail(gs, reliefWatch/2)
		}},
		{name: "cf-8-watch-held", setup: func(gs *GameState) { sail(gs, reliefWatch/2) }},
		{name: "cf-8-watch-treaty", setup: func(gs *GameState) {
			lastWatch(gs)
			press(gs, "Enter", "F", "Tab", "Tab", "Enter", "Escape")
		}},
		{name: "cf-8-watch-lure", setup: func(gs *GameState) {
			lastWatch(gs)
			drawOff(gs)
		}},
		{name: "cf-8-shore", setup: visit("sable-cove")},
		{name: "cf-8-quay", setup: func(gs *GameState) { press(gs, "Enter") }},
		{name: "cf-8-terms", setup: func(gs *GameState) { press(gs, "F") }},
		{name: "cf-8-market", setup: func(gs *GameState) { press(gs, "Tab", "Enter") }},
		{name: "cf-8-stock", setup: func(gs *GameState) { press(gs, "V") }},
		{name: "cf-8-thanks", setup: func(gs *GameState) { press(gs, "Escape", "F") }},
		{name: "cf-8-held", setup: func(gs *GameState) {
			press(gs, "Escape", "Escape")
			sail(gs, reliefWatch)
		}},
		{name: "cf-8-revisit", setup: func(gs *GameState) { press(gs, "Enter", "F") }},
		{name: "cf-8-runner", setup: func(gs *GameState) {
			visit("sable-cove")(gs)
			gs.navy.Line.Carried = reliefLot // Stage a successful crossing.
			press(gs, "Enter", "F", "Tab", "Enter", "V", "Escape", "Escape")
			sail(gs, reliefWatch)
		}},
		{name: "cf-8-partial", setup: func(gs *GameState) {
			visit("sable-cove")(gs)
			gs.navy.Line.Carried = reliefLot
			gs.linePort().Market().SetStock(gs.navy.Line.Good, 2, gs.economyCfg)
			press(gs, "Enter", "F", "Tab", "Enter", "V")
		}},
		{name: "cf-8-renewed", setup: func(gs *GameState) {
			visit("sable-cove")(gs)
			gs.navy.Line.Rewarded, gs.navy.Line.Sold = true, reliefLot
			press(gs, "Enter", "F", "Tab", "Enter")
		}},
		{name: "cf-8-warning", setup: func(gs *GameState) {
			visit("sable-cove", "Enter", "F", "Tab", "Enter")(gs)
			gs.hold.Cargo.SetStolen(gs.navy.Line.Good, 1)
			gs.contrabandOpen = true
		}},
		{name: "cf-8-lure", setup: func(gs *GameState) {
			visit("sable-cove")(gs)
			drawOff(gs)
		}},
		{name: "cf-8-early", setup: func(gs *GameState) {
			visit("sable-cove")(gs)
			gs.navy.Line.Carried = reliefLot
			press(gs, "Enter", "F", "Tab", "Enter", "V", "Escape", "Escape")
			drawOff(gs)
		}},
		{name: "cf-8-customs", setup: visit("sable-cove", "Enter", "F", "Tab", "Tab", "Enter")},
		{name: "cf-8-inspectors", setup: func(gs *GameState) { press(gs, "F") }},
		{name: "cf-8-offer", setup: func(gs *GameState) {
			visit("sable-cove")(gs)
			gs.diplomacy.Channel.Next += season // Stage an earlier offer in the war.
			press(gs, "Enter", "F", "Tab", "Tab", "Enter", "F")
		}},
		{name: "cf-8-loss", setup: func(gs *GameState) {
			visit("sable-cove", "Space")(gs)
			sail(gs, 2*reliefWatch)
		}},
		{name: "cf-8-surrender", setup: func(gs *GameState) { press(gs, "Enter") }},
		{name: "cf-8-governor", setup: func(gs *GameState) { press(gs, "F") }},
		{name: "cf-8-return", setup: visit("restoration", "Enter", "F")},
		{name: "cf-8-restored", setup: func(gs *GameState) { press(gs, "Tab", "Enter") }},
		{name: "cf-8-home", setup: func(gs *GameState) { press(gs, "F") }},
	}
}

func approachFrame(dir string, d, load int) func(*GameState) {
	return func(g *GameState) {
		g.saves.dir = dir
		if err := g.openTrial("../../docs/plan/evidence/cf-8-approach.sav"); err != nil {
			panic(err)
		}
		g.hold.Cargo.Set(g.navy.Line.Good, load)
		p := g.linePort()
		press(g, "Space", "R")
		for i := 0; i < 3500 && !g.paused && tilesApart(g.player.GetPos(), p.GetPos()) > d; i++ {
			g.advanceTravel(60)
		}
	}
}
