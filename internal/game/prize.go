package game

import (
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/dock"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
)

// prizeShip is a ship you took. Her hands come off your own deck and stay on
// your payroll. Any number can sail under you, as long as each has a hand.
type prizeShip struct {
	ID, Name string
	Vessel   ship.Ship
	Capstan  bool `json:",omitempty"`
	Cargo    economy.Manifest
	Parcel   economy.Parcel   `json:",omitzero"`
	Stolen   economy.Manifest `json:",omitzero"`
	Hands    int
	Order    prizeOrder
	Sale     prizeSale `json:",omitzero"`
	Port     string    // Where she is bound, or lies.
	Position common.Coordinates
	Heading  common.Facing
	Route    []common.Coordinates `json:",omitempty"`
	Progress float64
	Waited   int // Ticks spent behind another ship.
	Bill     int // What the yard is owed for mending her.
}

type prizeOrder uint8

const (
	withYou   prizeOrder = iota // Sails in your wake.
	toPort                      // Alone, for the chosen or nearest open port.
	berthed                     // Waits at the quay.
	lastOrder = berthed
)

const (
	leastCrew   = .5 // One hand can bring any ship home, slowly. Every other hand helps.
	patchedUp   = .75
	prizeWait   = 6   // Then she slips by whoever is in her way.
	sloopValue  = 80  // The yard has no list price for a sloop.
	saleShare   = .65 // What a yard pays for a ship it didn't build.
	formerNames = "Marigold,Swallow,Good Intent,Black Heron,Providence,Kestrel,Saint Agnes,Hopewell,Nightjar,Fair Rosamund,Tern,Constant Anne,Dolphin,Wild Rose,Mermaid,Sparrowhawk,Lady Grace,Petrel,Unicorn,Fortune,Golden Hind,Curlew,Patience,Red Fox"
)

func (p *prizeShip) atSea() bool { return p.Order != berthed }

func (p *prizeShip) hold() int { return p.Vessel.Specs().Hold + p.Vessel.Fittings.Special.Space() }

// plainHold is what your hull carries before any fitting. The configured
// capacity is a sloop's.
func (gs *GameState) plainHold() int {
	return gs.economyCfg.CargoCapacity + gs.flagship.Specs().Hold - ship.Sloop.Specs().Hold
}

// stowHold fits your own hold and berths to the ship you command. Goods
// already aboard stay.
func (gs *GameState) stowHold() {
	gs.company.hull = gs.flagship.Hull
	gs.hold.Cargo.OpenCrate = gs.flagship.OpenRounds > 0
	gs.hold.Cargo.SetCapacity(gs.plainHold() + gs.flagship.Fittings.Special.Space())
}

func (p *prizeShip) goods() int { return p.Cargo.Total() + p.Parcel.Space() }

func hullBerths(h ship.HullID, capstan bool) int {
	n := h.Specs().FullHands
	if capstan {
		n = n * 3 / 5
	}
	return n
}

func hullWatch(h ship.HullID, capstan bool) int {
	n := h.Specs().MinimumHands
	if capstan {
		n = n * 3 / 4
	}
	return n
}

func (p *prizeShip) berths() int { return hullBerths(p.Vessel.Hull, p.Capstan) }
func (p *prizeShip) watch() int  { return hullWatch(p.Vessel.Hull, p.Capstan) }

func (p *prizeShip) crewShare() float64 {
	return leastCrew + (1-leastCrew)*min(1, float64(p.Hands)/float64(p.watch()))
}

// share is her speed against the same ship whole and fully crewed. Her hands
// patch what they can on the way, so damage only costs so much.
func (p *prizeShip) share() float64 {
	return p.crewShare() * max(patchedUp, float64(100-p.Vessel.Slowed())/100)
}

func (gs *GameState) prizeSpeed(p *prizeShip) float64 {
	whole := p.Vessel
	whole.H, whole.S = 100, 100
	speed := whole.BaseSpeed(gs.sailingCfg.HullSpeed, gs.economyCfg.SailUpgradeHullBonus) * gs.prizePace(p)
	if p.Cargo.Used()+p.Parcel.Space()+p.Vessel.AmmoSpace() > p.Vessel.Specs().Hold { // Only racks can carry this much.
		speed *= ship.RackedSpeed
	}
	return speed
}

