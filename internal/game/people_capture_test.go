//go:build capture

package game

import (
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

// peopleShots follows one officer from hiring to meeting them again at sea.
func peopleShots() []shotSpec {
	sail := func(gs *GameState, most int, until func() bool) {
		for range most {
			if until() {
				return
			}
			gs.paused, ViewType = false, world.ViewTypeMainMap
			gs.processTick()
		}
	}
	steps := []shotSpec{
		{name: "people-1-favour", setup: func(gs *GameState) {
			ports := gs.towns.GetTowns()
		port:
			for i := 2; i < len(ports); i++ {
				if gs.recruits[i].goal() != findWreck || ports[i].Market().Stock(economy.GoodRum) < 1 {
					continue
				}
				for _, tile := range ports[i].GetPositions() {
					for _, pos := range gs.world.GetAdjacentCoords(tile) {
						if gs.world.InOcean(pos) {
							gs.player.SetPos(pos)
							break port
						}
					}
				}
			}
			press(gs, "Enter", "M", "B", "Escape", "H", "Down", "Enter", "K", "Enter", "Tab")
		}},
		{name: "people-2-friend", setup: func(gs *GameState) { press(gs, "Enter") }},
		{name: "people-3-pay", setup: func(gs *GameState) { press(gs, "Escape", "Escape", "U") }},
		{name: "people-4-mutiny", setup: func(gs *GameState) {
			gs.closeDock()
			gs.stores.Morale = 12
			ViewType = world.ViewTypeMutiny
		}},
		{name: "people-5-part", setup: func(gs *GameState) {
			ViewType = world.ViewTypeMainMap
			gs.stores.Morale, gs.stores.Food, gs.hold.Gold = 75, 8, 60
			press(gs, "Enter", "K")
			gs.openPerson(1)
			press(gs, "L")
		}},
		{name: "people-6-hail", setup: func(gs *GameState) {
			press(gs, "Down", "Down", "Enter")
			if gs.company.Former.Hero.Name == "" {
				gs.partWays()
			}
			gs.closeDock()
			f := &gs.company.Former
			sail(gs, 400, func() bool { return f.Ship != "" })
			ship := gs.npcs.GetByID(f.Ship)
			for _, pos := range gs.world.GetAdjacentCoords(gs.player.GetPos()) {
				if gs.world.InOcean(pos) && !gs.buildOccupancy().IsOccupied(pos, "") {
					ship.SetPos(pos)
					break
				}
			}
			gs.stores.Food = 4
			gs.hailShip(ship)
		}},
		{name: "people-7-robbed", setup: func(gs *GameState) {
			ship := gs.npcs.GetByID(gs.company.Former.Ship)
			gs.closeHail()
			gs.rememberSeizure(ship)
			gs.rememberSeizure(ship)
			gs.hailShip(ship)
		}},
	}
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
