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
	cost := fmt.Sprintf("You fired %s. Your hull is at %.0f%% and your sails are at %.0f%%.", counted(result.Ships[rules.A].RoundsUsed, "round"), math.Ceil(d.now.You.H), math.Ceil(d.now.You.S))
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
		if m.Unseen || (m.Kind != rules.Fire && m.Kind != rules.Miss && m.Kind != rules.Impact) {
			continue
		}
		e.lastShotStep = d.now.Step
		if m.Actor == rules.A && c.Chasing && m.Kind != rules.Miss {
			e.drewWithGuns = true
		}
		who, target := "Our", "the brig’s"
		if m.Actor == rules.B {
			who, target = "The brig’s", "our"
		}
		switch m.Kind {
		case rules.Fire:
			e.lastShot = who + " broadside is in flight."
		case rules.Miss:
			e.lastShot = who + " broadside missed."
		case rules.Impact:
			part := "hull"
			if m.Shot == rules.Chain {
				part = "rigging"
			} else if m.Shot == rules.Grape {
				part = "crew"
			}
			e.lastShot = fmt.Sprintf("%d of %d shots hit %s %s.", m.Hits, m.Pieces, target, part)
		}
	}
}
