package game

import (
	"fmt"

	"pirate-wars/internal/common"
	"pirate-wars/internal/dock"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
)

const (
	lineRadius      = 4
	inspectionTicks = 6
	reliefLot       = 3
	hookDamage      = 40
)

// The patrol stays in the ordinary navy slot from departure to landfall.
// A captured load ends its watch. Even after the month turns the load
// remains aboard until the brig reaches its own quay.
type lineOrders struct {
	Landings careerLandings `json:",omitzero"`
	Deadline int            `json:",omitempty"` // Final count of the stores after two failed watches.
	Recalled bool           `json:",omitempty"`

	Port          string
	Month         int
	Good          economy.Good
	Seized        int
	Runner        string
	Leg           int
	Inbound       bool
	Inspection    int
	Cleared       bool
	Carried, Sold int
	Rewarded      bool
	DrewOff       bool   `json:",omitempty"`
	CoveredRunner bool   `json:",omitempty"`
	Yielded       bool   `json:",omitempty"`
	TurnedBack    bool   `json:",omitempty"`
	HookOrder     bool   `json:",omitempty"`
	Hooked        bool   `json:",omitempty"`
	Torn          int    `json:",omitempty"`
	Follow        string `json:",omitempty"`
}

func (gs *GameState) landImports(port string, units int) {
	if units <= 0 {
		return
	}
	if gs.imports == nil {
		gs.imports = make(map[string]int)
	}
	gs.imports[port] += units
}

func lineFlag(month int) string {
	var flag string
	switch month % 6 {
	case 1:
		flag = "Dutch"
	case 2:
		flag = "English"
	default:
		return ""
	}
	if month/6%2 != 0 {
		return rivalFlag(flag)
	}
	return flag
}

func (gs *GameState) lineTarget(flag string) *town.Town {
	first := dock.NearbyPorts(gs.startingBerth, gs.world, gs.towns, "")
	list := gs.towns.GetTowns()
	open := 0
	var target *town.Town
	for i := range list {
		p := &list[i]
		if p.GetFlag() != rivalFlag(flag) {
			continue
		}
		open++
		if p == first[0].Port || p == first[1].Port || gs.protectedQuay(p.GetID()) {
			continue
		}
		// The displaced governor asks for the first available expedition.
		if p.FoundingFlag() == flag {
			return p
		}
		if target == nil {
			target = p
			continue
		}
		count, best := gs.imports[p.GetID()], gs.imports[target.GetID()]
		if count > best || count == best && p.GetID() < target.GetID() {
			target = p
		}
	}
	if open < 2 {
		return nil
	}
	return target
}

// Keep the smaller legacy chart and the Coral Gate trials on their
// original routes. Only ordinary wide-sea careers issue these orders.
func (gs *GameState) postLine() {
	flag := lineFlag(gs.month())
	if flag == "" || !gs.WarState(flag).AtWar || gs.navy != nil || gs.towns == nil || gs.player == nil || gs.world.Sea().Chart < common.WideSea.Chart {
		return
	}
	target := gs.lineTarget(flag)
	if target == nil || target.FoundingFlag() != flag && gs.imports[target.GetID()] == 0 {
		return
	}
	occupied := gs.buildOccupancy()
	best := town.MaxMovementCost
	var home *town.Town
	var start common.Coordinates
	ports := gs.towns.GetTowns()
	for i := range ports {
		p := &ports[i]
		if p.GetFlag() != flag {
			continue
		}
		for _, tile := range p.GetPositions() {
			for _, d := range common.Directions {
				at := common.AddDirection(tile, d)
				if !gs.world.InOcean(at) || occupied.IsOccupied(at, navyID) || at == gs.player.GetPos() {
					continue
				}
				if c := target.HeatMap.GetCost(at); c > 0 && c < best {
					best, home, start = c, p, at
				}
			}
		}
	}
	// Do not tie up the only escort on a crossing longer than a month's
	// sailing even with a fresh following wind. The weather may still turn.
	const openWaterCost = 6
	if home == nil || float64(best) > openWaterCost*gs.sailingCfg.HullSpeed*economy.TicksPerMonth {
		return
	}
	gs.navy = newNavalPatrol(home, start)
	gs.navy.Line = lineOrders{Port: target.GetID(), Good: target.Industry().Demand, Month: gs.month()}
	// Only interrupt a relevant passage. The chart carries the public
	// warning for captains elsewhere, including before they set out.
	if gs.months.remaining > 0 || (gs.markedPort() != target && gs.course.PortID != target.GetID() && tilesApart(gs.player.GetPos(), target.GetPos()) > sailRange) {
		return
	}
	msg := fmt.Sprintf("The %s have sent a brig to stop %s bound for %s.", flag, gs.navy.Line.Good, target.GetName())
	gs.record(logEntry{Event: logEvent(msg)})
	gs.interrupt(Stop{Reason: stopNews, Text: msg, logged: true})
}

