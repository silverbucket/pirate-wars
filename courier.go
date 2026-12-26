package main

import (
	"fmt"

	"pirate-wars/cmd/dock"
	"pirate-wars/cmd/tavern"
)

type courierJob struct {
	destination string
	steps       int
	reward      int
	broker      int  // Home + 1 of the Quartermaster who found it, or zero for the harbourmaster's own.
	legacy      bool // Previously signed fixed-rate contracts retain their agreed terms.
	accepted    bool
	due         int
}

// updateCourier runs once on arrival, never while drawing the dock.
func (gs *GameState) updateCourier() {
	gs.courierPaid = 0
	gs.shareResult = ""
	gs.contractResult = ""
	gs.offers = [2]courierJob{}
	if gs.job.accepted {
		if gs.job.destination != gs.dockTown.GetID() {
			return
		}
		defer gs.recognizeAmbition(gs.careerProgress())
		gs.courierPaid = gs.creditGold(gs.letterPayout(gs.job))
		gs.happened(Deed{Kind: deliveredLetter, Actor: gs.player.GetID(), Port: gs.job.destination, Flag: gs.dockTown.GetFlag(), Amount: gs.courierPaid})
		if gs.job.broker != 0 && gs.job.broker == gs.company.Command.ID {
			gs.shareResult = fmt.Sprintf("Your %dg share as Quartermaster was deducted when you signed.", gs.company.Command.Share)
		} else if broker := gs.letterBroker(); broker != nil && gs.fulfill(broker, earnShare) {
			gs.shareResult = "For signing the letter · " + broker.Name + " earned a share · +1 XP and trust"
		}
		if gs.job.due != 0 {
			gs.settleContract()
		}
		// A separately marked trade report still has a bid to compare on arrival.
		if gs.markedLead == gs.job.mark() {
			gs.markedLead = tavern.Rumor{}
		}
	}
	gs.job = courierJob{}
	gs.post.Peak = 0
	if gs.world == nil || gs.player == nil || gs.towns == nil {
		return
	}
	gs.previewRoutes(gs.dockTown.GetID())
	gs.selectOffer()
}

func (gs *GameState) previewRoutes(home string) {
	routes := dock.NearbyPorts(gs.player.GetPos(), gs.world, gs.towns, home)
	for i, r := range routes {
		if r.Port != nil {
			gs.offers[i] = gs.newLetter(r.Port.GetID(), r.Steps, letterFinders[i])
		}
	}
}

func (gs *GameState) selectOffer() {
	gs.job = gs.offers[0]
}

// The harbourmaster offers the first letter. A Quartermaster finds a second,
// longer one and keeps a share.
var letterFinders = [2]assignment{navigator, quartermaster}

func (gs *GameState) otherLetter() (courierJob, bool) {
	if gs.job.accepted || gs.company.holder(quartermaster) == nil || gs.offers[1].destination == "" || gs.offers[1].reward <= 0 {
		return courierJob{}, false
	}
	if gs.job.broker != 0 {
		return gs.offers[0], true
	}
	return gs.offers[1], true
}

// refreshLetters follows the Quartermaster. Their letter goes with them.
func (gs *GameState) refreshLetters() {
	if gs.job.accepted || gs.offers[1].destination == "" {
		return
	}
	theirs := gs.job.destination == gs.offers[1].destination
	gs.offers[1] = gs.newLetter(gs.offers[1].destination, gs.offers[1].steps, quartermaster)
	if !theirs {
		return
	}
	gs.job = gs.offers[1]
	if gs.job.broker == 0 || gs.job.reward <= 0 {
		gs.job = gs.offers[0]
	}
	gs.estimateLetter()
}

func (gs *GameState) switchLetter() {
	if job, ok := gs.otherLetter(); ok {
		gs.job = job
		gs.estimateLetter()
	}
}

func (gs *GameState) newLetter(destination string, steps int, duty assignment) courierJob {
	h := gs.company.holder(quartermaster)
	if duty != quartermaster || h == nil {
		return gs.letterQuote(destination, steps, navigator, 0)
	}
	job := gs.letterQuote(destination, steps, duty, h.Share)
	job.broker = h.Home + 1
	return job
}

func (gs *GameState) letterBroker() *officer {
	if gs.job.broker == 0 {
		return nil
	}
	return gs.company.person(gs.job.broker)
}

func (gs *GameState) letterQuote(destination string, steps int, duty assignment, share int) courierJob {
	reward := gs.grossLetter(steps)
	if reward == 0 {
		return courierJob{}
	}
	if duty == quartermaster {
		reward -= share
	}
	return courierJob{destination: destination, steps: steps, reward: reward}
}

func (j courierJob) mark() tavern.Rumor {
	if j.legacy {
		return tavern.Rumor{TownID: j.destination, Text: fmt.Sprintf("Sealed letter. Dock to collect %d gold.", j.reward)}
	}
	return tavern.Rumor{TownID: j.destination, Text: "Sealed letter. Dock to collect payment."}
}

