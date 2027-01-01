package game

import (
	"fmt"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
)

// A meeting is a course for the flagship. The other captain keeps the
// original orders, even when we carry a letter to the same port.
type fleetMeeting struct {
	route, homeward []common.Coordinates
	returnDays      int
	uncertain       bool
	passage         passageEstimate
	letter          courierJob
	reason          string
	noMail          string
	supplies        provisionQuote
	fee             int
}

func (gs *GameState) apart(p *prizeShip) bool {
	return p != nil && p.Order != withYou && !gs.alongside(p) && !gs.boatAway()
}

func (gs *GameState) planMeeting(p *prizeShip) fleetMeeting {
	port := gs.towns.GetByID(p.meetAt())
	var m fleetMeeting
	buyer := gs.towns.GetByID(p.Port)
	if p.Sale.ReturnTo != "" && len(p.Route) > 0 && !gs.portClosed(buyer) {
		if back, why := gs.previewHome(*p, p.Sale, p.Sale.ReturnTo); why == "" {
			m.homeward = back.Route
			if a, b := gs.prizeTravelTicks(p), gs.prizeTravelTicks(&back); a > 0 && b > 0 {
				m.returnDays = economy.Days(a + b)
			}
		}
	}
	// Once the sale clears, the return is a normal passage. A closure
	// can still send her to a different quay on that leg.
	m.uncertain = p.Order == toPort && (len(p.Route) == 0 || gs.portClosed(port) || p.Sale.ReturnTo != "" && len(m.homeward) == 0)
	switch {
	case gs.needsHookOrder():
		m.reason = "The brig has hooked us. Close this chart and choose Cut loose or Yield cargo before sailing."
	case gs.navy != nil && gs.navy.Line.Hooked && gs.linePort() != nil:
		m.reason = "We’re still hooked. Close this chart and finish the encounter first."
	case p.Sale.ReturnTo != "" && gs.portClosed(buyer):
		m.reason = buyer.GetName() + " is closed. Wait for word of her next berth before setting sail."
	case gs.portClosed(port):
		m.reason = port.GetName() + " is closed to us. We can’t meet at the quay until they let us in."
	case p.Sale.ReturnTo != "" && len(m.homeward) == 0:
		m.reason = "There’s no clear passage back. Wait for news of where she’ll berth."
	case gs.waitingForPrize(p):
		m.reason = "We’re here first. Wait offshore with sails furled. Press 8 to speed up."
	case p.Order == toPort && len(p.Route) == 0:
		m.reason = "Her destination is uncertain. Wait for word of an open quay."
	case !canBerth(gs.flagship.Hull, port):
		m.reason = "We can’t reach the quay at " + port.GetName() + " in this ship."
	case gs.job.accepted && gs.job.destination != p.meetAt():
		m.reason = "We’ve promised a letter to " + gs.towns.GetByID(gs.job.destination).GetName() + ". Deliver it first, or plot a detour on the chart."
	case gs.course.Active && gs.course.PortID == p.meetAt():
		m.route = gs.course.Route
		m.reason = "We’re already steering for " + port.GetName() + ". Dock with Enter when we arrive."
	case gs.course.Active || len(gs.course.Points) > 0 || gs.pursuit.Mode != 0 || gs.retryDue != 0:
		m.reason = "We have sailing orders. Finish them or change course on the chart."
	case gs.company.helmsman() == nil || !gs.canPlotPort():
		m.reason = "Post a trained navigator in Crew to sail there, or plot the passage on the chart."
	default:
		m.route = gs.portRoute(p.meetAt(), gs.course.Order == "Avoid")
		m.passage = gs.estimatePassage(m.route)
		if !m.passage.Valid {
			m.reason = "We can’t plot a clear passage in this wind. Try the chart."
		}
	}
	switch {
	case m.reason != "":
		m.noMail = m.reason
		return m
	case gs.job.accepted:
		m.noMail = "We’ve already signed for this letter. Set sail to deliver it."
	case gs.dockTown == nil:
		m.noMail = "Dock first to ask the postmaster about a letter for " + port.GetName() + "."
	default:
		m.noMail = "The postmaster has no letter for " + port.GetName() + " today."
		for _, j := range append([]courierJob{gs.job}, gs.otherLetters()...) {
			if j.destination == p.meetAt() && j.reward > 0 && j.reward <= gs.grossLetter(j.steps) {
				m.letter = j
				m.noMail = ""
				break
			}
		}
	}
	// Departure can load supplies after signing. Use the existing
	// provisioning order without changing the player's actual mark.
	if gs.dockTown != nil && gs.stores.Provision != 0 {
		preview := *gs
		preview.markedLead.TownID = p.meetAt()
		preview.storePassage = m.passage
		m.supplies = preview.provisionQuote()
	}
	job := m.letter
	if gs.job.accepted {
		job = gs.job
	}
	if job.destination != "" {
		m.fee = gs.letterPayAtLoad(job, gs.hold.Cargo.Total()+m.supplies.buy)
	}
	return m
}