func (gs *GameState) validLine(s *navySave, home *town.Town) bool {
	l := s.Line
	if l == (lineOrders{}) {
		// A patrol returning from a treaty escort can outlast the truce.
		return tilesApart(home.GetPos(), s.Nav.Position) <= treatyLimit
	}
	p := gs.towns.GetByID(l.Port)
	if p == nil || !gs.validTerms(l, p, home.GetFlag()) {
		return false
	}
	return s.Escort == "" && s.Drove == "" &&
		l.Month > 0 && l.Month <= gs.month() && lineFlag(l.Month) == home.GetFlag() && l.Good == p.Industry().Demand &&
		(!l.HookOrder || l.Hooked) && l.Torn >= 0 && l.Torn <= hookDamage && (!l.Hooked || l.DrewOff && l.Runner != "" && l.Seized == 0 && l.Torn == 0 && l.Inspection == 0) &&
		(l.Follow == "" || l.Runner != "" && gs.knownShip(l.Follow)) &&
		(!l.CoveredRunner || l.Runner != "") &&
		(!l.Yielded || l.Runner != "" && l.Seized > 0) && l.Seized >= 0 && l.Seized <= ship.Brig.Specs().Hold && l.Inspection >= 0 && l.Inspection <= inspectionTicks &&
		l.Carried >= 0 && (l.Deadline > 0 && !l.Rewarded || l.Sold >= 0 && l.Sold <= reliefLot && l.Rewarded == (l.Sold == reliefLot)) &&
		(l.Runner == "" && l.Leg == 0 || gs.knownShip(l.Runner) && l.Leg >= 0)
}

func (gs *GameState) linePort() *town.Town {
	n := gs.navy
	if n == nil || n.Line.Port == "" || n.Line.Recalled || n.Line.Seized > 0 || n.Line.Month != gs.month() || !gs.WarState(n.flag).AtWar {
		return nil
	}
	return gs.towns.GetByID(n.Line.Port)
}

func (gs *GameState) onStation(p *town.Town) bool {
	return p != nil && gs.linePort() == p && tilesApart(gs.navy.GetPos(), p.GetPos()) <= lineRadius
}

// The first loaded captain to risk this approach runs the line. Pin that
// decision to the shipment so a second leg gets no special treatment.
func (gs *GameState) divertCarriers() {
	p := gs.linePort()
	if !gs.onStation(p) {
		return
	}
	l := &gs.navy.Line
	ships := gs.npcs.GetList()
	for i := range ships {
		n := &ships[i]
		if n.TraderAmount() == 0 || n.TraderGood() != l.Good || tilesApart(n.GetPos(), p.GetPos()) > stationLimit || p.Alongside(n.GetPos()) || n.GetID() == gs.pursuit.ID {
			continue
		}
		dest, ok := n.DestinationTown()
		if !ok || dest.GetID() != l.Port {
			continue
		}
		if l.Runner == "" {
			l.Runner, l.Leg = n.GetID(), n.Shipment()
		}
		if (l.Runner != n.GetID() || l.Leg != n.Shipment()) && n.Divert(gs.towns, gs.economyCfg, gs.world.InOcean) {
			to, _ := n.DestinationTown()
			gs.nextCarrier(n.GetID(), n.TraderAmount(), to.GetName())
		}
	}
}

