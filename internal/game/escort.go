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
	view                           escortView
	quay                           *ebiten.Image
	merchant, port, flag, lastShot string
	engaged, drewWithGuns          bool
	lastShotStep                   int
	hitsTaken                      int
	incoming, damage               string
	incomingUntil                  float64
	crates, unloaded               int
}

func (gs *GameState) beginEscort() error {
	r, p := gs.visibleRunner(), gs.linePort()
	if gs.lineTrial == "" || r == nil || p == nil || gs.duel != nil || r.TraderHands() < 1 {
		return fmt.Errorf("the escort trial needs a merchant approaching a guarded port")
	}
	i := factionIndex(gs.navy.flag)
	foe := npc.NewPatrol(navyID, patrolCaptains[i].name, common.Flags[i], gs.navy.GetPos(), common.FacingW, 0, ship.Armed(ship.Brig), 24)
	setup := gs.battleSetup(foe)
	setup.AtIndigo(r.TraderHands())
	fight, err := rules.New(setup)
	if err != nil {
		return err
	}
	trial := &escortTrial{merchant: firstName(r.GetName()), port: p.GetName(), flag: gs.navy.flag, crates: r.TraderAmount()}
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
	if err := gs.openTrial(gs.lineTrial); err != nil {
		gs.setNotice("Could not reopen the escort trial.")
		return
	}
	if err := gs.beginEscort(); err != nil {
		gs.setNotice(err.Error())
	}
}

// Put the original trader alongside and let the normal exchange settle
// her own cargo. A fight ending on its own never mints a delivery.
func (gs *GameState) finishEscort() {
	d := gs.duel
	r, p := gs.lineRunner(), gs.linePort()
	if r == nil || p == nil {
		return
	}
	gs.spendRounds(d.fight.Result().Ships[rules.A].RoundsUsed)
	v, _ := d.fight.Channel()
	if v.Search >= 1 {
		gs.navy.Line.Seized = r.Confiscate(ship.Brig.Specs().Hold)
		return
	}
	if !v.Landed {
		return
	}
	at, ok := gs.channelBerth(p.GetID(), r.GetID())
	if !ok {
		return
	}
	r.SetPos(at)
	call := gs.npcs.ExchangeAtQuay(r, gs.economyCfg, gs.world, gs.towns, gs.news, gs.clock.CurrentTick())
	if call.Port == p.GetID() {
		gs.landImports(call.Port, call.Unloaded)
		d.escort.unloaded = call.Unloaded
	}
}

func (d *duel) escortReport() gateReport {
	e := d.escort
	result := d.fight.Result()
	cost := fmt.Sprintf("The brig landed %s. You fired %s. Your hull is at %.0f%% and your sails are at %.0f%%.",
		counted(e.hitsTaken, "hit"), counted(result.Ships[rules.A].RoundsUsed, "round"), math.Ceil(d.now.You.H), math.Ceil(d.now.You.S))
	switch {
	case e.unloaded > 0:
		return gateReport{true, "Delivery succeeded", fmt.Sprintf("%s unloaded %s at %s.", e.merchant, counted(e.unloaded, "crate"), e.port), cost, shipIcon}
	case result.Cause == rules.Seized:
		cause := "The brig took"
		if e.engaged {
			cause = "The brig returned and took"
		}
		return gateReport{false, "Delivery failed", fmt.Sprintf("%s %s’s %s. %s received none.", cause, e.merchant, counted(e.crates, "crate"), e.port), cost, anchorIcon}
	case result.Ships[rules.A].Outcome != rules.Afloat:
		return gateReport{false, "You lost your ship", e.merchant + " lost her escort before reaching the quay.", cost, skullIcon}
	case result.Ships[rules.B].Outcome != rules.Afloat:
		return gateReport{true, "You broke the blockade", e.merchant + " has a clear passage. Her cargo is still aboard.", cost, shipIcon}
	case result.Cause == rules.Delivered:
		return gateReport{false, "The quay is full", e.merchant + " reached port but could not unload.", cost, anchorIcon}
	default:
		return gateReport{false, "You left the crossing", e.merchant + " is still at sea. The brig holds the passage.", cost, anchorIcon}
	}
}

// Remember what drew the brig away for this engagement only.
func (e *escortTrial) observe(d *duel, seen []rules.Moment) {
	c, _ := d.fight.Channel()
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
		if c.Chasing && m.Kind != rules.Miss {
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
