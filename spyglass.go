package main

// The spyglass belongs to the ship. Older voyages gave it an owner, so any
// value other than zero means it is aboard.
func (c *shipCompany) hasGlass() bool { return c.Spyglass != 0 }

// huntRange is how far the watch spots traders under Hunt orders.
func (c *shipCompany) huntRange() int {
	radius := c.eyeRange()
	if c.hasGlass() {
		radius++
	}
	return radius
}

func (c *shipCompany) eyeRange() int {
	if c.holder(navigator) != nil {
		return 7
	}
	return 5
}

func (gs *GameState) recoverGlass() {
	if gs.dockPage != dockPageTavern || gs.company.hasGlass() {
		return
	}
	gs.company.Spyglass = 1
	gs.room.gave = true
	gs.record(logEntry{Event: "Recovered a brass spyglass at the tavern"})
	gs.setNotice("Spyglass aboard · X at sea shows a ship’s cargo and hands")
}