func (gs *GameState) lineRunner() *npc.Npc {
	if gs.navy == nil || gs.navy.Line.Runner == "" || (gs.linePort() == nil && !gs.navy.Line.Yielded) {
		return nil
	}
	l := gs.navy.Line
	r := gs.npcs.GetByID(l.Runner)
	if r == nil || r.Shipment() != l.Leg || r.TraderGood() != l.Good || r.TraderAmount() == 0 {
		return nil
	}
	return r
}

// The runner heaves to at the buoys while a decoy draws the guard
// away. No cargo moves until the ordinary trader reaches its berth.
func (gs *GameState) waitForGap() {
	p := gs.linePort()
	if p == nil {
		return
	}
	if gs.navy.Line.Hooked || gs.onStation(p) && gs.navy.Line.Inbound && !gs.navy.Line.Cleared {
		if r := gs.lineRunner(); r != nil && r.GetID() != gs.pursuit.ID && tilesApart(r.GetPos(), p.GetPos()) <= lineRadius && (!p.Alongside(r.GetPos()) || gs.navy.Line.Hooked) {
			r.Signal()
		}
		return
	}
	r := gs.lineRunner()
	if r == nil || r.GetID() == gs.pursuit.ID || !gs.onStation(p) || p.Alongside(r.GetPos()) {
		return
	}
	if route := gs.runnerFlank(p, r); len(route) > 0 {
		r.Flank(route[0])
		return
	}
	// A cornered runner heaves to. The brig must close the last tile
	// itself. Outside the buoys a poor offer can wait for an opening.
	d := tilesApart(r.GetPos(), p.GetPos())
	if d <= lineRadius+1 && gs.openWater(r.GetPos(), gs.navy.GetPos()) &&
		(tilesApart(r.GetPos(), gs.navy.GetPos()) <= 2 || d > lineRadius && gs.runnerAllowance(r) == 0) {
		r.Signal()
	}
}

// Report one later shipment near the captain. Its destination changes
// at diversion, but only an actual exchange counts as a delivery.
func (gs *GameState) nextCarrier(id string, crates int, divertedTo string) {
	l := &gs.navy.Line
	first, next := gs.npcs.GetByID(l.Runner), gs.npcs.GetByID(id)
	if l.Follow != "" || first == nil || next == nil || first.Shipment() != l.Leg+1 || id == l.Runner ||
		gs.month() != l.Month || gs.months.remaining > 0 || gs.rangeTo(next) > hullRange || !gs.openWater(gs.player.GetPos(), next.GetPos()) {
		return
	}
	l.Follow = id
	port := gs.towns.GetByID(l.Port).GetName()
	msg := fmt.Sprintf("You sent the brig home. %s just unloaded %d more crates of %s at %s.", firstName(next.GetName()), crates, l.Good, port)
	if divertedTo != "" {
		msg = fmt.Sprintf("The brig is back on watch. %s turned away from %s with %d crates of %s and is bound for %s.", firstName(next.GetName()), port, crates, l.Good, divertedTo)
	}
	gs.record(logEntry{Event: logEvent(msg)})
	gs.interrupt(Stop{line: nextCarrierReport, Reason: stopArrival, Level: stopPause, Text: msg, logged: true})
}

