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
	Active      bool
	Side        string `json:",omitempty"`
	Shots       [2]int `json:",omitzero"`
	Ready       int    `json:",omitempty"`
	Spent       int    `json:",omitempty"`
	FirstCredit bool   `json:",omitempty"`
	Repelled    bool   `json:",omitempty"`
}

const (
	eastVolley                 = 2 // Crates the eastern battery needs for one shot.
	lastChance                 = "Last chance, Captain! Press Q to fire before they land."
	westBatteryX, westBatteryY = -1.8, -.38
	firstLanding               = 6 * economy.TicksPerDay
	lastLanding                = 14 * economy.TicksPerDay
	respite                    = 4 * economy.TicksPerDay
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
	if a.FirstCredit && (now < firstLanding || a.Side == "" || a.Side == "English" && a.Shots[0] != 2 || a.Side == "French" && !a.Repelled) {
		return false
	}
	if a.Shots == [2]int{} {
		return (a.Side == "" || a.Side == "French") && a.Ready == 0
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

// The west battery starts loaded. At the east battery the gunners
// need two crates to fire. If the captain sinks the lead boat,
// the guns miss the second. A miss still costs powder.
func (s portSiege) batteryVolley(wave int) bool {
	stock, held := s.Assault.Spent, s.Assault.Repelled
	if wave == 1 {
		stock, held = s.Assessed, s.held()
	}
	a := s.Assault
	return !held && (wave == 0 || stock >= eastVolley) && a.Shots[wave] < 2
}

// A gun crew earns credit for stopping a landing or silencing a battery.
// Only net deliveries needed at the bell count. Never credit surplus twice.
func (s portSiege) aided(wave, stock int) bool {
	a := s.Assault
	if a.Side == "English" {
		return a.Shots[wave] == 2
	}
	return a.Side == "French" && a.holds(wave, stock) && (a.Shots[wave] > 0 || s.Supplied > stock-a.needed(wave))
}

func (gs *GameState) commend(flag string, points int) {
	before := gs.standing(flag).Score
	gs.changeStanding(flag, points)
	gs.siege.Award += gs.standing(flag).Score - before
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
	// The west garrison keeps the rest of its delivery, even if a
	// broadside saved a crate. The east battery needs its own stores.
	reserved := max(a.Spent, min(stock, s.Supplied))
	market.SetStock(economy.GoodPowder, stock-reserved, gs.economyCfg)
	s.Deadline = a.deadline()
	a.FirstCredit = s.aided(0, stock)
	s.Supplied = 0
	msg := "The wall fell."
	switch {
	case a.Repelled:
		msg = "We stopped the first landing, Captain. That buys us four extra days."
	case a.Side == "English" && a.Shots[0] == 1:
		msg = "The last French gun sank a boat. The survivors broke through the wall."
	case a.Side == "English":
		msg = "Both boats landed. The French have moved their guns east."
	case a.Side == "French" && a.Shots[0] == 1:
		msg = "You sank one boat, but the other broke through the west wall."
	case s.batteryVolley(0):
		msg = "One boat got past the guns and breached the wall."
	}
	if !a.Repelled && a.Spent > 0 {
		msg += " The powder bought " + economy.CountDays(min(a.Spent, 2)) + "."
	}
	if gs.atWestBerth() {
		msg += " Sail east around the pier to meet the next wave."
	} else if !a.Repelled {
		msg += " The next wave will land to the east."
	}
	if a.FirstCredit {
		gs.commend(a.Side, reliefStanding/2)
		if s.Award > 0 {
			msg += fmt.Sprintf(" Your %s standing rose by %d.", a.Side, s.Award)
		} else {
			msg += " " + gs.siegeCredit()
		}
	}
	gs.record(logEntry{Event: logEvent(msg), PortID: s.Port})
	if gs.months.remaining == 0 {
		gs.interrupt(Stop{Reason: stopNews, Level: stopPause, Text: msg, logged: true})
	}
}

func (gs *GameState) atWestBerth() bool {
	p := gs.towns.GetByID(gs.siege.Port)
	return gs.player.GetPos().X < p.GetPos().X && gs.adjacentDockTown() == p
}

func (gs *GameState) assaultUnderway() bool {
	return gs.siege.Assault.Active && gs.siegePending()
}

// Relative to the centre of Coral Gate. Both approaches stay offshore.
// Use the same positions for sighting, firing and drawing.
func (gs *GameState) assaultTarget(boats bool) (float64, float64) {
	if !boats {
		if gs.clock.CurrentTick() >= firstLanding {
			return 2.68, -.49
		}
		return westBatteryX, westBatteryY
	}
	now := gs.clock.CurrentTick()
	wave := gs.siege.Assault.wave(now)
	if wave == 0 {
		u := float64(now) / firstLanding
		return -4.5 + 1.8*u, 2.3 - 1.6*u
	}
	// Both routes clear the west berth. A breach opens the far beach.
	u := float64(now-firstLanding) / float64(gs.siege.Deadline-firstLanding)
	if !gs.siege.Assault.Repelled {
		return 5.5 - 2.7*u, 2.3 - 1.6*u
	}
	return 4.5 - 2.3*u, 2.3 - 1.6*u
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
		return "Our allies"
	}
	if a.Shots[a.wave(now)] >= 2 {
		if boats {
			return "Both sunk"
		}
		return "Guns silenced"
	}
	if gs.hold.Cargo.Amount(economy.GoodPowder) == 0 {
		return "No ammunition"
	}
	if gs.flagship.G == 0 {
		return "Guns disabled"
	}
	if a.Ready > now {
		return "Reloading"
	}
	if gs.assaultRange(boats) > 3 {
		return fmt.Sprintf("%.1f tiles away · range 3", math.Ceil(10*gs.assaultRange(boats))/10)
	}
	x, y := gs.assaultTarget(boats)
	p := gs.towns.GetByID(gs.siege.Port).GetPos()
	if !gs.openWater(gs.player.GetPos(), common.Coordinates{X: p.X + int(math.Round(x)), Y: p.Y + int(math.Round(y))}) {
		return "Land in the way"
	}
	return ""
}

// Preview a hit against the same stores and deadline used at the bell.
func (gs *GameState) shoreOrder(boats bool, due int) (string, bool) {
	now := gs.clock.CurrentTick()
	a := gs.siege.Assault
	wave := a.wave(now)
	side, goal := "English", "Silence both"
	if boats {
		side, goal = "French", "Sink both"
	}
	stock := gs.towns.GetByID(gs.siege.Port).Market().Stock(economy.GoodPowder)
	if boats && a.holds(wave, stock) {
		return "Fort already safe", false
	}
	a.Side = side
	a.Shots[wave]++
	enough := a.Shots[wave] == 2 || boats && a.holds(wave, stock)
	aboard := gs.hold.Cargo.Amount(economy.GoodPowder)
	if !enough && (now+economy.TicksPerDay >= due || aboard < 2) {
		if !boats {
			return "No credit for one hit", false
		}
		need := a.needed(wave) - stock
		if aboard-1 < need || gs.adjacentDockTown() != gs.towns.GetByID(gs.siege.Port) {
			return "Still " + crates(need) + " short", false
		}
		goal = fmt.Sprintf("Then sell %d", need)
	}
	gain := min(reliefStanding/2, 100-gs.standing(side).Score)
	if gain == 0 {
		return "Standing at limit", false
	}
	if enough {
		goal = "Last gun"
		if boats {
			goal = "Hold fort"
		}
	}
	return fmt.Sprintf("%s · %s +%d", goal, side, gain), true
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
	if a.Side == "" {
		side, enemy, key := "English", "French", "E"
		if boats {
			side, enemy, key = enemy, side, "Q"
		}
		loss := min(reliefStanding, gs.standing(enemy).Score+100)
		task := "Silence both French guns to protect the landing."
		if boats {
			task = "A shot sinks one boat. We need a day to reload."
		}
		if now+economy.TicksPerDay >= s.landingDue(now) || gs.hold.Cargo.Amount(economy.GoodPowder) < 2 {
			task = "One shot won't silence both guns."
			if boats {
				stock := gs.towns.GetByID(s.Port).Market().Stock(economy.GoodPowder)
				task = "One hit will hold the fort."
				if need := a.needed(w) - stock - 1; need > 0 {
					task = "One hit leaves us " + crates(need) + " short."
				}
			}
		}
		prompt := fmt.Sprintf("Fight for the %s? %s Firing costs you %d standing with the %s. Press %s to fire or Space to cancel.", side, task, loss, enemy, key)
		if !gs.paused || gs.heldNotice != prompt || gs.activeNotice() != prompt {
			gs.paused, gs.heldNotice = true, prompt
			gs.slowDown()
			gs.setNotice(prompt)
			return
		}
		gs.togglePause()
		a.Side = side
		gs.changeStanding(enemy, -loss)
	}
	if gs.paused && gs.heldNotice == lastChance+" · Space to resume" {
		gs.togglePause()
	}
	gs.hold.Cargo.Remove(economy.GoodPowder, 1)
	gs.shoreBoom = true
	gs.slowDown()
	a.Shots[w]++
	a.Ready = now + economy.TicksPerDay
	msg := "Your broadside struck the French battery. One gun remains."
	if boats {
		msg = "We sank one English boat, Captain. The other is still coming. Our crew needs a day to reload."
	}
	if a.Shots[w] == 2 {
		msg = "You silenced the fort. The English can land unopposed."
		if boats {
			msg = "You sank both boats. The English will try again from the east."
		}
	}
	if w == 1 && a.Shots[w] == 2 && boats {
		msg = "Both boats are down. The English are withdrawing."
	}
	gs.record(logEntry{Event: logEvent(msg), PortID: s.Port})
	gs.setNotice(msg)
}

func (s portSiege) landingDue(now int) int {
	if now < firstLanding {
		return firstLanding
	}
	return s.Deadline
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
	due := s.landingDue(now)
	left := gs.hold.Cargo.Amount(economy.GoodPowder)
	ready := max(now, a.Ready)
	one := ready+economy.TicksPerDay >= due || left < 2
	if a.Side == "English" {
		if ready >= due || left == 0 || one && a.Shots[w] == 0 {
			return "The crew cannot silence both guns in time."
		}
		if w == 1 && gs.towns.GetByID(s.Port).Market().Stock(economy.GoodPowder) >= eastVolley {
			return "Silence both guns or a boat will take fire."
		}
		if w == 0 {
			return "Silence the west battery to protect the landing."
		}
		return "Silence the east battery to protect the landing."
	}
	stock := gs.towns.GetByID(s.Port).Market().Stock(economy.GoodPowder)
	missing := a.needed(w) - stock
	if missing <= 0 {
		return "The fort has enough ammunition for this attack."
	}
	if ready >= due || left == 0 {
		return "The fort still needs " + crates(missing) + "."
	}
	if a.Shots[w] == 1 {
		return "Sink the last boat or deliver " + crates(missing) + "."
	}
	if missing == 1 {
		return "Sink one boat or deliver one more crate."
	}
	if one {
		if ViewType == world.ViewTypeMainMap && gs.shotBlocked(true) != "" {
			return "The garrison needs " + crates(missing) + " now."
		}
		if left < missing || gs.adjacentDockTown() != gs.towns.GetByID(s.Port) {
			return fmt.Sprintf("One hit still leaves us %s short.", crates(missing-1))
		}
		return fmt.Sprintf("Sink one and sell %s, or sell %d.", crates(missing-1), missing)
	}
	return fmt.Sprintf("Sink both boats or bring %s to the fort.", crates(missing))
}

// Describe the captain's actual contribution, even if the town later fell.
func (gs *GameState) assaultResult() gateReport {
	s := gs.siege
	a := s.Assault
	title, line, next := "Coral Gate fell.", "The English landing party stormed the fort.", "The English flag now flies over the harbour."
	won := a.Side == "English"
	switch {
	case a.Side == "French" && a.Shots[1] == 1 && !s.held():
		line = "You sank one boat. The other took the fort."
		if s.batteryVolley(1) {
			line = "You sank one boat. The east guns missed the other."
		}
	case s.batteryVolley(1):
		line = "French fire sank one boat. The other reached the fort."
		if a.Side == "English" && a.Shots[1] == 1 {
			line = "You silenced one gun. The other sank a boat."
		}
	}
	if s.held() {
		title, line, next = "Coral Gate held.", "The French batteries drove the boats offshore.", "The French still control the harbour."
		won = a.Side != "English"
	}
	last := s.aided(1, s.Assessed)
	if a.FirstCredit || last {
		if a.Side == "English" {
			line = "You shielded the first landing from French fire."
			if s.batteryVolley(1) {
				line = "You saved the first wave. The east guns sank a boat."
			}
			if last {
				line = "You silenced the east battery. Both boats made shore."
			}
			if last && a.FirstCredit {
				line = "You silenced both batteries. All four boats made shore."
			}
			if won {
				title = "Coral Gate fell!"
			}
		} else {
			if !last && a.Shots[1] == 1 {
				line = "You held the west wall and sank one boat. The other took the fort."
			}
			if !last && a.Shots[1] == 0 {
				line = "You held the west wall. The east battery fell silent."
				if s.batteryVolley(1) {
					line = "You held the west wall. One boat slipped past the east guns."
				}
			}
			if last {
				line = "Your ammunition kept the eastern guns firing."
			}
			if last && a.Shots[1] > 0 {
				line = "Your guns stopped the last landing."
			}
			if last && a.FirstCredit {
				line = "You held the west wall and stopped the eastern landing."
			}
			if won {
				title = "Coral Gate held!"
			}
		}
		next = "Siege total  ·  " + gs.siegeCredit()
	}
	return gateReport{won, title, line, next, bellIcon}
}
