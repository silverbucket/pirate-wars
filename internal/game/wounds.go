package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/people"
)

const (
	maxScars          = 6
	woundWarningTicks = 60 // About a week before the deadline.
	boardingInjury    = 30 // What leading a fight on deck costs, and too hurt to lead one.
	noTreatment       = "Need a ration or a Quartermaster."
)

func (p *character) maxHealth() int {
	return 100 - 10*p.Scars
}

func (gs *GameState) validWound(p *character) bool {
	if p.TreatBy == 0 {
		return true
	}
	left := p.TreatBy - gs.clock.CurrentTick()
	return (p.Scars < maxScars || p.Mortal) && p.TreatBy > 0 && p.Health <= boardingInjury && left > 0 && left <= economy.TicksPerMonth
}

func (gs *GameState) woundTick() {
	now := gs.clock.CurrentTick()
	check := func(p *character, name string) {
		if p.TreatBy == 0 {
			return
		}
		var msg string
		switch {
		case now >= p.TreatBy:
			p.TreatBy = 0
			p.Scars++
			msg = fmt.Sprintf("%s scarred · Maximum health %d", name, p.maxHealth())
			gs.record(logEntry{Event: logEvent(msg)})
		case p.TreatBy-now == woundWarningTicks:
			if p.Mortal {
				msg = name + " will die in a week without care · Crew (K), Wounded (X)"
			} else {
				msg = name + " · One week to treat · Crew (K), Wounded (X)"
			}
		default:
			return
		}
		gs.interrupt(Stop{Reason: stopCrew, Text: msg})
	}
	c := &gs.company
	if c.Profile.Mortal && c.Profile.TreatBy <= now {
		gs.loseCaptain()
		if gs.captainLost {
			return
		}
	} else {
		check(&c.Profile, c.Captain)
	}
	for i := len(c.Officers) - 1; i >= 0; i-- {
		h := c.hero(i)
		if h.Profile.Mortal && h.Profile.TreatBy <= now {
			gs.loseOfficer(i)
			continue
		}
		check(&h.Profile, h.Name)
	}
}

func (gs *GameState) treatment() (cost, id int, name string) {
	c := &gs.company
	if h := c.holder(quartermaster); h != nil && h.Profile.TreatBy == 0 {
		return 0, h.Home + 1, h.Name
	}
	return 1, c.Command.ID, c.Captain
}

func (gs *GameState) nextPatient() (*character, string, int) {
	c := &gs.company
	p, name, index := &c.Profile, c.Captain, -1
	for i := range c.Officers {
		h := c.hero(i)
		if due := h.Profile.TreatBy; due != 0 && (p.TreatBy == 0 || due < p.TreatBy) {
			p, name, index = &h.Profile, h.Name, i
		}
	}
	return p, name, index
}

func (gs *GameState) openPatient() {
	p, _, i := gs.nextPatient()
	if p.TreatBy == 0 {
		return
	}
	if i < 0 {
		gs.companyPage = captainPage
	} else {
		gs.openPerson(i)
	}
}

func (gs *GameState) treatWound() {
	p, name := gs.sheetProfile()
	if p == nil || p.TreatBy == 0 {
		gs.openPatient()
		return
	}
	cost, id, healer := gs.treatment()
	if gs.rations() < cost {
		gs.setNotice(noTreatment)
		return
	}
	gs.changeRations(-cost)
	p.Mortal = false
	p.TreatBy = 0
	p.Health = min(p.maxHealth(), p.Health+boardingInjury)
	msg := fmt.Sprintf("%s treated · Health %d", name, p.Health)
	if cost != 0 {
		msg += " · One ration used"
	}
	if p != &gs.company.Profile {
		h := gs.sheetOfficer()
		if !h.CaredBy[id] {
			h.CaredBy[id] = true
			if id == gs.company.Command.ID {
				gs.kindness(h, people.Tended, careRegard)
			}
			msg += fmt.Sprintf(" · Regard for %s +%d", healer, careRegard)
		}
	}
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg)
}

func (gs *GameState) treatmentRow(p *character) overlayRow {
	cost, id, healer := gs.treatment()
	detail := "Captain · 1 ration · +30 health"
	if cost == 0 {
		detail = healer + " · +30 health free"
	}
	if p != &gs.company.Profile && !gs.sheetOfficer().CaredBy[id] {
		detail += fmt.Sprintf(" · +%d regard for the healer", careRegard)
	}
	warning := "Treat within " + gs.daysLeft(p.TreatBy) + " or lose 10 max health"
	if p != &gs.company.Profile {
		warning = fmt.Sprintf("Treat within %s or lose 10 max health permanently", gs.daysLeft(p.TreatBy))
	}
	if p.Mortal {
		warning = "Dies in " + gs.daysLeft(p.TreatBy) + " without treatment"
	}
	return overlayRow{kind: rowCallout, height: 56, icon: hatIcon, text: warning, subtext: detail, buttons: []overlayAction{{label: "Treat (X)", style: btnSuccess, disabled: gs.rations() < cost, disabledReason: noTreatment, do: gs.treatWound}}}
}