func (gs *GameState) recordPortCall(call npc.PortCall) {
	gs.landImports(call.Port, call.Unloaded)
	if l := gs.covered; l.Runner != "" && call.Ship == l.Runner {
		gs.covered = escortLeg{}
		r := gs.npcs.GetByID(call.Ship)
		if r != nil && r.Shipment() == l.Leg+1 && call.Port == l.Port && call.Unloaded > 0 && call.Good == l.Good && l.Month == gs.month() {
			msg := fmt.Sprintf("%s landed %s at %s.", firstName(r.GetName()), storesOf(call.Good, call.Unloaded), gs.towns.GetByID(l.Port).GetName())
			gs.record(logEntry{PortID: l.Port, Event: logEvent(msg)})
			if gs.signStatement(call, r.GetName(), lineFlag(l.Month)) {
				msg += " Send " + firstName(r.GetName()) + "’s statement from the Port Office."
			}
			if gs.months.remaining == 0 {
				gs.interrupt(Stop{line: runnerLanded, Reason: stopArrival, Level: stopPause, Text: msg, logged: true})
			}
			return
		}
	}
	p := gs.linePort()
	if gs.navy != nil && gs.navy.Line.Yielded {
		p = gs.towns.GetByID(gs.navy.Line.Port)
		if call.Port == gs.navy.Line.Port && call.Good == gs.navy.Line.Good && call.Unloaded > 0 {
			gs.nextCarrier(call.Ship, call.Unloaded, "")
		}
	}
	if p == nil || call.Unloaded == 0 || call.Port != p.GetID() || call.Ship != gs.navy.Line.Runner || gs.months.remaining > 0 || tilesApart(gs.player.GetPos(), p.GetPos()) > sailRange {
		return
	}
	r := gs.npcs.GetByID(call.Ship)
	if r == nil || r.Shipment() != gs.navy.Line.Leg+1 {
		return
	}
	msg := fmt.Sprintf("%s got through. %s received %d crates of %s.", firstName(r.GetName()), p.GetName(), call.Unloaded, gs.navy.Line.Good)
	escort := gs.duel != nil && gs.duel.escort != nil
	if escort {
		msg = fmt.Sprintf("%s landed %s at %s during the battle.", firstName(r.GetName()), storesOf(call.Good, call.Unloaded), p.GetName())
	} else if gs.navy.Line.Yielded {
		msg = fmt.Sprintf("You gave up %s. %s landed %s of %s at %s. The port is open.", crates(gs.navy.Line.Seized), firstName(r.GetName()), crates(call.Unloaded), call.Good, p.GetName())
	} else if gs.navy.Line.Torn > 0 {
		msg = fmt.Sprintf("You cut loose. Sails are at %d%% and you are %d%% slower. %s delivered %d crates to %s. The brig can resume its patrol.", gs.flagship.S, gs.flagship.Slowed(), firstName(r.GetName()), call.Unloaded, p.GetName())
	} else if gs.onStation(p) && (gs.navy.Line.CoveredRunner || gs.navy.Line.DrewOff) {
		msg = fmt.Sprintf("You drew the brig away long enough for %s to land %d crates of %s at %s. The brig is back on watch.", firstName(r.GetName()), call.Unloaded, call.Good, p.GetName())
	} else if gs.navy.Line.DrewOff {
		msg = fmt.Sprintf("You drew the brig away. %s delivered %d crates of %s to %s. The brig can return.", firstName(r.GetName()), call.Unloaded, gs.navy.Line.Good, p.GetName())
	}
	gs.record(logEntry{Event: logEvent(msg)})
	witness := gs.takeStatement(call, r.GetName())
	if escort {
		gs.duel.escort.statement = witness
		return
	}
	gs.interrupt(Stop{line: runnerLanded, Reason: stopArrival, Level: stopPause, Text: msg, logged: true})
}

func (gs *GameState) sailToStation(p *town.Town) {
	n := gs.navy
	from := n.GetPos()
	next, ok := gs.npcs.PortStep(from, p, gs.buildOccupancy(), gs.world.InOcean)
	if !ok {
		return
	}
	heading, _ := common.FacingFromDelta(next.X-from.X, next.Y-from.Y)
	n.SetHeading(heading)
	speed := gs.sailingCfg.EffectiveSpeed(heading, sailing.SailFull, gs.wind)
	n.SetLastSpeed(speed)
	if n.AccumulateSpeed(speed) {
		n.SetPos(next)
	}
}