func (gs *GameState) prizeByID(id string) *prizeShip {
	for _, p := range gs.prizes {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// countPrizeHands tells the company who is away. Only the rest can work
// or fight aboard your own ship. Everyone still eats and draws pay.
func (gs *GameState) countPrizeHands() {
	gs.company.prizeHands = 0
	for _, p := range gs.prizes {
		gs.company.prizeHands += p.Hands
	}
}

// slowestInCompany is the consort holding you back, or nil.
func (gs *GameState) slowestInCompany(own float64) *prizeShip {
	var slowest *prizeShip
	for _, p := range gs.prizes {
		if v := gs.prizeSpeed(p); p.Order == withYou && v < own {
			slowest, own = p, v
		}
	}
	return slowest
}

// takeReason is what stops you putting hands aboard a beaten ship. Her size
// never does.
func (gs *GameState) takeReason() string {
	ready := gs.company.readyHands()
	if gs.scene.Kind == victoryScene && len(gs.scene.Crew) > 0 {
		if f := gs.plannedHolds(); len(f) > 0 {
			ready = f[0].fit
		} else {
			ready = 0
		}
	}
	if ready < 2 {
		return "You need two fit hands: one for her and one for your own ship"
	}
	return ""
}

func (gs *GameState) takeTrader(foe *npc.Npc) *prizeShip {
	if gs.takeReason() != "" || foe == nil || gs.npcs.GetByID(foe.GetID()) != foe || foe.Response() != npc.Yielded {
		return nil
	}
	// Taking the hull also takes everything left aboard after the split.
	tookPowder := foe.Manifest()[economy.GoodPowder] > 0
	if gs.scene.TakeHull && !gs.moveCargo(foe) {
		return nil
	}
	p := &prizeShip{ID: foe.GetID(), Vessel: foe.Condition(), Position: foe.GetPos(), Heading: foe.GetFacing()}
	p.Cargo, p.Parcel = foe.Manifest(), foe.Parcel()
	if !gs.lawfulPrize(foe) {
		p.Stolen = p.Cargo
		if p.Parcel.Space() > 0 {
			p.Parcel.Stolen = true
		}
	}
	gs.confirmPrize(foe, tookPowder)
	gs.rememberSeizure(foe)
	if gs.bountyTarget(p.ID) {
		gs.bounty.Won = true
	}
	if f := gs.company.Former; f.Ship == p.ID {
		// They wait a year for another ship. Nobody can sign them on meanwhile.
		f.Ship, f.Bound, f.Took, f.Due = "", "", 0, gs.clock.CurrentTick()+ashoreTime
		f.Met = true // Taking their ship was the reunion.
		gs.company.Former = f
		gs.record(logEntry{Event: logEvent(f.Hero.Name + " left in the longboat")})
	}
	name := foe.GetName()
	gs.loseTrader(foe)
	return gs.manPrize(p, name)
}

// takePirate wins the ship and whatever she had already stolen. Nobody can say
// whose that was, so it counts as yours. Her people
// are gone, so nobody asks first. She can be cut loose like any other.
func (gs *GameState) takePirate(foe *npc.Npc, loot economy.Manifest) {
	if gs.takeReason() != "" {
		return
	}
	p := &prizeShip{ID: foe.GetID(), Vessel: foe.Condition(), Heading: foe.GetFacing(), Cargo: loot}
	gs.manPrize(p, foe.GetName())
	gs.ships.boarding = p.ID
}

// manPrize sends a first crew across. Your own sails come first. Whatever the
// player then changes, she is never left without a hand at sea.
func (gs *GameState) manPrize(p *prizeShip, from string) *prizeShip {
	p.Name = gs.newShipName(p.ID)
	c := &gs.company
	ready := c.readyHands()
	p.Hands = max(1, min(p.watch(), ready-1, ready-c.fullWatch()))
	gs.prizes = append(gs.prizes, p)
	gs.countPrizeHands()
	p.Position = gs.waterNear(gs.player.GetPos(), p.ID)
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("Took a %s from %s · Named her the %s", strings.ToLower(p.Vessel.Specs().Name), from, p.Name))})
	if p.Vessel.Repairs() > 0 {
		gs.sendToPort(p)
	}
	return p
}

func (gs *GameState) newShipName(id string) string {
	names := strings.Split(formerNames, ",")
	h := fnv.New32a()
	h.Write([]byte(id))
	start := int(h.Sum32() % uint32(len(names)))
	for i := range names {
		name := names[(start+i)%len(names)]
		if name != gs.flagName && !slices.ContainsFunc(gs.prizes, func(p *prizeShip) bool { return p.Name == name }) {
			return name
		}
	}
	return names[start]
}

// waterNear is the closest free water to a place, never the place itself.
func (gs *GameState) waterNear(at common.Coordinates, id string) common.Coordinates {
	taken := gs.buildOccupancy()
	deep := id == gs.player.GetID() && gs.needsChannel()
	if ship := gs.prizeByID(id); ship != nil {
		deep = deepDraught(ship.Vessel.Hull)
	}
	best, near := at, math.Inf(1)
	for y := at.Y - 4; y <= at.Y+4; y++ {
		for x := at.X - 4; x <= at.X+4; x++ {
			p := common.Coordinates{X: x, Y: y}
			d := math.Hypot(float64(x-at.X), float64(y-at.Y))
			if d > 0 && d < near && (!deep || gs.world.DeepApproach(p)) && common.Inbounds(p) && gs.world.IsPassableByBoat(p) && gs.world.InOcean(p) && !taken.IsOccupied(p, id) {
				best, near = p, d
			}
		}
	}
	return best
}

