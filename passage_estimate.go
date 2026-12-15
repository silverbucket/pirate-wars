package main

import (
	"math"

	"pirate-wars/cmd/common"
)

type passageEstimate struct {
	Hours, Meals, Wages int
	Steps, Shoals       int
	Valid               bool
}

// estimatePassage holds the current wind and crew performance steady.
// Supplies are requirements for the crossing, even if stores run short.
func (gs *GameState) estimatePassage(path []common.Coordinates) passageEstimate {
	if len(path) == 0 || gs.clock == nil || gs.clock.TicksPerDay() <= 0 {
		return passageEstimate{}
	}
	from := gs.player.GetPos()
	shoals := 0
	for _, p := range path {
		if !common.Inbounds(p) || !common.IsPositionAdjacent(from, p) || !gs.world.IsPassableByBoat(p) {
			return passageEstimate{}
		}
		if gs.world.GetPositionType(p) == common.TerrainTypeShallowWater {
			shoals++
		}
		from = p
	}
	ticks := gs.passageTicks(path)
	if ticks == math.MaxInt {
		return passageEstimate{}
	}

	// Count midnights through the arrival tick before rounding the duration.
	// Every second midnight is payday. Include outstanding pay only once.
	now, day := gs.clock.CurrentTick(), gs.clock.TicksPerDay()
	start, end := now/day, (now+ticks)/day
	return passageEstimate{
		Hours: (ticks*24 + day - 1) / day,
		Meals: end - start,
		Wages: gs.stores.Arrears + (end/2-start/2)*crewPay(gs.company.Hands),
		Steps: len(path), Shoals: shoals, Valid: true,
	}
}
