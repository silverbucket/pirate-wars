package game

import (
	"fmt"

	"pirate-wars/internal/economy"
)

// CF-1 is opt-in via the staged career. Only the final ultimatum is in
// play. Keep its assessment so later purchases can't rewrite the result.
const (
	fortPowder     = 6
	reliefStanding = 6
)

type portSiege struct {
	Run      powderRun    `json:",omitzero"`
	Assault  shoreAssault `json:",omitzero"`
	Port     string
	Deadline int
	Assessed int
	Escort   string `json:",omitempty"` // The rescued trader, until the next port call.
	Landed   bool   `json:",omitempty"`
	Supplied int    `json:",omitempty"` // Net powder sold here by the captain.
	Award    int    `json:",omitempty"` // Actual change after the national cap.
}

func (gs *GameState) siegePending() bool {
	return gs.siege.Port != "" && gs.clock.CurrentTick() < gs.siege.Deadline
}

func (gs *GameState) restoreSiege(s portSiege) bool {
	if s == (portSiege{}) {
		return true
	}
	p := gs.towns.GetByID(s.Port)
	if p == nil || rivalFlag(p.GetFlag()) == "" || s.Deadline <= 0 || s.Assessed < 0 || gs.zoneAt(p.GetPos()) == homeWaters {
		return false
	}
	if !s.Assault.valid(s, gs.clock.CurrentTick()) {
		return false
	}
	limit := 0
	if s.Assault.Active {
		if gs.clock.CurrentTick() >= firstLanding {
			limit += s.landingAward(0)
		}
		if gs.clock.CurrentTick() >= s.Deadline {
			limit += s.landingAward(1)
		}
	} else if s.helped() {
		limit = reliefStanding
	}
	if s.Award < 0 || s.Award > limit || s.Landed && s.Escort != "" {
		return false
	}
	r := s.Run
	if r != (powderRun{}) && (r.Ship == "" || r.Name == "" || r.Voyage < 0 || r.Taken < 0 || r.Lost < 0 || r.Resold < 0 || r.Delivered < 0 || r.DockedAt < 0 || r.DockedAt > gs.clock.CurrentTick() || r.Delivered > 0 && r.DockedAt == 0 || r.Threatened && (s.Escort == r.Ship || s.Landed)) {
		return false
	}
	other := false
	for _, q := range gs.towns.GetTowns() {
		if q.GetID() != s.Port && q.GetFlag() == p.GetFlag() {
			other = true
			break
		}
	}
	if !other {
		return false
	}
	gs.siege = s
	if gs.siegePending() {
		return s.Assessed == 0
	}
	if !s.held() {
		p.Occupy(rivalFlag(p.GetFlag()))
	}
	return true
}

// A filed accusation belongs to the authority that heard it, including
// when a player revisits a conquered port and saves again.
func (gs *GameState) flagAtReceipt(port string, tick int) string {
	p := gs.towns.GetByID(port)
	if port == gs.siege.Port && tick < gs.siege.Deadline {
		return p.FoundingFlag()
	}
	flag := p.GetFlag()
	for i := len(gs.accords) - 1; i >= 0; i-- {
		a := gs.accords[i]
		// A truce buyout takes place at the desk after this tick's mail.
		if a.Port == port && a.Kind != inspections && (a.Tick > tick || a.Tick == tick && a.Kind == restitution) {
			flag = rivalFlag(flag)
		}
	}
	return flag
}

// Buying back a delivery cancels its credit. A surplus sale alone
// cannot earn a commendation once the garrison has enough.
func (gs *GameState) siegeTrade(port string, good economy.Good, sold int) {
	if good == economy.GoodPowder && gs.siegePending() && port == gs.siege.Port {
		// The captain confirms before selling or dispatching a boat. Only
		// an actual delivery binds us, even if the tide delayed the boat.
		if sold > 0 && gs.siege.Assault.Active && gs.siege.Assault.Side == "" {
			gs.siege.Assault.Side = "French"
			gs.changeStanding("English", -reliefStanding)
		}
		gs.siege.Supplied += sold
	}
}

func (s portSiege) helped() bool {
	if s.Assault.Active {
		return s.held() && s.Assault.Side == "French" && (s.Assault.FirstCredit || s.aided(1, s.Assessed))
	}
	return s.Assessed >= fortPowder && (s.Landed || s.Supplied > s.Assessed-fortPowder)
}

// Traders unload and buy their next cargo in one movement pass. If the
// shipment was taken en route, an empty arrival must not earn credit.
func (gs *GameState) checkReliefCargo() {
	s := &gs.siege
	if s.Escort != "" {
		n := gs.npcs.GetByID(s.Escort)
		if n == nil || powder(n) == 0 {
			s.Escort = ""
		}
	}
}

// Only the first port call by the rescued merchant can complete the escort.
func (gs *GameState) reliefArrival() {
	s := &gs.siege
	if s.Escort == "" || !gs.siegePending() {
		return
	}
	for _, call := range gs.npcs.PortCalls() {
		if call.Ship == s.Escort {
			s.Escort = ""
			s.Landed = call.Port == s.Port
			return
		}
	}
}