func (gs *GameState) lineTick() {
	n := gs.navy
	n.ClearMovedFlag()
	n.SetLastSpeed(0)
	l := &n.Line
	p := gs.linePort()
	if p == nil {
		home := gs.towns.GetByID(n.Station)
		if !home.Alongside(n.GetPos()) {
			gs.sailToStation(home)
			return
		}
		if l.Seized > 0 {
			home.Market().AddStock(l.Good, l.Seized)
			home.Market().RecalcBuyPrices(gs.economyCfg)
			gs.landImports(n.Station, l.Seized)
		}
		gs.exchangeMail([]npc.PortCall{{Ship: navyID, Port: n.Station}})
		gs.loseMail(navyID)
		gs.navy = nil
		return
	}
	// Resolve an actual grapple before reconsidering the target.
	d := tilesApart(gs.player.GetPos(), p.GetPos())
	if l.Hooked {
		l.Hooked, l.HookOrder = false, false
		if gs.player.GetSail() == sailing.SailFurled {
			gs.takeLineCargo(gs.hold.Cargo.Amount(l.Good), false)
		} else {
			l.Torn = min(hookDamage, gs.flagship.S)
			gs.flagship.S -= l.Torn
			gs.record(logEntry{Event: logEvent(fmt.Sprintf("You cut free of the brig. Your sails are at %d%%.", gs.flagship.S))})
		}
		return
	}
	// Reassess both ships every step, including after leaving station.
	// An inspection already alongside must finish or be escaped first.
	if (l.Inbound || l.DrewOff) && !l.TurnedBack && l.Inspection == 0 && !l.Cleared && gs.lineRunner() != nil {
		beyondPatrol := d >= stationLimit || gs.navyRange() > flagRange
		if beyondPatrol || (l.Torn == 0 && gs.preferRunner(p)) {
			l.Inbound, l.TurnedBack = false, true
			if r := gs.visibleRunner(); r != nil && gs.manual() && !gs.resting() && gs.months.remaining == 0 {
				reason := "We’re beyond the patrol."
				if !beyondPatrol {
					reason = "The brig can still catch her."
				}
				msg := fmt.Sprintf("%s still carries %s. %s", firstName(r.GetName()), counted(r.TraderAmount(), "crate"), reason)
				gs.interrupt(Stop{line: brigReturns, Reason: stopArrival, Level: stopPause, Text: msg})
			}
		}
	}
	if l.DrewOff && !l.TurnedBack && d > lineRadius && d < stationLimit && gs.lineRunner() != nil && gs.navyRange() <= flagRange {
		if l.Torn > 0 {
			return
		}
		if gs.navyRange() > 1 {
			gs.sailGuard(p, gs.player.GetPos(), false, stationLimit)
		}
		if gs.navyRange() == 1 && gs.hold.Cargo.Amount(l.Good) > 0 && gs.flagship.S > 0 && !gs.resting() && gs.months.remaining == 0 {
			l.Hooked = true
			gs.player.SetSail(sailing.SailFurled)
			gs.interrupt(Stop{line: brigHooks, Reason: stopHostile, Level: stopPause, Text: "The brig caught your rigging. Raise sail to cut loose or stay furled to yield."})
		}
		return
	}
	if gs.onStation(p) {
		// Remember who opened the crossing after the chase ends.
		if l.DrewOff && gs.runnerInReach(p) != nil {
			l.CoveredRunner = true
		}
		l.DrewOff = false
	}
	if gs.playerApproach(p) {
		return
	}
	if !gs.onStation(p) {
		gs.sailToStation(p)
		return
	}
	if r := gs.runnerInReach(p); r != nil {
		if tilesApart(n.GetPos(), r.GetPos()) > 1 {
			gs.sailGuard(p, r.GetPos(), false, stationLimit)
		} else {
			witnessed := gs.navyRange() <= flagRange || gs.visibleRunner() == r
			l.Seized = r.Confiscate(ship.Brig.Specs().Hold)
			if witnessed {
				cause := "The brig held the channel."
				if l.CoveredRunner || l.DrewOff {
					cause = "The brig returned before she could unload."
				} else if l.TurnedBack {
					cause = "The brig chose her shipment over yours."
				} else if gs.player.GetSail() == sailing.SailFurled {
					cause = "You held back."
				}
				msg := fmt.Sprintf("The %s took %s from %s. %s received none. %s", n.flag, counted(l.Seized, "crate"), firstName(r.GetName()), p.GetName(), cause)
				gs.record(logEntry{Event: logEvent(msg)})
				gs.interrupt(Stop{line: runnerCaught, Reason: stopArrival, Level: stopPause, Text: msg, logged: true})
			}
		}
		return
	}
	if tilesApart(n.GetPos(), p.GetPos()) > 2 {
		gs.sailToStation(p)
	}
}