func (gs *GameState) takeLetter() {
	if !gs.job.accepted {
		if gs.job.destination == "" || gs.job.reward <= 0 {
			return
		}
		gross := gs.grossLetter(gs.job.steps)
		if gross < gs.job.reward {
			return
		}
		gs.offices.Origin = gs.dockTown.GetID()
		gs.post = postAccount{Spent: postCapacity - gs.postPoints() + gross*pointsPerGold, Updated: gs.clock.CurrentTick(), Peak: gs.letterLoad()}
		duty := assignment("")
		if gs.job.broker != 0 {
			duty = quartermaster
		}
		gs.record(logEntry{Event: tookLetter, Duty: duty, Destination: gs.job.destination})
	}
	if gs.dockFocus == dockPageMenu {
		gs.dockFocus = dockPageRecruit
	}
	gs.job.accepted = true
	if gs.markedLead.TownID != gs.job.destination || (gs.markedLead.Summary == "" && gs.markedLead.Quote == "") {
		gs.markedLead = gs.job.mark()
	}
}

// Route planning belongs to entering the quay, never the draw loop.
// Visiting a shop or hiring hands can change the next estimate.
func (gs *GameState) estimateLetter() {
	gs.letterPassage = passageEstimate{}
	if gs.job.destination != "" && gs.wind != nil && gs.world != nil && gs.clock != nil {
		gs.letterPassage = gs.estimatePassage(gs.plannedRoute(gs.job.destination))
	}
}

func (gs *GameState) letterBudget() (string, string) {
	p := gs.letterPassage
	terms := fmt.Sprintf("%dg less 1g per crate at peak · Min 1g", gs.job.reward)
	if gs.job.legacy {
		terms = fmt.Sprintf("Fixed pay · %dg", gs.job.reward)
	}
	if !p.Valid {
		return "No time estimate", fmt.Sprintf("Shortest route %d tiles · %s", gs.job.steps, terms)
	}
	detail := fmt.Sprintf("%d tiles · %s", p.Steps, terms)
	food := foodPrice * gs.rationsFor(p.Meals)
	net := gs.letterPayout(gs.job) - p.Wages - food
	heading := fmt.Sprintf("%s · Wages %dg · Food %dg · Net %+dg", capitalized(p.span()), p.Wages, food, net)
	return heading, detail
}

func (gs *GameState) courierRows() []overlayRow {
	var rows []overlayRow
	if gs.courierPaid > 0 {
		receipt := fmt.Sprintf("Harbourmaster paid %d gold. You and each posted officer earned 1 XP.", gs.courierPaid)
		if gs.contractResult != "" {
			receipt = gs.contractResult + " · You and each posted officer earned 1 XP."
		}
		height := 72
		if gs.shareResult != "" {
			height = 104
		}
		rows = append(rows, overlayRow{
			kind: rowCallout, height: height, icon: coinIcon, detail: gs.shareResult,
			text:        "Letter delivered",
			subtext:     receipt,
			badge:       fmt.Sprintf("+%dg", gs.courierPaid),
			badgeColor:  colorGood,
			badgeBg:     colorGoodBg,
			badgeEdge:   colorGoodEdge,
			accentColor: colorGood,
		})
	}
	if gs.job.destination == "" {
		if gs.postPoints() < pointsPerGold {
			rows = append(rows, overlayRow{kind: rowCallout, icon: letterIcon, text: gs.postNotice()})
		}
		return rows
	}
	port := gs.towns.GetByID(gs.job.destination)
	title := fmt.Sprintf("Deliver a letter to %s", port.GetName())
	heading, detail := gs.letterBudget()
	label := "Take letter (J)"
	badge := fmt.Sprintf("+%dg", gs.letterPayout(gs.job))
	badgeFg := colorGood
	badgeBg := colorGoodBg
	badgeEd := colorGoodEdge
	accent := colorGood

	if gs.job.accepted {
		if gs.job.due != 0 {
			detail = gs.contractLabel()
		}
		label = "Mark destination (J)"
		badge = fmt.Sprintf("Aboard · %dg", gs.letterPayout(gs.job))
		if gs.markedLead.TownID == gs.job.destination {
			badge += " · Marked"
		}
	}
	row := overlayRow{
		kind: rowCallout, height: 104, detail: heading,
		icon: letterIcon, text: title,
		subtext:     detail,
		badge:       badge,
		badgeColor:  badgeFg,
		badgeBg:     badgeBg,
		badgeEdge:   badgeEd,
		accentColor: accent,
	}
	if !gs.job.accepted || gs.markedLead.TownID != gs.job.destination {
		row.cardAction = gs.takeLetter
		row.buttons = []overlayAction{{label: label, style: btnSuccess, do: gs.takeLetter}}
	}
	if other, ok := gs.otherLetter(); ok {
		name := gs.towns.GetByID(other.destination).GetName()
		h := gs.company.holder(quartermaster)
		row.height = 104
		note := fmt.Sprintf("%s has one to %s · %dg after a %dg share", h.Name, name, gs.letterPayout(other), h.Share)
		if gs.job.broker != 0 {
			note = fmt.Sprintf("The harbourmaster has one to %s · %dg", name, gs.letterPayout(other))
		}
		return append(rows, row, overlayRow{kind: rowCallout, height: 44, text: note, buttons: []overlayAction{{label: "Other letter (O)", style: btnInfo, do: gs.switchLetter}}})
	}
	return append(rows, row)
}
