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
		rows = append(rows, overlayRow{text: fmt.Sprintf("Letter delivered. Earned %d gold.", gs.courierPaid), heading: true})
	}
	if gs.job.destination == "" {
		return rows
	}
	port := gs.towns.GetByID(gs.job.destination)
	title := fmt.Sprintf("Letter for %s   /   %d gold", port.GetName(), gs.job.reward)
	detail := fmt.Sprintf("%d sailing steps by the shortest water route. No cargo space needed.", gs.job.steps)
	label := "Take letter (J)"
	if gs.job.accepted {
		detail = "Letter aboard. Dock at the destination to get paid."
		label = "Restore mark (J)"
	}
	row := overlayRow{text: title, heading: true}
	if !gs.job.accepted || gs.markedLead != gs.job.mark() {
		row.buttons = []overlayAction{{label: label, do: gs.takeLetter}}
	}
	return append(rows, row, overlayRow{text: detail, dim: true})
}
