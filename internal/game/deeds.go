package game

import (
	"slices"

	"pirate-wars/internal/common"
)

type DeedKind string

const deliveredLetter DeedKind = "delivered letter"

// Deed describes what already happened. Readers never pay out the reward.
type Deed struct {
	ID, Tick          int
	Kind              DeedKind
	Actor, Port, Flag string
	Victim, Authority string
	At                common.Coordinates
	Amount            int

	Event  string  // Deeds from one battle share it and count once for renown.
	Claims []claim // What this could count as. See renown.go.
}

// Dock actions take place between ticks and settle before another action
// (including a save) can run. At sea the whole tick settles together.
func (gs *GameState) happened(d Deed) {
	if gs.readingDeeds {
		panic("a deed reader cannot create another deed")
	}
	gs.progress.LastDeed++
	d.ID, d.Tick = gs.progress.LastDeed, gs.clock.CurrentTick()
	d.Event = gs.event
	gs.deeds = append(gs.deeds, d)
	if len(d.Claims) > 0 {
		gs.talk = append(gs.talk, d)
	}
	if !gs.collectStops {
		gs.finishDeeds()
	}
}

func (gs *GameState) finishDeeds() {
	if len(gs.deeds) == 0 {
		return
	}
	gs.readingDeeds = true
	for _, d := range gs.deeds {
		if d.Kind == demandMade || d.Kind == forceUsed {
			gs.breakPledge(d.Flag)
			gs.witnessDemand(d)
		}
		if d.Kind == deliveredLetter {
			gs.record(logEntry{Event: paidLetter, PortID: d.Port, Gold: d.Amount})
		}
	}
	for _, d := range gs.deeds {
		if d.Kind == deliveredLetter {
			gs.creditDelivery(d)
		}
	}
	for _, d := range gs.deeds {
		if d.Kind == deliveredLetter {
			gs.company.Deliveries++
			for i := range gs.company.Officers {
				if h := gs.company.hero(i); h.Post != "" {
					gs.teach(h)
				}
			}
		}
	}
	gs.readRenown()
	gs.deeds = gs.deeds[:0]
	gs.readingDeeds = false
}

// Career evidence outlives the captain's last 1,500 log entries.
type careerTotals struct {
	LastDeed  int
	SalePorts []string
	Smuggled  int
	Fame      fame
}

func (p *careerTotals) trade(e logEntry) {
	switch e.Event {
	case soldCargo:
		if e.PortID != "" && e.Quantity > 0 && !slices.Contains(p.SalePorts, e.PortID) {
			p.SalePorts = append(p.SalePorts, e.PortID)
		}
	case smuggledCargo:
		p.Smuggled += e.Quantity
	}
}