// alongside is close enough to row between the ships.
func (gs *GameState) alongside(p *prizeShip) bool {
	if gs.boatAway() && gs.crossing.Boat == p.ID {
		return false
	}
	if p.Order == berthed {
		port := gs.adjacentDockTown()
		return port != nil && port.GetID() == p.Port
	}
	at := gs.player.GetPos()
	return p.Order == withYou || p.Position == at || common.IsPositionAdjacent(p.Position, at)
}

func (gs *GameState) waitingForPrize(p *prizeShip) bool {
	return p.Order == toPort && len(p.Route) > 0 && !gs.boatAway() && gs.adjacentDockTown() == gs.towns.GetByID(p.meetAt())
}

func (gs *GameState) alongsideReason(p *prizeShip) string {
	switch {
	case gs.alongside(p):
		return ""
	case gs.boatAway() && gs.crossing.Boat == p.ID:
		if gs.crossing.Returning {
			return "She is on her way back."
		}
		return "She is trading at " + gs.towns.GetByID(p.Port).GetName() + "."
	case p.Order != withYou && !canBerth(gs.flagship.Hull, gs.towns.GetByID(p.Port)):
		return "We can’t reach the quay at " + gs.towns.GetByID(p.Port).GetName() + " in this ship."
	case p.Order == berthed:
		return "She lies at " + gs.towns.GetByID(p.Port).GetName() + ". Meet her there."
	}
	if p.Sale.Units > 0 {
		return p.Name + " is bound for " + gs.towns.GetByID(p.Port).GetName() + ". Her captain can sell without you."
	}
	if gs.waitingForPrize(p) {
		return "She’s still at sea. Wait until she docks to send anyone across."
	}
	return "She is sailing for " + gs.towns.GetByID(p.Port).GetName() + ". Meet her there."
}

// moveHands rows hands between the ships. A positive count goes to her.
func (gs *GameState) moveHandsReason(p *prizeShip, n int) string {
	c := &gs.company
	if reason := gs.alongsideReason(p); reason != "" {
		return reason
	}
	switch {
	case n > 0 && c.readyHands()-n < 1:
		return "Your own ship needs at least one fit hand."
	case n > 0 && p.Hands+n > p.berths():
		return fmt.Sprintf("She has berths for %d.", p.berths())
	case n < 0 && p.Order == berthed && p.Hands+n < 0:
		return "Nobody is aboard her."
	case n < 0 && p.Order != berthed && p.Hands+n < 1:
		return "She needs at least one hand to sail."
	case n < 0 && c.aboardHands()-n > c.berths():
		return fmt.Sprintf("Your ship has berths for %d.", c.berths())
	}
	return ""
}

func (gs *GameState) moveHands(p *prizeShip, n int) bool {
	if gs.moveHandsReason(p, n) != "" {
		return false
	}
	p.Hands += n
	gs.countPrizeHands()
	return true
}

// As on the trading sloop, let temporary traffic clear en route if it
// blocks every passage to the quay.
func (gs *GameState) prizeRoute(hull ship.HullID, start common.Coordinates, port string) []common.Coordinates {
	metric, free := waterSteps, unreservedSteps
	if deepDraught(hull) {
		metric, free = channelSteps, clearChannelSteps
	}
	if route := gs.routeToPort(start, port, false, metric); route != nil {
		return route
	}
	return gs.routeToPort(start, port, false, free)
}

// nearestYard is the closest port by sea that will let her in, and the way.
func (gs *GameState) nearestYard(hull ship.HullID, at common.Coordinates) (string, []common.Coordinates) {
	if here := gs.towns.AdjacentTown(at, gs.world); here != nil && canBerth(hull, here) && !gs.portClosed(here) {
		return here.GetID(), nil
	}
	for _, r := range dock.ReachablePorts(at, gs.world, gs.towns, "", len(gs.towns.GetTowns())) {
		if r.Port == nil || !canBerth(hull, r.Port) || gs.portClosed(r.Port) {
			continue
		}
		if route := gs.prizeRoute(hull, at, r.Port.GetID()); len(route) > 0 {
			return r.Port.GetID(), route
		}
	}
	return "", nil
}

func (gs *GameState) sendReason(p *prizeShip) string {
	if reason := gs.alongsideReason(p); reason != "" {
		return reason
	}
	if here := gs.adjacentDockTown(); here != nil && canBerth(p.Vessel.Hull, here) {
		if gs.portClosed(here) {
			return here.GetName() + " is closed to you."
		}
		return ""
	}
	if p.Order != toPort {
		if port, _ := gs.nearestYard(p.Vessel.Hull, p.Position); port == "" {
			return "No port she can reach will let her in."
		}
	}
	return ""
}

func (gs *GameState) sendToPort(p *prizeShip) {
	if gs.sendReason(p) != "" {
		return
	}
	if here := gs.adjacentDockTown(); here != nil && canBerth(p.Vessel.Hull, here) {
		p.Sale = prizeSale{}
		p.Order, p.Port, p.Route, p.Progress, p.Waited = berthed, here.GetID(), nil, 0, 0
		return
	}
	port, route := gs.nearestYard(p.Vessel.Hull, p.Position)
	if port == "" {
		gs.ships.said = "No port she can reach will let her in."
		return
	}
	p.Sale = prizeSale{}
	p.Order, p.Port, p.Route, p.Progress, p.Waited = toPort, port, route, 0, 0
	if len(route) == 0 {
		p.Order, p.Route = berthed, nil
	}
}

