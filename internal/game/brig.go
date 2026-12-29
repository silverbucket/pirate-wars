package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

// The shipwright quotes the missing watches before signing anybody on.
// The sloop stays in the captain's fleet, with her own fittings and damage.
type yardQuote struct {
	buy                             bool
	escort                          *prizeShip
	hires, escortHands, cost, wages int
	reason                          string
}

func (gs *GameState) brigName() string {
	if gs.flagName != "Constance" && !slices.ContainsFunc(gs.prizes, func(p *prizeShip) bool { return p.Name == "Constance" }) {
		return "Constance"
	}
	return gs.newShipName(gs.dockTown.GetID())
}

func (gs *GameState) quoteWatch(pair bool) yardQuote {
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
	if ViewType != world.ViewTypeDock || gs.dockTown == nil || gs.dockPage != dockPageBrig {
		return
	}
	q := gs.quoteWatch(pair)
	if q.reason != "" {
		return
	}
	c := &gs.company
	companion := q.escort
	if q.buy {
		id := gs.shipIDs.Next()
		name := gs.flagName
		if name == "" {
			name = gs.newShipName(id)
		}
		companion = &prizeShip{
			ID: id, Name: name, Order: berthed, Port: gs.dockTown.GetID(),
			Position: gs.player.GetPos(), Heading: gs.player.GetFacing(), Vessel: gs.flagship, Capstan: c.Capstan,
		}
		gs.prizes = append(gs.prizes, companion)
		gs.flagName, gs.flagship, c.Capstan = gs.brigName(), ship.New(ship.Brig), false
		gs.stowHold()
		gs.leftOldShip(companion)
	}
	n := q.hires
	c.Experience = c.withRecruits(n, recruitExperience)
	c.Hands += n
	if pair {
		companion.Hands += q.escortHands
		gs.countPrizeHands()
		gs.keepCompany(companion)
	}
	gs.hold.Gold -= q.cost
	event := fmt.Sprintf("You hired %d hands", n)
	if q.buy {
		event = fmt.Sprintf("You bought %s and hired %d hands", gs.flagName, n)
	}
	if n == 0 {
		event = "The watch is ready"
		if q.buy {
			event = "You bought " + gs.flagName
		}
	}
	if pair {
		event += ". " + companion.Name + " will escort you"
	}
	gs.record(logEntry{Event: logEvent(event), Gold: -q.cost})
	gs.openDockPage(dockPageMenu)
	if companion != nil {
		gs.openShips(companion)
		gs.ships.receipt = fmt.Sprintf("%s. You have %dg left. Wages will cost %dg.", event, gs.hold.Gold, q.wages)
	} else {
		gs.setNotice(fmt.Sprintf("The watch is ready. You have %dg left.", gs.hold.Gold))
	}
}

func (gs *GameState) watchRow(pair bool) overlayRow {
	q := gs.quoteWatch(pair)
	title, key, verb := "Fill the flagship’s watch", "F", "Hire hands"
	if q.buy {
		title, verb = "Take command and leave your sloop here", "Buy the brig"
	}
	if pair {
		title, key, verb = "Sail with your sloop as escort", "E", "Crew both"
		if q.escort != nil {
			title = "Have " + q.escort.Name + " escort you"
		}
		if q.cost == 0 {
			verb = "Call alongside"
		}
	}
	price := ""
	hires := q.hires
	terms := fmt.Sprintf("I’ll hire %d more hands for %dg.", hires, hires*handPrice)
	if hires == 1 {
		terms = fmt.Sprintf("I’ll hire one more hand for %dg.", handPrice)
	}
	if hires == 0 {
		terms = "Your crew can sail her."
	}
	if spare := q.escortHands - hires; spare > 0 {
		terms = fmt.Sprintf("Your crew can spare %d for the escort.", spare)
		if hires > 0 {
			terms += fmt.Sprintf(" I’ll hire the rest for %dg.", hires*handPrice)
		}
	}
	if q.buy && pair {
		verb = "Buy and crew both"
	}
	if q.buy && q.escortHands <= hires {
		terms += fmt.Sprintf(" The brig needs %d on watch.", ship.Brig.Specs().MinimumHands)
		if pair {
			terms += fmt.Sprintf(" Your sloop needs %d.", q.escortHands)
		}
	}
	detail := fmt.Sprintf("You’ll have %dg left. Next payday costs %dg.", gs.hold.Gold-q.cost, q.wages)
	if q.reason != "" {
		detail = q.reason
	}
	if gs.hold.Gold-q.cost < q.wages && q.reason == "" {
		detail = fmt.Sprintf("Only %dg will remain. You’ll owe %dg on payday.", gs.hold.Gold-q.cost, q.wages)
	}
	if !q.buy && pair && q.escort == nil {
		title = "Bring an escort"
		terms = "A second watch can earn a second fee."
	}
	if q.cost > 0 {
		price = fmt.Sprintf(" %dg", q.cost)
	}
	action := overlayAction{label: fmt.Sprintf("%s%s (%s)", verb, price, key), style: btnSuccess,
		disabled: q.reason != "", disabledReason: q.reason, do: func() { gs.signWatch(pair) }}
	return overlayRow{kind: rowCallout, icon: hatIcon, height: 126, text: title, subtext: terms, detail: detail, buttons: []overlayAction{action}}
}

