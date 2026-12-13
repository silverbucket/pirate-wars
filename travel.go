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

func (gs *GameState) cycleRate() {
	if gs.travelRate >= 8 {
		gs.travelRate = 1
		return
	}
	if reason := gs.slowReason(); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.travelRate *= 2
}

func (gs *GameState) slowReason() string {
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
	delta := common.FacingToDelta(gs.player.GetFacing())
	for range 2 {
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
	if ViewType != world.ViewTypeMainMap || gs.paused {
		gs.travelRate = 1
		return false
	}
	interval := gs.sailingCfg.TickMS * tps
	gs.tickProgress += 1000 * gs.travelRate
	advanced := false
	// Bound work even with a custom tick shorter than an update.
	for range 8 {
		if gs.tickProgress < interval {
			break
		}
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
	gs.tickProgress %= interval
	return advanced
}

func (gs *GameState) travelLabel() string {
	if gs.paused {
		return "PAUSED"
	}
	return fmt.Sprintf("Time %dx", gs.travelRate)
}