// An immediate seizure beats a chase. Inside the line the brig compares
// loads at equal reach. Outside it will only pursue a larger load within
// three tiles, and never sail past the nearer inbound merchant to do so.
func (gs *GameState) preferRunner(p *town.Town) bool {
	r := gs.runnerInReach(p)
	if r == nil {
		return false
	}
	guard := gs.navy.GetPos()
	other, ours := tilesApart(guard, r.GetPos()), gs.navyRange()
	out := tilesApart(gs.player.GetPos(), p.GetPos()) > lineRadius
	cargo := gs.hold.Cargo.Amount(gs.navy.Line.Good)
	if other == 1 || !gs.openWater(guard, gs.player.GetPos()) {
		return true
	}
	// A captain who struck sail after the brig turned has offered
	// the cargo. Take the surrender if the merchant is no closer.
	offered := !out && gs.navy.Line.Inbound && gs.player.GetSail() == sailing.SailFurled
	if ours == 1 || offered && ours <= other {
		return false
	}
	if out && (ours > 3 || other < ours) {
		return true
	}
	return r.TraderAmount() >= cargo && (out || other <= ours)
}

func (gs *GameState) runnerInReach(p *town.Town) *npc.Npc {
	r := gs.lineRunner()
	if r == nil || r.GetID() == gs.pursuit.ID || tilesApart(r.GetPos(), p.GetPos()) > lineRadius || !gs.openWater(gs.navy.GetPos(), r.GetPos()) {
		return nil
	}
	return r
}

func (gs *GameState) underInspection(p *town.Town) bool {
	return gs.onStation(p) && gs.navy.Line.Inspection > 0 && gs.navyRange() <= 1
}

// The warning gives the helm time to move. The ship has to stay alongside
// for the entire search. A captain can also strike sail to yield at once.
func (gs *GameState) playerApproach(p *town.Town) bool {
	n := gs.navy
	l := &n.Line
	at := gs.player.GetPos()
	d := tilesApart(at, p.GetPos())
	cargo := gs.hold.Cargo.Amount(l.Good)
	if gs.months.remaining > 0 || gs.resting() || cargo == 0 || d > stationLimit-1 {
		l.Inbound, l.Cleared, l.Inspection, l.Carried = false, false, 0, 0
		return false
	}
	if d > lineRadius {
		l.Inspection, l.Carried, l.Cleared = 0, 0, false
		if !l.Inbound || !gs.onStation(p) || gs.navyRange() > flagRange {
			l.Inbound = false
			return false
		}
		gs.sailGuard(p, at, false, stationLimit)
		if !gs.onStation(p) {
			l.Inbound = false
			l.DrewOff = true
		}
		return true
	}
	if !gs.onStation(p) {
		l.Inspection = 0
		return false
	}
	crossing := gs.player.MovedThisTick() && tilesApart(gs.player.GetPreviousPos(), p.GetPos()) > lineRadius
	if crossing {
		if gs.preferRunner(p) {
			l.Inbound, l.TurnedBack = false, true
			return false
		}
		l.Inbound = true
		l.TurnedBack = false
		l.Carried = cargo
		if gs.navyRange() <= flagRange && gs.navyRange() > 1 {
			gs.interrupt(Stop{line: brigTurns, Reason: stopHostile, Level: stopPause, Text: "The brig has turned toward you."})
		}
	}
	if !l.Inbound {
		return false
	}
	l.Carried = min(l.Carried, cargo)
	if p.Alongside(at) && (gs.navyRange() > 1 || l.Cleared) {
		l.Inbound, l.Inspection = false, 0
		msg := "You got through. Press Enter to dock."
		if gs.portClosed(p) {
			msg = "You passed the brig, but the port still bars your ship."
		} else if l.Sold < reliefLot && l.Carried >= reliefLot-l.Sold {
			msg = fmt.Sprintf("You got through. Press Enter to dock and sell %d crates of %s for relief.", reliefLot-l.Sold, l.Good)
		}
		if gs.player.MovedThisTick() && gs.shoalAt(at) && gs.player.GetSail() == sailing.SailFull {
			msg += " The shoals damaged your hull by 1%."
		}
		gs.interrupt(Stop{line: lineArrival, Reason: stopDanger, Level: stopPause, Text: msg})
		return false
	}
	if l.Cleared {
		return false
	}
	if gs.navyRange() > 1 {
		l.Inspection = 0
		if gs.navyRange() <= flagRange {
			gs.sailGuard(p, at, false, stationLimit)
			return true
		}
		return false
	}
	return gs.inspectCargo(cargo)
}

