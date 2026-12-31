package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/ship"
)

// The shipwright quotes the missing watches before signing anybody on.
// The sloop stays in the captain's fleet, with her own fittings and damage.
type yardQuote struct {
	buy                             bool
	escort, from                    *prizeShip
	transfer                        int
	hires, escortHands, cost, wages int
	reason                          string
}

// Any remaining places in the escort watch come from the flagship.
func (q yardQuote) fromFlagship() int {
	return max(0, q.escortHands-q.hires-q.transfer)
}

func (gs *GameState) brigName() string {
	if gs.brigInPort() && gs.flagName != "Constance" && !slices.ContainsFunc(gs.prizes, func(p *prizeShip) bool { return p.Name == "Constance" }) {
		return "Constance"
	}
	return gs.newShipName(gs.dockTown.GetID())
}

func (gs *GameState) quoteWatch(pair bool) yardQuote {
	if !pair && len(gs.prizes) > 1 && gs.mailGuard() == 1 {
		// The flagship needs no recruits. Offer the same escort as the
		// paid order, using hands from a single ship tied up here.
		q := gs.watchCost(true)
		if q.escort != nil && q.hires > 0 {
			for _, p := range gs.prizes {
				if p != q.escort && p.Order == berthed && p.Hands >= q.hires && gs.alongside(p) &&
					(q.from == nil || p.Hands > q.from.Hands) {
					q.from = p
				}
			}
			if q.from != nil {
				return yardQuote{from: q.from, transfer: q.hires, escort: q.escort, escortHands: q.escortHands, wages: gs.payDue()}
			}
		}
	}
	return gs.watchCost(pair)
}

func (gs *GameState) watchCost(pair bool) yardQuote {
	c := &gs.company
	q := yardQuote{buy: gs.flagship.Hull == ship.Sloop}
	watch, berths := c.fullWatch(), c.berths()
	if q.buy {
		spec := ship.Brig.Specs()
		watch, berths, q.cost = spec.MinimumHands, spec.FullHands, spec.Price
		if pair {
			q.escortHands = c.fullWatch()
		}
	} else if pair {
		for _, p := range gs.prizes {
			if p.Order != toPort && gs.alongside(p) && p.Bill == 0 && p.Vessel.G > 40 {
				if q.escort == nil || max(0, p.watch()-p.Hands) < q.escortHands {
					q.escort, q.escortHands = p, max(0, p.watch()-p.Hands)
				}
			}
		}
	}
	q.hires = max(0, watch+q.escortHands-c.readyHands())
	q.cost += handPrice * q.hires
	q.wages = crewPay(c.Hands+q.hires) + gs.stores.Arrears
	left := gs.hold.Gold - q.cost
	switch {
	case c.aboardHands()+q.hires-q.escortHands > berths:
		q.reason = "Wait for your wounded or sick hands to recover."
	case !q.buy && !guardShip(gs.flagship):
		q.reason = "The postmaster needs a flagship with at least twelve guns in fighting trim."
	case pair && q.buy && gs.flagship.G <= 40:
		q.reason = "Repair the sloop’s guns first."
	case pair && !q.buy && q.escort == nil:
		q.reason = "Bring a second ship alongside and settle her repairs first."
	case !q.buy && q.hires == 0 && q.escortHands == 0 && (!pair || q.escort.Order == withYou):
		q.reason = "Those watches are already manned."
	case gs.stores.Reserve && left < q.wages:
		q.reason = fmt.Sprintf("You need %dg more to keep %dg for wages.", q.wages-left, q.wages)
	case left < 0:
		q.reason = fmt.Sprintf("You’re %dg short. Allow another %dg for payday.", -left, q.wages)
	}
	return q
}