const alreadyDispatched = "She is already sailing there."

func (gs *GameState) prizeDispatchReason(p *prizeShip) string {
	if reason := gs.followReason(p); reason != "" {
		return reason
	}
	port := gs.markedPort()
	switch {
	case port == nil:
		return "Mark a port on the chart first."
	case gs.portClosed(port):
		return port.GetName() + " is closed to you."
	case !canBerth(p.Vessel.Hull, port):
		return p.Name + " needs a working deepwater quay. Choose another port."
	case port == gs.adjacentDockTown():
		return "You are already there. Press P to leave her here."
	case p.Order == toPort && p.Port == port.GetID():
		return alreadyDispatched
	}
	return ""
}

// Plan from the same patch of free water for the preview and the order.
func (gs *GameState) dispatchPlan(p *prizeShip) prizeShip {
	plan := *p
	plan.Sale = prizeSale{}
	if p.Order == berthed {
		// A moored ship's last position can be well back along the line.
		plan.Position = gs.waterNear(gs.player.GetPos(), p.ID)
	}
	plan.Port = gs.markedPort().GetID()
	plan.Route = gs.prizeRoute(p.Vessel.Hull, plan.Position, plan.Port)
	plan.Order, plan.Progress, plan.Waited = toPort, 0, 0
	return plan
}

// Keep the chart mark independent of the order. The captain can sail
// elsewhere as soon as the prize has her own copy of the passage.
func (gs *GameState) dispatchPrize(p *prizeShip) {
	gs.sendMarked(p, prizeSale{})
}

func (gs *GameState) sendMarked(p *prizeShip, lot prizeSale) {
	// Adding a sale to a delivery leaves the passage and sailing progress intact.
	reason := gs.prizeDispatchReason(p)
	if reason == "" {
		plan := gs.dispatchPlan(p)
		if plan.Route == nil {
			gs.ships.said = "She cannot reach " + gs.markedPort().GetName() + " from here."
			return
		}
		*p = plan
	} else if reason != alreadyDispatched || lot.Units == 0 || p.Sale.Units > 0 {
		gs.ships.said = reason
		return
	}
	gs.recordDispatch(p, lot)
}

func (gs *GameState) recordDispatch(p *prizeShip, lot prizeSale) {
	p.Sale = lot
	msg := "Sent " + p.Name + " to " + gs.towns.GetByID(p.Port).GetName()
	if lot.Units > 0 {
		msg = gs.saleOrderText(p)
	}
	gs.record(logEntry{Event: logEvent(msg), Destination: p.Port})
}

func (gs *GameState) followReason(p *prizeShip) string {
	switch {
	case gs.alongsideReason(p) != "":
		return gs.alongsideReason(p)
	case p.Hands < 1:
		return "She needs at least one hand to sail."
	case p.Bill > 0:
		return fmt.Sprintf("Pay the %dg repair bill before she sails.", p.Bill)
	}
	return ""
}

func (gs *GameState) keepCompany(p *prizeShip) {
	if gs.followReason(p) != "" {
		return
	}
	if p.Order == berthed {
		p.Position = gs.waterNear(gs.player.GetPos(), p.ID)
	}
	p.Sale = prizeSale{}
	p.Order, p.Port, p.Route, p.Progress, p.Waited = withYou, "", nil, 0, 0
}

// yardCost is the price of mending her, on the terms your own ship gets.
func (p *prizeShip) yardCost() int { return p.Bill + (p.Vessel.Repairs()+9)/10 }

func (gs *GameState) mendReason(p *prizeShip) string {
	switch {
	case gs.alongsideReason(p) != "":
		return gs.alongsideReason(p)
	case gs.adjacentDockTown() == nil:
		return "Only a port can mend her."
	case p.yardCost() == 0:
		return "She needs no repairs."
	}
	return gs.purchaseReason(p.yardCost())
}

func (gs *GameState) mendPrize(p *prizeShip) {
	if gs.mendReason(p) != "" {
		return
	}
	cost := p.yardCost()
	gs.hold.Gold -= cost
	p.Bill, p.Vessel.H, p.Vessel.S, p.Vessel.G = 0, 100, 100, 100
	gs.record(logEntry{Event: logEvent("Paid for repairs to " + p.Name), Gold: -cost})
}

func shipValue(v ship.Ship) int {
	price := v.Specs().Price
	if price == 0 {
		price = sloopValue
	}
	return int(math.Round(float64(price) * saleShare * float64(v.H) / 100))
}

func (p *prizeShip) offer() int {
	return shipValue(p.Vessel) + p.Vessel.Fittings.Special.Resale()
}

func (p *prizeShip) salePrice() int {
	return max(0, p.offer()-p.Bill)
}

