package main

import "fmt"

const maxScars = 6

func (p *character) maxHealth() int {
	return 100 - 10*p.Scars
}

func (gs *GameState) validWound(p *character) bool {
	if p.TreatBy == 0 {
		return true
	}
	left := p.TreatBy - gs.clock.CurrentTick()
	return (p.Scars < maxScars || p.Mortal) && p.TreatBy > 0 && p.Health <= boardingInjury && left > 0 && left <= gs.clock.TicksPerDay()
}

func (gs *GameState) woundTick() {
	now := gs.clock.CurrentTick()
	captain := gs.company.Command.ID
	check := func(p *character, name string, h *officer) {
		if p.TreatBy == 0 {
			return
		}
		switch {
		case now >= p.TreatBy:
			p.TreatBy = 0
			p.Scars++
			msg := fmt.Sprintf("%s scarred · Maximum health %d", name, p.maxHealth())
			if h != nil {
				h.Fear = boardingFear{Captain: captain, Remaining: confidenceDistance}
				if h.afraidOf(gs.company.Command.ID) {
					msg += " · Afraid to board · See profile"
				}
			}
			gs.record(logEntry{Event: logEvent(msg)})
			gs.setNotice(msg)
		case p.TreatBy-now == gs.clock.TicksPerDay()/4:
			if p.Mortal {
				gs.setNotice(name + " will die in 6h without care · K, X")
			} else {
				gs.setNotice(name + " · 6h to treat · Company (K), Wounds (X)")
			}
		default:
			return
		}
		gs.travelRate, gs.tickProgress = 1, 0
	}
	c := &gs.company
	if c.Profile.Mortal && c.Profile.TreatBy <= now {
		gs.loseCaptain()
		if gs.captainLost {
			return
		}
	} else {
		check(&c.Profile, c.Captain, nil)
	}
	for i := len(c.Companions); i >= 0; i-- {
		h := c.hero(i)
		if i > 0 && h.Profile.Mortal && h.Profile.TreatBy <= now {
			gs.loseCompanion(i - 1)
			continue
		}
		check(&h.Profile, h.Name, h)
	}
}

func (gs *GameState) treatment() (cost, id int, name string) {
	c := &gs.company
	if h := c.specialist(surgeon); h != nil && h.Profile.TreatBy == 0 {
		return 0, h.Home + 1, h.Name
	}
	return 1, c.Command.ID, c.Captain
}

func (gs *GameState) nextPatient() (*character, string, int) {
	c := &gs.company
	p, name, index := &c.Profile, c.Captain, -1
	for i := 0; i <= len(c.Companions); i++ {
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
		gs.companyPage = heroesPage
		gs.heroIndex = i
	}
	gs.sheetOpen = true
	gs.statIndex = 0
}

func (gs *GameState) treatWound() {
	if !gs.sheetOpen {
		gs.openPatient()
		return
	}
	p, name, _ := gs.profile()
	cost, id, healer := gs.treatment()
	if p.TreatBy == 0 || gs.stores.Food < cost {
		return
	}
	gs.stores.Food -= cost
	p.Mortal = false
	p.TreatBy = 0
	p.Health = min(p.maxHealth(), p.Health+boardingInjury)
	msg := fmt.Sprintf("%s treated · Health %d", name, p.Health)
	if cost != 0 {
		msg += " · One ration used"
	}
	if p != &gs.company.Profile {
		h := gs.company.hero(gs.heroIndex)
		if !h.CaredBy[id] {
			h.CaredBy[id] = true
			msg += " · Trust +1 in " + healer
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
	if p != &gs.company.Profile && !gs.company.hero(gs.heroIndex).CaredBy[id] {
		detail += " · +1 trust in healer"
	}
	warning := "Treat before " + gs.returnTime(p.TreatBy) + " or lose 10 max health"
	if p != &gs.company.Profile {
		warning = fmt.Sprintf("Treat by %s or lose 10 max health permanently", gs.returnTime(p.TreatBy))
		if !p.Mortal {
			detail += fmt.Sprintf(". Fear fades after steering %d course tiles.", confidenceDistance)
		}
	}
	if p.Mortal {
		warning = "Death without treatment by " + gs.returnTime(p.TreatBy)
	}
	return overlayRow{kind: rowCallout, height: 56, icon: hatIcon, text: warning, subtext: detail, buttons: []overlayAction{{label: "Treat (X)", style: btnSuccess, disabled: gs.stores.Food < cost, disabledReason: "Need a ration or a surgeon.", do: gs.treatWound}}}
}
