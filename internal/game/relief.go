package game

import (
	"fmt"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
)

// This is the merchant's head start, not a delivery. Her cargo stays on
// the real trader until she docks. As with the duel, a reload restarts
// the encounter from the hail.
type reliefRun struct {
	port, raider, trader string
	crates               int
	dispatch             string
	engaged, clear       bool
	lead                 float64
	taken                int
	thanks               string
}

const reliefSeconds = 90

func (gs *GameState) beginRelief() {
	if !gs.siegePending() || gs.duel == nil || gs.pirate == nil || gs.pirate.Mode != "fight" {
		return
	}
	for id, r := range gs.regard {
		if !r.Defending {
			continue
		}
		n := gs.npcs.GetByID(id)
		if n == nil || powder(n) < 2 {
			return
		}
		dest, ok := n.DestinationTown()
		if !ok || dest.GetID() != gs.siege.Port {
			return
		}
		run := &reliefRun{trader: id, port: dest.GetName(), raider: gs.pirate.surname(), crates: powder(n)}
		if gs.onRun(n) {
			if count, _ := gs.reportedPowder(); count >= 0 {
				run.dispatch = fmt.Sprintf("%d aboard. The fort expects to need %d.", run.crates, max(0, fortPowder-count))
			}
		}
		gs.duel.relief = run
		return
	}
}

func (r *reliefRun) covering(v rules.View) bool {
	return v.Hidden == 0 && (v.Range <= rules.Chain.Reach() || v.Foe.S <= 50)
}

func (r *reliefRun) advance(v rules.View, seen []rules.Moment) {
	if r.clear {
		return
	}
	for _, m := range seen {
		if m.Kind == rules.Impact && m.Actor == rules.A || m.Kind == rules.Grapple {
			r.engaged = true
		}
	}
	if v.Foe.Outcome != rules.Afloat || v.Foe.S == 0 {
		r.clear = true
		return
	}
	if !r.engaged || !r.covering(v) {
		return
	}
	r.lead += rules.StepSeconds
	if v.Foe.S <= 50 {
		r.lead += rules.StepSeconds
	}
	r.clear = r.lead >= reliefSeconds
}

func (r *reliefRun) report(v rules.View) string {
	switch {
	case r.clear:
		return fmt.Sprintf("The merchant is clear! Sail %.1f lengths away or finish the fight.", rules.EscapeRange)
	case !r.engaged:
		return "Hit " + r.raider + " to draw him away from the powder ship."
	case !r.covering(v):
		return "Close to four lengths or " + r.raider + " can turn back for the powder."
	case v.Foe.S <= 50:
		return "You tore his sails. The powder ship is pulling away fast!"
	default:
		return "Stay within four lengths to cover the merchant's escape."
	}
}

// A pirate who can still give chase collects the same share as at the
// original demand. Settle before releasing the pirate and only once.
func (gs *GameState) finishRelief(you, them rules.After) bool {
	won := you.Outcome == rules.Afloat && them.Outcome != rules.Afloat
	if gs.duel == nil || gs.duel.relief == nil {
		return won
	}
	r := gs.duel.relief
	r.clear = r.clear || them.Outcome != rules.Afloat || them.S == 0
	if r.clear {
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("You got the powder ship past %s. She carries %d crates to %s.", r.raider, r.crates, r.port)), PortID: gs.siege.Port})
		return you.Outcome == rules.Afloat
	}
	if n := gs.npcs.GetByID(r.trader); n != nil {
		_, r.taken = gs.takePirateShare(n)
		gs.record(logEntry{Event: logEvent(r.aftermath()), PortID: gs.siege.Port})
	}
	return false
}

// The result is read before the voyage spends the days lost to the fight.
func (gs *GameState) reliefDelivery(r *reliefRun) string {
	due := gs.siege.Deadline - gs.rest.Ticks
	if due <= gs.clock.CurrentTick() || r.taken == 0 || gs.hold.Cargo.Amount(economy.GoodPowder) < r.taken || gs.portClosed(gs.towns.GetByID(gs.siege.Port)) {
		return ""
	}
	return fmt.Sprintf("After the fight, you have %s to sell %d crates at the market.", gs.daysLeft(due), r.taken)
}

func (r *reliefRun) aftermath() string {
	if r.clear {
		return fmt.Sprintf("The merchant escaped with %d crates. The powder still has to reach %s.", r.crates, r.port)
	}
	return fmt.Sprintf("%s took %d crates. The merchant has %d left for %s.", r.raider, r.taken, r.crates-r.taken, r.port)
}
