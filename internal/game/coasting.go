package game

import (
	"fmt"
	"math"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/tavern"
)

// A coasting run is a plan for ordinary market sales. Neither buyer owes us
// anything. Only the local merchant can turn the reported bids into cash.
type coastalLot struct {
	Port             string
	Good             economy.Good
	Units, Cost, Bid int
	Seen             int `json:",omitempty"`
}

type coastingRun struct {
	First, Last coastalLot
	Account     freightAccount `json:",omitzero"`
	Received    int
	FirstSold   bool `json:",omitempty"` // The harbour can take the entire first payment.
	Purse       int  `json:",omitempty"`
}

func (r coastingRun) cost() int { return r.First.Cost + r.Last.Cost }
func (r coastingRun) margin(debt rescueDebt) int {
	net, _ := debt.split(r.First.Bid + r.Last.Bid)
	return net - r.cost()
}

// Each extra unit raises the gross margin, but the harbour's share can
// wipe out that gain. On a tie keep our cash and hold space free.
func bestCoastalLot(prices []coastalLot, debt rescueDebt) coastalLot {
	if debt.Owed == 0 {
		return prices[len(prices)-1]
	}
	best, gain := prices[1], math.MinInt
	for _, l := range prices[1:] {
		paid, _ := debt.split(l.Bid)
		if net := paid - l.Cost; net > gain {
			best, gain = l, net
		}
	}
	return best
}

// Walk the price curves just once per good. Stop when the next piece would
// earn nothing. Leave the crew's food and fighting stores alone.
func (gs *GameState) coastalLots(b buyerReport, sold [economy.GoodCount]bool) [][]coastalLot {
	var lots [][]coastalLot
	for _, g := range b.word.Goods() {
		// A replacement must not ask us to sell and buy back the same cargo.
		if sold[g] || g == economy.GoodProvisions || g == economy.GoodAmmunition || gs.hold.Cargo.Amount(g) > 0 {
			continue
		}
		buy, sell, hold := *gs.dockTown.Market(), b.market, gs.hold.Cargo
		budget := gs.spendableGold()
		gold, bid := budget, 0
		lot := []coastalLot{{}}
		for sell.SellPrice(g, gs.economyCfg) > buy.BuyPrice(g) && economy.BuyFromTown(&buy, &hold, &gold, gs.economyCfg, g, 1) == 1 {
			sample := hold
			economy.SellToTown(&sell, &sample, &bid, gs.economyCfg, g, 1)
			lot = append(lot, coastalLot{b.id, g, len(lot), budget - gold, bid, b.word.Tick})
		}
		if len(lot) > 1 {
			lots = append(lots, lot)
		}
	}
	return lots
}

type freightChoice struct {
	coastingRun
	debt              rescueDebt // Balance after any local sale in the preview.
	direct            coastalLot
	short, long       passageEstimate
	shortNet, longNet int
}

func (q freightChoice) preferBoth() bool { return q.longNet*q.short.Days > q.shortNet*q.long.Days }

// Earlier arrears still need cash on hand, but the previous voyage
// already counted them. Only charge paydays crossed by this route.
func (gs *GameState) freightPassage(route []common.Coordinates) passageEstimate {
	p := gs.estimatePassage(route)
	p.Wages = max(0, p.Wages-gs.stores.Arrears)
	return p
}

func (gs *GameState) crossingCost(p passageEstimate) int {
	return p.Wages + gs.rationCost(gs.rationsFor(p.Meals))
}

func (gs *GameState) soldHere() [economy.GoodCount]bool {
	// The dock clock stands still. Include sales at this stop even after
	// the captain has finished the run or reloaded beside the same quay.
	var sold [economy.GoodCount]bool
	for _, e := range slices.Backward(gs.history) {
		if e.Tick != gs.clock.CurrentTick() {
			break
		}
		if e.Event == soldCargo && e.PortID == gs.dockTown.GetID() && e.Good.Valid() {
			sold[e.Good] = true
		}
	}
	if gs.coasting.FirstSold {
		sold[gs.coasting.Last.Good] = true // Preview of the local cash sale.
	}
	return sold
}

