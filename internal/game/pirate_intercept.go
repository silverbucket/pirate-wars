package game

// An adjacent hail can interrupt the demand only before the crews commit.
func (gs *GameState) canDivertPirate() bool {
	p := gs.pirate
	return p != nil && p.Mode == "signal" && gs.clock.CurrentTick() < p.ResolveTick &&
		gs.pirateRange() == 1 && !gs.resting() && !gs.fighting()
}

func (gs *GameState) divertPirate() {
	trader := gs.npcs.GetByID(gs.pirate.Target)
	gs.releasePirate() // Give the trader the usual head start after separation.
	p := gs.pirate
	p.Target = gs.player.GetID()
	p.Seen, p.Heading = gs.player.GetPos(), gs.player.GetFacing()
	gs.fightPirate()
	if trader != nil && p.Mode == "fight" {
		r := gs.relationWith(trader)
		r.Defending = true
		gs.remember(trader.GetID(), r, 0)
		gs.beginRelief()
	}
}

func (gs *GameState) hailHint(id, normal string) string {
	if gs.canDivertPirate() {
		return "H · Fight pirate"
	}
	if gs.signalling(id) {
		return "Under threat"
	}
	return normal
}
