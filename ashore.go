package main

import "slices"

// An officer without a place aboard waits at a port. They keep their history
// and their post, if it is still free. Coming back costs nothing.
type ashoreOfficer struct {
	Officer officer
	Port    string
}

func (gs *GameState) waitReason(h *officer) string {
	if h.Profile.TreatBy != 0 {
		return "Treat their wound first (X)."
	}
	return ""
}

func (gs *GameState) leaveAshore() {
	c := &gs.company
	open := gs.sheetOfficer()
	if gs.dockTown == nil || gs.companyPage != personPage || open == nil {
		return
	}
	h := *open
	if reason := gs.waitReason(&h); reason != "" {
		gs.setNotice(reason)
		return
	}
	steered := c.helmsman() != nil
	c.Ashore = append(c.Ashore, ashoreOfficer{Officer: h, Port: gs.dockTown.GetID()})
	c.Officers = slices.Delete(c.Officers, gs.heroIndex, gs.heroIndex+1)
	gs.heroIndex = 0
	gs.companyPage = crewPage
	gs.watchChanged(steered)
	msg := h.Name + " waits at " + gs.dockTown.GetName()
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg)
}

func (gs *GameState) waitsHere(a ashoreOfficer) bool {
	return gs.dockTown != nil && a.Port == gs.dockTown.GetID()
}

// waitingHere names the officers a captain can fetch from this quay.
func (gs *GameState) waitingHere() string {
	name, n := "", 0
	for _, a := range gs.company.Ashore {
		if gs.waitsHere(a) {
			name = a.Officer.Name
			n++
		}
	}
	switch n {
	case 0:
		return ""
	case 1:
		return name + " is waiting here for you."
	}
	return officerCount(n) + " are waiting here for you."
}

func (gs *GameState) ashoreReason(i int) string {
	a := gs.company.Ashore[i]
	if !gs.waitsHere(a) {
		return "Dock at " + gs.towns.GetByID(a.Port).GetName() + " to bring them aboard."
	}
	return gs.company.berthReason()
}

func (gs *GameState) bringAboard(i int) {
	c := &gs.company
	if reason := gs.ashoreReason(i); reason != "" {
		gs.setNotice(reason)
		return
	}
	h := c.Ashore[i].Officer
	c.Ashore = slices.Delete(c.Ashore, i, i+1)
	h = *c.join(h)
	gs.refreshLetters()
	gs.selectOfficer(len(c.Officers) - 1)
	msg := h.Name + " came back aboard"
	if h.Post != "" {
		msg += " as " + string(h.Post)
	} else {
		msg += " · Give them a post (P)"
	}
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg)
}

// join adds an officer and gives them the post they had, when it is free.
func (c *shipCompany) join(h officer) *officer {
	if h.Post != "" && (c.holder(h.Post) != nil || c.postsHeld() >= c.postLimit()) {
		h.Post = ""
	}
	c.Officers = append(c.Officers, h)
	return &c.Officers[len(c.Officers)-1]
}

func (gs *GameState) validAshore() bool {
	for _, a := range gs.company.Ashore {
		if gs.towns.GetByID(a.Port) == nil || a.Officer.Profile.TreatBy != 0 {
			return false
		}
	}
	return true
}
