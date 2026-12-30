package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
)

// The dispatch names one voyage. Keep the two claims separate: answering
// the player's hail must neither settle Crane's share nor reopen the toll.
type powderRun struct {
	Ship, Name                             string
	Voyage, Taken, Lost, Delivered, Resold int
	Threatened                             bool
	DockedAt                               int
}

func (gs *GameState) onRun(n *npc.Npc) bool {
	r := gs.siege.Run
	return r.Ship != "" && n != nil && r.DockedAt == 0 && r.Ship == n.GetID() && r.Voyage == n.Shipment() && gs.siegePending()
}

// Either demand costs the captain's endorsement, even if she refuses.
func (gs *GameState) threatenRunner(n *npc.Npc) {
	if gs.onRun(n) {
		gs.siege.Run.Threatened = true
		gs.siege.Escort = ""
	}
}

func powder(n *npc.Npc) int { return n.Manifest()[economy.GoodPowder] }

func (gs *GameState) raidTarget(n *npc.Npc) bool {
	if gs.onRun(n) {
		return gs.siege.Run.Lost == 0 && powder(n) >= 2
	}
	return n != nil && n.Response() == npc.NoDemand && n.TraderAmount() >= 2
}

// An ordinary pirate still sees just the lead lot. Crane has been sent
// after this particular powder shipment, even under a lighter waterline.
func (gs *GameState) takePirateShare(n *npc.Npc) (economy.Good, int) {
	p := gs.pirate
	good, units := n.TraderGood(), n.TraderAmount()
	if gs.onRun(n) {
		good, units = economy.GoodPowder, powder(n)
	}
	v := p.Ship.Condition()
	share := min(p.share(units), p.Cargo.Fits(good, v.Specs().Hold-v.AmmoSpace()))
	taken := 0
	if gs.onRun(n) {
		if gs.raidTarget(n) {
			taken = n.RaidPowder(share)
			gs.siege.Run.Lost = taken
		}
	} else {
		taken = n.PayPirate(share)
	}
	p.Cargo[good] += taken
	return good, taken
}

// Read the manifest before the merchant unloads and immediately buys the
// next cargo. A captured, sunk or diverted vessel never makes this call.
func (gs *GameState) runArrival(cargo int) {
	s := &gs.siege
	r := &s.Run
	if r.Ship == "" || r.DockedAt != 0 || !gs.siegePending() {
		return
	}
	for _, call := range gs.npcs.PortCalls() {
		if call.Ship != r.Ship || call.Port != s.Port {
			continue
		}
		r.DockedAt, r.Delivered = gs.clock.CurrentTick(), cargo
		msg := fmt.Sprintf("%s landed %s of powder at Coral Gate.", r.Name, crates(cargo))
		if s.Escort == r.Ship && !r.Threatened && cargo > 0 {
			if n := gs.npcs.GetByID(r.Ship); n != nil {
				gs.creditRescue(n)
			}
		}
		gs.record(logEntry{Event: logEvent(msg), PortID: s.Port})
		port := gs.towns.GetByID(s.Port)
		if gs.adjacentDockTown() == port || gs.dockTown == port {
			if gs.sightings == nil {
				gs.sightings = make(map[string]npc.Report)
			}
			gs.sightings[s.Port] = npc.Sighting(port, gs.company.Captain, gs.clock.CurrentTick())
			gs.setNotice(msg)
		}
		return
	}
}

func (r powderRun) account() string {
	line := ""
	if r.Taken > 0 {
		line = fmt.Sprintf("You took %s. ", crates(r.Taken))
	}
	if r.Lost > 0 {
		line += fmt.Sprintf("Crane took %s. ", crates(r.Lost))
	}
	if r.DockedAt == 0 {
		return line + r.Name + " missed the count."
	}
	line += fmt.Sprintf("%s landed %s.", r.Name, crates(r.Delivered))
	if r.Resold > 0 {
		line += fmt.Sprintf(" You sold %s of stolen powder.", crates(r.Resold))
	}
	return line
}

