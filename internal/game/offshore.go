package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

// A crossing exists only while a boat is away. Hands and cargo belong
// to the actual ship throughout the trip.
type shoreRun struct {
	Boat      string
	Buy       bool
	Load      economy.Manifest
	Homeward  []common.Coordinates
	Returning bool
	Handling  int `json:",omitempty"` // Ticks spent moving cargo by hand at a landing.
	Traded    int
	Gold      int
}

type boatOrder struct {
	Route     []common.Coordinates // The sea is paused while orders are given.
	Haven     string               // A reachable deepwater quay if no boat can go ashore.
	Boat      string
	Good      economy.Good
	Units     int
	Buy       bool
	Mix       bool
	Other     economy.Manifest // The rest of the order while adjusting one good.
	Confirmed economy.Manifest // The exact load offered for a military pledge.
}

func (r *shoreRun) clone() *shoreRun {
	if r == nil {
		return nil
	}
	copy := *r
	copy.Homeward = slices.Clone(r.Homeward)
	return &copy
}

// A crossing starts with an empty manifest. The gunner’s open crate
// still travels with the hull, even when only one round remains.
func (p *prizeShip) boatSpace() int { return p.hold() - p.Vessel.AmmoSpace() }

func (gs *GameState) boatAway() bool { return gs.crossing != nil }

func (gs *GameState) validRun() bool {
	r := gs.crossing
	if r == nil {
		return true
	}
	p := gs.prizeByID(r.Boat)
	if !gs.needsChannel() || p == nil || p.Order != toPort || p.Sale.Units > 0 || deepDraught(p.Vessel.Hull) ||
		gs.anchorages()[gs.player.GetPos()] != gs.towns.GetByID(p.Port) {
		return false
	}
	if slices.Min(r.Load[:]) < 0 || slices.Max(r.Load[:]) > p.boatSpace() || r.Load.Used() > p.boatSpace() || r.Load.Total() == 0 ||
		r.Traded < 0 || r.Traded > r.Load.Total() || len(p.Route) == 0 && r.Handling == 0 ||
		p.Stolen != (economy.Manifest{}) || p.Parcel.Space() != 0 || !r.Returning && (r.Traded != 0 || r.Gold != 0) {
		return false
	}
	if r.Buy {
		if r.Gold > 0 || r.Traded != p.goods() {
			return false
		}
		for i, n := range p.Cargo {
			if n > r.Load[i] {
				return false
			}
		}
	} else if r.Gold < 0 || !(r.Traded == 0 && p.Cargo == r.Load || r.Traded == r.Load.Total() && p.goods() == 0) {
		return false
	}
	if r.Handling < 0 || r.Handling > handlingTicks(r.Traded) ||
		r.Handling > 0 && (!r.Returning || gs.towns.AdjacentTown(p.Position, gs.world) != gs.towns.GetByID(p.Port)) {
		return false
	}
	end := p.Position
	if len(p.Route) > 0 {
		end = p.Route[len(p.Route)-1]
	}
	if !r.Returning {
		if len(r.Homeward) == 0 || gs.towns.AdjacentTown(end, gs.world) != gs.towns.GetByID(p.Port) {
			return false
		}
		for _, step := range r.Homeward {
			if !gs.world.InOcean(step) || !common.IsPositionAdjacent(step, end) {
				return false
			}
			end = step
		}
	} else if len(r.Homeward) != 0 {
		return false
	}
	return common.IsPositionAdjacent(end, gs.player.GetPos())
}

func (gs *GameState) boats() []*prizeShip {
	var list []*prizeShip
	for _, p := range gs.prizes {
		if p.Order == withYou && !deepDraught(p.Vessel.Hull) && p.goods() == 0 && common.IsPositionAdjacent(p.Position, gs.player.GetPos()) {
			list = append(list, p)
		}
	}
	return list
}

func (gs *GameState) openOffshore() bool {
	port := gs.offshorePort()
	if port == nil {
		return false
	}
	if gs.portClosed(port) {
		gs.offerDiversion(port.GetID())
		return false
	}
	// A paused arrival stays visible on returning to sea. Its resume
	// prompt does not belong over a fresh order at the anchorage.
	if gs.notice.text == gs.heldNotice && gs.heldNotice != "" {
		gs.notice = notice{}
	}
	gs.takeHelm()
	gs.clearCourse()
	gs.player.SetSail(sailing.SailFurled)
	gs.orderBoat = boatOrder{Good: port.Industry().Demand, Units: 1}
	if boats := gs.boats(); len(boats) > 0 {
		gs.chooseBoat(boats[0])
		if gs.boatLimit() == 0 {
			gs.orderBoat.Buy = true
			gs.orderBoat.Good = port.Industry().Product
		}
		gs.adjustLoad(town.SupplyLot - 1)
	} else {
		gs.orderBoat.Haven, _ = gs.nearestYard(gs.flagship.Hull, gs.player.GetPos())
	}
	ViewType = world.ViewTypeOffshore
	return true
}

