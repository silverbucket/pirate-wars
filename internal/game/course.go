package game

import (
	"fmt"
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"
)

const maxWaypoints = 32
const courseRunRate = 64

// Points are the captain's orders. Route is the navigator's remaining
// tile-by-tile passage to PortID and expires when the captain takes over.
type shipCourse struct {
	Points, Route          []common.Coordinates
	LegStart               common.Coordinates
	PortID, Order, WatchID string
	OtherShips             []string
	Active, Short          bool
	Waiting                int // consecutive ticks held for traffic on a port passage
}

func (gs *GameState) courseLabel() string {
	if gs.course.Active && gs.company.helmsman() == nil {
		return "Hold heading"
	}
	if n := len(gs.course.Points); n > 0 {
		end := gs.course.Points[n-1]
		for _, w := range gs.wrecks {
			if gs.guided && w.known && !w.recovered && common.IsPositionAdjacent(end, w.pos) {
				return "Wreck"
			}
		}
		if port := gs.markedPort(); gs.guided && port != nil && gs.towns.AdjacentTown(end, gs.world) == port {
			return port.GetName()
		}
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
	c.WatchID, c.OtherShips = "", nil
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

const helmTaken = "You have the helm · N to resume course"

func (gs *GameState) takeHelm() {
	gs.waitPort, gs.retryDue = "", 0
	if gs.pursuit.Mode != 0 {
		gs.pursuit.Mode = 0
		gs.setNotice("You have the helm · T to stop tracking")
	}
	if gs.course.Active {
		gs.course.Active = false
		gs.course.Waiting = 0
		gs.course.Route = nil
		gs.slowDown()
		gs.setNotice(helmTaken)
	}
}

func (gs *GameState) stopCourse(message string) {
	gs.takeHelm()
	gs.player.SetSail(sailing.SailFurled)
	gs.interrupt(Stop{Reason: stopArrival, Text: message})
}

func (gs *GameState) clearCourse() {
	if gs.retryDue != 0 {
		gs.waitPort, gs.retryDue = "", 0
		gs.slowDown()
	}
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
	if gs.company.helmsman() == nil {
		gs.holdHeading()
		return
	}
	c := &gs.course
	if len(c.Points) == 0 {
		port := gs.markedPort()
		if port == nil {
			gs.setNotice("M · Plot waypoints or mark a port")
			return
		}
		if !gs.canPlotPort() {
			gs.setNotice(gs.plotHint())
			return
		}
		if port == gs.adjacentDockTown() {
			if gs.portClosed(port) || port.GetID() == gs.petition.Destination {
				gs.setNotice(gs.buoyHint(port))
			} else {
				gs.setNotice("Already alongside · Enter to dock at sea")
			}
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
			gs.offerDiversion(port.GetID())
			return
		}
		c.PortID, c.Route = port.GetID(), route
	}
	gs.preview = nil
	c.Active = true
	c.Waiting = 0
	gs.pursuit = pursuit{}
	ViewType = world.ViewTypeMainMap
	speed := " · R to speed up"
	if gs.hiddenAtSea("Run course") {
		speed = ""
	}
	gs.setNotice(gs.company.helmName() + " at helm · " + gs.courseLabel() + speed)
	gs.notice.watchSpecific = true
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
	if gs.navy != nil && (gs.navy.GetPos() == at || gs.course.Order == "Avoid" && common.IsPositionAdjacent(at, gs.navy.GetPos())) {
		return true
	}
	if gs.pirateAt(at) {
		return true
	}
	if gs.cutter != nil && (gs.cutter.GetPos() == at || gs.course.Order == "Avoid" && common.IsPositionAdjacent(at, gs.cutter.GetPos())) {
		return true
	}
	if gs.hunter != nil && (gs.hunter.GetPos() == at || gs.course.Order == "Avoid" && common.IsPositionAdjacent(at, gs.hunter.GetPos())) {
		return true
	}
	if gs.fleet.AtSea && (gs.fleet.Position == at || !gs.fleet.following() && gs.course.Order == "Avoid" && common.IsPositionAdjacent(at, gs.fleet.Position)) {
		return true
	}
	ships := gs.npcs.GetList()
	for i := range ships {
		ship := &ships[i]
		if gs.squeezes(ship) {
			continue
		}
		if ship.GetPos() == at || gs.course.Order == "Avoid" && common.IsPositionAdjacent(at, ship.GetPos()) {
			return true
		}
	}
	return false
}

// Choose helm and sail only. The normal movement tick still charges speed,
// checks occupancy and moves traders before the watch reports the result.
func (gs *GameState) steerCourse() {
	if gs.company.helmsman() == nil {
		gs.checkHeading()
		return
	}
	c := &gs.course
	from := gs.player.GetPos()
	var next common.Coordinates
	if c.PortID != "" {
		if !gs.clearPassage() {
			return
		}
		next = c.Route[0]
	} else {
		next = waypointStep(c.LegStart, from, c.Points[0])
		if next == from {
			gs.player.SetSail(sailing.SailFurled)
			return
		}
		if !common.Inbounds(next) || !gs.world.IsPassableByBoat(next) {
			gs.stopCourse("Leg blocked · M to replot or take the helm")
			return
		}
		if gs.trafficBlocks(next) {
			gs.stopCourse("A ship blocks our course. Press N to resume when she clears.")
			return
		}
	}
	gs.steerStep(next)
}

func (gs *GameState) steerStep(next common.Coordinates) {
	from := gs.player.GetPos()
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
	case gs.shoalAt(next) || gs.inSquall(next, 2):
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
			msg := "Arrived at " + gs.courseLabel() + " · Enter to dock"
			if port := gs.offshorePort(); port != nil {
				msg = "Press Enter to anchor off " + port.GetName() + "."
			}
			if port := gs.towns.GetByID(c.PortID); port != nil && (gs.portClosed(port) || port.GetID() == gs.petition.Destination) {
				msg = gs.buoyHint(port)
			}
			gs.stopCourse(msg)
			c.Short = false
			c.PortID = ""
			return
		}
	} else if gs.finishWaypoint() {
		return
	}
	gs.checkWatch()
}

// A manual approach can leave the ship on the next waypoint when the
// captain hands the course back. Only the final point ends the order.
func (gs *GameState) finishWaypoint() bool {
	c := &gs.course
	pos := gs.player.GetPos()
	if len(c.Points) == 0 || c.Points[0] != pos {
		return false
	}
	c.LegStart = pos
	c.Points = c.Points[1:]
	if len(c.Points) > 0 {
		return false
	}
	gs.stopCourse("Final waypoint reached")
	return true
}