// leavePrizeReason covers selling her in port and leaving her at sea.
func (gs *GameState) leavePrizeReason(p *prizeShip) string {
	c := &gs.company
	switch {
	case gs.prizeByID(p.ID) != p:
		return "She has already left your fleet."
	case gs.alongsideReason(p) != "":
		return gs.alongsideReason(p)
	case gs.adjacentDockTown() != nil && p.goods() > 0:
		if gs.takeLoad(p).count() < p.goods() {
			return "Your hold is too small for her cargo. Make her flagship to sell her goods at the market."
		}
		return "Press G to take her cargo before you sell her."
	case c.aboardHands()+p.Hands > c.berths():
		return fmt.Sprintf("Your ship has berths for %d. Her %d hands won't fit.", c.berths(), p.Hands)
	}
	return ""
}

func (gs *GameState) partWith(p *prizeShip) {
	if gs.leavePrizeReason(p) != "" {
		return
	}
	if port := gs.adjacentDockTown(); port != nil {
		paid := gs.creditSale(p.salePrice())
		gs.record(logEntry{Event: logEvent("Sold the " + p.Name + " at " + port.GetName()), Gold: paid})
	} else {
		gs.record(logEntry{Event: logEvent("Left the " + p.Name + " adrift")})
	}
	gs.dropPrize(p)
}

func (gs *GameState) dropPrize(p *prizeShip) {
	gs.recallPrizeCaptain(p)
	gs.prizes = slices.DeleteFunc(gs.prizes, func(o *prizeShip) bool { return o == p })
	gs.countPrizeHands()
}

// Bulk transfers move a seal first, just as the two decks preview it.
type bulkLoad struct {
	goods  economy.Manifest
	parcel economy.Parcel
}

func (l bulkLoad) count() int { return l.goods.Total() + l.parcel.Space() }

func (l bulkLoad) text() string {
	goods := tollText(l.goods)
	if l.parcel.Space() == 0 {
		return goods
	}
	if goods == "" {
		return l.parcel.Kind
	}
	return goods + " and " + l.parcel.Kind
}

func bulkTransfer(dst economy.CargoHold, goods economy.Manifest, parcel economy.Parcel) bulkLoad {
	var load bulkLoad
	if parcel.MoveTo(&dst.Parcel, dst.FreeSpace()) {
		load.parcel = dst.Parcel
	}
	load.goods = dst.Pack(goods)
	return load
}

func (gs *GameState) takeLoad(p *prizeShip) bulkLoad {
	return bulkTransfer(gs.hold.Cargo, p.Cargo, p.Parcel)
}

func (gs *GameState) giveLoad(p *prizeShip) bulkLoad {
	return bulkTransfer(p.cargoView().hold, gs.hold.Cargo.Manifest(), gs.hold.Cargo.Parcel)
}

// takeGoods and giveGoods move whatever fits.
func (gs *GameState) takeGoodsReason(p *prizeShip) string {
	switch {
	case gs.alongsideReason(p) != "":
		return gs.alongsideReason(p)
	case p.Parcel.Space() > 0 && p.goods() == 1 && gs.hold.Cargo.Parcel.Space() > 0:
		return "You already guard one seal on this ship."
	case p.goods() == 0:
		return "Her hold is empty."
	case gs.takeLoad(p).count() == 0:
		return "None of her cargo fits in your hold."
	}
	return ""
}

func (gs *GameState) takeGoods(p *prizeShip) {
	if gs.takeGoodsReason(p) != "" {
		return
	}
	p.Parcel.MoveTo(&gs.hold.Cargo.Parcel, gs.hold.Cargo.FreeSpace())
	for _, g := range economy.AllGoods {
		n, hot := gs.hold.Cargo.Load(g, p.Cargo[g], p.Stolen[g])
		p.Cargo[g] -= n
		p.Stolen[g] -= hot
	}
	gs.trackLetterCargo()
	gs.checkSaleLoad(p)
}

func (gs *GameState) giveGoodsReason(p *prizeShip) string {
	switch {
	case gs.alongsideReason(p) != "":
		return gs.alongsideReason(p)
	case p.Parcel.Space() > 0 && gs.hold.Cargo.Total() == 1 && gs.hold.Cargo.Parcel.Space() > 0:
		return "She already carries a sealed shipment."
	case gs.hold.Cargo.Total() == 0:
		return "Your hold is empty."
	case gs.giveLoad(p).count() == 0:
		return "None of your cargo fits in her hold."
	}
	return ""
}

func (gs *GameState) giveGoods(p *prizeShip) {
	if gs.giveGoodsReason(p) != "" {
		return
	}
	gs.hold.Cargo.Parcel.MoveTo(&p.Parcel, p.hold()-p.Vessel.AmmoSpace()-p.Cargo.Used())
	for _, g := range economy.AllGoods {
		n, hot := gs.hold.Cargo.Unload(g, p.Cargo.Fits(g, p.hold()-p.Vessel.AmmoSpace()-p.Parcel.Space()))
		p.Cargo[g] += n
		p.Stolen[g] += hot
	}
	gs.checkContrabandLot()
}

