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
	accepted    bool
	due         int
}

// updateCourier runs once on arrival, never while drawing the dock.
func (gs *GameState) updateCourier() {
	gs.courierPaid = 0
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
		if gs.company.Duty == quartermaster {
			gs.fulfill(&gs.company.Officer, earnShare)
		}
		if gs.job.due != 0 {
			gs.settleContract()
		}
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
	return letterQuote(destination, steps, duty, gs.company.Officer.Share)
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
	gs.dockFocus = 0
	gs.job.accepted = true
	gs.markedLead = gs.job.mark()
}

func (gs *GameState) courierRows() []overlayRow {
	var rows []overlayRow
	if gs.courierPaid > 0 {
		receipt := fmt.Sprintf("Harbourmaster paid %d gold. %s earned 1 XP.", gs.courierPaid, gs.company.Officer.Name)
		if gs.contractResult != "" {
			receipt = gs.contractResult + " · Officer +1 XP"
		}
		rows = append(rows, overlayRow{
			kind: rowCallout, height: 72, icon: coinIcon,
			text:        "Letter Delivered!",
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
	title := fmt.Sprintf("Dispatch to %s", port.GetName())
	detail := fmt.Sprintf("%d tiles by water · No cargo space needed", gs.job.steps)
	label := "Take letter (J)"
	badge := fmt.Sprintf("+%dg", gs.job.reward)
	badgeFg := colorGood
	badgeBg := colorGoodBg
	badgeEd := colorGoodEdge
	accent := colorGood

	if gs.job.accepted {
		detail = "Dock there to collect your gold"
		if gs.job.due != 0 {
			detail = gs.contractLabel()
		}
		label = "Restore mark (J)"
		badge = "Letter aboard"
	}
	row := overlayRow{
		kind: rowCallout,
		icon: letterIcon, text: title,
		subtext:     detail,
		badge:       badge,
		badgeColor:  badgeFg,
		badgeBg:     badgeBg,
		badgeEdge:   badgeEd,
		accentColor: accent,
	}
	if !gs.job.accepted || gs.markedLead != gs.job.mark() {
		row.cardAction = gs.takeLetter
		row.buttons = []overlayAction{{label: label, style: btnSuccess, do: gs.takeLetter}}
	}
	return append(rows, overlayRow{kind: rowSection, text: "SEALED ORDERS"}, row)
}
