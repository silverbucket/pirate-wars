package game

import (
	"fmt"
	"math"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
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

// A tactical replay of the visible WP-8 crossing. It can only be opened
// against a disposable trial and never replaces an active career fight.
type escortTrial struct {
	charted                        bool
	berth                          common.Coordinates
	pierAngle                      float64
	goods                          string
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
	trial := &escortTrial{approach: setup.Blockade.Approach, merchant: firstName(r.GetName()), port: p.GetName(), flag: gs.navy.flag, crates: r.TraderAmount()}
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
	if gs.duel.escort.charted {
		if err := gs.openTrial(gs.lineTrial); err != nil {
			gs.setNotice("Could not reopen the escort trial.")
		}
		return
	}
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

// The merchant exchanges cargo once, even if a boarding action or a
// broadside is still underway. Keep the same duel and settle its magazine
// only after the last shot, before making room for any recovered crates.
func (gs *GameState) advanceEscort() {
	d := gs.duel
	e := d.escort
	v, _ := d.fight.Channel()
	if v.Resolved() && !e.resolved {
		e.resolved = true
		d.slow = true
		gs.settleCrossing(v)
	}
	if !d.fight.Done() {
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
		gs.navy.Line.Seized = r.Confiscate(ship.Brig.Specs().Hold)
		return
	}
	at, ok := gs.channelBerth(p.GetID(), r.GetID())
	if e := gs.duel.escort; e.charted {
		at, ok = e.berth, true
	}
	if !ok {
		return
	}
	r.SetPos(at)
	call := gs.npcs.ExchangeAtQuay(r, gs.economyCfg, gs.world, gs.towns, gs.news, gs.clock.CurrentTick())
	if call.Port == p.GetID() {
		gs.landImports(call.Port, call.Unloaded)
		gs.duel.escort.unloaded = call.Unloaded
	}
}

func (d *duel) escortReport() gateReport {
	e := d.escort
	result := d.fight.Result()
	cost := fmt.Sprintf("The brig landed %s. You fired %s. Your hull is at %.0f%% and your sails are at %.0f%%.",
		counted(e.hitsTaken, "hit"), counted(result.Ships[rules.A].RoundsUsed, "round"), math.Ceil(d.now.You.H), math.Ceil(d.now.You.S))
	you, brig := result.Ships[rules.A].Outcome, result.Ships[rules.B].Outcome
	c, _ := d.fight.Channel()
	if you != rules.Afloat {
		title := map[rules.Outcome]string{rules.Sunk: "Your sloop sank", rules.Struck: "You surrendered", rules.Captured: "The brig took your sloop"}[you]
		detail := e.merchant + " lost her escort before reaching the quay."
		if e.unloaded > 0 {
			detail = fmt.Sprintf("%s still delivered %s to %s.", e.merchant, counted(e.unloaded, "crate"), e.port)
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
		} else if result.Cause == rules.Delivered && e.unloaded > 0 {
			title = "Delivery succeeded"
		} else if c.Withdrawing {
			title = "The brig withdrew"
		}
	}
	switch {
	case e.unloaded > 0:
		return gateReport{true, title, fmt.Sprintf("%s delivered %s to %s.", e.merchant, counted(e.unloaded, "crate"), e.port), cost, shipIcon}
	case c.Search >= 1:
		detail := fmt.Sprintf("The brig took %s. %s received none.", counted(e.crates, "crate"), e.port)
		switch {
		case e.recovered > 0:
			detail = fmt.Sprintf("You recovered %s. %s received none.", counted(e.recovered, "crate"), e.port)
		case brig == rules.Sunk:
			detail = "The shipment went down with the brig."
		case brig != rules.Afloat:
			detail = "Your hold was full. The cargo stayed on the brig."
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
func (e *escortTrial) observe(d *duel, seen []rules.Moment) {
	c, _ := d.fight.Channel()
	turned := c.Chasing && !e.chasing
	e.chasing = c.Chasing
	e.engaged = e.engaged || c.Chasing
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
func (e *escortTrial) brigVolley(d *duel, m rules.Moment) {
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