// First find the strongest direct cargo by earnings per day. Keep that
// full load on offer. Only divert if another buyer improves the total
// after upkeep, ranking detours by the return on each extra day.
func (gs *GameState) coastingOffer() freightChoice {
	sold := gs.soldHere()
	best := freightChoice{debt: gs.debt}
	var path []common.Coordinates
	var first []coastalLot
	near := slices.Clone(gs.buyers)
	slices.SortStableFunc(near, func(a, b buyerReport) int { return a.steps - b.steps })
	near = near[:min(5, len(near))]
	lots := make([][][]coastalLot, len(near))
	avoid := gs.course.Order == "Avoid"
	for i, b := range near {
		port := gs.towns.GetByID(b.id)
		if !gs.quoted(b) || gs.portClosed(port) || !canBerth(gs.flagship.Hull, port) {
			continue
		}
		lots[i] = gs.coastalLots(b, sold)
		if len(lots[i]) == 0 {
			continue
		}
		route := gs.portRoute(b.id, avoid)
		p := gs.freightPassage(route)
		if !p.Valid {
			continue
		}
		for _, prices := range lots[i] {
			l := bestCoastalLot(prices, gs.debt)
			paid, _ := gs.debt.split(l.Bid)
			net := paid - l.Cost - gs.crossingCost(p)
			if net*max(1, best.short.Days) > best.shortNet*p.Days {
				first, path = prices, route
				best.direct, best.short, best.shortNet = l, p, net
			}
		}
	}
	// When comparing the remaining delivery with a new cargo, we only
	// need the best direct run after selling here.
	if first == nil || gs.coasting.FirstSold {
		return best
	}
	for i, b := range near {
		if b.id == best.direct.Port || len(lots[i]) == 0 {
			continue
		}
		leg := gs.routeToPort(path[len(path)-1], b.id, avoid, sailingTime)
		if len(leg) == 0 {
			continue
		}
		p := gs.freightPassage(append(path, leg...))
		if !p.Valid {
			continue
		}
		upkeep := gs.crossingCost(p)
		for _, last := range lots[i] {
			if last[1].Good == best.direct.Good {
				continue
			}
			n := len(last) - 1
			for _, a := range first[1:] {
				hold := gs.hold.Cargo
				hold.Add(a.Good, a.Units)
				n = min(n, hold.Fits(last[1].Good))
				for n > 0 && a.Cost+last[n].Cost > gs.spendableGold() {
					n--
				}
				if n == 0 {
					break
				}
				_, remaining := gs.debt.split(a.Bid)
				r := coastingRun{First: a, Last: bestCoastalLot(last[:n+1], remaining)}
				net := r.margin(gs.debt) - upkeep
				if net > best.shortNet && (net-best.shortNet)*max(1, best.long.Days-best.short.Days) > (best.longNet-best.shortNet)*max(1, p.Days-best.short.Days) {
					best.coastingRun, best.long, best.longNet = r, p, net
				}
			}
		}
	}
	return best
}

func (r coastingRun) next() coastalLot {
	if r.FirstSold {
		return r.Last
	}
	return r.First
}

func (gs *GameState) validCoastingRun(r coastingRun) bool {
	if r == (coastingRun{}) {
		return true
	}
	valid := func(l coastalLot) bool {
		// OpenNews gives a new captain reports already two to four days old.
		return gs.towns.GetByID(l.Port) != nil && l.Good.Valid() && l.Good != economy.GoodProvisions && l.Good != economy.GoodAmmunition &&
			l.Units > 0 && l.Units <= ship.Merchantman.Specs().Hold && l.Cost > 0 && l.Cost <= math.MaxInt/4 &&
			l.Bid > 0 && l.Bid <= math.MaxInt/4 && l.Seen >= -4*economy.TicksPerDay && l.Seen <= gs.clock.CurrentTick()
	}
	if r.Purse < 0 || !valid(r.First) || !r.Account.valid(gs.stores.Arrears) {
		return false
	}
	if r.Last == (coastalLot{}) {
		return !r.FirstSold && r.Received == 0
	}
	return valid(r.Last) && r.First.Port != r.Last.Port && r.First.Good != r.Last.Good && r.Received >= 0 && r.Received <= math.MaxInt/4
}

// Losses, sales and transfers can interrupt a run. Never offer to sell a
// replacement stolen lot, or silently change the quantity on the order.
func (gs *GameState) aboard(l coastalLot) bool {
	return gs.hold.Cargo.Amount(l.Good)-gs.hold.Cargo.Stolen(l.Good) >= l.Units
}

func (gs *GameState) stillAboard() bool {
	r := gs.coasting
	return (r.FirstSold || gs.aboard(r.First)) && gs.aboard(r.Last)
}

