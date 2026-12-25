package main

import "fmt"

func (o *officer) treatmentRate() int {
	if o == nil {
		return 1
	}
	if o.XP > 0 {
		return 3
	}
	return 2
}

func (c *shipCompany) recoveryRate() int {
	return c.holder(quartermaster).treatmentRate()
}

func (c *shipCompany) caregiver() string {
	if hero := c.holder(quartermaster); hero != nil {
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

	heal := func(p *character, name string) {
		if p.Health <= 0 || p.TreatBy != 0 || p.Health >= p.maxHealth() {
			return
		}
		p.Health = min(p.maxHealth(), p.Health+c.mealHealing(p))
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s recovering · Health %d", name, p.Health))})
	}
	heal(&c.Profile, c.Captain)
	for i := range c.Officers {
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

// monthsToSail is how long the ship stays short of a full watch. It covers
// every injury when the healed crew is still too small.
func (c *shipCompany) monthsToSail() int {
	rate := c.recoveryRate()
	short := min(c.Wounded+c.Sick, c.fullWatch()-c.readyHands())
	return (short + rate - 1) / rate
}

func (c *shipCompany) monthsToRecover(extraWounds int) int {
	rate := c.recoveryRate()
	return (c.Wounded + c.Sick + extraWounds + rate - 1) / rate
}
