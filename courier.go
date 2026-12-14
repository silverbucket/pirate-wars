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
}

// updateCourier runs once on arrival, never while drawing the dock.
func (gs *GameState) updateCourier() {
	gs.courierPaid = 0
	if gs.job.accepted {
		if gs.job.destination != gs.dockTown.GetID() {
			return
		}
		gs.courierPaid = gs.job.reward
		gs.hold.Gold += gs.courierPaid
		gs.record(logEntry{Event: paidLetter, Gold: gs.courierPaid})
		if gs.markedLead == gs.job.mark() {
			gs.markedLead = tavern.Rumor{}
		}
	}
	gs.job = courierJob{}
	if gs.world == nil || gs.player == nil || gs.towns == nil {
		return
	}
	dest, steps := dock.NearestPort(gs.player.GetPos(), gs.world, gs.towns, gs.dockTown.GetID())
	if dest != nil {
		gs.job = newLetter(dest.GetID(), steps)
	}
}

func newLetter(destination string, steps int) courierJob {
	return courierJob{destination: destination, steps: steps, reward: 8 + steps/10}
}

func (j courierJob) mark() tavern.Rumor {
	return tavern.Rumor{TownID: j.destination, Text: fmt.Sprintf("Sealed letter. Dock to collect %d gold.", j.reward)}
}

func (gs *GameState) takeLetter() {
	if !gs.job.accepted {
		gs.record(logEntry{Event: tookLetter, Destination: gs.job.destination})
	}
	gs.job.accepted = true
	gs.markedLead = gs.job.mark()
}

func (gs *GameState) courierRows() []overlayRow {
	var rows []overlayRow
	if gs.courierPaid > 0 {
		rows = append(rows, overlayRow{
			kind:        rowCallout,
			text:        "Letter Delivered!",
			subtext:     fmt.Sprintf("Harbourmaster paid your courier fee of %d gold.", gs.courierPaid),
			badge:       fmt.Sprintf("+%dg", gs.courierPaid),
			badgeColor:  colorGood,
			badgeBg:     colorGoodBg,
			badgeEdge:   colorGoodEdge,
			accentColor: colorGood,
		})
	}
	if gs.job.destination == "" {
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
		detail = "Sealed letter aboard · Dock at destination to collect payment"
		label = "Restore mark (J)"
		badge = "ABOARD"
	}
	row := overlayRow{
		kind:        rowCallout,
		text:        title,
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
	return append(rows, overlayRow{kind: rowSection, text: "HARBOURMASTER DISPATCH"}, row)
}