// Run at the opening bell, before market consumption and new arrivals.
func (gs *GameState) settleSiege() {
	s := &gs.siege
	if s.Assault.Active && gs.clock.CurrentTick() == firstLanding {
		gs.firstLanding()
		return
	}
	if s.Port == "" || gs.clock.CurrentTick() != s.Deadline {
		return
	}
	p := gs.towns.GetByID(s.Port)
	s.Assessed = p.Market().Stock(economy.GoodPowder)
	if s.Assault.Active {
		spent := 0
		if s.held() {
			spent = s.Assault.needed(1)
		} else if s.batteryVolley(1) {
			spent = eastVolley
		}
		if spent > 0 {
			p.Market().SetStock(economy.GoodPowder, s.Assessed-spent, gs.economyCfg)
		}
	}
	s.Escort = ""
	if s.Assault.Active {
		if points := s.landingAward(1); points > 0 {
			gs.commend(s.Assault.Side, points)
		}
	} else if s.helped() {
		gs.commend(p.GetFlag(), reliefStanding)
	}
	if s.helped() {
		gs.relieved(p)
	}
	if !s.held() {
		p.Occupy(rivalFlag(p.GetFlag()))
		delete(gs.offices.Posts, s.Port)
		if gs.navy != nil && gs.navy.Station == s.Port {
			gs.loseMail(navyID)
			gs.navy = nil
		}
		if !gs.validPetition() {
			gs.petition = petition{}
			gs.record(logEntry{Event: "Apology returned · The receiving office has changed"})
		}
	}
	msg := gs.siegeResult()
	if s.Run.Ship != "" {
		gs.record(logEntry{Event: logEvent(s.Run.account()), PortID: s.Port})
	}
	gs.record(logEntry{Event: logEvent(msg), PortID: s.Port})
	if gs.months.remaining == 0 {
		gs.interrupt(Stop{Reason: stopNews, Level: stopPause, Text: msg, logged: true})
	}
}

func (gs *GameState) siegeResult() string {
	s := gs.siege
	p := gs.towns.GetByID(s.Port)
	if s.Assault.Active {
		r := gs.assaultResult()
		return r.title + " " + r.detail + " " + r.next
	}
	if !s.held() {
		return fmt.Sprintf("With only %d of %d crates, %s surrendered to the %s.", s.Assessed, fortPowder, p.GetName(), p.GetFlag())
	}
	if s.helped() {
		return fmt.Sprintf("You helped the %s hold %s. %s", p.GetFlag(), p.GetName(), gs.siegeCredit())
	}
	return fmt.Sprintf("The %s held %s. The garrison had enough powder.", p.GetFlag(), p.GetName())
}

func (gs *GameState) siegeCredit() string {
	flag := gs.towns.GetByID(gs.siege.Port).GetFlag()
	if gs.siege.Assault.Active {
		flag = gs.siege.Assault.Side
	}
	if gs.siege.Award == 0 {
		return flag + " standing is already at its limit."
	}
	return fmt.Sprintf("%s standing +%d", flag, gs.siege.Award)
}

func (gs *GameState) siegeTimeLeft() string {
	return gs.daysLeft(gs.siege.Deadline) + " left"
}

func (gs *GameState) siegeNotice() string {
	p := gs.towns.GetByID(gs.siege.Port)
	if gs.canDivertPirate() {
		return fmt.Sprintf("Press H to draw %s away from the powder ship bound for %s.", gs.pirate.surname(), p.GetName())
	}
	if gs.siege.Run.Ship != "" {
		return gs.runForecast()
	}
	stock := p.Market().Stock(economy.GoodPowder)
	if stock >= fortPowder {
		return fmt.Sprintf("%s has enough powder. The garrison counts its stores on %s.", p.GetName(), dueDate(gs.siege.Deadline))
	}
	missing := fortPowder - stock
	msg := fmt.Sprintf("%s still needs %s of powder before %s.", p.GetName(), crates(missing), dueDate(gs.siege.Deadline))
	if !gs.course.Active && gs.markedPort() == p && p != gs.adjacentDockTown() {
		msg += " Press N to sail there."
	}
	return msg
}

func (gs *GameState) siegeRow() overlayRow {
	p := gs.dockTown
	row := overlayRow{kind: rowCallout, height: 60, icon: anchorIcon}
	if !gs.siegePending() {
		row.text = "The siege is over."
		row.subtext = gs.siegeResult()
		if gs.siege.helped() {
			row.text = "You helped defend " + p.GetName() + "."
			row.subtext = "The garrison salutes you. " + gs.siegeCredit()
		}
		return row
	}
	stock := p.Market().Stock(economy.GoodPowder)
	if gs.assaultUnderway() {
		row.text = "The English are landing."
		row.subtext = gs.assaultReport()
		return row
	}
	row.text = "The fort needs " + crates(fortPowder-stock) + " of powder."
	row.subtext = "You have " + gs.siegeTimeLeft() + " to sell powder at the market."
	if stock >= fortPowder {
		row.text = "The fort has enough powder."
		if gs.siege.Landed {
			row.text = "The ship you saved delivered the powder."
		}
		row.subtext = "Leave the powder here until " + dueDate(gs.siege.Deadline) + ". You have " + gs.siegeTimeLeft() + "."
	}
	return row
}
