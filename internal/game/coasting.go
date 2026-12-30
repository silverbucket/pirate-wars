package game

import (
	"fmt"
	"math"
	"slices"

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
}

type coastingRun struct {
	First, Last coastalLot
	Received    int
}

func (r coastingRun) cost() int { return r.First.Cost + r.Last.Cost }
func (r coastingRun) margin(debt rescueDebt) int {
	net, _ := debt.split(r.First.Bid + r.Last.Bid)
	return net - r.cost()
}

// Walk the price curves just once per good. Stop when the next piece would
// earn nothing. Leave the crew's food and fighting stores alone.
func (gs *GameState) coastalLots(b buyerReport) [][]coastalLot {
	var lots [][]coastalLot
	for _, g := range b.word.Goods() {
		if g == economy.GoodProvisions || g == economy.GoodAmmunition || gs.hold.Cargo.Amount(g) > 0 {
			continue
		}
		buy, sell, hold := *gs.dockTown.Market(), b.market, gs.hold.Cargo
		budget := gs.spendableGold()
		gold, bid := budget, 0
		lot := []coastalLot{{}}
		for sell.SellPrice(g, gs.economyCfg) > buy.BuyPrice(g) && economy.BuyFromTown(&buy, &hold, &gold, gs.economyCfg, g, 1) == 1 {
			sample := hold
			economy.SellToTown(&sell, &sample, &bid, gs.economyCfg, g, 1)
			lot = append(lot, coastalLot{b.id, g, len(lot), budget - gold, bid})
		}
		if len(lot) > 1 {
			lots = append(lots, lot)
		}
	}
	return lots
}

// Try different splits between two nearby buyers. Different goods keep
// each price curve independent. Tight cash or space can favour a smaller
// first sale. Visit the nearer buyer first.
func (gs *GameState) coastingOffer() coastingRun {
	var best coastingRun
	near := slices.Clone(gs.buyers)
	slices.SortStableFunc(near, func(a, b buyerReport) int { return a.steps - b.steps })
	var earlier [][]coastalLot
	for _, b := range near[:min(5, len(near))] {
		if !gs.quoted(b) || gs.portClosed(gs.towns.GetByID(b.id)) {
			continue
		}
		lots := gs.coastalLots(b)
		for _, first := range earlier {
			for _, last := range lots {
				if first[1].Good == last[1].Good {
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
					r := coastingRun{First: a, Last: last[n]}
					firstNet, _ := gs.debt.split(a.Bid)
					if firstNet > a.Cost && r.margin(gs.debt) > firstNet-a.Cost && r.margin(gs.debt) > best.margin(gs.debt) {
						best = r
					}
				}
			}
		}
		earlier = append(earlier, lots...)
	}
	return best
}

func (r coastingRun) next() coastalLot {
	if r.Received > 0 {
		return r.Last
	}
	return r.First
}

func (gs *GameState) validRun(r coastingRun) bool {
	if r == (coastingRun{}) {
		return true
	}
	valid := func(l coastalLot) bool {
		return gs.towns.GetByID(l.Port) != nil && l.Good.Valid() && l.Good != economy.GoodProvisions && l.Good != economy.GoodAmmunition &&
			l.Units > 0 && l.Units <= ship.Merchantman.Specs().Hold && l.Cost > 0 && l.Bid > l.Cost && l.Bid <= math.MaxInt/4
	}
	if !valid(r.First) {
		return false
	}
	if r.Last == (coastalLot{}) {
		return r.Received == 0
	}
	return valid(r.Last) && r.First.Port != r.Last.Port && r.First.Good != r.Last.Good && r.Received >= 0 && r.Received <= math.MaxInt/4
}

// Losses, sales and transfers can interrupt a run. Never offer to sell a
// replacement stolen lot, or silently change the quantity on the order.
func (gs *GameState) stillAboard() bool {
	aboard := func(l coastalLot) bool {
		return l.Units == 0 || (gs.hold.Cargo.Amount(l.Good) >= l.Units && gs.hold.Cargo.Stolen(l.Good) == 0)
	}
	r := gs.coasting
	return (r.Received > 0 || aboard(r.First)) && aboard(r.Last)
}

