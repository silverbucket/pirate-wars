package game

import (
	"math"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/mutiny"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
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
	if !gs.onStation(p) || gs.cutter != nil || gs.chaser() != nil || gs.boatAway() || gs.pursuit.Waiting != 0 || gs.siegePending() ||
		gs.resting() || gs.inScene() || gs.wind.Strength == 0 || gs.company.readyHands() < 2 || gs.fortPanelVisible() {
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
// A demand alongside reserves the merchant until the crews part.
func (gs *GameState) canEngageBrig() bool {
	return gs.sightedCrossing() && gs.navyRange() <= 3 && !gs.signalling(gs.navy.Line.Runner)
}

func (gs *GameState) engageBrig() {
	if gs.fighting() || !gs.canEngageBrig() {
		return
	}
	n := gs.navy
	ids := gs.shipIDs
	watch := n.Combat
	if watch.ID == "" {
		watch = brigWatch{ids.Next(), ship.Armed(ship.Brig), 24}
	}
	foe := n.captain(watch)
	d := gs.voyageEscort(foe)
	if d == nil {
		gs.setNotice("We need a free berth and a clear sight of the brig.")
		return
	}
	gs.shipIDs, n.Combat = ids, watch
	gs.npcs.SetPatrol(foe)
	gs.lineReport, gs.heldNotice = 0, ""
	gs.enterBattle(foe, d)
}

// The map and mail use the permanent navy slot. A brig needs its own
// identity to keep her damage and magazine if she sails again or is taken.
type brigWatch struct {
	ID     string
	Vessel ship.Ship
	Hands  int
}

func (n *navalPatrol) captain(w brigWatch) *npc.Npc {
	i := factionIndex(n.flag)
	return npc.NewPatrol(w.ID, patrolCaptains[i].name, common.Flags[i], n.GetPos(), n.GetFacing(), n.GetLastSpeed(), w.Vessel, w.Hands)
}

func (gs *GameState) restoreEscort(scene *scene) bool {
	n := gs.navy
	if n == nil || n.Combat == (brigWatch{}) {
		return true
	}
	w := n.Combat
	if n.Line.Port == "" || !gs.shipIDs.Issued(w.ID) || w.ID == gs.player.GetID() || w.ID == gs.blockade.ID || gs.npcs.GetByID(w.ID) != nil || gs.prizeByID(w.ID) != nil ||
		!w.Vessel.Valid() || w.Vessel.Hull != ship.Brig || w.Vessel.H == 0 || w.Hands < 1 || w.Hands > 24 {
		return false
	}
	if gs.pursuit.ID == w.ID || scene != nil && scene.Kind == defeatScene && scene.Battle.Rival == w.ID {
		if gs.cutter != nil || gs.pursuit.ID == w.ID && (!gs.fighting() || scene != nil) {
			return false
		}
		gs.npcs.SetPatrol(n.captain(w))
	}
	return true
}

func (gs *GameState) voyageEscort(foe *npc.Npc) *duel {
	n, r, p := gs.navy, gs.visibleRunner(), gs.linePort()
	at, shore, ok := gs.escortBerth(r)
	if !ok {
		return nil
	}
	setup := gs.battleSetup(foe)
	setup.Blockade = &rules.Blockade{Escort: true, ReliefHands: r.TraderHands(), Route: &rules.EscortRoute{
		Pursuing: n.Line.Inbound || gs.brigPursuing(),
		Start:    battlePoint(r.GetPos()), Heading: 45 * float64(r.GetFacing()), Hull: battleHulls[r.Condition().Hull], Berth: battlePoint(at),
	}}
	fight, err := rules.New(setup)
	if err != nil {
		return nil
	}
	delta := battlePoint(shore).Sub(battlePoint(at))
	e := &escortEncounter{portFlag: p.GetFlag(), berth: at, pierAngle: math.Atan2(delta.Y, delta.X), merchant: common.ShortCaptainName(r.GetName()), port: p.GetName(), flag: n.flag, crates: r.TraderAmount(), good: n.Line.Good}
	return newDuel(&duel{voyage: true, leader: gs.battleLeader(setup), fight: fight, escort: e, slow: true, foe: rival{name: foe.GetName(), ship: n.flag + " brig", deck: mutiny.WarBrig}})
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

// partEscort runs inside settleBattle after spending rounds and applying
// wounds. A cargo can belong to only one hold, port or prize at a time.
func (gs *GameState) partEscort(foe *npc.Npc, you, them rules.After) (loot economy.Manifest) {
	n, e := gs.navy, gs.duel.escort
	c, _ := gs.duel.fight.Channel()
	n.Line.CoveredRunner = n.Line.CoveredRunner || e.engaged
	gs.settleCrossing(c)
	if c.Resolved() {
		gs.checkBounty(true)
		gs.expireReceipts()
	}
	if n.Line.Seized > 0 {
		gs.record(logEntry{Event: logEvent("The " + e.flag + " brig took " + cargoUnits(e.good, n.Line.Seized) + " from " + e.merchant + ".")})
	}
	gs.partShips(foe, you, them)
	gs.player.SetSail(sailing.SailFurled)
	n.Line.Inbound, n.Line.DrewOff = false, false
	n.Line.TurnedBack = true
	if you.Outcome == rules.Afloat {
		gs.npcs.SetPatrol(nil)
	}
	if them.Outcome == rules.Afloat {
		n.SetPos(foe.GetPos())
		n.SetHeading(foe.GetFacing())
		n.SetLastSpeed(0)
		n.Combat.Vessel, n.Combat.Hands = foe.Condition(), max(1, them.Ready)
		return
	}
	if !c.Resolved() && n.Line.Deadline == 0 && you.Outcome == rules.Afloat {
		l := n.Line
		gs.covered = escortLeg{l.Port, l.Runner, l.Leg, l.Month, l.Good}
	}
	if n.Line.Seized > 0 && them.Outcome != rules.Sunk {
		if gs.takeReason() == "" {
			loot[n.Line.Good] = n.Line.Seized
		} else {
			e.recovered = gs.hold.Cargo.Add(n.Line.Good, n.Line.Seized)
		}
	}
	gs.loseMail(navyID)
	gs.navy = nil
	return
}

// A victory can precede the merchant's arrival. Remember just this leg
// after removing the patrol, never an award or a promise to unload.
type escortLeg struct {
	Port, Runner string
	Leg, Month   int
	Good         economy.Good
}

func (l escortLeg) active(gs *GameState) bool {
	if l.Runner == "" || l.Month != gs.month() || lineFlag(l.Month) == "" {
		return false
	}
	r := gs.npcs.GetByID(l.Runner)
	if r == nil || r.Shipment() != l.Leg || r.TraderAmount() == 0 || r.TraderGood() != l.Good {
		return false
	}
	p, ok := r.DestinationTown()
	return ok && p.GetID() == l.Port && p.Industry().Demand == l.Good && p.GetFlag() == rivalFlag(lineFlag(l.Month))
}

func (gs *GameState) escortAftermath() string {
	e := gs.duel.escort
	switch {
	case gs.inScene():
		return "Your crew await news of their fate."
	case e.prize && e.statement:
		return "Your crew took the brig. Send " + e.merchant + "’s statement from the Port Office."
	case e.prize:
		return "Your crew took the brig. You can give her orders in Ships."
	case e.statement:
		return "Send " + e.merchant + "’s statement from the Port Office to seek a truce."
	case gs.navy == nil && gs.duel.fight.Result().Ships[rules.B].Outcome != rules.Sunk && gs.takeReason() != "":
		return "You have too few fit hands to keep the brig."
	default:
		return "Your crew will need two days to get back under way."
	}
}