func (gs *GameState) inspectCargo(cargo int) bool {
	n := gs.navy
	l := &n.Line
	if l.Inspection == 0 {
		patent := &gs.patents[factionIndex(n.flag)]
		year := gs.month()/economy.MonthsPerYear + 1
		if patent.Granted > 0 && gs.standing(n.flag).Score >= protectorStanding && patent.PassageYear != year {
			patent.PassageYear, l.Cleared = year, true
			return false
		}
		l.Inspection = inspectionTicks
		gs.interrupt(Stop{line: lineSearch, Reason: stopHostile, Level: stopPause, Text: fmt.Sprintf("The %s demand your %s.", n.flag, l.Good)})
		return true
	}
	l.Inspection--
	if l.Inspection == 0 || gs.player.GetSail() == sailing.SailFurled {
		gs.takeLineCargo(cargo, true)
	}
	return true
}

func (gs *GameState) takeLineCargo(cargo int, inspected bool) {
	n := gs.navy
	l := &n.Line
	l.Yielded = gs.lineRunner() != nil
	l.Inbound = false
	l.Seized = gs.hold.Cargo.Remove(l.Good, min(cargo, ship.Brig.Specs().Hold))
	gs.checkCargoPlan()
	l.Inspection, l.Carried = 0, 0
	cause := "You stayed within reach."
	if gs.player.GetSail() == sailing.SailFurled {
		cause = "You struck sail."
	}
	msg := fmt.Sprintf("%s The %s took %s of %s. The channel is open.", cause, n.flag, crates(l.Seized), l.Good)
	if l.Yielded {
		r := gs.lineRunner()
		msg = fmt.Sprintf("The %s took your %s. %s still has %s aboard.", n.flag, crates(l.Seized), firstName(r.GetName()), crates(r.TraderAmount()))
	}
	gs.record(logEntry{Event: logEvent(msg)})
	if inspected {
		msg += gs.inspectionReceipt(*l)
	}
	gs.interrupt(Stop{line: lineLoss, Reason: stopHostile, Level: stopPause, Text: msg, logged: true})
}

func (gs *GameState) lineSale(good economy.Good, units int) {
	p := gs.linePort()
	if p == nil || p != gs.dockTown || good != gs.navy.Line.Good {
		return
	}
	l := &gs.navy.Line
	if l.Rewarded {
		return
	}
	if l.Deadline > 0 {
		// Purchases count against relief even before the first sale. Moving
		// units between these two counters never adds to the qualifying load.
		landed := min(units, l.Carried)
		l.Sold += landed
		l.Carried -= landed
		return
	}
	if units <= 0 {
		return
	}
	landed := min(units, l.Carried, reliefLot-l.Sold)
	l.Sold += landed
	l.Carried -= landed
	if result := gs.creditRunner(p); result != "" {
		gs.record(logEntry{Event: logEvent(result)})
	}
}

// During an ultimatum the fort must still have the supplies at the count.
func (gs *GameState) creditRunner(p *town.Town) string {
	l := &gs.navy.Line
	if l.Rewarded || l.Sold < reliefLot {
		return ""
	}
	l.Sold, l.Rewarded = reliefLot, true
	if l.Month == gs.month() {
		gs.presentAccount(blockadeAccount{Port: l.Port, Tick: gs.clock.CurrentTick(), Crates: l.Sold, Good: l.Good})
	}
	flag := p.GetFlag()
	before := gs.standing(flag).Score
	gs.changeStanding(flag, 12)
	gs.honour(flag)
	if l.Deadline > 0 {
		return fmt.Sprintf("You relieved %s. Your %s standing is %+d (%+d). You have %d of %d service credits.", p.GetName(), flag, gs.standing(flag).Score, gs.standing(flag).Score-before, gs.patents[factionIndex(flag)].Service, protectorService)
	}
	msg := fmt.Sprintf("You relieved %s. Your %s standing rose by %d.", p.GetName(), flag, gs.standing(flag).Score-before)
	if before == 100 {
		msg = fmt.Sprintf("You relieved %s. Your %s standing is already at its highest.", p.GetName(), flag)
	}
	return msg
}