// Let urgent business and mail keep their usual place on the quay.
func (gs *GameState) coastalArrival() {
	gs.tradeReceipt = ""
	if !gs.stillAboard() {
		if gs.markedLead == gs.coasting.next().mark() {
			gs.markedLead = tavern.Rumor{}
		}
		gs.coasting = coastingRun{}
		gs.tradeReceipt = "We no longer have the cargo we set out with. The merchant can buy what’s left."
	}
	if gs.dockFocus != dockPageMenu || gs.shortQuay() || gs.job.accepted || gs.courierPaid > 0 {
		return
	}
	if gs.coasting.First.Units > 0 || gs.tradeReceipt != "" ||
		(gs.flagship.Hull != ship.Sloop && gs.canPlotPort() && gs.company.helmsman() != nil && gs.coastingOffer().First.Units > 0) {
		gs.dockFocus = dockPageMerchant
	}
}

func (gs *GameState) coastalPassage(l coastalLot) bool {
	p := gs.towns.GetByID(l.Port)
	switch {
	case !gs.canPlotPort() || gs.company.helmsman() == nil:
		gs.setNotice("Post a trained navigator before we sail.")
	case gs.portClosed(p):
		gs.setNotice(gs.portRefusal(p))
	case len(gs.portRoute(l.Port, gs.course.Order == "Avoid")) == 0:
		gs.setNotice("The way to " + p.GetName() + " is blocked. Try again when traffic clears.")
	default:
		return true
	}
	return false
}

func (l coastalLot) mark() tavern.Rumor {
	return tavern.Rumor{TownID: l.Port, Summary: fmt.Sprintf("Dock to sell %s. We heard a bid of %dg.", l.Good, l.Bid)}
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

func (gs *GameState) loadCoastwise(seen coastingRun, both bool) {
	if !gs.atTownPage(dockPageMenu) || gs.job.accepted || gs.coasting != (coastingRun{}) || !gs.compareLoads || seen.First.Units == 0 {
		return
	}
	if gs.askBeforeLeavingKit(func() { gs.loadCoastwise(seen, both) }) {
		return
	}
	gs.compareLoads = false
	if gs.coastingOffer() != seen {
		gs.setNotice("The terms have changed. Check both loads again.")
		return
	}
	if !gs.coastalPassage(seen.First) {
		return
	}
	if !both {
		seen.Last = coastalLot{}
	}
	// Repricing both lots above proves the whole purchase fits before either
	// transaction touches the market. Dock time stands still through departure.
	for _, l := range []coastalLot{seen.First, seen.Last} {
		if l.Units == 0 {
			continue
		}
		gs.merchantQty = l.Units
		gs.buyGoodAtDock(l.Good)
	}
	gs.coasting = seen
	gs.sailWithCargo()
}

func (gs *GameState) lotPayment(l coastalLot) int {
	gross := gs.saleValue(*gs.dockTown.Market(), gs.hold.Cargo, l.Good, l.Units)
	net, _ := gs.debt.split(gross)
	return net
}

func (gs *GameState) landCargo(l coastalLot, seen int) {
	r := gs.coasting
	if !gs.atTownPage(dockPageMenu) || l.Units <= 0 || l != r.next() || (l.Port != gs.dockTown.GetID() && r.Received == 0) || !gs.stillAboard() || gs.lotPayment(l) != seen {
		return
	}
	before, qty := gs.hold.Gold, gs.merchantQty
	gs.merchantQty = l.Units
	gs.sellGoodAtDock(l.Good)
	gs.merchantQty = qty
	paid := gs.hold.Gold - before
	if paid <= 0 {
		return
	}
	if r.Received == 0 && r.Last.Units > 0 {
		gs.coasting.Received = paid
		gs.markedLead = r.Last.mark()
		return
	}
	if gs.markedLead == l.mark() {
		gs.markedLead = tavern.Rumor{}
	}
	gs.coasting = coastingRun{}
	paid += r.Received
	gs.tradeReceipt = fmt.Sprintf("We paid %dg for the cargo and brought in %dg.", r.cost(), paid)
	if paid >= r.cost() {
		gs.tradeReceipt += fmt.Sprintf(" We made %dg before wages and food.", paid-r.cost())
	} else {
		gs.tradeReceipt += fmt.Sprintf(" We lost %dg before wages and food.", r.cost()-paid)
	}
	gs.record(logEntry{Event: logEvent(gs.tradeReceipt)})
}
