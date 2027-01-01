package game

import (
	"time"

	"pirate-wars/internal/economy"
)

type monthPassage struct {
	remaining int
	reason    string
}

// passMonths starts time ashore. The caller owns the scene and the berth
// for re-entry. No flagship, pursuit or customs encounter sails in its place.
func (gs *GameState) passMonths(n int, reason string) {
	if n <= 0 || gs.months.remaining != 0 {
		return
	}
	if gs.chaser() == nil {
		gs.dropCutter() // One bound for home is long gone by the time you sail.
	}
	gs.months = monthPassage{remaining: n * economy.TicksPerMonth, reason: reason}
}

// Frame size affects drawing only. Stop on a whole tick even on slow devices.
func (gs *GameState) advanceMonths(limit int) {
	deadline := time.Now().Add(8 * time.Millisecond)
	for limit > 0 && gs.months.remaining > 0 {
		gs.worldTick()
		gs.months.remaining--
		if gs.captainLost {
			gs.months.remaining = 0
			return
		}
		limit--
		if !time.Now().Before(deadline) {
			break
		}
	}
	if gs.months.remaining == 0 && gs.loss.pending {
		gs.finishRescue()
	}
	if gs.months.remaining == 0 && gs.season.active {
		gs.finishSeason()
	}
}

func (gs *GameState) calendarAndMarkets() {
	gs.clock.Tick()
	gs.settleSiege()
	gs.settlementTick()
	gs.clearPlunder()

	if gs.clock.CurrentTick()%economy.TicksPerMonth == 0 {
		ports := gs.towns.GetTowns()
		for i := range ports {
			ports[i].SettleMonth(gs.economyCfg, gs.campaignOrder(&ports[i]))
		}
		gs.treatyTick()
		gs.forgiveCharges()
		gs.postLine()
		gs.imports = nil
	}
}
