package game

import (
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
)

type watchCourse struct {
	berth, turn common.Coordinates
	heading     common.Facing
}

func (gs *GameState) watchVisit() bool {
	p := gs.dockTown
	if p == nil || p.GetFlag() != "Dutch" || gs.audience&skipOffer != 0 || gs.portScore(p) < protectorStanding || !gs.portProtects(p, gs.player.GetID()) {
		return false
	}
	if gs.navy != nil && (gs.navy.Sweep == nil || gs.navy.Station != p.GetID()) {
		return false
	}
	return gs.commission == "" && gs.bounty.Ship == "" && !gs.treatyVisit() && !gs.officeOrders() && !gs.localTerms() && !gs.protectedQuay(p.GetID()) && !gs.siegePending() && len(gs.watchCourses()) != 0
}

// The watch knows the harbour approaches. Offer up to two distinct bearings
// with clear water all the way from a free berth to the edge of the station.
func (gs *GameState) watchCourses() []watchCourse {
	if n := gs.navy; n != nil {
		if n.Sweep == nil {
			return nil
		}
		return []watchCourse{{berth: n.GetPos(), turn: *n.Sweep}}
	}
	p := gs.dockTown
	origin := p.GetPos()
	occupied := gs.buildOccupancy()
	var routes []watchCourse
	for f := common.FacingN; f <= common.FacingNW; f++ {
		delta := common.FacingToDelta(f)
		at := origin
		var berth common.Coordinates
		clear := false
		for d := 1; d <= stationLimit; d++ {
			at = common.AddDirection(at, delta)
			if !gs.world.InOcean(at) {
				clear = false
				continue
			}
			if p.Alongside(at) && !occupied.IsOccupied(at, navyID) {
				berth, clear = at, true
			}
		}
		if !clear || tilesApart(berth, at) <= coverRange {
			continue
		}
		route := watchCourse{berth, at, f}
		if len(routes) == 0 {
			routes = append(routes, route)
			continue
		}
		// Keep the widest choice of departures from this quay.
		if len(routes) == 1 {
			routes = append(routes, route)
		} else if tilesApart(routes[0].turn, route.turn) > tilesApart(routes[0].turn, routes[1].turn) {
			routes[1] = route
		}
	}
	return routes
}

func (gs *GameState) sendWatch(r watchCourse) {
	if gs.navy != nil || !gs.watchVisit() {
		return
	}
	for _, available := range gs.watchCourses() {
		if available == r {
			n := newNavalPatrol(gs.dockTown, r.berth)
			n.SetHeading(r.heading)
			n.Sweep = &r.turn
			gs.navy = n
			course := bearingWords(gs.dockTown.GetPos(), r.turn)
			gs.record(logEntry{Event: logEvent("You asked the Dutch watch to patrol " + course + " of " + gs.dockTown.GetName() + ".")})
			return
		}
	}
}

// The usual rescue takes priority in navyTick. Once the launch has made
// its outward pass it goes home by the same rules as any other patrol.
func (gs *GameState) outwardWatch(post *town.Town) bool {
	n := gs.navy
	if n.Sweep == nil {
		return false
	}
	reached := tilesApart(n.GetPos(), *n.Sweep) <= 1
	if !reached && gs.portProtects(post, gs.player.GetID()) {
		gs.sailGuard(post, *n.Sweep, false, stationLimit)
		// Check cover on arrival, before the captain sails out of the watch.
		reached = tilesApart(n.GetPos(), *n.Sweep) <= 1
		if !reached && n.GetLastSpeed() > 0 {
			return true
		}
	}
	n.Sweep = nil
	if gs.navyRange() <= hullRange {
		msg := "The Dutch patrol is turning back to " + post.GetName() + ". She won’t follow us any farther."
		if gs.pirateClosing() {
			msg = "The Dutch patrol is heading home. The pirate is still after us."
		} else if reached && gs.underGuard(gs.player.GetID(), gs.player.GetPos()) {
			until := gs.giveHeadStart(gs.player.GetID())
			msg = "The Dutch patrol is heading home. Pirates won’t give chase before " + economy.DateAt(until).DayMonth() + "."
		}
		gs.record(logEntry{Event: logEvent(msg)})
		if gs.activeNotice() == "" {
			gs.setNotice(msg)
		}
	}
	return reached // The patrol cannot also sail home on the same tick.
}