func (gs *GameState) checkCargoPlan() bool {
	if gs.stillAboard() {
		return false
	}
	if gs.markedLead == gs.coasting.next().mark() {
		gs.markedLead = tavern.Rumor{}
	}
	short, other := gs.coasting.next(), gs.coasting.Last
	if gs.aboard(short) {
		short, other = other, short
	}
	gs.freightReceipt = fmt.Sprintf("We ran short of %s and cancelled the run.", short.Good)
	if !gs.coasting.FirstSold && other.Units > 0 && gs.aboard(other) {
		gs.freightReceipt += " We had " + other.cargo() + " left aboard."
	}
	gs.coasting = coastingRun{}
	gs.record(logEntry{Event: logEvent(gs.freightReceipt)})
	gs.checkMerchantPassage()
	return true
}

// Let urgent business and mail keep their usual place on the quay.
func (gs *GameState) coastalArrival() {
	gs.checkCargoPlan()
	// Remember newer bids even if we divert before making the first sale.
	for _, l := range []*coastalLot{&gs.coasting.First, &gs.coasting.Last} {
		if l.Units == 0 || l == &gs.coasting.First && gs.coasting.FirstSold {
			continue
		}
		for _, b := range gs.buyers {
			if b.id == l.Port && b.known && b.word.Tick > l.Seen && slices.Contains(b.word.Goods(), l.Good) {
				l.Bid = gs.saleValue(b.market, gs.hold.Cargo, l.Good, l.Units)
				l.Seen = b.word.Tick
			}
		}
	}
	if gs.dockFocus != dockPageMenu || gs.shortQuay() || gs.job.accepted || gs.courierPaid > 0 {
		return
	}
	if gs.coasting.First.Units > 0 || gs.freightReceipt != "" ||
		(gs.flagship.Hull != ship.Sloop && gs.canPlotPort() && gs.company.helmsman() != nil && gs.coastingOffer().First.Units > 0) {
		gs.dockFocus = dockPageMerchant
	}
}

func (gs *GameState) coastalObstacle(l coastalLot, clear bool) string {
	p := gs.towns.GetByID(l.Port)
	switch {
	case !gs.canPlotPort() || gs.company.helmsman() == nil:
		return "Post a trained navigator before we sail."
	case gs.portClosed(p):
		return p.GetName() + " is hostile. Petition at the buoy."
	case !canBerth(gs.flagship.Hull, p):
		return "We need a smaller ship to dock at " + p.GetName() + "."
	case !clear:
		return "The way to " + p.GetName() + " is blocked."
	}
	return ""
}

func (gs *GameState) coastalPassage(l coastalLot) bool {
	if why := gs.coastalObstacle(l, len(gs.portRoute(l.Port, gs.course.Order == "Avoid")) > 0); why != "" {
		gs.setNotice(why)
		return false
	}
	return true
}

func (l coastalLot) mark() tavern.Rumor {
	return tavern.Rumor{TownID: l.Port, Summary: "Dock to sell " + l.cargo() + "."}
}

func (gs *GameState) sailWithCargo() {
	l := gs.coasting.next()
	if gs.askBeforeLeavingKit(gs.sailWithCargo) {
		return
	}
	gs.markedLead = l.mark()
	gs.closeDock()
	gs.sailTo(l.Port)
	gs.paused = false
}

// Buying stores can change the quantity we can carry. Keep the lead only
// for the same cargo and buyer, then recheck the full displayed quote below.
func (gs *GameState) followsLead(l coastalLot) bool {
	return l.Units > 0 && l.Port == gs.freightLead.Port && l.Good == gs.freightLead.Good
}