// Project the last dispatch through the monthly draw. Work on a copy,
// never the unseen shelves or a prediction of other ships' arrivals.
func (gs *GameState) reportedPowder() (int, string) {
	report, ok := gs.sightings[gs.siege.Port]
	if !ok {
		return -1, ""
	}
	port := *gs.towns.GetByID(gs.siege.Port)
	*port.Market() = report.Market(gs.economyCfg)
	for month := report.Tick / economy.TicksPerMonth; month < (gs.siege.Deadline-1)/economy.TicksPerMonth; month++ {
		before := port.Market().Stock(economy.GoodPowder)
		port.AdvanceMarket(gs.economyCfg, gs.campaignOrder(&port))
		if before == port.Market().Stock(economy.GoodPowder) {
			break
		}
	}
	return port.Market().Stock(economy.GoodPowder), careerDate(report.Tick).DayMonth()
}

func (gs *GameState) runForecast() string {
	stock, date := gs.reportedPowder()
	due := dueDate(gs.siege.Deadline)
	if stock < 0 {
		return "Coral Gate needs six crates by dawn on " + due + "."
	}
	if gs.siege.Run.DockedAt != 0 && gs.sightings[gs.siege.Port].Tick >= gs.siege.Run.DockedAt {
		return fmt.Sprintf("Coral Gate reported %s on %s. They need six by dawn on %s.", crates(stock), date, due)
	}
	return fmt.Sprintf("Without %s, the fort expects %d of 6 crates by dawn on %s (%s report).", gs.siege.Run.Name, stock, due, date)
}

func (gs *GameState) foodIssue(food int) string {
	need := gs.rationsFor(1)
	date := gs.nextStores()
	if food >= need {
		return fmt.Sprintf("All %d hands can eat on %s.", gs.galleyHands(), date)
	}
	return fmt.Sprintf("Feed %d hands by %s or lose %d morale. We lack %s.", gs.galleyHands(), date, min(gs.stores.Morale, gs.company.hardship()), crates(need-food))
}

func (gs *GameState) runPreview(n *npc.Npc, flagship *fleetHold) (string, string, string, bool) {
	stock, date := gs.reportedPowder()
	left := powder(n) - gs.scene.totalOrder().Goods[economy.GoodPowder]
	aboard, _ := flagship.projected()
	rations := gs.stores.Food + aboard[economy.GoodProvisions]
	food := gs.foodIssue(rations)
	if gs.scene.TakeHull {
		left = 0
	}
	forecast := fmt.Sprintf("%s keeps %s of powder.", n.GetName(), crates(left))
	if gs.scene.TakeHull {
		forecast = "Your prize won’t sail to Coral Gate."
	}
	if stock >= 0 {
		if missing := fortPowder - stock - left; missing > 0 {
			forecast += fmt.Sprintf(" On the %s figures, they’ll be %d short.", date, missing)
		} else {
			forecast += " That covers the " + date + " estimate if she arrives."
		}
	}
	threat := "The powder must land before dawn on " + dueDate(gs.siege.Deadline) + "."
	if gs.pirate != nil && gs.pirate.Target == n.GetID() {
		if left < 2 {
			threat = gs.pirate.surname() + " will break off. Land your powder before dawn on " + dueDate(gs.siege.Deadline) + "."
		} else {
			threat = fmt.Sprintf("%s can still take %s. Hail him when he stops her.", gs.pirate.surname(), crates(gs.pirate.share(left)))
		}
	}
	if !gs.scene.TakeHull {
		if ticks, ok := n.PassageTicks(gs.sailingCfg, gs.economyCfg, gs.wind, gs.world.IsPassableByBoat); ok && ticks >= gs.siege.Deadline-gs.clock.CurrentTick() {
			forecast = n.GetName() + " may miss the count in this wind."
		}
	}
	return forecast, threat, food, rations >= gs.rationsFor(1)
}
