package main

import (
	"encoding/json"
)

// Voyages saved before the five posts had one first officer with a duty, a
// separate helmsman and eight specialist stations.
const (
	oldHelmsman     assignment = "Helmsman"
	oldLookout      assignment = "Lookout"
	oldMasterGunner assignment = "Master gunner"
	oldBoatswain    assignment = "Boatswain"
	oldCarpenter    assignment = "Carpenter"
	oldMasterAtArms assignment = "Master-at-arms"
	oldCook         assignment = "Cook"
	oldSurgeon      assignment = "Surgeon"
)

var postFor = map[assignment]assignment{
	oldHelmsman:     navigator,
	navigator:       navigator,
	oldLookout:      navigator,
	oldMasterGunner: gunner,
	oldBoatswain:    bosun,
	oldCarpenter:    bosun,
	firstMate:       firstMate,
	oldMasterAtArms: firstMate,
	quartermaster:   quartermaster,
	oldCook:         quartermaster,
	oldSurgeon:      quartermaster,
}

// When two old posts merge into one, or three posts are already filled, the
// earlier one here keeps its officer. Everybody else stays aboard without one.
var oldStations = [...]assignment{firstMate, oldSurgeon, oldBoatswain, oldMasterGunner, oldMasterAtArms, oldCarpenter, oldCook, oldLookout}

type oldOfficer struct {
	officer
	Station assignment
}

type oldCompany struct {
	Officer    *oldOfficer
	Companions []oldOfficer
	Duty       assignment
	Helm       int // Home + 1. Zero was the first officer and -1 was nobody.
}

func (c *shipCompany) UnmarshalJSON(data []byte) error {
	type current shipCompany       // Without this method.
	c.Experience = startExperience // Older voyages never counted it.
	if err := json.Unmarshal(data, (*current)(c)); err != nil {
		return err
	}
	var old oldCompany
	if err := json.Unmarshal(data, &old); err != nil {
		return err
	}
	if old.Officer != nil {
		c.adopt(old)
	}
	return nil
}

func (c *shipCompany) adopt(old oldCompany) {
	first := old.Officer.officer
	if first.Name == "" || old.Duty != navigator && old.Duty != quartermaster {
		return // An empty roster fails validation, as a damaged voyage should.
	}
	c.oldDuty = old.Duty
	c.Officers = []officer{first}
	for _, h := range old.Companions {
		c.Officers = append(c.Officers, h.officer)
	}
	if c.Spyglass != 0 {
		c.Spyglass = 1 // It used to have an owner. Now it belongs to the ship.
	}
	give := func(i int, old assignment) {
		post := postFor[old]
		if post != "" && c.Officers[i].Post == "" && c.holder(post) == nil && c.postsHeld() < c.postLimit() {
			c.Officers[i].Post = post
		}
	}
	give(0, old.Duty)
	for i := range c.Officers {
		if old.Helm != 0 && c.Officers[i].Home+1 == old.Helm {
			give(i, oldHelmsman)
		}
	}
	for _, station := range oldStations {
		for i, h := range old.Companions {
			if h.Station == station {
				give(i+1, station)
			}
		}
	}
}

// settleOrders drops sailing orders the old watch gave and the new one can't
// carry out. The captain picks them up again from a stopped ship.
func (gs *GameState) settleOrders(s *voyageSave) {
	c := &gs.company
	if c.oldDuty == "" {
		return
	}
	if c.CaptainPlots && !c.captainCanPlot() {
		c.CaptainPlots = false
	}
	steers := c.helmsman() != nil
	holding := s.Course.PortID == "" && len(s.Course.Points) == 0
	if s.Course.Active && (!steers || holding) {
		s.Course.Active, s.Course.Waiting, s.Course.Route = false, 0, nil
	}
	if s.Course.PortID != "" && !gs.canPlotPort() {
		s.Course = shipCourse{Order: s.Course.Order}
	}
	c.oldDuty = ""
}
