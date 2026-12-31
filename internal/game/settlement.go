package game

import (
	"fmt"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
)

const (
	reliefWatch    = 4 * economy.TicksPerDay
	recovery       = 2 * economy.MonthsPerYear * economy.TicksPerMonth
	inspectionTerm = recovery / 2
	inspectionBond = 12
	passageMoney   = 24
)

// Each front has just two rivals. A change of government therefore toggles
// between the founding flag and its rival. Inspections leave the flag alone.
type portAccord struct {
	Port string
	Tick int
	Kind string
}

const (
	surrender   = "surrender"
	restitution = "restitution"
	inspections = "inspections"
)

func (a portAccord) until() int {
	if a.Kind == inspections {
		return a.Tick + inspectionTerm
	}
	return a.Tick + recovery
}

func (gs *GameState) latestAccord(id string) portAccord {
	for i := len(gs.accords) - 1; i >= 0; i-- {
		if gs.accords[i].Port == id {
			return gs.accords[i]
		}
	}
	return portAccord{}
}

func (gs *GameState) protectedQuay(id string) bool {
	a := gs.latestAccord(id)
	return a.Port != "" && gs.clock.CurrentTick() < a.until()
}

func (gs *GameState) jointCustoms(id string) bool {
	a := gs.latestAccord(id)
	return a.Kind == inspections && gs.clock.CurrentTick() < a.until()
}

// Protect a reachable founding harbour, even if the losing side also
// holds land abroad. A crown can administer only one foreign port at once.
// During replay, apply the same geographic checks without using today's
// standing to judge whether a port was open years ago.
func (gs *GameState) transferable(p *town.Town, tick int, replay bool) bool {
	from := p.GetFlag()
	to := rivalFlag(from)
	if to == "" || gs.zoneAt(p.GetPos()) <= homeWaters {
		return false
	}
	if a := gs.latestAccord(p.GetID()); a.Port != "" && tick < a.until() {
		return false
	}
	refuge := false
	for _, q := range gs.towns.GetTowns() {
		if q.GetID() == p.GetID() {
			continue
		}
		if q.GetFlag() == to && q.FoundingFlag() != to && p.FoundingFlag() != to {
			return false
		}
		if q.GetFlag() == from && q.FoundingFlag() == from && gs.zoneAt(q.GetPos()) != unzoned && (replay || gs.portClosed(p) || !gs.portClosed(&q)) {
			refuge = true
		}
	}
	return refuge
}

func (gs *GameState) restoreAccords(history []portAccord) bool {
	if len(history) == 0 {
		return true
	}
	if gs.world.Sea().Chart < common.WideSea.Chart || gs.siege.Port != "" {
		return false
	}
	last := 0
	for _, a := range history {
		p := gs.towns.GetByID(a.Port)
		if p == nil || a.Tick < last || a.Tick > gs.clock.CurrentTick() || a.Tick < economy.TicksPerMonth || !gs.transferable(p, a.Tick, true) {
			return false
		}
		switch a.Kind {
		case inspections, surrender:
			if a.Kind == surrender && a.Tick%economy.TicksPerMonth < 2*reliefWatch {
				return false
			}
			if lineFlag(a.Tick/economy.TicksPerMonth) != rivalFlag(p.GetFlag()) {
				return false
			}
		case restitution:
			if p.GetFlag() == p.FoundingFlag() {
				return false
			}
		default:
			return false
		}
		if a.Kind != inspections {
			p.Occupy(rivalFlag(p.GetFlag()))
		}
		gs.accords = append(gs.accords, a)
		last = a.Tick
	}
	return true
}

func (gs *GameState) papersAtRisk(id string) bool {
	f := gs.diplomacy.front(gs.towns.GetByID(id).GetFlag())
	return gs.bounty.Port == id || f != nil && f.Roll == id
}

