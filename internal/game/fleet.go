package game

import (
	"fmt"
	"math"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/dock"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
)

const (
	sloopCost     = 12
	sloopWatch    = 2
	passageCost   = 1 + sloopWatch // Provisions plus one gold per hired hand.
	sloopCapacity = 5
)

type sloopMission uint8

const (
	tradeMission sloopMission = iota // Older saves always carry trade goods.
	surveyMission
	followMission
	escortMission
	patrolMission
	raidMission
)

// Port is the sloop's berth before dispatch and after collection. A passage
// stays on the books after settlement until the officer rejoins in person.
type tradeSloop struct {
	RaidIssuer, RaidShip string
	RaidSerial           int
	Sightings            patrolReport
	Mission              sloopMission
	Mapped               int
	Port, Destination    string
	Captain              int `json:",omitempty"` // Home + 1 of the officer you gave her to. Zero in older saves.
	MissedPay            int
	Patience             int    `json:",omitempty"` // Missed paydays they will stand, settled when they sailed.
	OrderedBy            int    // The officer accepted this captain’s orders before any succession.
	ReturnPort           string // A recall leaves the original sale and its receipt intact.
	Good                 economy.Good
	Units, Proceeds      int
	Stolen               int `json:",omitempty"` // How many of those units.
	Position             common.Coordinates
	Route                []common.Coordinates
	Progress             float64
	Delivered            bool // Sale settled or survey filed at destination.
	// Dispatch shares a quay with the flagship until the first step.
	AtSea   bool
	Blocked int
}

type fleetOrder struct {
	captain int // Home + 1 of the face you touched. Zero means the one you appointed.
	mission sloopMission
	hands   int
	ports   []dock.Passage
	index   int
	good    economy.Good

	charting bool // Planning the trip over the chart.
	route    []common.Coordinates
	routeFor string // The port that route leads to.
	age      int    // Frames since the page opened.
	event    int    // The age when she was bought or sent.
	guard    int    // The age before which the gold button ignores a second click.
	bought   bool
	sent     bool
}

func (gs *GameState) openFleet() {
	gs.order = fleetOrder{}
	if gs.fleet.Destination == "" && (gs.fleet.Port == "" || gs.fleet.Port == gs.dockTown.GetID()) {
		gs.order.ports = dock.ReachablePorts(gs.player.GetPos(), gs.world, gs.towns, gs.dockTown.GetID(), len(gs.towns.GetTowns()))
		for _, g := range economy.AllGoods {
			if gs.hold.Cargo.Amount(g) > 0 {
				gs.order.good = g
				break
			}
		}
	}
	gs.openDockPage(dockPageFleet)
}

// buyReason explains why she can't be bought yet. A sloop needs a captain, so
// nobody can buy one and find that it only sits in port.
func (gs *GameState) buyReason() string {
	c := &gs.company
	h := gs.sloopCaptain()
	switch {
	case len(c.Officers) == 0:
		return "You need an officer to captain her. Hire one in Recruit (H)."
	case gs.purchaseReason(sloopCost) != "":
		return gs.purchaseReason(sloopCost)
	case h == nil:
		return "Choose who will captain her."
	}
	return c.commandBlock(h)
}

func (gs *GameState) buySloop() {
	if gs.dockTown == nil || gs.fleet.Port != "" || gs.buyReason() != "" {
		return
	}
	h := gs.sloopCaptain()
	gs.fleet.Port, gs.fleet.Captain = gs.dockTown.GetID(), h.Home+1
	gs.hold.Gold -= sloopCost
	gs.order.bought, gs.order.event = true, gs.order.age
	gs.record(logEntry{Event: logEvent("Bought a trading sloop · " + h.Name + " captains her"), Gold: -sloopCost})
}

// orderUnits is what fits aboard the sloop. No captain of yours carries stolen
// cargo to a customs house.
func (gs *GameState) orderUnits() int {
	have := gs.hold.Cargo.Amount(gs.order.good)
	if gs.orderMeetsCustoms() {
		have -= gs.hold.Cargo.Stolen(gs.order.good)
	}
	return min(economy.Manifest{}.Fits(gs.order.good, gs.sloopCaptain().sloopSpace()), have)
}

