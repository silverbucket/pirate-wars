package main

import (
	"fmt"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/npc"
)

const signalTicks = 8

func (gs *GameState) signalling(id string) bool {
	p := gs.pirate
	return p != nil && p.Mode == "signal" && p.Target == id
}

// There is one aggressor. Its saved target reserves both ships until
// the deadline, regardless of where the player is or how fast time runs.
func (gs *GameState) traderContact() {
	p := gs.pirate
	if p == nil || (p.Mode != "close" && p.Mode != "signal") || p.Target == gs.player.GetID() {
		return
	}
	n := gs.npcs.GetByID(p.Target)
	if n == nil || n.Response() != npc.NoDemand || n.TraderAmount() < 2 || gs.engagement().ID == p.Target {
		gs.releasePirate()
		return
	}
	if p.Mode == "close" {
		if !common.IsPositionAdjacent(n.GetPos(), p.Ship.GetPos()) {
			return
		}
		if gs.sheltered(n.GetPos()) || gs.sheltered(p.Ship.GetPos()) {
			gs.releasePirate()
			return
		}
		p.Mode, p.ResolveTick = "signal", gs.clock.CurrentTick()+signalTicks
		return
	}
	if gs.clock.CurrentTick() < p.ResolveTick {
		return
	}
	result := n.GetName() + " held off Silas Crane"
	if n.TraderHands() < 10 || gs.robberyWinner(n) > 0 {
		good := n.TraderGood()
		taken := n.PayPirate(p.Ship.Condition().Specs().Hold)
		p.Cargo[good] += taken
		dest, _ := n.DestinationTown()
		result = fmt.Sprintf("Crane took %d %s from %s · %d left for %s", taken, good, n.GetName(), n.TraderAmount(), dest.GetName())
	}
	if gs.pirateRange() <= flagRange && tilesApart(n.GetPos(), gs.player.GetPos()) <= flagRange && gs.openWater(gs.player.GetPos(), n.GetPos()) {
		gs.record(logEntry{Event: logEvent(result)})
		gs.setNotice(result)
	}
	gs.releasePirate()
}
