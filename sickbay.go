package main

import "fmt"

func (o *officer) treatmentRate() int {
	if o == nil {
		return 1
	}
	if o.XP > 0 || o.Profile.bonus(resilience) > 0 {
		return 3
	}
	return 2
}

func (c *shipCompany) recoveryRate() int {
	return c.specialist(surgeon).treatmentRate()
}

func (c *shipCompany) caregiver() string {
	if hero := c.specialist(surgeon); hero != nil {
		return hero.Name
	}
	return "Crew"
}

// Always leave a hand to sail back for supplies.
func (c *shipCompany) illnessRisk() int {
	return min(2, max(0, c.readyHands()-1))
}

// Named crew recover independently of their current assignment.
func (gs *GameState) recoverLeaders() {
	c := &gs.company
	rate := 10 * c.recoveryRate()
	heal := func(p *character, name string) {
		if p.Health <= 0 || p.TreatBy != 0 || p.Health >= p.maxHealth() {
			return
		}
		p.Health = min(p.maxHealth(), p.Health+rate)
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s recovering · Health %d", name, p.Health))})
	}
	heal(&c.Profile, c.Captain)
	for i := 0; i <= len(c.Companions); i++ {
		h := c.hero(i)
		heal(&h.Profile, h.Name)
	}
}

func (gs *GameState) recoverHands() {
	c := &gs.company
	if c.Wounded+c.Sick == 0 || gs.stores.Morale == 0 {
		return
	}
	healed := min(c.Wounded+c.Sick, c.recoveryRate())
	sick := min(c.Sick, healed)
	c.Sick -= sick
	c.Wounded -= healed - sick
	report := fmt.Sprintf("%s · %d back on duty · %d wounded", c.caregiver(), healed, c.Wounded)
	if c.Sick > 0 {
		report += fmt.Sprintf(" · %d sick", c.Sick)
	}
	gs.record(logEntry{Event: logEvent(report)})
}

func (c *shipCompany) nightsToRecover(extraWounds int) int {
	rate := c.recoveryRate()
	return (c.Wounded + c.Sick + extraWounds + rate - 1) / rate
}

func (c *shipCompany) sickbayRow() overlayRow {
	rate := c.recoveryRate()
	row := overlayRow{kind: rowCallout, height: 56,
		text:    fmt.Sprintf("%d ready · %d wounded", c.readyHands(), c.Wounded),
		subtext: fmt.Sprintf("%s · After a meal, up to %d recover", c.caregiver(), rate)}
	if c.Sick > 0 {
		row.text += fmt.Sprintf(" · %d sick", c.Sick)
	}
	if c.Wounded+c.Sick > 0 {
		row.accentColor = colorWarn
		row.subtext = fmt.Sprintf("%s · %d per meal · Meals to full strength %d", c.caregiver(), rate, c.nightsToRecover(0))
	}
	if penalty := c.watchPenalty(c.readyHands()); penalty > 0 {
		row.badge, row.badgeColor = fmt.Sprintf("−%d%% speed · Need %d ready", penalty, c.fullWatch()), colorWarn
	}
	return row
}
