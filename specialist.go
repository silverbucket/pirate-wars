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

func (d assignment) perk(candidate *officer) string {
	switch d {
	case masterAtArms:
		if candidate == nil {
			return "Reduce injuries when boarding"
		}
		return fmt.Sprintf("Boarding injuries −%d", candidate.handsSaved())
	case masterGunner:
		if candidate == nil {
			return "Force surrender after a refused demand"
		}
		return fmt.Sprintf("Prevent %d hull damage in a clash", candidate.hullSaved())
	case firstMate:
		return "+3 payday morale · Mentor · Successor above 30 health"
	case surgeon:
		if candidate == nil {
			return "Save 4 morale · Heal 2–3 hands per meal"
		}
		return fmt.Sprintf("Save 4 morale · Heal %d hands per meal", candidate.treatmentRate())
	case carpenter:
		return "Repairs cost 1g less, minimum 1g"
	case cook:
		if candidate == nil {
			return "Raise morale and stretch stores"
		}
		return candidate.cooking().perk()
	case boatswain:
		if candidate == nil {
			return "Repair at sea with kits from the shipwright"
		}
		return fmt.Sprintf("Up to +%d hull per kit · Orders on Ship (S)", candidate.patchSize())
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
