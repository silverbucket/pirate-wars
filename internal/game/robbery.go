package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
)

const signalTicks = 8

func (gs *GameState) signalling(id string) bool {
	return slices.ContainsFunc(gs.pirates, func(p *pirateState) bool { return p.Mode == "signal" && p.Target == id })
}

// Each trader has one aggressor. Its saved target reserves both ships until
// the deadline, regardless of where the player is or how fast time runs.
func (gs *GameState) traderContact() {
	p := gs.pirate
	if p == nil || (p.Mode != "close" && p.Mode != "signal") || p.Target == gs.player.GetID() {
		return
	}
	n := gs.npcs.GetByID(p.Target)
	if !gs.raidTarget(n) || gs.engagement().ID == p.Target {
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
		if gs.onRun(n) && gs.pirateRange() <= flagRange && !gs.resting() && gs.months.remaining == 0 {
			gs.interrupt(Stop{Reason: stopNews, Level: stopPause, Text: p.surname() + " has stopped " + n.GetName() + "."})
		}
		return
	}
	if gs.clock.CurrentTick() < p.ResolveTick {
		return
	}
	result := n.GetName() + " held off " + p.Ship.GetName()
	if n.TraderHands() < shortCrew && p.Way != boardsOnHail || gs.robberyWinner(n) > 0 {
		good, taken := gs.takePirateShare(n)
		dest, _ := n.DestinationTown()
		result = fmt.Sprintf("%s took %d %s from %s · %d left for %s", p.surname(), taken, good, n.GetName(), n.LoadSize(), dest.GetName())
		if gs.onRun(n) {
			result = fmt.Sprintf("%s took %s. %s has %d left for %s.", p.surname(), crates(taken), n.GetName(), powder(n), dest.GetName())
		} else if gs.siegePending() && dest.GetID() == gs.siege.Port && good == economy.GoodPowder {
			result = fmt.Sprintf("%s took %d crates. Press N to carry your powder to %s.", p.surname(), taken, dest.GetName())
		}
	}
	if gs.pirateRange() <= flagRange && tilesApart(n.GetPos(), gs.player.GetPos()) <= flagRange && gs.openWater(gs.player.GetPos(), n.GetPos()) {
		gs.record(logEntry{Event: logEvent(result)})
		gs.setNotice(result)
	}
	gs.releasePirate()
}