func (gs *GameState) settleQuay(p *town.Town, kind string, cost int) {
	id := p.GetID()
	a := portAccord{id, gs.clock.CurrentTick(), kind}
	gs.accords = append(gs.accords, a)
	gs.hold.Gold -= cost
	var msg string
	if kind == inspections {
		msg = fmt.Sprintf("%s keeps its %s flag. Joint inspections end on %s.", p.GetName(), p.GetFlag(), careerDate(a.until()).Full())
	} else {
		p.Occupy(rivalFlag(p.GetFlag()))
		delete(gs.offices.Posts, id)
		if !gs.validPetition() {
			gs.petition = petition{}
			gs.record(logEntry{Event: "The change of government returned your apology."})
		}
		verb := "surrendered to"
		if p.GetFlag() == p.FoundingFlag() {
			verb = "returned to"
		}
		msg = fmt.Sprintf("%s %s the %s. Your standing here is now %+d.", p.GetName(), verb, p.GetFlag(), gs.portScore(p))
		if gs.portClosed(p) {
			msg = fmt.Sprintf("%s %s the %s. They bar your ship. Petition at the buoy.", p.GetName(), verb, p.GetFlag())
		}
		if kind == surrender && gs.months.remaining == 0 && p.Alongside(gs.player.GetPos()) {
			l := gs.navy.Line
			if l.Landings.Attack && l.Landings.Stopped != [2]int{} {
				msg += " Your guns helped the landing party ashore."
			} else if gs.hold.Cargo.Amount(l.Good) >= l.fortNeed()-p.Market().Stock(l.Good) {
				msg += " You kept the supplies aboard."
			}
		}
	}
	gs.record(logEntry{PortID: id, Event: logEvent(msg), Gold: -cost})
	if cost > 0 {
		// The new officers have not inspected this hold yet. Never reopen
		// a tavern deal already spent on this visit.
		gs.pastCustoms = false
		gs.contrabandOpen = gs.contrabandOpen && gs.smugglerIn()
		gs.envoyPort = gs.envoyDestination()
		gs.openDockPage(dockPageMenu)
		gs.setNotice(msg)
	} else if gs.months.remaining == 0 {
		gs.interrupt(Stop{line: fortLost, Reason: stopNews, Level: stopPause, Text: msg, logged: true})
	}
}

func (gs *GameState) termsAt(p *town.Town) bool {
	return p != nil && gs.onStation(p) && gs.navy.Line.Deadline > 0 && !gs.navy.Line.Hooked
}

func (l *lineOrders) endCount() {
	if l.Deadline > 0 && !l.Rewarded {
		l.Sold = 0
	}
	l.Deadline = 0
	l.Landings = careerLandings{}
}

func (gs *GameState) withdrawLine() {
	l := &gs.navy.Line
	l.Recalled = true
	l.endCount()
	l.Inspection, l.Carried = 0, 0
	l.Hooked, l.HookOrder, l.Inbound = false, false, false
}

// Called before the next sailing tick. A break in the cordon breaks the
// count. A new demand needs two whole watches before the brig goes home.
func (gs *GameState) settlementTick() {
	p := gs.linePort()
	if p == nil {
		if gs.navy != nil && gs.navy.Line.Deadline > 0 {
			l := &gs.navy.Line
			if l.Seized > 0 {
				gs.holdQuay(gs.towns.GetByID(l.Port), true)
			}
			l.endCount()
		}
		return
	}
	l := &gs.navy.Line
	now := gs.clock.CurrentTick()
	if !gs.onStation(p) || l.Hooked {
		if l.Deadline > 0 {
			gs.holdQuay(p, false)
		}
		l.endCount()
		return
	}
	stock := p.Market().Stock(l.Good)
	if l.Deadline == 0 {
		if gs.siege.Port != "" || gs.world.Sea().Chart < common.WideSea.Chart || stock >= reliefLot || (l.Month+1)*economy.TicksPerMonth <= now+2*reliefWatch || gs.papersAtRisk(l.Port) || !gs.transferable(p, now, false) {
			return
		}
		l.Deadline = now + 2*reliefWatch
		gs.announceTerms(p, p.GetName()+" faces surrender. "+gs.countTerms(p), false, fortDemand)
		return
	}
	if now != l.Deadline-reliefWatch && now != l.Deadline {
		return
	}
	if stock >= l.fortNeed() || gs.papersAtRisk(l.Port) || !gs.transferable(p, now, false) {
		gs.holdQuay(p, true)
		gs.withdrawLine()
	} else if now == l.Deadline {
		gs.settleQuay(p, surrender, 0)
		gs.withdrawLine()
	} else if gs.landingWatch(p) {
		gs.announceTerms(p, gs.landingWarning(p), false, fortDemand)
	} else {
		gs.announceTerms(p, fmt.Sprintf("%s still needs %s by %s. The %s brig holds the channel.", p.GetName(), storesOf(l.Good, reliefLot-stock), dueDate(l.Deadline), gs.navy.flag), false, fortDemand)
	}
}