func (gs *GameState) orderMeetsCustoms() bool {
	if gs.order.mission != tradeMission || gs.order.index >= len(gs.order.ports) {
		return false
	}
	dest := gs.order.ports[gs.order.index].Port
	return dest != nil && gs.hasCustoms(dest)
}

func (gs *GameState) orderCost() int { return legCost(gs.order.hands, gs.sloopCaptain()) }

func (c *shipCompany) commandBlock(h *officer) string {
	switch {
	case h == nil:
		return "Choose who will captain her."
	case h.Profile.TreatBy != 0:
		return "Treat their wound first."
	case c.regard(h) < loyalAt:
		return "They don’t trust you enough yet. Do the favor they asked for and pay on time."
	}
	return ""
}

// sloopCaptain is the officer you touched last, or else the one you appointed.
// Nobody is chosen for you.
func (gs *GameState) sloopCaptain() *officer {
	id := gs.order.captain
	if id == 0 {
		id = gs.fleet.Captain
	}
	for i := range gs.company.Officers {
		if h := gs.company.hero(i); h.Home+1 == id {
			return h
		}
	}
	return nil
}

// choosing means the sloop is here and can still change hands.
func (gs *GameState) choosing() bool {
	f := gs.fleet
	return gs.dockTown != nil && f.Destination == "" && (f.Port == "" || f.Port == gs.dockTown.GetID())
}

// pickCaptain shows what this officer would bring. A sloop you own passes to
// them at once if they can command, because nothing is spent until she sails.
func (gs *GameState) pickCaptain(i int) {
	if !gs.choosing() || i >= len(gs.company.Officers) {
		return
	}
	h := gs.company.hero(i)
	gs.order.captain = h.Home + 1
	if gs.fleet.Port != "" && gs.company.commandBlock(h) == "" {
		gs.fleet.Captain = h.Home + 1
	}
}

func (gs *GameState) nextSloopCaptain() {
	n := len(gs.company.Officers)
	if n == 0 {
		return
	}
	next := 0
	if h := gs.sloopCaptain(); h != nil {
		next = (slices.IndexFunc(gs.company.Officers, func(o officer) bool { return o.Home == h.Home }) + 1) % n
	}
	gs.pickCaptain(next)
}

func (gs *GameState) dispatchReason() string {
	c := &gs.company
	if len(gs.order.ports) == 0 {
		return "No routes available."
	}
	dest := gs.order.ports[gs.order.index].Port
	if gs.dockTown == nil || gs.fleet.Port != gs.dockTown.GetID() || gs.fleet.Destination != "" {
		return "Sloop unavailable."
	}
	if reason := c.commandBlock(gs.sloopCaptain()); reason != "" {
		return reason
	}
	switch {
	case dest == nil:
		return "No route to another port."
	case !gs.order.mission.convoy() && gs.portClosed(dest):
		return "Destination closed to your flag."
	case gs.order.hands < 0 || gs.order.hands > sloopWatch || gs.order.hands >= c.readyHands():
		return "Keep at least one ready hand aboard."
	case gs.order.mission == raidMission && gs.commission == "":
		return "Visit the Port Office (F) for a letter of marque."
	case gs.order.mission == raidMission && !gs.licensed(gs.papers.Enemy):
		return "Letter suspended · " + gs.warStatus(gs.commission)
	case gs.order.mission == tradeMission && gs.orderUnits() == 0 && gs.hold.Cargo.Amount(gs.order.good) > 0:
		return "Customs at " + dest.GetName() + " look for stolen cargo. Choose another port."
	case gs.order.mission == tradeMission && gs.orderUnits() == 0:
		return "Buy cargo at the merchant or change goods."
	}
	return gs.purchaseReason(gs.orderCost())
}

