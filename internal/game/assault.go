package game

import (
	"fmt"
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

// Only the staged campaign has shore batteries and landing boats. The first
// landing can open a breach, but only the second can decide the port.
type shoreAssault struct {
	Active   bool
	Side     string `json:",omitempty"`
	Shots    [2]int `json:",omitzero"`
	Ready    int    `json:",omitempty"`
	Spent    int    `json:",omitempty"`
	Repelled bool   `json:",omitempty"`
}

const (
	firstLanding = 6 * economy.TicksPerDay
	lastLanding  = 14 * economy.TicksPerDay
	respite      = 4 * economy.TicksPerDay
)

func (a shoreAssault) deadline() int {
	if a.Repelled {
		return lastLanding + respite
	}
	return lastLanding + min(2, a.Spent)*economy.TicksPerDay
}

func (a shoreAssault) valid(s portSiege, now int) bool {
	if !a.Active {
		return a == (shoreAssault{})
	}
	if s.Port != coralGate || s.Deadline != a.deadline() || a.Ready < 0 || a.Ready > now+economy.TicksPerDay || a.Ready >= s.Deadline+economy.TicksPerDay {
		return false
	}
	if now < firstLanding && (a.Repelled || a.Spent != 0 || a.Shots[1] > 0) {
		return false
	}
	for _, n := range a.Shots {
		if n < 0 || n > 2 {
			return false
		}
	}
	if a.Spent < 0 || a.Spent > a.needed(0) || now >= firstLanding && a.Repelled != a.holds(0, a.Spent) {
		return false
	}
	if a.Shots == [2]int{} {
		return a.Side == "" && a.Ready == 0
	}
	if a.Side != "French" && a.Side != "English" {
		return false
	}
	if a.Shots[1] > 0 {
		return a.Ready >= firstLanding+a.Shots[1]*economy.TicksPerDay
	}
	return a.Ready >= a.Shots[0]*economy.TicksPerDay && a.Ready < firstLanding+economy.TicksPerDay
}

func (a shoreAssault) wave(now int) int {
	if now < firstLanding {
		return 0
	}
	return 1
}

// Each boat carries half the landing party. One hit reduces the powder
// needed ashore. Both boats lost means nobody is left to take the fort.
func (a shoreAssault) needed(wave int) int {
	need := 3
	if wave == 1 && !a.Repelled {
		need = 6
	}
	if a.Side == "French" {
		if a.Shots[wave] == 2 {
			return 0
		}
		return need - a.Shots[wave]
	}
	return need + a.Shots[wave]
}

func (a shoreAssault) holds(wave, stock int) bool {
	return !(a.Side == "English" && a.Shots[wave] == 2) && stock >= a.needed(wave)
}

func (s portSiege) held() bool {
	if s.Assault.Active {
		return s.Assault.holds(1, s.Assessed)
	}
	return s.Assessed >= fortPowder
}

func (gs *GameState) firstLanding() {
	s := &gs.siege
	a := &s.Assault
	market := gs.towns.GetByID(s.Port).Market()
	stock := market.Stock(economy.GoodPowder)
	a.Repelled = a.holds(0, stock)
	a.Spent = min(stock, a.needed(0))
	if a.Side == "English" && a.Shots[0] == 2 {
		a.Spent = 0
	}
	market.SetStock(economy.GoodPowder, stock-a.Spent, gs.economyCfg)
	s.Deadline = a.deadline()
	msg := "The west wall fell. Stop the next landing or the French will surrender."
	switch {
	case a.Side == "English" && a.Repelled:
		msg = "The French held the wall. The English will try again from the east."
	case a.Side == "English":
		msg = "The French pulled back. Cover the next landing from the east."
	case a.Repelled && a.Spent == 0:
		msg = "Your guns broke the first landing. You gained four days."
	case a.Repelled:
		msg = "The French drove them back. You gained four days."
	case a.Spent > 0:
		msg = "The wall fell, but the powder bought you " + economy.CountDays(min(a.Spent, 2)) + "."
	}
	gs.record(logEntry{Event: logEvent(msg), PortID: s.Port})
	if gs.months.remaining == 0 {
		gs.interrupt(Stop{Reason: stopNews, Level: stopPause, Text: msg, logged: true})
	}
}

func (gs *GameState) assaultUnderway() bool {
	return gs.siege.Assault.Active && gs.siegePending()
}

// Relative to the centre of Coral Gate. Both approaches stay offshore.
// Use the same positions for sighting, firing and drawing.
func (gs *GameState) assaultTarget(boats bool) (float64, float64) {
	if !boats {
		return -1, -.25
	}
	now := gs.clock.CurrentTick()
	wave := gs.siege.Assault.wave(now)
	start, end, side := 0, firstLanding, -1.
	if wave == 1 {
		start, end, side = firstLanding, gs.siege.Deadline, 1
	}
	u := float64(now-start) / float64(end-start)
	return side * (4.5 - 2.6*u), 2.3 - 1.6*u
}

func (gs *GameState) assaultRange(boats bool) float64 {
	pos := gs.player.GetPos()
	p := gs.towns.GetByID(gs.siege.Port).GetPos()
	x, y := gs.assaultTarget(boats)
	return math.Hypot(float64(pos.X-p.X)-x, float64(pos.Y-p.Y)-y)
}

func (gs *GameState) shotBlocked(boats bool) string {
	now := gs.clock.CurrentTick()
	a := gs.siege.Assault

	if a.Side != "" && (a.Side == "French") != boats {
		return "Allied"
	}
	if a.Shots[a.wave(now)] >= 2 {
		if boats {
			return "Both sunk"
		}
		return "Guns silenced"
	}
	if gs.hold.Cargo.Amount(economy.GoodPowder) == 0 {
		return "No powder"
	}
	if gs.flagship.G == 0 {
		return "Guns disabled"
	}
	if a.Ready > now {
		return "Reloading"
	}
	if gs.assaultRange(boats) > 3 {
		return "Out of range"
	}
	x, y := gs.assaultTarget(boats)
	p := gs.towns.GetByID(gs.siege.Port).GetPos()
	if !gs.openWater(gs.player.GetPos(), common.Coordinates{X: p.X + int(math.Round(x)), Y: p.Y + int(math.Round(y))}) {
		return "Land in the way"
	}
	return ""
}

func (gs *GameState) fireOnShore(boats bool) {
	if !gs.assaultUnderway() || ViewType != world.ViewTypeMainMap || gs.resting() || gs.inScene() {
		return
	}
	if why := gs.shotBlocked(boats); why != "" {
		gs.setNotice(why + ".")
		return
	}
	s := &gs.siege
	a := &s.Assault
	now := gs.clock.CurrentTick()
	w := a.wave(now)
	gs.hold.Cargo.Remove(economy.GoodPowder, 1)
	gs.slowDown()
	penalty := ""
	if a.Side == "" {
		a.Side = "English"
		enemy := "French"
		if boats {
			a.Side, enemy = enemy, a.Side
		}
		before := gs.standing(enemy).Score
		gs.changeStanding(enemy, -reliefStanding)
		penalty = fmt.Sprintf(" %s standing %+d", enemy, gs.standing(enemy).Score-before)
	}
	a.Shots[w]++
	a.Ready = now + economy.TicksPerDay
	msg := "Your broadside struck the French battery. One gun is still firing."
	if boats {
		msg = "You sank an English boat. One is still coming ashore."
	}
	if a.Shots[w] == 2 {
		msg = "You silenced the fort. The English can land unopposed."
		if boats {
			msg = "You sank both boats. The English have called off this landing."
		}
	}
	if w == 1 && a.Shots[w] == 2 && boats {
		msg = "Both boats are down. The English are withdrawing."
	}
	msg += penalty
	gs.record(logEntry{Event: logEvent(msg), PortID: s.Port})
	gs.setNotice(msg)
}

func (gs *GameState) assaultReport() string {
	s := gs.siege
	a := s.Assault
	now := gs.clock.CurrentTick()
	w := a.wave(now)
	if a.Shots[w] == 2 {
		if a.Side == "French" {
			return "The boats are gone. The French hold this shore."
		}
		return "The French guns are silent. The English can land."
	}
	if a.Side == "English" {
		return "Silence the French guns to cover the landing."
	}
	stock := gs.towns.GetByID(s.Port).Market().Stock(economy.GoodPowder)
	missing := a.needed(w) - stock
	if missing <= 0 {
		return "The fort has enough powder for this attack."
	}
	return fmt.Sprintf("Sink the boats or sell %s of powder at Coral Gate.", crates(missing))
}

// The player can win on either side of the wall.
func (gs *GameState) assaultResult() gateReport {
	s := gs.siege
	if s.backedEnglish() {
		return gateReport{true, "Coral Gate fell!", "Your guns helped the English come ashore.", "The English now control the harbour.  ·  " + gs.siegeCredit(), bellIcon}
	}
	if !s.held() {
		return gateReport{false, "Coral Gate fell.", "The English landing party stormed the fort.", "The English flag now flies over the harbour.", bellIcon}
	}
	if !s.helped() {
		return gateReport{s.Assault.Side != "English", "Coral Gate held.", "The French batteries drove the boats offshore.", "The French still control the harbour.", bellIcon}
	}
	line := "Your powder kept the fort’s guns firing."
	if s.Assault.Side == "French" {
		line = "Your guns struck the English landing boats."
	}
	return gateReport{true, "Coral Gate held!", line, "The garrison salutes you.  ·  " + gs.siegeCredit(), bellIcon}
}
