package game

import (
	"fmt"
	"math"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/mutiny"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

type escortView int

const (
	escortOpening escortView = iota // follow the fight as soon as the captain sets sail
	escortBattle
	escortOverview // stay wide until the captain switches back
)

// The crossing visible from the helm, either staged or on the voyage chart.
type escortEncounter struct {
	portFlag                       string
	statement, prize               bool
	berth                          common.Coordinates
	pierAngle                      float64
	good                           economy.Good
	approach                       int
	view                           escortView
	quay                           *ebiten.Image
	merchant, port, flag, lastShot string
	engaged, chasing, drewWithGuns bool
	lastShotStep                   int
	hitsTaken                      int
	incoming, damage               string
	incomingUntil                  float64
	resolved                       bool
	crates, unloaded, recovered    int
}

func (gs *GameState) beginEscort() error {
	return gs.escortApproach(0)
}

func (gs *GameState) escortApproach(approach int) error {
	r, p := gs.visibleRunner(), gs.linePort()
	if gs.lineTrial == "" || r == nil || p == nil || gs.duel != nil || r.TraderHands() < 1 {
		return fmt.Errorf("the escort trial needs a merchant approaching a guarded port")
	}
	i := factionIndex(gs.navy.flag)
	foe := npc.NewPatrol(navyID, patrolCaptains[i].name, common.Flags[i], gs.navy.GetPos(), common.FacingW, 0, ship.Armed(ship.Brig), 24)
	setup := gs.battleSetup(foe)
	setup.AtIndigo(r.TraderHands(), approach)
	fight, err := rules.New(setup)
	if err != nil {
		return err
	}
	trial := &escortEncounter{portFlag: p.GetFlag(), approach: setup.Blockade.Approach, merchant: common.ShortCaptainName(r.GetName()), port: p.GetName(), flag: gs.navy.flag, crates: r.TraderAmount(), good: gs.navy.Line.Good}
	gs.duel = newDuel(&duel{fight: fight, escort: trial, slow: true, foe: rival{name: foe.GetName(), ship: gs.navy.flag + " brig", deck: mutiny.WarBrig}})
	gs.notice = notice{}
	ViewType = world.ViewTypeBattle
	return nil
}

func (gs *GameState) toggleEscortView() {
	d := gs.duel
	if d.fight.Done() || d.asking {
		return
	}
	if d.escort.view == escortBattle {
		d.escort.view = escortOverview
	} else {
		d.escort.view = escortBattle
	}
	if gs.settings.ReducedMotion {
		d.zoom = 0
		d.frame(1, true)
	}
}

func (gs *GameState) retryEscort() {
	gs.restartEscort(gs.duel.escort.approach)
}

func (gs *GameState) restartEscort(approach int) {
	if err := gs.openTrial(gs.lineTrial); err != nil {
		gs.setNotice("Could not reopen the escort trial.")
		return
	}
	if err := gs.escortApproach(approach); err != nil {
		gs.setNotice(err.Error())
	}
}

// Slow to show the crossing while the fight continues. A staged trial
// can exchange now because it never writes an active voyage.
func (gs *GameState) advanceEscort() {
	d := gs.duel
	e := d.escort
	v, _ := d.fight.Channel()
	if v.Resolved() && !e.resolved {
		e.resolved = true
		d.slow = true
		// A voyage save reopens the start of the fight. Commit the
		// shipment and both magazines together in settleBattle.
		if !d.voyage {
			gs.settleCrossing(v)
		}
	}
	if d.voyage || !d.fight.Done() {
		return
	}
	r := d.fight.Result()
	gs.spendRounds(r.Ships[rules.A].RoundsUsed)
	if v.Search < 1 {
		return
	}
	line := &gs.navy.Line
	switch r.Ships[rules.B].Outcome {
	case rules.Captured, rules.Struck:
		if r.Ships[rules.A].Outcome == rules.Afloat {
			e.recovered = gs.hold.Cargo.Add(line.Good, line.Seized)
			line.Seized -= e.recovered
		}
	case rules.Sunk:
		line.Seized = 0
	}
}

func (gs *GameState) settleCrossing(v rules.ChannelView) {
	r, p := gs.lineRunner(), gs.linePort()
	if r == nil || p == nil {
		return
	}
	if v.Search >= 1 {
		room := ship.Brig.Specs().Hold
		if gs.duel.voyage {
			vessel := gs.navy.Combat.Vessel
			room = (economy.Manifest{}).Fits(gs.navy.Line.Good, room-vessel.AmmoSpace())
		}
		gs.navy.Line.Seized = r.Confiscate(room)
		gs.duel.escort.crates = gs.navy.Line.Seized
		return
	}
	if !v.Landed {
		return
	}
	at := gs.duel.escort.berth
	if !gs.duel.voyage {
		var ok bool
		at, ok = gs.channelBerth(p.GetID(), r.GetID())
		if !ok {
			return
		}
	}
	r.SetPos(at)
	call := gs.npcs.ExchangeAtQuay(r, gs.economyCfg, gs.world, gs.towns, gs.news, gs.clock.CurrentTick())
	if call.Port == p.GetID() {
		gs.duel.escort.unloaded = call.Unloaded
		if gs.duel.voyage {
			gs.recordPortCall(call)
			gs.exchangeMail([]npc.PortCall{call})
		} else {
			gs.landImports(call.Port, call.Unloaded)
		}
	}
}

func (d *duel) escortReport() gateReport {
	e := d.escort
	result := d.fight.Result()
	cost := fmt.Sprintf("The brig landed %s. You fired %s. Your hull is at %.0f%% and your sails are at %.0f%%.",
		counted(e.hitsTaken, "hit"), counted(result.Ships[rules.A].RoundsUsed, "round"), math.Ceil(d.now.You.H), math.Ceil(d.now.You.S))
	ours, theirs := settled(result)
	you, brig := ours.Outcome, theirs.Outcome
	c, _ := d.fight.Channel()
	if you != rules.Afloat {
		title := map[rules.Outcome]string{rules.Sunk: "Your " + string(d.now.You.Hull) + " sank", rules.Struck: "You surrendered", rules.Captured: "The brig took your " + string(d.now.You.Hull)}[you]
		detail := e.merchant + " lost her escort before reaching the quay."
		if e.unloaded > 0 {
			detail = fmt.Sprintf("%s still delivered %s to %s.", e.merchant, cargoUnits(e.good, e.unloaded), e.port)
		} else if c.Search >= 1 {
			detail = "The shipment never reached " + e.port + "."
		} else if c.Landed {
			detail = e.merchant + " reached the quay but could not unload."
		}
		return gateReport{false, title, detail, cost, skullIcon}
	}
	title := "You broke away"
	switch brig {
	case rules.Captured:
		title = "You captured the brig"
	case rules.Struck:
		title = "The brig surrendered"
	case rules.Sunk:
		title = "You sank the brig"
	case rules.Afloat:
		if result.Cause == rules.Stalemate {
			title = "The fight ended in stalemate"
		} else if c.Search >= 1 {
			title = "The brig escaped"
		} else if (d.voyage || result.Cause == rules.Delivered) && e.unloaded > 0 {
			title = "Delivery succeeded"
		} else if c.Withdrawing {
			title = "The brig withdrew"
		}
	}
	switch {
	case e.unloaded > 0:
		return gateReport{true, title, fmt.Sprintf("%s delivered %s to %s.", e.merchant, cargoUnits(e.good, e.unloaded), e.port), cost, shipIcon}
	case c.Search >= 1:
		detail := fmt.Sprintf("The brig took %s. %s received none.", cargoUnits(e.good, e.crates), e.port)
		switch {
		case d.voyage && (brig == rules.Captured || brig == rules.Struck) && e.prize:
			return gateReport{true, title, fmt.Sprintf("Your prize holds %s. %s received none.", cargoUnits(e.good, e.crates), e.port), cost, shipIcon}
		case e.recovered > 0:
			detail = fmt.Sprintf("You recovered %s. %s received none.", cargoUnits(e.good, e.recovered), e.port)
		case brig == rules.Sunk:
			detail = "The shipment went down with the brig."
		case brig != rules.Afloat:
			detail = "The cargo stayed on the brig. " + e.port + " received none."
		case result.Cause == rules.Stalemate:
			detail = "The brig still holds the cargo."
		}
		return gateReport{e.recovered > 0, title, detail, cost, anchorIcon}
	case c.Landed:
		return gateReport{false, title, e.merchant + " reached port but could not unload.", cost, anchorIcon}
	case brig != rules.Afloat:
		return gateReport{true, title, e.merchant + " has a clear passage. Her cargo is still aboard.", cost, shipIcon}
	default:
		return gateReport{false, "You left the crossing", e.merchant + " was still at sea when you left.", cost, anchorIcon}
	}
}

// Remember what drew the brig away for this engagement only.
func (e *escortEncounter) observe(d *duel, seen []rules.Moment) {
	c, _ := d.fight.Channel()
	turned := c.Chasing && !e.chasing
	e.chasing = c.Chasing
	e.engaged = e.engaged || c.Chasing && !c.Resolved()
	if !c.Chasing {
		e.drewWithGuns = false
	}
	for _, m := range seen {
		if m.Kind != rules.Fire && m.Kind != rules.Miss && m.Kind != rules.Impact {
			continue
		}
		if m.Actor == rules.B {
			if !m.Unseen || m.Kind == rules.Impact {
				e.brigVolley(d, m)
			}
			continue
		}
		if m.Unseen {
			continue
		}
		e.lastShotStep = d.now.Step
		if turned && m.Kind != rules.Miss {
			e.drewWithGuns = true
		}
		switch m.Kind {
		case rules.Fire:
			e.lastShot = "Our broadside is in flight."
		case rules.Miss:
			e.lastShot = "Our broadside missed."
		case rules.Impact:
			part := "hull"
			if m.Shot == rules.Chain {
				part = "rigging"
			} else if m.Shot == rules.Grape {
				part = "crew"
			}
			e.lastShot = fmt.Sprintf("%d of %d shots hit the brig’s %s.", m.Hits, m.Pieces, part)
		}
	}
}

// The brig can fire in passing while pursuing Cordelia. Keep its volley
// separate from ours, even if both broadsides land on the same step.
func (e *escortEncounter) brigVolley(d *duel, m rules.Moment) {
	e.incomingUntil = d.clock + 5 // seconds of unpaused play, even at ×4
	e.damage = ""
	switch m.Kind {
	case rules.Fire:
		e.incoming = "The brig fired at us!"
	case rules.Miss:
		e.incoming = "The brig’s broadside missed us."
	case rules.Impact:
		e.hitsTaken += m.Hits
		e.incoming = fmt.Sprintf("%d of the brig’s %d shots hit us.", m.Hits, m.Pieces)
		before, after := d.last.You, d.now.You
		part, from, to := "Hull", before.H, after.H
		switch m.Shot {
		case rules.Chain:
			part, from, to = "Sails", before.S, after.S
		case rules.Grape:
			part, from, to = "Crew", before.C, after.C
		}
		e.damage = fmt.Sprintf("%s %.0f%% → %.0f%%", part, math.Ceil(from), math.Ceil(to))
	}
}
