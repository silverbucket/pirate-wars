package npc

import (
	"pirate-wars/internal/common"
	"pirate-wars/internal/ship"
)

// Contact is what a captain can observe about another sail. No manifest,
// orders, skills or purse cross the decision boundary.
type Contact struct {
	ID       string
	Position common.Coordinates
	Heading  common.Facing
	Hull     ship.HullID
	LoadBand int
}

func Sight(id string, pos common.Coordinates, heading common.Facing, hull ship.HullID, units, capacity int) Contact {
	band := 0
	switch {
	case units <= 0:
	case units*2 >= capacity:
		band = 3
	case units*4 >= capacity:
		band = 2
	default:
		band = 1
	}
	return Contact{id, pos, heading, hull, band}
}

func (n *Npc) Contact() Contact {
	return Sight(n.GetID(), n.GetPos(), n.GetFacing(), n.vessel.Hull, n.Manifest().Used()+n.parcel.Space(), n.vessel.Specs().Hold)
}

type Goal uint8

const (
	Deliver Goal = iota
	Exchange
	Close
	Flee
	Wait
	Flank
)

// Intent is a single tick's order. The route and the battle that produced
// it are saved, so loading needs no separate copy of a pending order.
type Intent struct {
	Goal   Goal
	Target Contact
}

func (n *Npc) decide(player Contact, battle Engagement) Intent {
	if battle.ID == n.GetID() {
		goal := Close
		if battle.Pace == 0 {
			goal = Wait
		} else if battle.Flee {
			goal = Flee
		}
		return Intent{Goal: goal, Target: player}
	}
	if n.agenda.tradeRoute[n.agenda.tradeTarget].Alongside(n.GetPos()) {
		return Intent{Goal: Exchange}
	}
	return Intent{Goal: Deliver}
}

// Decide reads the start of the tick. Only the subsequent movement pass
// spends random draws, reserves tiles and settles trades in sailing order.
func (ns *Npcs) Decide(player Contact, battle Engagement) {
	for i := range ns.list {
		n := &ns.list[i]
		n.intent = n.decide(player, battle)
	}
}

// Signal suspends this tick's delivery without changing the route.
func (n *Npc) Signal() { n.intent = Intent{Goal: Wait} }

// Flank orders one step around a patrol without changing the buyer or cargo.
func (n *Npc) Flank(at common.Coordinates) {
	if n.intent.Goal == Deliver {
		n.intent = Intent{Goal: Flank, Target: Contact{Position: at}}
	}
}
