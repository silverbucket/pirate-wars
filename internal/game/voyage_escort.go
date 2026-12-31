package game

import (
	"math"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/mutiny"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

// Pick a free berth on the merchant's side of the town. Keep the tile
// behind the pier so the warehouses face inland on any coast.
func (gs *GameState) escortBerth(r *npc.Npc) (berth, shore common.Coordinates, ok bool) {
	p := gs.linePort()
	taken := gs.buildOccupancy()
	best := math.Inf(1)
	for _, tile := range p.GetPositions() {
		for _, dir := range common.Directions {
			at := common.AddDirection(tile, dir)
			if !gs.world.InOcean(at) || at == gs.player.GetPos() || taken.IsOccupied(at, r.GetID()) || gs.towns.AdjacentTown(at, gs.world) != p {
				continue
			}
			d := battlePoint(at).Distance(battlePoint(r.GetPos()))
			if dir.X != 0 && dir.Y != 0 {
				d += rules.CellSize
			}
			if !gs.openWater(r.GetPos(), at) {
				d += 2 * rules.CellSize
			}
			if d < best {
				best, berth, shore, ok = d, at, tile, true
			}
		}
	}
	return
}

// The runner, guard and berth must still be present when the order
// reaches the helm. An inspection already alongside takes precedence.
func (gs *GameState) sightedCrossing() bool {
	p := gs.linePort()
	if gs.lineTrial == "" || !gs.onStation(p) || gs.cutter != nil || gs.fighting() || gs.resting() || gs.inScene() || gs.wind.Strength == 0 || gs.company.readyHands() < 2 || gs.fortPanelVisible() {
		return false
	}
	l := gs.navy.Line
	if l.Hooked || l.Inspection > 0 || l.Cleared || !gs.canExamine(gs.navy.GetPos()) || !gs.openWater(gs.player.GetPos(), gs.navy.GetPos()) {
		return false
	}
	r := gs.visibleRunner()
	if r == nil || r.TraderHands() < 1 || p.Alongside(r.GetPos()) {
		return false
	}
	dest, ok := r.DestinationTown()
	return ok && dest.GetID() == l.Port
}

// Close on the voyage map first. Beyond three tiles even a fresh
// sloop can be outside round shot range when the search ends.
func (gs *GameState) canEngageBrig() bool {
	return gs.sightedCrossing() && gs.navyRange() <= 3
}

func (gs *GameState) engageBrig() {
	if !gs.canEngageBrig() {
		return
	}
	n, r, p := gs.navy, gs.visibleRunner(), gs.linePort()
	at, shore, ok := gs.escortBerth(r)
	if !ok {
		gs.setNotice("Every berth is occupied. Wait for a ship to clear the quay.")
		return
	}
	i := factionIndex(n.flag)
	foe := npc.NewPatrol(navyID, patrolCaptains[i].name, common.Flags[i], n.GetPos(), n.GetFacing(), n.GetLastSpeed(), ship.Armed(ship.Brig), 24)
	setup := gs.battleSetup(foe)
	setup.Blockade = &rules.Blockade{Escort: true, ReliefHands: r.TraderHands(), Route: &rules.EscortRoute{
		Pursuing: n.Line.Inbound || gs.brigPursuing(),
		Start:    battlePoint(r.GetPos()), Heading: 45 * float64(r.GetFacing()), Hull: battleHulls[r.Condition().Hull], Berth: battlePoint(at),
	}}
	fight, err := rules.New(setup)
	if err != nil {
		gs.setNotice("We need a clear sight of the brig before we can engage.")
		return
	}
	delta := battlePoint(shore).Sub(battlePoint(at))
	e := &escortTrial{charted: true, berth: at, pierAngle: math.Atan2(delta.Y, delta.X), merchant: firstName(r.GetName()), port: p.GetName(), flag: n.flag, crates: r.TraderAmount(), goods: n.Line.Good.String()}
	gs.duel = newDuel(&duel{fight: fight, escort: e, slow: true, foe: rival{name: foe.GetName(), ship: n.flag + " brig", deck: mutiny.WarBrig}})
	gs.notice = notice{}
	ViewType = world.ViewTypeBattle
}

func (d *duel) harbourView(ease float64, still bool) {
	c, _ := d.fight.Channel()
	lo, hi := c.Quay, c.Quay
	for _, p := range []rules.Vec{c.Merchant, d.now.You.Position, d.now.Foe.Position} {
		lo.X, lo.Y = min(lo.X, p.X), min(lo.Y, p.Y)
		hi.X, hi.Y = max(hi.X, p.X), max(hi.Y, p.Y)
	}
	zoom := min(46, 840/max(1, hi.X-lo.X), 365/max(1, hi.Y-lo.Y))
	mid := lo.Add(hi).Scale(.5)
	mid.Y += 8 / zoom
	d.frameAt(mid, zoom, ease, still)
}
