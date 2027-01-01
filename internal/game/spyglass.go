package game

import "pirate-wars/internal/common"

// The spyglass belongs to the ship. Older voyages gave it an owner, so any
// value other than zero means it is aboard.
func (c *shipCompany) hasGlass() bool { return c.Spyglass != 0 }

// How far a ship can be examined and followed, in tiles. It belongs to the
// ship, never the window, so a larger screen shows more sea but tells no more.
const (
	nakedEye   = 8
	glassReach = 2
)

func (c *shipCompany) examineRange() int {
	reach := nakedEye
	if c.hasGlass() {
		reach += glassReach
	}
	if c.suffers(dimEyes) {
		reach -= dimTiles
	}
	return reach
}

func (gs *GameState) canExamine(at common.Coordinates) bool {
	return tilesApart(gs.player.GetPos(), at) <= gs.company.examineRange()
}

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
	gs.setNotice("Spyglass aboard · Examine ships up to 10 tiles away")
}
