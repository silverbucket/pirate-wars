package main

import (
	"fmt"
	"math"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"
)

const maxWaypoints = 32
const courseRunRate = 64

// Points are the captain's orders. Route is the navigator's remaining
// tile-by-tile passage to PortID and expires when the captain takes over.
type shipCourse struct {
	Points, Route          []common.Coordinates
	LegStart               common.Coordinates
	PortID, Order, WatchID string
	Active, Short          bool
}

func (gs *GameState) canPlotPort() bool {
	return gs.company.Duty == navigator && gs.company.Officer.XP >= 1
}

func (gs *GameState) courseLabel() string {
	if n := len(gs.course.Points); n > 0 {
		if n == 1 {
			return "1 waypoint"
		}
		return fmt.Sprintf("%d waypoints", n)
	}
	if port := gs.markedPort(); port != nil {
		return port.GetName()
	}
	return "No course"
}

func (gs *GameState) cycleOrder() {
	c := &gs.course
	switch c.Order {
	case "":
		c.Order = "Avoid"
	case "Avoid":
		c.Order = "Hunt"
	default:
		c.Order = ""
	}
	c.WatchID = ""
	if gs.preview != nil {
		gs.comparePassages()
		return
	}
	gs.setNotice("Orders · " + c.orderLabel())
}

func (c shipCourse) orderLabel() string {
	if c.Order == "" {
		return "Passage"
	}
	return c.Order
}

func (gs *GameState) takeHelm() {
	if gs.course.Active {
		gs.course.Active = false
		gs.course.Route = nil
		gs.travelRate = 1
		gs.setNotice("You have the helm · N to resume course")
	}
}

func (gs *GameState) stopCourse(message string) {
	gs.takeHelm()
	gs.player.SetSail(sailing.SailFurled)
	gs.tickProgress = 0
	gs.setNotice(message)
}

func (gs *GameState) clearCourse() {
	gs.preview = nil
	if gs.course.Active {
		gs.stopCourse("Course cancelled")
	}
	gs.course = shipCourse{Order: gs.course.Order}
}

func (gs *GameState) addWaypoint(at common.Coordinates) {
	if !common.Inbounds(at) || !gs.world.IsPassableByBoat(at) {
		gs.setNotice("Choose open water for a waypoint")
		return
	}
	c := &gs.course
	from := gs.player.GetPos()
	if len(c.Points) > 0 {
		from = c.Points[len(c.Points)-1]
	}
	if from == at {
		gs.setNotice("Choose a different tile")
		return
	}
	if len(c.Points) >= maxWaypoints {
		gs.setNotice("Course full · 32 waypoints")
		return
	}
	if c.Active {
		gs.stopCourse("Course changed")
	}
	if len(c.Points) == 0 {
		c.LegStart = from
	}
	c.Short = false
	c.PortID = ""
	c.Points = append(c.Points, at)
	gs.setNotice(gs.courseLabel() + " · N to sail")
}

func (gs *GameState) plannedRoute(id string) []common.Coordinates {
	if gs.course.Short {
		return gs.shortPortRoute(id, gs.course.Order == "Avoid")
	}
	return gs.portRoute(id, gs.course.Order == "Avoid")
}

func (gs *GameState) startCourse() {
	c := &gs.course
	if len(c.Points) == 0 {
		port := gs.markedPort()
		if port == nil {
			gs.setNotice("M · Plot waypoints or mark a port")
			return
		}
		if !gs.canPlotPort() {
			gs.setNotice("Port routes need a navigator with 1 XP · Plot waypoints instead")
			return
		}
		if port == gs.adjacentDockTown() {
			gs.setNotice("Already alongside · Enter to dock at sea")
			return
		}
		var route []common.Coordinates
		if gs.preview != nil {
			c.Short = gs.preview.selected == 1
			route = gs.preview.choices[gs.preview.selected].path
		} else {
			route = gs.plannedRoute(port.GetID())
		}
		if len(route) == 0 {
			gs.setNotice("No clear passage · Check traffic and orders")
			return
		}
		c.PortID, c.Route = port.GetID(), route
	}
	gs.preview = nil
	c.Active = true
	gs.pursuit = pursuit{}
	ViewType = world.ViewTypeMainMap
	gs.setNotice("Crew has the helm · " + gs.courseLabel() + " · R to run")
}