func (gs *GameState) loadCoastwise(seen freightChoice, both bool) {
	if !gs.atTownPage(dockPageMenu) || gs.job.accepted || gs.coasting != (coastingRun{}) {
		return
	}
	comparing := gs.compareLoads && seen.First.Units > 0
	following := !both && gs.followsLead(seen.direct)
	if !comparing && !following {
		return
	}
	if gs.askBeforeLeavingKit(func() { gs.loadCoastwise(seen, both) }) {
		return
	}
	gs.compareLoads = false
	if gs.coastingOffer() != seen {
		gs.setNotice("The terms have changed. Check the cargo again.")
		return
	}
	if !both {
		seen.First, seen.Last = seen.direct, coastalLot{}
	}
	if !gs.coastalPassage(seen.First) {
		return
	}
	seen.Purse = gs.hold.Gold
	seen.Account = freightAccount{Forecast: seen.shortNet, OpeningArrears: gs.stores.Arrears, FoodStock: gs.dockTown.Market().Stock(economy.GoodProvisions)}
	if both {
		seen.Account.Forecast = seen.longNet
	}
	// Repricing both lots above proves the whole purchase fits before either
	// transaction touches the market. Dock time stands still through departure.
	for _, l := range []coastalLot{seen.First, seen.Last} {
		if l.Units == 0 {
			continue
		}
		gs.buyLot(l.Good, l.Units)
	}
	gs.coasting = seen.coastingRun
	gs.sailWithCargo()
}

func (gs *GameState) lotPayment(l coastalLot) int {
	gross := gs.saleValue(*gs.dockTown.Market(), gs.hold.Cargo, l.Good, l.Units)
	net, _ := gs.debt.split(gross)
	return net
}

// Quote a replacement cargo with the space and proceeds we would have
// after this sale. Only the copies see the extra stock or payment.
func (gs *GameState) afterLocalSale(l coastalLot) freightChoice {
	after, port := *gs, *gs.dockTown
	after.dockTown = &port
	gross := 0
	economy.SellToTown(port.Market(), &after.hold.Cargo, &gross, gs.economyCfg, l.Good, l.Units)
	net, debt := gs.debt.split(gross)
	after.hold.Gold += net
	after.debt = debt
	return after.coastingOffer()
}

func (gs *GameState) landCargo(l coastalLot, seen int) {
	r := gs.coasting
	if !gs.atTownPage(dockPageMenu) || l.Units <= 0 || l != r.next() || (l.Port != gs.dockTown.GetID() && !r.FirstSold) || !gs.stillAboard() || gs.lotPayment(l) != seen {
		return
	}
	gs.sellLot(l.Good, l.Units)
}

func (gs *GameState) deliversLot(g economy.Good, n int) bool {
	l := gs.coasting.next()
	return l.Units > 0 && g == l.Good && n >= l.Units && gs.aboard(l) && (gs.coasting.FirstSold || l.Port == gs.dockTown.GetID())
}

func (gs *GameState) breaksDelivery(g economy.Good, n int) bool {
	if n <= 0 || gs.deliversLot(g, n) {
		return false
	}
	r := gs.coasting
	left := gs.hold.Cargo.Amount(g) - n
	if gs.atCustoms() {
		left -= gs.hold.Cargo.Stolen(g)
	}
	return !r.FirstSold && g == r.First.Good && left < r.First.Units || g == r.Last.Good && left < r.Last.Units
}

// A sale through the ordinary market counts exactly like the quay order.
// A broken lot ends the plan before a replacement purchase can revive it.
func (gs *GameState) coastalSale(paid, withheld int) {
	if gs.coasting.Account.Forecast > 0 {
		gs.coasting.Account.Withheld += withheld
	}
	r := gs.coasting
	l := r.next()
	defer gs.checkMerchantPassage()
	if !r.FirstSold && r.Last.Units > 0 {
		gs.coasting.FirstSold, gs.coasting.Received = true, paid
		gs.markedLead = r.Last.mark()
		return
	}
	if gs.markedLead == l.mark() {
		gs.markedLead = tavern.Rumor{}
	}
	gs.coasting = coastingRun{}
	paid += r.Received
	if r.Account.Forecast > 0 {
		gs.settleFreight(r, paid)
		return
	}
	// Voyages already under way in old saves have no upkeep records.
	gs.freightReceipt = fmt.Sprintf("We paid %dg and took %dg.", r.cost(), paid)
	if paid >= r.cost() {
		gs.freightReceipt += fmt.Sprintf(" We made %dg before wages and food.", paid-r.cost())
	} else {
		gs.freightReceipt += fmt.Sprintf(" We lost %dg before wages and food.", r.cost()-paid)
	}
	if r.Purse > 0 && r.Purse == gs.hold.Gold {
		gs.freightReceipt += fmt.Sprintf(" Our purse stayed at %dg.", r.Purse)
	} else if r.Purse > 0 {
		gs.freightReceipt += fmt.Sprintf(" Our purse went from %dg to %dg.", r.Purse, gs.hold.Gold)
	}
	gs.record(logEntry{Event: logEvent(gs.freightReceipt)})
}
