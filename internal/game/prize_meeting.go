package game

import (
	"fmt"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
)

// A meeting is a course for the flagship. The other captain keeps the
// original orders, even when we carry a letter to the same port.
type fleetMeeting struct {
	route    []common.Coordinates
	passage  passageEstimate
	letter   courierJob
	reason   string
	supplies provisionQuote
	fee      int
}

func (gs *GameState) apart(p *prizeShip) bool {
	return p != nil && p.Order != withYou && !gs.alongside(p) && !gs.boatAway()
}

func (gs *GameState) planMeeting(p *prizeShip) fleetMeeting {
	port := gs.towns.GetByID(p.Port)
	var m fleetMeeting
	switch {
	case gs.waitingForPrize(p):
		m.reason = "We’re here first. Wait offshore with sails furled. Press 8 to speed up."
	case gs.portClosed(port) || p.Order == toPort && len(p.Route) == 0:
		m.reason = "Her destination is uncertain. Wait for word of an open quay."
	case !canBerth(gs.flagship.Hull, port):
		m.reason = gs.alongsideReason(p)
	case gs.job.accepted && gs.job.destination != p.Port:
		m.reason = "We’ve promised a letter to " + gs.towns.GetByID(gs.job.destination).GetName() + ". Deliver it first, or plot a detour on the chart."
	case gs.course.Active && gs.course.PortID == p.Port:
		m.route = gs.course.Route
		m.reason = "We’re already steering for " + port.GetName() + ". Dock with Enter when we arrive."
	case gs.course.Active || len(gs.course.Points) > 0 || gs.pursuit.Mode != 0 || gs.retryDue != 0:
		m.reason = "We have sailing orders. Finish them or change course on the chart."
	case gs.company.helmsman() == nil || !gs.canPlotPort():
		m.reason = "Post a trained navigator in Crew to sail there, or plot the passage on the chart."
	default:
		m.route = gs.portRoute(p.Port, gs.course.Order == "Avoid")
		m.passage = gs.estimatePassage(m.route)
		if !m.passage.Valid {
			m.reason = "We can’t plot a clear passage in this wind. Try the chart."
		}
	}
	if gs.dockTown != nil && !gs.job.accepted && m.reason == "" {
		for _, j := range append([]courierJob{gs.job}, gs.otherLetters()...) {
			if j.destination == p.Port && j.reward > 0 && j.reward <= gs.grossLetter(j.steps) {
				m.letter = j
				break
			}
		}
	}
	// Departure can load supplies after signing. Use the existing
	// provisioning order without changing the player's actual mark.
	if m.reason == "" {
		if gs.dockTown != nil && gs.stores.Provision != 0 {
			preview := *gs
			preview.markedLead.TownID = p.Port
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
	}
	return m
}

func (gs *GameState) sailToMeet(mail bool) {
	p := gs.shownShip()
	if !gs.apart(p) {
		return
	}
	m := gs.planMeeting(p)
	if m.reason != "" || mail && m.letter.destination == "" {
		return
	}
	if gs.askBeforeLeavingKit(func() { gs.sailToMeet(mail) }) {
		return
	}
	if mail {
		gs.job = m.letter
		gs.takeLetter()
	}
	gs.clearCourse()
	gs.pinPort(gs.towns.GetByID(p.Port))
	gs.closeShips()
	if gs.dockTown != nil {
		gs.closeDock()
	}
	gs.sailTo(p.Port)
	if gs.course.Active {
		gs.paused = false
	}
}

func (gs *GameState) meetingStory(p *prizeShip) string {
	port := gs.towns.GetByID(p.Port).GetName()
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
	story := p.Name + " will wait for us at " + port + "."
	if p.Sale.Units > 0 {
		story = gs.saleOrderText(p)
	}
	if d := gs.passageDays(p); d > 0 {
		story += " In this wind she’s " + economy.CountDays(d) + " away."
	}
	return story
}