func (gs *GameState) dispatch() {
	if gs.dispatchReason() != "" {
		return
	}
	dest := gs.order.ports[gs.order.index].Port
	var route []common.Coordinates
	if gs.order.mission.convoy() {
		// Keep the departure port on the order until the ships reunite.
		dest = gs.dockTown
	} else {
		route = gs.shortPortRoute(dest.GetID(), false)
		if len(route) == 0 {
			gs.setNotice("No clear passage · Try again when traffic moves")
			return
		}
	}
	c := &gs.company
	h := gs.sloopCaptain()
	steered := c.helmsman() != nil
	units := gs.orderUnits()
	c.Away = *h
	c.SloopHands = gs.order.hands
	i := slices.Index(c.Officers, *h)
	c.Officers = slices.Delete(c.Officers, i, i+1)
	gs.heroIndex = 0
	gs.takeHelm()
	gs.watchChanged(steered)
	f := &gs.fleet
	f.OrderedBy, f.Captain = c.Command.ID, c.Away.Home+1
	f.Patience = sloopPatience(c.regard(&c.Away))
	f.Mission = gs.order.mission
	f.Position, f.Route, f.Destination = gs.player.GetPos(), route, dest.GetID()
	task := "Survey to " + dest.GetName()
	if f.Mission == tradeMission || f.Mission == followMission {
		f.Good, f.Units = gs.order.good, units
		gs.dropLost()
		if gs.orderMeetsCustoms() {
			gs.ownFirst(f.Good, func() { gs.hold.Cargo.Remove(f.Good, f.Units) })
		} else {
			_, f.Stolen = gs.hold.Cargo.Unload(f.Good, f.Units)
		}
		gs.movedOut()
		gs.checkContrabandLot()
		task = fmt.Sprintf("%d %s to %s", f.Units, f.Good, dest.GetName())
	}
	if f.Mission == raidMission {
		f.RaidIssuer = gs.commission
		f.RaidSerial = gs.papers.Serial
		task = "Raid " + gs.papers.Enemy + " shipping en route to " + dest.GetName()
	} else if f.Mission == patrolMission {
		task = "Patrol to " + dest.GetName()
	} else if f.Mission == escortMission {
		task = "Escort flagship · Storm watch"
	} else if f.following() {
		task = fmt.Sprintf("Follow flagship · %d goods", f.Units)
	}
	cost := gs.company.sloopCostPerLeg()
	gs.hold.Gold -= cost
	gs.record(logEntry{Event: logEvent(c.Away.Name + " · " + task), Gold: -cost})
	gs.order.charting, gs.order.sent, gs.order.event = false, true, gs.order.age
}

func (f tradeSloop) target() string {
	if f.ReturnPort != "" {
		return f.ReturnPort
	}
	return f.Destination
}

func (f tradeSloop) waiting() bool {
	return len(f.Route) == 0 && (f.ReturnPort != "" || f.Delivered)
}

func (gs *GameState) recallSloop() {
	f := &gs.fleet
	if f.following() && len(f.Route) <= 1 {
		return
	}
	if gs.dockTown == nil || f.Destination == "" || f.ReturnPort != "" || (f.Delivered && f.Destination == gs.dockTown.GetID()) {
		return
	}
	cost := gs.company.sloopCostPerLeg()
	if reason := gs.purchaseReason(cost); reason != "" {
		gs.setNotice(reason)
		return
	}
	port := gs.dockTown
	route := gs.routeToPort(f.Position, port.GetID(), false, waterSteps)
	if route == nil {
		gs.setNotice("No clear passage · Try again when traffic moves")
		return
	}
	f.ReturnPort, f.Route, f.Progress = port.GetID(), route, 0
	f.Blocked = 0
	if len(route) == 0 {
		f.AtSea = false
	}
	gs.hold.Gold -= cost
	gs.setNotice("Recall sent · Meet " + gs.company.Away.Name + " at " + port.GetName())
	gs.record(logEntry{Event: logEvent("Recalled " + gs.company.Away.Name + " to " + port.GetName()), Gold: -cost})
}

func (gs *GameState) rejoinReason() string {
	if gs.sloopClaimed() {
		return "Buy back the sloop first."
	}
	return gs.transferReason()
}