func (o boatOrder) load() economy.Manifest {
	m := o.Other
	m[o.Good] = o.Units
	return m
}

// An empty port ID quotes on a market copy without charging the captain. The
// flagship has to fit the return cargo alongside what stayed aboard.
func (gs *GameState) buyBoatLoad(m *economy.TownMarket, want economy.Manifest, portID string) (economy.Manifest, int) {
	source := m
	if portID == "" {
		quote := *m
		m = &quote
	}
	budget := gs.spendableGold()
	hold, gold := gs.hold.Cargo, budget
	var bought economy.Manifest
	for i, n := range want {
		if n > 0 {
			before := gold
			g := economy.Good(i)
			bought[i] = economy.BuyFromTown(m, &hold, &gold, gs.economyCfg, g, min(n, gs.stockForSale(source, g)))
			if portID != "" && bought[i] > 0 {
				// The fort counts purchases back out of mixed loads, just as at the quay.
				gs.hold.Gold -= before - gold
				gs.record(logEntry{Event: boughtCargo, PortID: portID, Good: g, Quantity: bought[i], Gold: gold - before})
			}
		}
	}
	return bought, budget - gold
}

func (gs *GameState) chooseBoat(p *prizeShip) {
	gs.orderBoat.Boat = p.ID
	gs.orderBoat.Route = gs.routeToPort(p.Position, gs.offshorePort().GetID(), false, waterSteps)
}

func (gs *GameState) boatLimit() int {
	o := gs.orderBoat
	p := gs.prizeByID(o.Boat)
	if p == nil {
		return 0
	}
	room := o.Other.Fits(o.Good, p.boatSpace())
	if o.Buy {
		m := gs.offshorePort().Market()
		market, hold := *m, gs.hold.Cargo
		budget := gs.spendableGold()
		for i, n := range o.Other {
			g := economy.Good(i)
			if n > 0 && (gs.stockForSale(m, g) < n || economy.BuyFromTown(&market, &hold, &budget, gs.economyCfg, g, n) != n) {
				return 0
			}
		}
		return economy.BuyFromTown(&market, &hold, &budget, gs.economyCfg, o.Good, min(room, gs.stockForSale(m, o.Good)))
	}
	for i, n := range o.Other {
		g := economy.Good(i)
		if n > 0 && (gs.hold.Cargo.Stolen(g) > 0 || gs.hold.Cargo.Amount(g) < n) {
			return 0
		}
	}
	if gs.hold.Cargo.Stolen(o.Good) > 0 {
		return 0
	}
	limit, _ := gs.deliveryLimit(gs.offshorePort().Market(), o.Good, min(room, gs.hold.Cargo.Amount(o.Good)))
	return limit
}

func (gs *GameState) adjustLoad(n int) {
	o := &gs.orderBoat
	if n < 0 && o.Units == 1 && o.Mix {
		// Drop just this stack and move the cursor to a remaining one.
		for i, qty := range o.Other {
			if qty > 0 {
				o.Good, o.Units, o.Other[i] = economy.Good(i), qty, 0
				return
			}
		}
	}
	o.Units = max(1, min(o.Units+n, gs.boatLimit()))
}

func loadName(load economy.Manifest) string {
	for i, n := range load {
		if n > 0 && n == load.Total() {
			return fmt.Sprintf("%d %s", n, economy.Good(i))
		}
	}
	return fmt.Sprintf("%d items", load.Total())
}

func describeLoad(load economy.Manifest) string {
	var goods []string
	for i, n := range load {
		if n == 0 {
			continue
		}
		g := economy.Good(i)
		unit := tradeUnit(g)
		if n != 1 {
			unit += "s"
		}
		goods = append(goods, fmt.Sprintf("%d %s of %s", n, unit, g))
	}
	switch len(goods) {
	case 1:
		return goods[0]
	case 2:
		return goods[0] + " and " + goods[1]
	default:
		return fmt.Sprintf("%d items across %d kinds of cargo", load.Total(), len(goods))
	}
}

func (gs *GameState) boatPledge(port *town.Town) bool {
	o := gs.orderBoat
	return !o.Buy && o.load()[economy.GoodPowder] > 0 && gs.siegeDelivery(port.Market(), economy.GoodPowder) && gs.siege.Assault.Side == ""
}