func (gs *GameState) brigScreen() overlayScreen {
	title := "Guard the mail"
	intro := overlayRow{kind: rowCallout, icon: shipIcon, text: "The postmaster needs an armed escort", subtext: "Keep a full watch aboard your flagship. Bring a second watch along to earn another fee."}
	if gs.flagship.Hull == ship.Sloop {
		title = "The brig " + gs.brigName()
		intro.text = fmt.Sprintf("“She’s yours for %dg, Captain.” You have %dg.", ship.Brig.Specs().Price, gs.hold.Gold)
		intro.subtext = fmt.Sprintf("She carries %d crates and mounts %d guns. Your crew and cargo go aboard. You keep the sloop.", ship.Brig.Specs().Hold, ship.Brig.Specs().Guns)
	}
	guard := overlayRow{kind: rowCallout, icon: letterIcon, text: fmt.Sprintf("The postmaster pays up to %dg extra per ship.", guardRate), subtext: "Sign at the Post House with a full watch. Keep both ships together to earn the second fee."}
	if gs.job.accepted {
		guard.subtext = "You’ve already signed for this letter. New hands can guard the next one."
	}
	if gs.yardLetter() {
		port := gs.towns.GetByID(gs.job.destination)
		guard.text = fmt.Sprintf("“I’ve a letter for %s, Captain.”", port.GetName())
		guard.subtext = fmt.Sprintf("Earn %dg on delivery. At the market, press D to find buyers for the return trip.", gs.letterPayout(gs.job))
		guard.buttons = []overlayAction{{label: "Carry letter (J)", style: btnPrimary, do: gs.sailFromYard}}
	} else if gs.job.destination != "" && !gs.job.accepted {
		fee := min(guardRate, gs.job.reward)
		base := gs.letterPayout(gs.job) - gs.guardPay(gs.job)
		guard.text = fmt.Sprintf("The postmaster needs a guard to %s.", gs.towns.GetByID(gs.job.destination).GetName())
		guard.subtext = fmt.Sprintf("With a full watch you’d earn %dg. Bring an escort too and you’d earn %dg. Sign at the Post House.", base+fee, base+2*fee)
		if !guardShip(gs.flagship) && gs.flagship.Hull != ship.Sloop {
			guard.subtext = "To guard the mail you need at least twelve guns. Take command of a brig or a frigate."
		}
	}
	rows := []overlayRow{intro, gs.watchRow(false), gs.watchRow(true), guard}
	if gs.flagship.Hull == ship.Sloop {
		rows = append(rows, overlayRow{kind: rowCallout, icon: wheelIcon, text: "You could take a brig at sea instead.", subtext: "Press H to hail a brig and V to demand the ship. If she fights, board her or force a surrender."})
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Back to the quay (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: title, icon: shipIcon, rows: rows}
}

// Give the captain a paying first crossing straight from the quote.
func (gs *GameState) yardLetter() bool {
	return gs.flagship.Hull == ship.Sloop && gs.quoteWatch(false).reason != "" &&
		gs.job.destination != "" && !gs.job.accepted && gs.company.helmsman() != nil
}

func (gs *GameState) sailFromYard() {
	if gs.dockTown == nil || gs.dockPage != dockPageBrig || !gs.yardLetter() {
		return
	}
	gs.takeLetter()
	if gs.job.accepted {
		gs.closeDock()
		gs.sailWithLetter()
	}
}