func (gs *GameState) commandReason(p *prizeShip) string {
	if gs.boatAway() {
		return "Wait for the trading boat to return."
	}
	c := &gs.company
	switch {
	case gs.alongsideReason(p) != "":
		return gs.alongsideReason(p)
	case p.Bill > 0 && gs.mendReason(p) != "":
		return gs.mendReason(p)
	case c.aboardHands() > p.berths():
		return fmt.Sprintf("She has berths for %d. You have %d aboard.", p.berths(), c.aboardHands())
	case p.Hands > c.berths():
		return fmt.Sprintf("Your ship has berths for %d. Her %d hands won't fit.", c.berths(), p.Hands)
	}
	if _, ok := gs.commandBerth(p); !ok {
		return "Take command in open water or at a working deepwater quay."
	}
	return ""
}

// takeCommand swaps the ships under the two crews. Everybody keeps their
// captain, and each hold stays in its own ship.
func (gs *GameState) takeCommand(p *prizeShip) {
	if gs.commandReason(p) != "" {
		return
	}
	if p.Bill > 0 {
		gs.mendPrize(p)
	}
	c := &gs.company
	if at, _ := gs.commandBerth(p); at != gs.player.GetPos() {
		gs.player.SetPos(at)
	}
	was := *p
	p.Sale = prizeSale{}
	p.ID = gs.shipIDs.Next()
	if a := c.prizeCommand(was.ID); a != nil {
		a.ShipID = p.ID
	}
	if gs.ships.id == was.ID {
		gs.ships.id, gs.ships.boats, gs.armed = p.ID, nil, ""
	}
	// Reserve the incoming flagship's name while naming the old ship.
	if gs.flagName == "" {
		p.Name = gs.newShipName(p.ID)
	} else {
		p.Name = gs.flagName
	}
	p.Vessel, p.Capstan = gs.flagship, c.Capstan
	p.Parcel, gs.hold.Cargo.Parcel = gs.hold.Cargo.Parcel, was.Parcel
	for _, g := range economy.AllGoods {
		p.Cargo[g], p.Stolen[g] = gs.hold.Cargo.Amount(g), gs.hold.Cargo.Stolen(g)
		gs.hold.Cargo.Set(g, was.Cargo[g])
		gs.hold.Cargo.SetStolen(g, was.Stolen[g])
	}
	gs.flagName, gs.flagship, c.Capstan = was.Name, was.Vessel, was.Capstan
	gs.stowHold()
	gs.checkContrabandLot()
	gs.record(logEntry{Event: logEvent("Took command of the " + gs.flagName)})
	gs.leftOldShip(p)
}

// prizeSailing is her own handling. Her crew beat to windward rather than
// lie head to wind, since nobody steers her route by hand.
func (gs *GameState) prizeSailing(p *prizeShip) sailing.Config {
	cfg := gs.sailingCfg
	cfg.HullSpeed = gs.prizeSpeed(p)
	cfg.PointOfSailIrons = max(cfg.PointOfSailIrons, cfg.PointOfSailClose)
	return cfg
}

func (gs *GameState) passageDays(p *prizeShip) int {
	if ticks := gs.prizeTravelTicks(p); ticks > 0 {
		return economy.Days(ticks)
	}
	return 0
}

// Like the flagship's passage estimate, hold today's wind steady. Carry
// each step's surplus forward exactly as sailPrize does, without traffic.
func (gs *GameState) prizeTravelTicks(p *prizeShip) int {
	cfg := gs.prizeSailing(p)
	from, progress, ticks := p.Position, p.Progress, 0
	for _, next := range p.Route {
		heading, _ := common.FacingFromDelta(next.X-from.X, next.Y-from.Y)
		speed := cfg.EffectiveSpeed(heading, gs.prizeSail(p, next), gs.wind)
		if speed <= 0 {
			return 0
		}
		n := max(1, int(math.Ceil((1-progress)/speed)))
		progress += float64(n)*speed - 1
		ticks += n
		from = next
	}
	return max(1, ticks)
}

func (gs *GameState) prizePassageTicks(p *prizeShip, route []common.Coordinates) float64 {
	cfg := gs.prizeSailing(p)
	slow := 1/cfg.PointOfSailRun + 2/cfg.PointOfSailBroad + 2/cfg.PointOfSailBeam + 2/cfg.PointOfSailClose + 1/cfg.PointOfSailIrons
	breeze := (cfg.WindStrengthFactor(1) + cfg.WindStrengthFactor(2) + cfg.WindStrengthFactor(3)) / 3
	pace := cfg.HullSpeed * breeze * 8 / slow
	ticks := 0.
	for _, next := range route {
		ticks += 1 / (pace * cfg.SailMultiplier(gs.prizeSail(p, next)))
	}
	return ticks
}

// prizeSail keeps her hull off the shoals, unless it's coppered.
func (gs *GameState) prizeSail(p *prizeShip, next common.Coordinates) sailing.SailSetting {
	if gs.world.GetPositionType(next) == common.TerrainTypeShallowWater && (p.Vessel.Fittings.Special != ship.CopperSheathing || p.Vessel.Hull == ship.Brig) {
		return sailing.SailHalf
	}
	return sailing.SailFull
}

