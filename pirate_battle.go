package main

import (
	rules "pirate-wars/cmd/battle"
	"pirate-wars/cmd/common"
)

// A boarding threat can be fought with a full hold. No demand, crime or
// room for a merchant's prize is required to defend the ship.
func (gs *GameState) fightPirate() {
	p := gs.pirate
	if p == nil || gs.fighting() || gs.resting() || p.Target != gs.player.GetID() ||
		!common.IsPositionAdjacent(gs.player.GetPos(), p.Ship.GetPos()) {
		return
	}
	d := gs.newBattle(p.Ship)
	if d == nil {
		gs.releasePirate()
		return
	}
	p.Mode = "fight"
	gs.enterBattle(p.Ship, d)
}

// A beaten pirate leaves the roster. A surviving opponent keeps the
// damage and returns home, including when the player loses the ship.
func (gs *GameState) settlePirate(outcome rules.Outcome) {
	if outcome == rules.Afloat {
		gs.releasePirate()
		return
	}
	if gs.company.LastFought == gs.rest.Ship {
		gs.company.LastFought = ""
	}
	gs.rest.Ship = ""
	gs.loseMail(gs.pirate.Ship.GetID())
	gs.npcs.SetPirate(nil)
	gs.pirate = nil
}