// Follow each leg as a straight line, rounding the next step onto the grid.
// The helmsman never chooses a detour without a navigator.
func waypointStep(start, from, to common.Coordinates) common.Coordinates {
	dx, dy := float64(to.X-start.X), float64(to.Y-start.Y)
	span := max(math.Abs(dx), math.Abs(dy))
	if span == 0 || from == to {
		return from
	}
	distance := max(math.Abs(float64(from.X-start.X)), math.Abs(float64(from.Y-start.Y))) + 1
	return common.Coordinates{X: start.X + int(math.Round(dx*distance/span)), Y: start.Y + int(math.Round(dy*distance/span))}
}

func (gs *GameState) trafficBlocks(at common.Coordinates) bool {
	for _, ship := range gs.npcs.GetList() {
		if ship.GetPos() == at || gs.course.Order == "Avoid" && common.IsPositionAdjacent(at, ship.GetPos()) {
			return true
		}
	}
	return false
}

// Choose helm and sail only. The normal movement tick still charges speed,
// checks occupancy and moves traders before the watch reports the result.
func (gs *GameState) steerCourse() {
	c := &gs.course
	from := gs.player.GetPos()
	var next common.Coordinates
	if c.PortID != "" {
		if gs.trafficBlocks(c.Route[0]) {
			c.Route = gs.plannedRoute(c.PortID)
			if len(c.Route) == 0 {
				gs.stopCourse("Traffic blocks the passage · N to retry")
				return
			}
		}
		next = c.Route[0]
	} else {
		next = waypointStep(c.LegStart, from, c.Points[0])
		if next == from {
			gs.player.SetSail(sailing.SailFurled)
			return
		}
		if !common.Inbounds(next) || !gs.world.IsPassableByBoat(next) || gs.trafficBlocks(next) {
			gs.stopCourse("Leg blocked · M to replot or take the helm")
			return
		}
	}
	want, ok := common.FacingFromDelta(next.X-from.X, next.Y-from.Y)
	if !ok {
		gs.stopCourse("Off course · N to replot")
		return
	}
	facing := gs.player.GetFacing()
	if facing != want {
		turn := 1
		if common.FacingSeparation(common.TackPort(facing), want) < common.FacingSeparation(common.TackStarboard(facing), want) {
			turn = -1
		}
		gs.player.SetHeading(common.RotateFacing(facing, turn))
	}
	switch {
	case gs.player.GetFacing() != want:
		gs.player.SetSail(sailing.SailFurled)
	case gs.world.GetPositionType(next) == common.TerrainTypeShallowWater:
		gs.player.SetSail(sailing.SailHalf)
	default:
		gs.player.SetSail(sailing.SailFull)
	}
}

func (gs *GameState) checkCourse() {
	c := &gs.course
	pos := gs.player.GetPos()
	if c.PortID != "" {
		if c.Route[0] == pos {
			c.Route = c.Route[1:]
		}
		if len(c.Route) == 0 {
			gs.stopCourse("Arrived at " + gs.courseLabel() + " · Enter to dock")
			c.Short = false
			c.PortID = ""
			return
		}
	} else if c.Points[0] == pos {
		c.LegStart = pos
		c.Points = c.Points[1:]
		if len(c.Points) == 0 {
			gs.stopCourse("Final waypoint reached")
			return
		}
	}
	if c.Order == "Hunt" {
		radius := 5.0
		if gs.company.specialist(lookout) != nil {
			radius = 7
		}

		if ship := gs.npcs.GetByID(c.WatchID); ship != nil && gs.rangeTo(ship) <= radius {
			return
		}
		c.WatchID = ""
		ships := gs.npcs.GetList()
		for i := range ships {
			if distance := gs.rangeTo(&ships[i]); distance <= radius {
				c.WatchID = ships[i].GetID()
				if distance > 5 {
					gs.stopCourse("Lookout · Trader " + tileBearing(pos, ships[i].GetPos()) + " · N to continue")
				} else {
					gs.stopCourse(ships[i].GetName() + " sighted · X to examine or N to continue")
				}
				return
			}
		}
	}
}