// prizeTick moves every ship you own after everybody else has moved.
func (gs *GameState) prizeTick() {
	ashore := gs.months.remaining > 0
	lead, was := gs.player.GetPos(), gs.player.GetPreviousPos()
	for _, p := range gs.prizes {
		switch p.Order {
		case toPort:
			gs.sailPrize(p)
		case withYou:
			if ashore {
				continue
			}
			from := p.Position
			gs.closeUp(p, lead, was)
			lead, was = p.Position, from
		}
	}
}

// closeUp takes the water the ship ahead has just left, so a line of any
// length follows wherever the first of them can sail.
func (gs *GameState) closeUp(p *prizeShip, lead, was common.Coordinates) {
	if p.Position != lead && p.Position != gs.player.GetPos() && common.IsPositionAdjacent(p.Position, lead) {
		return
	}
	next := was
	if next == lead || next == gs.player.GetPos() || !common.IsPositionAdjacent(next, lead) || !gs.world.IsPassableByBoat(next) || gs.sloopBlocked(next) {
		next = gs.waterNear(lead, p.ID)
	}
	if deepDraught(p.Vessel.Hull) && !gs.world.DeepApproach(next) {
		next = gs.waterNear(lead, p.ID)
		if !gs.world.DeepApproach(next) {
			return
		}
	}
	if heading, ok := common.FacingFromDelta(next.X-p.Position.X, next.Y-p.Position.Y); ok {
		p.Heading = heading
	}
	p.Position = next
}

func (gs *GameState) sailPrize(p *prizeShip) {
	if gs.boatAway() && gs.crossing.Boat == p.ID && gs.crossing.Handling > 0 {
		gs.crossing.Handling--
		if gs.crossing.Handling == 0 && len(p.Route) == 0 {
			gs.unloadBoat(p)
		}
		return
	}
	if len(p.Route) == 0 {
		port := gs.towns.GetByID(p.Port)
		if (gs.portClosed(port) || !canBerth(p.Vessel.Hull, port)) && gs.clock.CurrentTick()%economy.TicksPerDay != 0 {
			return // Retry once a day while every reachable yard is closed.
		}
		gs.berthPrize(p)
		return
	}
	next := p.Route[0]
	heading, _ := common.FacingFromDelta(next.X-p.Position.X, next.Y-p.Position.Y)
	p.Heading = heading
	p.Progress = min(2, p.Progress+gs.prizeSailing(p).EffectiveSpeed(heading, gs.prizeSail(p, next), gs.wind))
	if p.Progress < 1 {
		return
	}
	// She slips past other traffic in the end, but never through a hunter.
	if gs.sloopBlocked(next) && (p.Waited < prizeWait || gs.hunter != nil && gs.hunter.GetPos() == next) {
		p.Waited = min(p.Waited+1, prizeWait)
		return
	}
	p.Position, p.Route, p.Progress, p.Waited = next, p.Route[1:], p.Progress-1, 0
	if len(p.Route) == 0 {
		gs.berthPrize(p)
	}
}

// berthPrize brings her in. The yard starts at once and sends you the bill.
func (gs *GameState) berthPrize(p *prizeShip) {
	if gs.boatAway() && gs.crossing.Boat == p.ID {
		gs.finishLeg(p)
		return
	}
	port := gs.towns.GetByID(p.Port)
	if gs.portClosed(port) || !canBerth(p.Vessel.Hull, port) {
		// A flag or a verdict may have changed during the passage.
		selling := p.Sale.Units > 0
		p.Sale = prizeSale{}
		id, route := gs.nearestYard(p.Vessel.Hull, p.Position)
		if id == "" {
			if selling {
				msg := port.GetName() + " turned " + p.Name + " away. She will wait at sea with her cargo. The sale is off."
				gs.record(logEntry{Event: logEvent(msg), PortID: p.Port})
				gs.interrupt(Stop{Reason: stopArrival, Text: msg, logged: true})
			}
			p.Route, p.Progress, p.Waited = nil, 0, 0
			return
		}
		p.Port, p.Route, p.Progress, p.Waited = id, route, 0, 0
		msg := fmt.Sprintf("%s turned %s away. She is sailing to %s.", port.GetName(), p.Name, gs.towns.GetByID(id).GetName())
		if selling {
			msg += " The sale is off. She keeps the cargo."
		}
		gs.record(logEntry{Event: logEvent(msg), PortID: id})
		gs.interrupt(Stop{Reason: stopArrival, Text: msg, logged: true})
		return
	}
	// A saved passage can run out before the ship reaches the quay.
	if gs.towns.AdjacentTown(p.Position, gs.world) != port {
		p.Route, p.Progress, p.Waited = gs.prizeRoute(p.Vessel.Hull, p.Position, p.Port), 0, 0
		return
	}
	cost := p.yardCost()
	p.Order, p.Route, p.Progress, p.Waited = berthed, nil, 0, 0
	p.Bill, p.Vessel.H, p.Vessel.S, p.Vessel.G = cost, 100, 100, 100
	msg := p.Name + " is safe at " + port.GetName() + "."
	selling := p.Sale.Units > 0
	home := p.Sale.ReturnTo
	paid := 0
	if selling {
		var sold bool
		msg, paid, sold = gs.settlePrizeSale(p)
		if home != "" {
			if !sold {
				msg += " She’ll wait here with the cargo."
			} else {
				msg += " " + gs.returnAfterSale(p, home)
			}
		}
	}
	repairs := ""
	if cost > 0 {
		repairs = fmt.Sprintf(" You still owe the yard %dg for repairs.", cost)
		if !selling {
			repairs = fmt.Sprintf(" The shipwright has finished the repairs. You owe the yard %dg.", cost)
		}
	}
	gs.record(logEntry{Event: logEvent(msg + repairs), PortID: port.GetID(), Gold: paid})
	if selling {
		if paid > 0 {
			msg = "At " + port.GetName() + ", " + msg + fmt.Sprintf(" You received %dg.", paid)
		}
		gs.interrupt(Stop{Reason: stopArrival, Text: msg + repairs, logged: true})
		return
	}
	msg += repairs
	if gs.alongside(p) {
		msg += " Press Y for your ships."
	} else if !canBerth(gs.flagship.Hull, port) {
		msg += " We can’t reach her quay in this ship."
	} else {
		msg += " Meet her there."
	}
	gs.interrupt(Stop{Reason: stopArrival, Text: msg})
}