func (gs *GameState) holdQuay(p *town.Town, homeward bool) {
	supplied := false
	msg := p.GetName() + " holds. The " + gs.navy.flag + " brig is sailing home."
	l := gs.navy.Line
	canRestart := (l.Month+1)*economy.TicksPerMonth > gs.clock.CurrentTick()+1+2*reliefWatch
	if !homeward {
		msg = "The brig left its station. "
		if l.DrewOff {
			msg = "You drew the brig away. "
		}
		msg += "The count at " + p.GetName() + " is off."
		if canRestart {
			msg += " If the brig returns, it can start a new count."
		}
	}
	if homeward && l.fortNeed() == 0 {
		msg = "You sank the last boats, Captain. " + p.GetName() + " holds and the " + gs.navy.flag + " brig is sailing home."
	} else if homeward && !l.Landings.Attack && l.Landings.Stopped != [2]int{} && p.Market().Stock(l.Good) >= l.fortNeed() {
		msg = "Your guns helped the garrison hold " + p.GetName() + ". The " + gs.navy.flag + " brig is sailing home."
	}
	if p.Market().Stock(l.Good) >= max(1, l.fortNeed()) {
		supplied = gs.suppliedFort()
		if result := gs.creditRunner(p); result != "" {
			msg = result
			if !homeward {
				msg = "The count is off. " + result
				if canRestart {
					msg = "The count is off. Leave supplies ashore. " + result
				}
			}
		} else if supplied && homeward && l.fortNeed() > 0 {
			msg = "Your supplies helped " + p.GetName() + " hold. The " + gs.navy.flag + " brig is sailing home."
		}
	}
	event := fortSaved
	if !homeward {
		event = fortReprieve
	}
	gs.announceTerms(p, msg, supplied, event)
}

// Only credit the captain in the story for net deliveries during this demand.
// A trader can also fill the stores, and the captain can buy a shipment back.
func (gs *GameState) suppliedFort() bool {
	l, net := gs.navy.Line, 0
	for i := len(gs.history) - 1; i >= 0; i-- {
		e := gs.history[i]
		if e.Tick < l.Deadline-2*reliefWatch {
			break
		}
		if e.PortID != l.Port || e.Good != l.Good {
			continue
		}
		switch e.Event {
		case soldCargo, smuggledCargo:
			net += e.Quantity
		case boughtCargo:
			net -= e.Quantity
		}
	}
	return net > 0
}

func (gs *GameState) announceTerms(p *town.Town, msg string, supplied bool, event lineEvent) {
	gs.record(logEntry{PortID: p.GetID(), Event: logEvent(msg), SuppliedFort: supplied})
	if gs.months.remaining > 0 {
		return
	}
	level := stopSlow
	if gs.course.PortID == p.GetID() || gs.markedPort() == p || tilesApart(gs.player.GetPos(), p.GetPos()) <= sailRange {
		level = stopPause
	}
	gs.interrupt(Stop{line: event, Reason: stopNews, Level: level, Text: msg, logged: true})
}

func (gs *GameState) validTerms(l lineOrders, p *town.Town, flag string) bool {
	if !l.validLandings(gs.clock.CurrentTick()) {
		return false
	}
	if l.Recalled {
		if l.Deadline != 0 || l.Inspection != 0 || l.Hooked || l.Seized != 0 {
			return false
		}
		if p.GetFlag() == flag {
			a := gs.latestAccord(l.Port)
			return a.Kind == surrender && a.Tick/economy.TicksPerMonth == l.Month
		}
	}
	if l.Deadline != 0 {
		now := gs.clock.CurrentTick()
		if gs.siege.Port != "" || gs.world.Sea().Chart < common.WideSea.Chart || l.Month != gs.month() || l.Deadline <= now || l.Deadline-now > 2*reliefWatch || l.Deadline >= (l.Month+1)*economy.TicksPerMonth || !gs.WarState(flag).AtWar || !gs.transferable(p, now, true) {
			return false
		}
	}
	return p.GetFlag() == rivalFlag(flag)
}
