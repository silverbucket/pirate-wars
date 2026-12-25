package main

import (
	"math"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
)

// span says how long the crossing takes, in days or about how many weeks.
func (e passageEstimate) span() string { return economy.Span(e.Days * economy.TicksPerDay) }

type passageEstimate struct {
	Days, Meals, Wages int
	Steps, Shoals      int
	Valid              bool
}

// estimatePassage holds the current wind and crew performance steady.
// Supplies are requirements for the crossing, even if stores run short.
func (gs *GameState) estimatePassage(path []common.Coordinates) passageEstimate {
	if len(path) == 0 || gs.clock == nil {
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

	// Count months turning through the arrival tick before rounding the
	// duration. Every second one is payday. Include outstanding pay only once.
	now, month := gs.clock.CurrentTick(), economy.TicksPerMonth
	start, end := now/month, (now+ticks)/month
	return passageEstimate{
		Days:  economy.Days(ticks),
		Meals: end - start,
		Wages: gs.stores.Arrears + (end/2-start/2)*crewPay(gs.company.Hands),
		Steps: len(path), Shoals: shoals, Valid: true,
	}
}