// passConsort trades places with a ship in your own line.
func (gs *GameState) passConsort(id string, occupied sailing.Occupancy) bool {
	p := gs.prizeByID(id)
	if p == nil || p.Order != withYou {
		return false
	}
	from, to := gs.player.GetPos(), p.Position
	if deepDraught(p.Vessel.Hull) && !gs.world.DeepApproach(from) {
		return false
	}
	p.Position = from
	delete(occupied, common.CoordToKey(to))
	occupied[common.CoordToKey(from)] = id
	return true
}

// moorConsorts leaves the ships in your line at the port that took you in.
func (gs *GameState) moorConsorts(port string) {
	for _, p := range gs.prizes {
		if p.Order == withYou {
			yard := port
			if !canBerth(p.Vessel.Hull, gs.towns.GetByID(port)) {
				yard, _ = gs.nearestYard(p.Vessel.Hull, p.Position)
				if yard == "" {
					continue
				}
			}
			p.Order, p.Port, p.Route, p.Progress, p.Waited = berthed, yard, nil, 0, 0
		}
	}
}

func (p *prizeShip) clone() *prizeShip {
	c := *p
	c.Route = slices.Clone(p.Route)
	return &c
}

func clonePrizes(list []*prizeShip) []*prizeShip {
	var out []*prizeShip
	for _, p := range list {
		out = append(out, p.clone())
	}
	return out
}

func (gs *GameState) validPrize(p *prizeShip) bool {
	if p == nil || p.Name == "" || !gs.shipIDs.Issued(p.ID) && !oldShipID(p.ID) || gs.npcs.GetByID(p.ID) != nil || p.ID == gs.player.GetID() ||
		!p.Vessel.Valid() || p.Vessel.H == 0 || p.Order > lastOrder || p.Hands < 0 || p.Hands > p.berths() || p.Hands == 0 && p.atSea() ||
		p.Bill < 0 || p.Waited < 0 || p.Waited > prizeWait || !(p.Progress >= 0 && p.Progress <= 2) || slices.Min(p.Cargo[:]) < 0 || !validStolen(p.Stolen, p.Cargo) ||
		p.Heading < common.FacingN || p.Heading > common.FacingNW {
		return false
	}
	if home := p.Sale.ReturnTo; home != "" && (home == p.Port || gs.towns.GetByID(home) == nil) {
		return false
	}
	if p.Sale != (prizeSale{}) && (p.Order != toPort || !p.Sale.valid() || p.Sale.Units > p.hold() || !p.coversSale()) {
		return false
	}
	if p.Order == withYou {
		if p.Port != "" || len(p.Route) != 0 {
			return false
		}
	} else if gs.towns.GetByID(p.Port) == nil || p.Order == berthed && len(p.Route) != 0 {
		return false
	}
	if !p.atSea() {
		return true
	}
	water := func(c common.Coordinates) bool { return common.Inbounds(c) && gs.world.IsPassableByBoat(c) }
	if !water(p.Position) {
		return false
	}
	from := p.Position
	for _, step := range p.Route {
		if !water(step) || !common.IsPositionAdjacent(from, step) {
			return false
		}
		from = step
	}
	return true
}

func (gs *GameState) restorePrizes(list []*prizeShip, name string) bool {
	seen := map[string]bool{}
	for _, p := range list {
		if !gs.validPrize(p) || seen[p.ID] {
			return false
		}
		seen[p.ID] = true
	}
	gs.prizes, gs.flagName = clonePrizes(list), name
	return true
}

func savedPrizeHands(list []*prizeShip) (n int) {
	for _, p := range list {
		if p != nil {
			n += max(0, p.Hands)
		}
	}
	return n
}
