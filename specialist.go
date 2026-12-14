package main

import "slices"

const (
	firstMate assignment = "First mate"
	surgeon   assignment = "Surgeon"
	carpenter assignment = "Carpenter"
	lookout   assignment = "Lookout"
	cook      assignment = "Cook"
)

var specialistDuties = [...]assignment{firstMate, surgeon, carpenter, lookout, cook}

func (d assignment) perk(candidate *officer) string {
	switch d {
	case firstMate:
		return "+3 morale when wages are paid"
	case surgeon:
		return "Missed meals or pay cost 4 less morale"
	case carpenter:
		return "Repairs cost 1g less, minimum 1g"
	case cook:
		if candidate == nil {
			return "Raise morale and stretch stores"
		}
		return candidate.cooking().perk()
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