func (gs *GameState) transferReason() string {
	f := gs.fleet
	if f.following() {
		if len(f.Route) > 1 || gs.dockTown == nil {
			return "Wait for the sloop to come alongside."
		}
	} else if !f.waiting() || gs.dockTown == nil || gs.dockTown.GetID() != f.target() {
		return "Meet the sloop at its berth."
	}
	if !f.Delivered && gs.hold.Cargo.Fits(f.Good) < f.Units {
		need := f.Units - gs.hold.Cargo.Fits(f.Good)
		if f.Good == economy.GoodTimber || f.Good == economy.GoodMedicine {
			return fmt.Sprintf("Only %d of her %d %s fit. Sell some cargo first.", f.Units-need, f.Units, f.Good)
		}
		if gs.home.Port == gs.dockTown.GetID() && sloopCapacity-gs.home.total() >= need {
			return fmt.Sprintf("Store %d goods ashore (S, O).", need)
		}
		return fmt.Sprintf("Free %d cargo spaces to unload.", need)
	}
	return ""
}

func (gs *GameState) collectSloop() {
	if gs.rejoinReason() != "" {
		return
	}
	f := gs.fleet
	if !f.Delivered && f.Units > 0 {
		gs.dropLost()
		gs.hold.Cargo.Load(f.Good, f.Units, f.Stolen)
		gs.fleet.Units = 0
		gs.tookAboard()
	}
	c := &gs.company
	c.join(c.Away)
	gs.refreshLetters()
	gs.record(logEntry{Event: logEvent(c.Away.Name + " rejoined the company")})
	gs.setNotice(c.Away.Name + " rejoined the company")
	gs.fleet = tradeSloop{Port: gs.dockTown.GetID(), Captain: c.Away.Home + 1}
	c.Away = officer{}
	c.SloopHands = 0
	gs.openFleet()
}

// Trading ships move before the sloop, so check their final positions.
func (gs *GameState) sloopBlocked(next common.Coordinates) bool {
	if gs.navy != nil && gs.navy.GetPos() == next {
		return true
	}
	if gs.pirateAt(next) {
		return true
	}
	if gs.hunter != nil && gs.hunter.GetPos() == next {
		return true
	}
	if gs.months.remaining == 0 && (gs.player.GetPos() == next || gs.cutter != nil && gs.cutter.GetPos() == next) {
		return true
	}
	ships := gs.npcs.GetList()
	for i := range ships {
		if ships[i].GetPos() == next {
			return true
		}
	}
	return false
}

// Let passing traffic clear first. Keep the old path if every berth is
// occupied and bound the cost of retrying a long crossing.
func (gs *GameState) clearSloopPassage() bool {
	f := &gs.fleet
	if !gs.sloopBlocked(f.Route[0]) {
		f.Blocked = 0
		return true
	}
	f.Blocked++
	if f.Blocked == 4 || f.Blocked == trafficWait {
		var route []common.Coordinates
		if f.following() {
			route = gs.followDetour()
		} else {
			route = gs.routeToPort(f.Position, f.target(), false, waterSteps)
		}
		if len(route) > 0 && !gs.sloopBlocked(route[0]) {
			f.Route = route
			f.Blocked = 0
			return true
		}
	}
	if f.Blocked == trafficWait {
		f.Blocked = 1
	}
	return false
}

