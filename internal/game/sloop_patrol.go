package game

import (
	"fmt"
	"slices"
)

const (
	patrolLimit   = 5
	sightingRange = 12
	sightingPay   = 2
)

type patrolReport [patrolLimit]string

func (r patrolReport) count() int {
	if n := slices.Index(r[:], ""); n >= 0 {
		return n
	}
	return len(r)
}

// Count actual ships seen underway, once each, even if a trader changes cargo.
func (gs *GameState) sightTraders() {
	f := &gs.fleet
	count := f.Sightings.count()
	if count == patrolLimit {
		return
	}
	ships := gs.npcs.GetList()
	for i := range ships {
		n := &ships[i]
		if !closeTo(f.Position, n.GetPos(), gs.company.Away.lookout()) || slices.Contains(f.Sightings[:count], n.GetID()) {
			continue
		}
		f.Sightings[count] = n.GetID()
		count++
		if count == patrolLimit {
			return
		}
	}
}

// knownShip accepts a ship afloat, or one that was until you sank her.
func (gs *GameState) knownShip(id string) bool {
	return gs.npcs.GetByID(id) != nil || gs.shipIDs.Issued(id) || oldShipID(id)
}

// shipName still answers for a ship you have sunk.
func (gs *GameState) shipName(id string) string {
	if n := gs.npcs.GetByID(id); n != nil {
		return n.GetName()
	}
	return "A ship since sunk"
}

func (gs *GameState) validPatrol() bool {
	f := &gs.fleet
	n := f.Sightings.count()
	for i, id := range f.Sightings {
		if i >= n {
			if id != "" {
				return false
			}
		} else if !gs.knownShip(id) || slices.Contains(f.Sightings[:i], id) {
			return false
		}
	}
	return !f.Delivered || f.Proceeds == n*sightingPay && (n < 3 || gs.company.Away.XP > 0)
}

func (gs *GameState) filePatrol() {
	f := &gs.fleet
	n := f.Sightings.count()
	f.Proceeds = n * sightingPay
	paid := gs.creditGold(f.Proceeds)
	msg := fmt.Sprintf("Patrol · Ships logged %d · +%dg", n, paid)
	if n >= 3 {
		gs.teach(&gs.company.Away)
		msg += " · +1 XP"
	}
	gs.record(logEntry{Event: logEvent(msg), Gold: paid, PortID: f.Destination})
	gs.interrupt(Stop{Reason: stopArrival, Text: msg})
}

func (gs *GameState) patrolRow(expenses int) overlayRow {
	f := &gs.fleet
	n := f.Sightings.count()
	detail := fmt.Sprintf("Pays %dg on arrival. Spotting three ships earns the captain 1 XP.", n*sightingPay)
	if f.Delivered {
		detail = fmt.Sprintf("Paid %dg, or %+dg after costs.", f.Proceeds, f.Proceeds-expenses)
		if n >= 3 {
			detail += " The sloop captain earned 1 XP."
		}
	} else if f.ReturnPort != "" {
		detail = "Patrol cancelled. No payment."
	}
	return overlayRow{kind: rowCallout, icon: bookIcon, text: fmt.Sprintf("Patrol · %d of %d ships spotted · Cost %dg", n, patrolLimit, expenses), subtext: detail}
}
