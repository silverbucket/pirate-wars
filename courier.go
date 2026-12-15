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
	broker      int // Signing quartermaster's Home + 1, or zero for a navigator.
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
		gs.courierPaid = gs.job.reward
		gs.hold.Gold += gs.courierPaid
		gs.company.Officer.XP++
		gs.company.Deliveries++
		gs.changeStanding(gs.dockTown.GetFlag(), 1)
		gs.record(logEntry{Event: paidLetter, Officer: gs.company.Officer.Name, Gold: gs.courierPaid, Duty: gs.company.Duty})
		if gs.job.broker != 0 && gs.job.broker == gs.company.Command.ID {
			gs.shareResult = fmt.Sprintf("Your %dg share as quartermaster was deducted when you signed.", gs.company.Command.Share)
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
			gs.offers[i] = gs.newLetter(r.Port.GetID(), r.Steps, duties[i])
		}
	}
}

func (gs *GameState) selectOffer() {
	gs.job = gs.offers[0]
	if gs.company.Duty == quartermaster {
		gs.job = gs.offers[1]
	}
}

func (gs *GameState) newLetter(destination string, steps int, duty assignment) courierJob {
	job := letterQuote(destination, steps, duty, gs.company.Officer.Share)
	if duty == quartermaster {
		job.broker = gs.company.Officer.Home + 1
	}
	return job
}

func (gs *GameState) letterBroker() *officer {
	c := &gs.company
	id := gs.job.broker
	if id == 0 {
		return nil
	}
	for i := 0; i <= len(c.Companions); i++ {
		if h := c.hero(i); h.Home+1 == id {
			return h
		}
	}
	for _, h := range []*officer{&c.Away, &c.Former.Hero} {
		if h.Name != "" && h.Home+1 == id {
			return h
		}
	}
	return nil
}

func letterQuote(destination string, steps int, duty assignment, share int) courierJob {
	reward := 8 + steps/10
	if duty == quartermaster {
		reward -= share
	}
	return courierJob{destination: destination, steps: steps, reward: reward}
}

func (j courierJob) mark() tavern.Rumor {
	return tavern.Rumor{TownID: j.destination, Text: fmt.Sprintf("Sealed letter. Dock to collect %d gold.", j.reward)}
}

func (gs *GameState) takeLetter() {
	if !gs.job.accepted {
		gs.record(logEntry{Event: tookLetter, Duty: gs.company.Duty, Destination: gs.job.destination})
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
	if !p.Valid {
		if !gs.job.accepted && gs.job.steps > 0 {
			return "No time estimate", fmt.Sprintf("Shortest route %d tiles · No cargo space needed", gs.job.steps)
		}
		return "Sealed orders · No route estimate", "No cargo space needed"
	}
	detail := fmt.Sprintf("Planned route %d tiles · No cargo space needed", p.Steps)
	food := foodPrice * gs.rationsFor(p.Meals)
	net := gs.job.reward - p.Wages - food
	heading := fmt.Sprintf("Est. %dh · Wages %dg · Food %dg · Net %+dg", p.Hours, p.Wages, food, net)
	// A favor is optional. Only quote the extra purchase if still needed.
	officer := gs.company.Officer
	if gs.company.Duty == navigator && officer.XP == 0 && !officer.FavorDone &&
		!gs.company.captainCanPlot() && gs.company.trainedCompanion() == nil {
		_, good := officer.favor()
		market := gs.dockTown.Market()
		if gs.hold.Cargo.Amount(good) == 0 && market.Stock(good) > 0 {
			price := market.BuyPrice(good)
			detail = fmt.Sprintf("Planned route %d tiles · Optional favor · %dg for %s leaves %+dg net", p.Steps, price, good, net-price)
		}
	}
	return heading, detail
}

func (gs *GameState) courierRows() []overlayRow {
	var rows []overlayRow
	if gs.courierPaid > 0 {
		receipt := fmt.Sprintf("Harbourmaster paid %d gold. %s earned 1 XP.", gs.courierPaid, gs.company.Officer.Name)
		if gs.contractResult != "" {
			receipt = gs.contractResult + " · " + gs.company.Officer.Name + " earned 1 XP."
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
		if gs.offers[0].destination != "" {
			rows = append(rows, overlayRow{text: "No second route. Return to your ship (Esc, K) to assign a navigator."})
		}
		return rows
	}
	port := gs.towns.GetByID(gs.job.destination)
	title := fmt.Sprintf("Deliver a letter to %s", port.GetName())
	heading, detail := gs.letterBudget()
	label := "Take letter (J)"
	badge := fmt.Sprintf("+%dg", gs.job.reward)
	badgeFg := colorGood
	badgeBg := colorGoodBg
	badgeEd := colorGoodEdge
	accent := colorGood

	if gs.job.accepted {
		if gs.job.due != 0 {
			detail = gs.contractLabel()
		}
		label = "Mark destination (J)"
		badge = fmt.Sprintf("Aboard · %dg", gs.job.reward)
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
	return append(rows, row)
}
