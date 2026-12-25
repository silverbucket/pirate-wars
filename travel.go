package main

import (
	"fmt"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"
)

func (gs *GameState) togglePause() {
	gs.paused = !gs.paused
	gs.travelRate = 1
}

func (gs *GameState) changeRate(rate int) {
	if gs.travelRate >= 8 {
		gs.travelRate = 1
		return
	}
	if reason := gs.slowReason(); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.travelRate = rate
}

func (gs *GameState) slowReason() string {
	if gs.cutter != nil {
		return gs.cutter.name() + " in pursuit · Normal speed only"
	}
	if gs.pursuit.Mode != 0 {
		return "Normal speed while following a ship."
	}
	if gs.course.Active || gs.trip.Due != 0 && gs.player.GetSail() == sailing.SailFurled {
		return ""
	}
	if gs.player.GetSail() == sailing.SailFurled {
		return "Set sail before speeding up."
	}
	pos := gs.player.GetPos()
	if gs.adjacentDockTown() != nil {
		return "Normal speed in harbour."
	}
	for _, ship := range gs.npcs.GetList() {
		if common.IsPositionAdjacent(pos, ship.GetPos()) {
			return "Normal speed. Ship alongside."
		}
	}
	helm := gs.helm
	for range 2 {
		delta := helm.step(gs.bearing())
		pos = common.AddDirection(pos, delta)
		if !common.Inbounds(pos) || !gs.world.IsPassableByBoat(pos) {
			return "Normal speed. Land ahead."
		}
	}
	return ""
}

// advanceTravel runs once per fixed Ebitengine update. The remainder is in
// milliseconds multiplied by updates per second, so no fractional frame is lost.
func (gs *GameState) advanceTravel(tps int) bool {
	if ViewType == world.ViewTypeBattle {
		return gs.advanceDuel(tps)
	}
	if ViewType != world.ViewTypeMainMap || gs.paused {
		gs.travelRate = 1
		return false
	}
	interval := max(1, gs.sailingCfg.TickMS) * tps
	gs.tickProgress += 1000 * gs.travelRate
	advanced := false
	for gs.tickProgress >= interval {
		gs.tickProgress -= interval
		gs.processTick()
		advanced = true
		if gs.travelRate > 1 {
			if reason := gs.slowReason(); reason != "" {
				gs.travelRate = 1
				gs.tickProgress = 0
				gs.setNotice(reason)
				break
			}
		}
	}
	return advanced
}

func (gs *GameState) travelLabel() string {
	if gs.paused {
		return "PAUSED"
	}
	return fmt.Sprintf("Time %dx", gs.travelRate)
}
