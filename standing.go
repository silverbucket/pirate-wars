package main

import (
	"fmt"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
)

const embargoMonths = 2

type reputation struct {
	Score     int
	Reopens   int
	Patrolled bool
}

// Use the same flag order as seeded merchants. An older voyage starts
// neutral. A quiet spell reopens hostile ports without erasing distrust.
type standings [5]reputation

func factionIndex(flag string) int {
	for i, f := range common.Flags {
		if f.Name == flag {
			return i
		}
	}
	return -1
}

func (gs *GameState) standing(flag string) reputation {
	if i := factionIndex(flag); i >= 0 {
		return gs.relations[i]
	}
	return reputation{}
}

func (gs *GameState) changeStanding(flag string, delta int) {
	i := factionIndex(flag)
	if i < 0 {
		return
	}
	r := &gs.relations[i]
	r.Score = max(-2, min(3, r.Score+delta))
	if r.Score == -2 {
		r.Reopens = gs.clock.CurrentTick() + embargoMonths*economy.TicksPerMonth
	} else {
		r.Reopens = 0
		r.Patrolled = false
	}
}

func (gs *GameState) reopenPorts() {
	for i, r := range gs.relations {
		if r.Reopens > 0 && gs.clock.CurrentTick() >= r.Reopens {
			if gs.notice.text == gs.refusal(common.Flags[i].Name) {
				gs.notice = notice{}
			}
			if gs.cutter != nil && gs.cutter.flag == common.Flags[i].Name {
				gs.setNotice(gs.cutter.name() + " recalled · Ports reopened")
				gs.cutter = nil
			}
			gs.relations[i] = reputation{Score: -1}
			if gs.waitPort != "" && gs.retryDue == 0 && gs.towns.GetByID(gs.waitPort).GetFlag() == common.Flags[i].Name {
				p := gs.towns.GetByID(gs.waitPort)
				gs.waitPort = ""
				gs.interrupt(Stop{Level: stopPause, Reason: stopArrival, Text: p.GetName() + " reopened · Enter to dock"})
			}
		}
	}
}

func (s standings) valid(tick, day int) bool {
	for _, r := range s {
		if r.Score < -2 || r.Score > 3 {
			return false
		}
		if r.Score == -2 {
			if r.Reopens <= tick || r.Reopens > tick+embargoMonths*day {
				return false
			}
		} else if r.Reopens != 0 || r.Patrolled {
			return false
		}
	}
	return true
}

func (gs *GameState) refusal(flag string) string {
	return "Hostile standing −2 · " + gs.portStanding(flag)
}

func (gs *GameState) portStanding(flag string) string {
	r := gs.standing(flag)
	if r.Reopens > 0 {
		return fmt.Sprintf("%s · Shut until %s", flag, dueDate(r.Reopens))
	}
	status := "Neutral"
	if r.Score > 0 {
		status = "Friendly"
	} else if r.Score < 0 {
		status = "Wary"
	}
	return fmt.Sprintf("%s · %s %+d", flag, status, r.Score)
}
