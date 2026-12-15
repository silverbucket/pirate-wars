package main

import "pirate-wars/cmd/common"

// Each squall crosses the chart from west to east over four days.
// The track depends only on the seed and clock, preserving wind and trade.
const squallRadius = 32

func (gs *GameState) squallCenter() common.Coordinates {
	period := 4 * gs.clock.TicksPerDay()
	tick := gs.clock.CurrentTick()
	const margin = squallRadius + 16
	return common.Coordinates{
		X: (tick%period)*(common.WorldCols+2*margin)/period - margin,
		Y: margin + int((gs.seed*137+uint64(tick/period)*283)%uint64(common.WorldRows-2*margin)),
	}
}

func (gs *GameState) inSquall(pos common.Coordinates, extra int) bool {
	c := gs.squallCenter()
	dx, dy := pos.X-c.X, pos.Y-c.Y
	r := squallRadius + extra
	return dx*dx+dy*dy <= r*r
}