func (gs *GameState) signWatch(pair bool) {
	if !gs.atTownPage(dockPageBrig) || gs.yard.receipt != "" || gs.yard.choice == "" || pair != (gs.yard.choice == "E") {
		return
	}
	q := gs.quoteWatch(pair)
	if q.reason != "" || q != gs.yard.quote {
		return
	}
	source := gs.quoteWatch(false).from
	c := &gs.company
	companion := q.escort
	if q.buy {
		id := gs.shipIDs.Next()
		brig := gs.brigName()
		name := gs.flagName
		if name == "" {
			gs.flagName = brig // Reserve the name shown on the quote.
			name = gs.newShipName(id)
		}
		companion = &prizeShip{
			ID: id, Name: name, Order: berthed, Port: gs.dockTown.GetID(),
			Position: gs.player.GetPos(), Heading: gs.player.GetFacing(), Vessel: gs.flagship, Capstan: c.Capstan,
		}
		gs.prizes = append(gs.prizes, companion)
		gs.flagName, gs.flagship, c.Capstan = brig, ship.New(ship.Brig), false
		gs.stowHold()
		gs.leftOldShip(companion)
	}
	n := q.hires
	if n > 0 {
		c.Experience = c.withRecruits(n, recruitExperience)
		c.Hands += n
	}
	if q.from != nil {
		q.from.Hands -= q.transfer
	}
	if pair || q.from != nil {
		companion.Hands += q.escortHands
		gs.countPrizeHands()
		gs.keepCompany(companion)
	}
	gs.hold.Gold -= q.cost
	event := fmt.Sprintf("You hired %s", countHands(n))
	if q.buy {
		event = fmt.Sprintf("You bought %s and hired %s", gs.flagName, countHands(n))
	}
	if n == 0 {
		event = "The watch is ready"
		if q.buy {
			event = "You bought " + gs.flagName
		}
	}
	if q.from != nil {
		event = fmt.Sprintf("You sent %s from %s to %s", countHands(q.transfer), q.from.Name, companion.Name)
	} else if pair {
		event += ". " + companion.Name + " will escort you"
	}
	gs.record(logEntry{Event: logEvent(event), Gold: -q.cost})
	gs.yard = yardVisit{receipt: event + ".", raised: gs.order.age, quote: q, source: source}
	if q.from != nil {
		gs.yard.receipt += " Both watches are full. Keep the guns above 40% to earn guard pay."
	}
	if q.cost > 0 {
		gs.yard.receipt += fmt.Sprintf(" You paid %dg and have %dg left.", q.cost, gs.hold.Gold)
	}
	if n := q.fromFlagship(); n > 0 && !q.buy {
		gs.yard.receipt += fmt.Sprintf(" You sent %s from %s, leaving %d fit aboard.", countHands(n), gs.flagshipLabel(), c.readyHands())
	}
	if companion != nil {
		gs.yard.other = companion.ID
	}
	gs.estimateLetter()
}

func (gs *GameState) yardLetter() bool {
	return gs.job.destination != "" && gs.company.helmsman() != nil && gs.yard.choice == ""
}

// Signing sets the mark before the quartermaster fills standing orders.
// Use the passage already estimated at the quay, without changing the chart.
func (gs *GameState) yardDeparture() (int, provisionQuote) {
	if gs.stores.Provision == 0 || !gs.yardLetter() {
		return gs.letterPayout(gs.job), provisionQuote{}
	}
	preview := *gs
	preview.markedLead.TownID = gs.job.destination
	preview.storePassage = gs.letterPassage
	q := preview.provisionQuote()
	return gs.letterPayAtLoad(gs.job, gs.hold.Cargo.Total()+q.buy), q
}

func (gs *GameState) sailFromYard() {
	if !gs.atTownPage(dockPageBrig) || !gs.yardLetter() {
		return
	}
	if gs.askBeforeLeavingKit(gs.sailFromYard) {
		return
	}
	gs.takeLetter()
	if gs.job.accepted {
		gs.closeDock()
		gs.sailWithLetter()
		if gs.course.Active {
			gs.paused = false
		}
	}
}
