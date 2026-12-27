package game

import "pirate-wars/internal/common"

// Use the same port centres as the chart. Only crossing into range counts,
// so leaving harbour and lingering near a quay stay quiet.
func (gs *GameState) passingPort() string {
	if !gs.course.Active || !gs.player.MovedThisTick() || gs.towns == nil {
		return ""
	}
	const radiusSquared = 5 * 5
	distance := func(a, b common.Coordinates) int {
		dx, dy := a.X-b.X, a.Y-b.Y
		return dx*dx + dy*dy
	}
	best, report := radiusSquared+1, ""
	ports := gs.towns.GetTowns()
	for i := range ports {
		port := &ports[i]
		if port.GetID() == gs.markedLead.TownID || port.GetID() == gs.course.PortID {
			continue
		}
		at := port.GetPos()
		if d := distance(gs.player.GetPos(), at); d < best && distance(gs.player.GetPreviousPos(), at) > radiusSquared {
			best, report = d, "Passing "+port.GetName()
		}
	}
	return report
}