// The sloop can carry mail to the buyer even if the prize will come home.
// Plan just that leg on a copy. Keep bills and shortages on the full chart.
func (gs *GameState) buyerLetter(out prizeShip) (fleetMeeting, bool) {
	out.Sale.ReturnTo = ""
	m := gs.planMeeting(&out)
	if m.reason == "" && gs.job.accepted && gs.job.destination == out.Port {
		m.letter, m.noMail = gs.job, ""
	}
	return m, m.noMail == "" && m.supplies.cost == 0 && m.passage.Wages <= gs.hold.Gold &&
		gs.rationsFor(m.passage.Meals) <= gs.rations()
}

// Price the letter to one port whatever orders the ship on screen has.
func (gs *GameState) letterTo(p *prizeShip, dest string) (fleetMeeting, bool) {
	out := *p
	out.Port = dest
	return gs.buyerLetter(out)
}

func (gs *GameState) quayLetter(p *prizeShip) (fleetMeeting, bool) {
	if p == nil || gs.dockTown == nil || gs.boatAway() || !gs.alongside(p) {
		return fleetMeeting{}, false
	}
	// Hearing another offer for the same buyer doesn't commit us to it.
	// Recheck the actual hold and leave the prize in port.
	if p.Order == berthed && gs.job.destination != "" {
		o := gs.ships.offer
		loaded := gs.ships.loaded.Port == gs.job.destination
		decline := gs.armed == "trade "+p.ID && o.purchase.Port == gs.job.destination && (loaded || o.shared.ours > 0)
		if decline || (gs.armed == "" && loaded) {
			return gs.letterTo(p, gs.job.destination)
		}
	}
	if gs.armed != "" || gs.otherLoad(p).Units > 0 {
		return fleetMeeting{}, false
	}
	if p.Sale.Units > 0 {
		if m, ok := gs.buyerLetter(*p); ok {
			return m, true
		}
	}
	if gs.job.destination == "" {
		return fleetMeeting{}, false
	}
	// With nothing but the mail to carry, the navigator only interrupts when
	// our ships can fill the watch. After that the offer to sail stays put.
	m, ok := gs.letterTo(p, gs.job.destination)
	return m, ok && (gs.ships.mailTo == gs.job.destination || gs.planMailWatch(p, m).crew != nil)
}

func (gs *GameState) sailToMeet(mail bool) {
	p := gs.shownShip()
	var m fleetMeeting
	if gs.apart(p) {
		m = gs.planMeeting(p)
	} else {
		var ok bool
		if m, ok = gs.quayLetter(p); !mail || !ok {
			return
		}
	}
	gs.ships.said = m.reason
	if mail {
		gs.ships.said = m.noMail
	}
	if gs.ships.said != "" {
		return
	}
	if gs.askBeforeLeavingKit(func() { gs.sailToMeet(mail) }) {
		return
	}
	dest := p.meetAt()
	if mail {
		dest = m.letter.destination
		if !gs.job.accepted {
			gs.job = m.letter
			gs.takeLetter()
		}
	}
	gs.clearCourse()
	gs.pinPort(gs.towns.GetByID(dest))
	gs.closeShips()
	if gs.dockTown != nil {
		gs.closeDock()
	}
	gs.sailTo(dest)
	if gs.course.Active && gs.paused {
		gs.togglePause()
	}
}

func (gs *GameState) meetingStory(p *prizeShip) string {
	dest := gs.towns.GetByID(p.Port)
	port := dest.GetName()
	if p.Order == berthed {
		story := p.Name + " is waiting at " + port + "."
		if p.Bill > 0 {
			story += fmt.Sprintf(" The yard is owed %dg for repairs.", p.Bill)
		} else if p.goods() > 0 {
			story += " She still has cargo aboard."
		}
		return story
	}
	if len(p.Route) == 0 {
		return p.Name + " is still at sea and has no clear passage to the quay."
	}
	if gs.portClosed(dest) {
		if p.goods() == 0 {
			return p.Name + " is sailing to " + port + ". If it stays closed, she’ll seek another quay."
		}
		return p.Name + " is sailing to " + port + ". If it stays closed, she’ll keep her cargo and seek another quay."
	}
	if home := p.Sale.ReturnTo; home != "" && len(gs.ships.meeting.homeward) == 0 {
		return p.Name + " is bound for " + port + ". If she still can’t return to " + gs.towns.GetByID(home).GetName() + " after the sale, she’ll wait at " + port + "."
	}
	story := p.Name + " will wait for us at " + port + "."
	if p.Sale.Units > 0 {
		story = gs.saleOrderText(p)
	}
	if p.Sale.ReturnTo != "" {
		if d := gs.ships.meeting.returnDays; d > 0 {
			story += " Allow " + economy.CountDays(d) + " in this wind."
		}
		return story + " If the sale fails, she’ll wait at the buyer’s quay."
	}
	if d := gs.passageDays(p); d > 0 {
		story += " In this wind she’s " + economy.CountDays(d) + " away."
	}
	if cost := p.yardCost(); cost > 0 {
		story += fmt.Sprintf(" The yard will charge us %dg for repairs.", cost)
	}
	return story
}
