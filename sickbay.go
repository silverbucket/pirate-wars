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

func (gs *GameState) recoverHands() {
	c := &gs.company
	if c.Wounded == 0 || gs.stores.Morale == 0 {
		return
	}
	healed := min(c.Wounded, c.recoveryRate())
	c.Wounded -= healed
	report := fmt.Sprintf("%s · %d back on duty · %d wounded", c.caregiver(), healed, c.Wounded)
	gs.record(logEntry{Event: logEvent(report)})
}

func (c *shipCompany) nightsToRecover(extraWounds int) int {
	rate := c.recoveryRate()
	return (c.Wounded + extraWounds + rate - 1) / rate
}

func (c *shipCompany) sickbayRow() overlayRow {
	rate := c.recoveryRate()
	row := overlayRow{kind: rowCallout, height: 56,
		text:    fmt.Sprintf("%d ready · %d wounded", c.readyHands(), c.Wounded),
		subtext: fmt.Sprintf("%s · Nightly recovery limit %d", c.caregiver(), rate)}
	if c.Wounded > 0 {
		row.accentColor = colorWarn
		row.subtext = fmt.Sprintf("%s · %d per night · Midnights to full strength %d", c.caregiver(), rate, c.nightsToRecover(0))
	}
	if penalty := watchPenalty(c.readyHands()); penalty > 0 {
		row.badge, row.badgeColor = fmt.Sprintf("−%d%% speed · Need %d ready", penalty, sailingWatch), colorWarn
	}
	return row
}