func (gs *GameState) launchBoat() {
	if ViewType != world.ViewTypeOffshore {
		return
	}
	o := gs.orderBoat
	p, port := gs.prizeByID(o.Boat), gs.offshorePort()
	if port == nil || gs.portClosed(port) || !slices.Contains(gs.boats(), p) || o.Units < 1 || o.Units > gs.boatLimit() {
		return
	}
	route := o.Route
	if route == nil {
		gs.setNotice("There is no clear passage. Give the other ships room.")
		ViewType = world.ViewTypeMainMap
		return
	}
	if gs.boatPledge(port) && o.Confirmed != o.load() {
		gs.orderBoat.Confirmed = o.load()
		return
	}
	var back []common.Coordinates
	if len(route) > 0 {
		back = append([]common.Coordinates{p.Position}, route[:len(route)-1]...)
	}
	slices.Reverse(back)
	if !o.Buy {
		for i, n := range o.load() {
			p.Cargo[i] = gs.hold.Cargo.Remove(economy.Good(i), n)
		}
		gs.checkCargoPlan()
	}
	p.Order, p.Port, p.Route, p.Waited, p.Progress = toPort, port.GetID(), route, 0, 0
	gs.crossing = &shoreRun{Boat: o.Boat, Buy: o.Buy, Load: o.load(), Homeward: back}
	gs.paused = false
	gs.notice = notice{}
	ViewType = world.ViewTypeMainMap
	// A consort can already be alongside both the captain and the town.
	if len(route) == 0 {
		gs.finishLeg(p)
	}
}

// A landing with no working cargo quay moves five crates by hand
// in a quarter day. Market prices are still settled at landfall.
func handlingTicks(crates int) int {
	return (crates + town.SupplyLot - 1) / town.SupplyLot * (economy.TicksPerDay / 4)
}

// Use the price, stock, relations and wage reserve at landfall. A closed
// port sends the ship home with her original load.
func (gs *GameState) finishLeg(p *prizeShip) {
	r := gs.crossing
	port := gs.towns.GetByID(p.Port)
	if r.Returning {
		gs.unloadBoat(p)
		return
	}
	// A relief ship or a broadside can fill the magazine while we are
	// crossing. Bring the whole order back if the fort can no longer take it.
	powder := p.Cargo[economy.GoodPowder]
	accepted, _ := gs.deliveryLimit(port.Market(), economy.GoodPowder, powder)
	if !gs.portClosed(port) && accepted == powder {
		if r.Buy {
			var cost int
			p.Cargo, cost = gs.buyBoatLoad(port.Market(), r.Load, p.Port)
			r.Traded, r.Gold = p.Cargo.Total(), -cost
			gs.siegeTrade(p.Port, economy.GoodPowder, -p.Cargo[economy.GoodPowder])
		} else {
			r.Traded = p.goods()
			defer gs.recognizeAmbition(gs.careerProgress())
			for i, n := range p.Cargo {
				if n > 0 {
					good := economy.Good(i)
					gross := sloopSale(port.Market(), gs.economyCfg, good, n)
					// Boats may only carry lawful cargo to the counter.
					gs.siegeTrade(p.Port, good, n)
					r.Gold += gs.completeSale(p.Port, good, n, gross)
				}
			}
			p.Cargo = economy.Manifest{}
		}
	}
	if r.Traded == 0 {
		gs.record(logEntry{Event: logEvent(p.Name + " couldn’t trade at " + port.GetName() + "."), PortID: p.Port})
	}
	p.Route, r.Homeward, r.Returning = r.Homeward, nil, true
	if port.Harbour.Quay != town.Developed {
		r.Handling = handlingTicks(r.Traded)
	}
	if len(p.Route) == 0 && r.Handling == 0 {
		gs.unloadBoat(p)
	}
}

func (gs *GameState) unloadBoat(p *prizeShip) {
	r := gs.crossing
	msg := fmt.Sprintf("The %s returned without trading.", p.Name)
	if r.Traded > 0 {
		verb, goods := "sold", r.Load
		if r.Buy {
			verb, goods = "bought", p.Cargo
		}
		msg = fmt.Sprintf("%s returned. She %s %s for %d gold.", p.Name, verb, describeLoad(goods), max(r.Gold, -r.Gold))
	}
	p.Order, p.Port, p.Route, p.Progress, p.Waited = withYou, "", nil, 0, 0
	gs.crossing = nil
	gs.takeGoods(p)
	if p.goods() > 0 {
		msg += " Some cargo remains aboard."
	}
	gs.interrupt(Stop{Reason: stopArrival, Level: stopPause, Text: msg})
	gs.refreshActionBar()
}
