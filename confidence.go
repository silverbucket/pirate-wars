package main

const confidenceDistance = 20

// One untreated wound can scar a hero. The next is fatal, so only
// one captain can ever be responsible for that scar.
type boardingFear struct {
	Captain, Remaining int
}

func (h *officer) afraidOf(id int) bool {
	return h != nil && h.Fear.Remaining > 0 && h.Fear.Captain == id
}

func (h *officer) validFear(c *shipCompany) bool {
	f := h.Fear
	if f.Remaining == 0 {
		return f.Captain == 0
	}
	return f.Remaining > 0 && f.Remaining <= confidenceDistance && h.Profile.Scars > 0 && f.Captain != h.Home+1 && c.knownCaptain(f.Captain)
}

func (gs *GameState) rebuildConfidence(h *officer) {
	if !gs.course.Active || gs.pursuit.Mode != 0 || !h.afraidOf(gs.company.Command.ID) {
		return
	}
	h.Fear.Remaining--
	if h.Fear.Remaining == 0 {
		h.Fear = boardingFear{}
		msg := h.Name + " has overcome the fear of boarding"
		gs.record(logEntry{Event: logEvent(msg)})
		gs.setNotice(msg)
	}
}
