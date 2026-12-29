package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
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
	result := n.GetName() + " held off " + p.Ship.GetName()
	if n.TraderHands() < shortCrew && p.Way != boardsOnHail || gs.robberyWinner(n) > 0 {
		good := n.TraderGood()
		taken := n.PayPirate(min(p.share(n.TraderAmount()), p.Cargo.Fits(good, p.Ship.Condition().Specs().Hold)))
		p.Cargo[good] += taken
		dest, _ := n.DestinationTown()
		result = fmt.Sprintf("%s took %d %s from %s · %d left for %s", p.surname(), taken, good, n.GetName(), n.TraderAmount(), dest.GetName())
		if gs.siegePending() && dest.GetID() == gs.siege.Port && good == economy.GoodPowder {
			result = fmt.Sprintf("%s took %d crates. Press N to carry your powder to %s.", p.surname(), taken, dest.GetName())
		}
	}
	if gs.pirateRange() <= flagRange && tilesApart(n.GetPos(), gs.player.GetPos()) <= flagRange && gs.openWater(gs.player.GetPos(), n.GetPos()) {
		gs.record(logEntry{Event: logEvent(result)})
		gs.setNotice(result)
	}
	gs.releasePirate()
}
