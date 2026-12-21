package main

import (
	"fmt"
	"slices"
)

const (
	masterAtArms assignment = "Master-at-arms"
	masterGunner assignment = "Master gunner"
	boatswain    assignment = "Boatswain"
	firstMate    assignment = "First mate"
	surgeon      assignment = "Surgeon"
	carpenter    assignment = "Carpenter"
	lookout      assignment = "Lookout"
	cook         assignment = "Cook"
)

var specialistDuties = [...]assignment{firstMate, surgeon, carpenter, lookout, cook, boatswain, masterGunner, masterAtArms}

func (gs *GameState) postEffect(d assignment, candidate *officer) string {
	switch d {
	case masterAtArms:
		if candidate.afraidOf(gs.company.Command.ID) {
			return fmt.Sprintf("Afraid · Needs %d course tiles at helm", candidate.Fear.Remaining)
		}
		return fmt.Sprintf("Boarding injuries −%d", candidate.handsSaved())
	case masterGunner:
		return fmt.Sprintf("Prevent %d hull damage in a clash", candidate.hullSaved())
	case firstMate:
		if !candidate.fitToSucceed() {
			return "Cannot inherit. Heal wounds and exceed 30 HP."
		}
		return "Trains hands, succeeds you · +3 payday morale"
	case surgeon:
		return fmt.Sprintf("Heals %d per meal · Hardship costs 4 less morale", candidate.treatmentRate())
	case carpenter:
		return "Port repairs cost 1g less, minimum 1g"
	case cook:
		g := candidate.cooking()
		meals := gs.mealsWithCook(gs.company.aboardHands(), gs.stores.Food, g)
		return fmt.Sprintf("Food for %d nights · +%d morale per meal", meals, g.morale)
	case boatswain:
		return fmt.Sprintf("Repair at sea · Up to +%d hull per kit", candidate.patchSize())
	case lookout:
		return "Hunt spots traders 2 tiles farther"
	}
	return ""
}

func (c *shipCompany) specialist(duty assignment) *officer {
	if duty == "" {
		return nil
	}
	for i := range c.Companions {
		if c.Companions[i].Station == duty {
			return &c.Companions[i]
		}
	}
	return nil
}

// The first officer already has a duty. Only companions can staff these posts.
func (c *shipCompany) validStations() bool {
	if c.Officer.Station != "" {
		return false
	}
	seen := map[assignment]bool{}
	for _, hero := range c.Companions {
		duty := hero.Station
		if duty == "" {
			continue
		}
		if seen[duty] || !slices.Contains(specialistDuties[:], duty) {
			return false
		}
		seen[duty] = true
	}
	return true
}