// The sloop follows its own plotted sea passage using the same wind as the
// flagship. The live market prices each unit when it actually reaches port.
func (gs *GameState) fleetTick() {
	f := &gs.fleet
	if f.Destination == "" || f.waiting() {
		return
	}
	if f.following() && !gs.followWake() {
		return
	}
	if len(f.Route) > 0 {
		if !gs.clearSloopPassage() {
			return
		}
		next := f.Route[0]
		heading, _ := common.FacingFromDelta(next.X-f.Position.X, next.Y-f.Position.Y)
		sail := sailing.SailFull
		if gs.world.GetPositionType(next) == common.TerrainTypeShallowWater {
			sail = sailing.SailHalf
		}
		h := &gs.company.Away
		cfg := gs.sailingCfg
		cfg = h.Profile.HelmPerk.apply(cfg)
		cfg.HullSpeed *= 1 + float64(gs.company.helmBonus(h))/100
		if h.trade() == swift {
			cfg.HullSpeed *= 1 + swiftBonus/100.
		}
		f.Progress += cfg.EffectiveSpeed(heading, sail, gs.wind)
		if f.Progress < 1 {
			return
		}
		f.Progress--
		f.Position = next
		if f.Mission == raidMission {
			gs.raidMerchant()
		}
		if f.Mission == patrolMission && f.ReturnPort == "" {
			gs.sightTraders()
		}
		if f.Mission == surveyMission && f.ReturnPort == "" {
			f.Mapped += gs.surveyRadius(next, sightRadius)
		}
		f.Route = f.Route[1:]
		f.AtSea = len(f.Route) > 0
		if f.following() && len(f.Route) == 1 && !gs.player.MovedThisTick() && gs.adjacentDockTown() != nil {
			gs.interrupt(Stop{Reason: stopArrival, Text: "Sloop alongside · Rejoin at the shipwright (S, L, R)"})
		}
		if len(f.Route) > 0 {
			return
		}
		f.Progress = 0
		if f.ReturnPort != "" {
			port := gs.towns.GetByID(f.ReturnPort)
			gs.record(logEntry{Event: logEvent(gs.company.Away.Name + " returned by sloop"), PortID: f.ReturnPort})
			if gs.sloopClaimed() {
				gs.interrupt(Stop{Reason: stopArrival, Text: "Buy back the sloop at " + port.GetName() + " (S, L, B)"})
				return
			}
			gs.interrupt(Stop{Reason: stopArrival, Text: "Sloop back · Meet " + gs.company.Away.Name + " at " + port.GetName()})
			return
		}
	}
	dest := gs.towns.GetByID(f.Destination)
	if gs.portClosed(dest) {
		return
	}
	f.Delivered = true
	if f.Mission == patrolMission {
		gs.filePatrol()
		return
	}
	if f.Mission == surveyMission {
		reward := ""
		if f.Mapped > 0 {
			gs.teach(&gs.company.Away)
			reward = " · +1 XP"
		}
		msg := fmt.Sprintf("%s · %d new squares at %s%s", gs.company.Away.Name, f.Mapped, dest.GetName(), reward)
		gs.record(logEntry{Event: logEvent(msg), PortID: f.Destination})
		gs.interrupt(Stop{Reason: stopArrival, Text: msg})
		return
	}
	if f.Mission == raidMission && f.Units == 0 {
		msg := "Raid ended · No prize at " + dest.GetName()
		gs.record(logEntry{Event: logEvent(msg), PortID: f.Destination})
		gs.interrupt(Stop{Reason: stopArrival, Text: msg})
		return
	}
	gross := sloopSale(dest.Market(), gs.economyCfg, f.Good, f.Units)
	gs.landImports(f.Destination, f.Units)
	paid := gs.creditSale(gross)
	f.Proceeds = paid
	gs.teach(&gs.company.Away)
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("Sloop · %d %s sold · %dg expenses", f.Units, f.Good, gs.company.sloopCostPerLeg())), PortID: f.Destination, Gold: paid})
	gs.interrupt(Stop{Reason: stopArrival, Text: fmt.Sprintf("Sloop +%dg · Collect %s at %s", paid, gs.company.Away.Name, dest.GetName())})
}

func sloopSale(m *economy.TownMarket, cfg economy.Config, g economy.Good, n int) int {
	hold := economy.NewCargoHold(n)
	hold.Set(g, n)
	gold := 0
	economy.SellToTown(m, &hold, &gold, cfg, g, n)
	return gold
}

