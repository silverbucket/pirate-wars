package game

import "slices"

// Each officer lives in exactly one roster. Their old post is remembered
// here for the return crossing, just as on the trading sloop.
type prizeCaptain struct {
	ShipID  string
	Officer officer
}

func (c *shipCompany) prizeCommand(id string) *prizeCaptain {
	for i := range c.PrizeCaptains {
		if c.PrizeCaptains[i].ShipID == id {
			return &c.PrizeCaptains[i]
		}
	}
	return nil
}

func (gs *GameState) officerShip(home int) *prizeShip {
	for i := range gs.company.PrizeCaptains {
		a := &gs.company.PrizeCaptains[i]
		if a.Officer.Home == home {
			return gs.prizeByID(a.ShipID)
		}
	}
	return nil
}

func (gs *GameState) validPrizeCaptains() bool {
	seen := map[string]bool{}
	for _, a := range gs.company.PrizeCaptains {
		h := a.Officer
		if seen[a.ShipID] || gs.prizeByID(a.ShipID) == nil || !h.Profile.valid() || h.Profile.TreatBy != 0 ||
			h.Post != "" && !slices.Contains(posts[:], h.Post) || gs.fleet.Captain == h.Home+1 {
			return false
		}
		seen[a.ShipID] = true
	}
	for _, p := range gs.prizes {
		if p.Sale.Units > 0 && !seen[p.ID] {
			return false
		}
	}
	return true
}

// Prize captains steer their own hull with the same bonus as a navigator.
// They never replace a deckhand or fill a post on the flagship.
func (gs *GameState) prizePace(p *prizeShip) float64 {
	if a := gs.company.prizeCommand(p.ID); a != nil {
		return p.share() * (1 + float64(gs.company.helmBonus(&a.Officer))/100)
	}
	return p.share()
}

func (gs *GameState) prizeCandidate() *officer {
	c := &gs.company
	order := c.crewOrder()
	if len(order) == 0 {
		return nil
	}
	return c.hero(order[gs.ships.candidate%len(order)])
}

func (gs *GameState) nextCandidateReason(p *prizeShip) string {
	if reason := gs.alongsideReason(p); reason != "" {
		return reason
	}
	if gs.company.prizeCommand(p.ID) != nil {
		return "Bring the captain back before choosing a replacement."
	}
	if len(gs.company.Officers) < 2 {
		return "There are no other officers aboard your flagship."
	}
	return ""
}

func (gs *GameState) nextCandidate(p *prizeShip) {
	gs.ships.candidate = (gs.ships.candidate + 1) % len(gs.company.Officers)
}

func (gs *GameState) appointReason(p *prizeShip) string {
	if reason := gs.alongsideReason(p); reason != "" {
		return reason
	}
	if gs.company.prizeCommand(p.ID) != nil {
		return ""
	}
	h := gs.prizeCandidate()
	switch {
	case h == nil:
		return "Hire an officer in port to give this ship a captain."
	case h.Profile.TreatBy != 0:
		return "Treat " + firstName(h.Name) + "’s wound first."
	}
	return ""
}

// A nearby prize can sail under the captain's orders even with a new
// officer. The separate trading venture has its own trust requirement.
func (gs *GameState) changePrizeCaptain(p *prizeShip) {
	c := &gs.company
	gs.armed = ""
	if c.prizeCommand(p.ID) != nil {
		gs.recallPrizeCaptain(p)
		return
	}
	h := *gs.prizeCandidate()
	steered := c.helmsman() != nil
	index := slices.Index(c.Officers, h)
	c.Officers = slices.Delete(c.Officers, index, index+1)
	c.PrizeCaptains = append(c.PrizeCaptains, prizeCaptain{ShipID: p.ID, Officer: h})
	if gs.fleet.Captain == h.Home+1 {
		gs.fleet.Captain = 0
	}
	if gs.order.captain == h.Home+1 {
		gs.order.captain = 0
	}
	gs.heroIndex, gs.ships.candidate = 0, 0
	gs.watchChanged(steered)
	gs.record(logEntry{Event: logEvent(h.Name + " took command of " + p.Name + ".")})
}

// Also run when the ship is sold, abandoned or turned into a tavern.
func (gs *GameState) recallPrizeCaptain(p *prizeShip) {
	c := &gs.company
	a := c.prizeCommand(p.ID)
	if a == nil {
		return
	}
	if p.Sale.Units > 0 {
		p.Sale = prizeSale{}
		gs.ships.receipt = "The sale is off. " + p.Name + " will carry the cargo and wait."
	}
	steered := c.helmsman() != nil
	h := c.join(a.Officer)
	c.PrizeCaptains = slices.DeleteFunc(c.PrizeCaptains, func(a prizeCaptain) bool { return a.ShipID == p.ID })
	gs.watchChanged(steered)
	msg := h.Name + " returned from " + p.Name
	if h.Post != "" {
		msg += " as " + string(h.Post)
	}
	gs.record(logEntry{Event: logEvent(msg + ".")})
}