func (gs *GameState) validFleet() bool {
	f, h := gs.fleet, gs.company.Away
	if f.Mission != raidMission && (f.RaidIssuer != "" || f.RaidShip != "" || f.RaidSerial != 0) {
		return false
	}
	if f.Mission != patrolMission && f.Sightings != (patrolReport{}) {
		return false
	}
	if f.Captain < 0 || f.Captain > gs.company.lastHero()+1 || f.Captain != 0 && f.Port == "" {
		return false
	}
	if f.Blocked < 0 || f.Blocked >= trafficWait || (len(f.Route) == 0 && (f.AtSea || f.Blocked != 0)) || (f.AtSea && gs.sloopBlocked(f.Position)) {
		return false
	}
	if f.Port != "" && gs.towns.GetByID(f.Port) == nil {
		return false
	}
	if f.Stolen < 0 || f.Stolen > max(0, f.Units) {
		return false
	}
	if f.Destination == "" {
		return f.MissedPay == 0 && f.Patience == 0 && f.Mission == tradeMission && f.Mapped == 0 && f.OrderedBy == 0 && f.ReturnPort == "" && h == (officer{}) && len(f.Route) == 0 && f.Position == (common.Coordinates{}) && f.Progress == 0 && !f.Delivered && f.Units == 0 && f.Stolen == 0 && f.Proceeds == 0 && f.Good == 0
	}
	if !gs.company.knownCaptain(f.OrderedBy) {
		return false
	}
	if f.MissedPay < 0 || f.MissedPay > gs.clock.CurrentTick()/(2*economy.TicksPerMonth) || gs.missesLeft() < 0 {
		return false
	}
	if gs.sloopClaimed() {
		if f.ReturnPort != f.Port {
			return false
		}
	} else if f.MissedPay > 0 && gs.stores.Arrears == 0 {
		return false
	}
	dest := gs.towns.GetByID(f.Destination)
	if f.Port == "" || dest == nil || (f.Destination == f.Port) != f.Mission.convoy() || h.Name == "" || h.Profile.TreatBy != 0 || !h.Profile.valid() {
		return false
	}
	switch f.Mission {
	case raidMission:
		if !gs.validRaid() {
			return false
		}
	case patrolMission:
		if f.Mapped != 0 || f.Good != 0 || f.Units != 0 || !gs.validPatrol() {
			return false
		}
	case escortMission:
		if f.Mapped != 0 || f.Delivered || f.Units != 0 || f.Good != 0 {
			return false
		}
	case followMission:
		if f.Mapped != 0 || f.Delivered || !slices.Contains(economy.AllGoods, f.Good) || f.Units < 0 || f.Units > (economy.Manifest{}).Fits(f.Good, h.sloopSpace()) {
			return false
		}
	case tradeMission:
		if f.Mapped != 0 || !slices.Contains(economy.AllGoods, f.Good) || f.Units < 1 || f.Units > (economy.Manifest{}).Fits(f.Good, h.sloopSpace()) {
			return false
		}
	case surveyMission:
		if f.Mapped < 0 || f.Good != 0 || f.Units != 0 || f.Proceeds != 0 || f.Delivered && f.Mapped > 0 && h.XP == 0 {
			return false
		}
	default:
		return false
	}
	if math.IsNaN(f.Progress) || f.Progress < 0 || f.Progress >= 1 {
		return false
	}
	if f.Proceeds < 0 || (!f.Delivered && f.Proceeds != 0) || (len(f.Route) == 0 && f.Progress != 0) {
		return false
	}
	if f.Delivered && f.ReturnPort == "" && len(f.Route) > 0 {
		return false
	}
	pos := f.Position
	if !common.Inbounds(pos) || !gs.world.IsPassableByBoat(pos) {
		return false
	}
	for _, next := range f.Route {
		if !common.Inbounds(next) || !common.IsPositionAdjacent(pos, next) || !gs.world.IsPassableByBoat(next) {
			return false
		}
		pos = next
	}
	if f.following() {
		return pos == gs.player.GetPos() && (f.AtSea || gs.towns.AdjacentTown(f.Position, gs.world) == gs.towns.GetByID(f.Port))
	}
	target := gs.towns.GetByID(f.target())
	return target != nil && gs.towns.AdjacentTown(pos, gs.world) == target
}

func (c *shipCompany) aboardHands() int     { return c.Hands - c.SloopHands - c.prizeHands }
func (c *shipCompany) sloopCostPerLeg() int { return legCost(c.SloopHands, &c.Away) }
