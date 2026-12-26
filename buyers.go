package main

import (
	"fmt"
	"slices"
	"strings"

	"pirate-wars/cmd/dock"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/tavern"
)

type shipmentReport struct {
	name             string
	amount, distance int
}

type buyerReport struct {
	id          string
	steps, tick int
	market      economy.TownMarket
	incoming    [3]shipmentReport
}

type freightTip struct {
	good                economy.Good
	cost, bid, rivalBid int
}

// Copy the bids and inbound manifests once on arrival. Buying here
// changes the cost of another lot but never refreshes a distant bid.
func (gs *GameState) postBuyers() {
	gs.buyers = nil
	if gs.world == nil || gs.clock == nil || gs.towns == nil || gs.player == nil {
		return
	}
	for _, route := range dock.ReachablePorts(gs.player.GetPos(), gs.world, gs.towns, gs.dockTown.GetID(), 3) {
		p := route.Port
		r := buyerReport{id: p.GetID(), steps: route.Steps, tick: gs.clock.CurrentTick(), market: *p.Market()}
		if gs.npcs != nil {
			for _, s := range gs.npcs.GetList() {
				if s.TraderAmount() == 0 {
					continue
				}
				dest, ok := s.DestinationTown()
				if !ok || dest.GetID() != r.id {
					continue
				}
				d := int(p.HeatMap.GetCost(s.GetPos()))
				old := r.incoming[s.TraderGood()]
				if old.amount == 0 || d < old.distance {
					r.incoming[s.TraderGood()] = shipmentReport{s.GetName(), s.TraderAmount(), d}
				}
			}
		}
		gs.buyers = append(gs.buyers, r)
	}
}

func (gs *GameState) freightTip(r buyerReport) (freightTip, bool) {
	return gs.bestLot(*gs.dockTown.Market(), r)
}

func (gs *GameState) bestLot(origin economy.TownMarket, r buyerReport) (freightTip, bool) {
	budget := gs.spendableGold()
	var best freightTip
	found := false
	for _, g := range economy.AllGoods {
		buy, hold, gold := origin, gs.hold.Cargo, budget
		if economy.BuyFromTown(&buy, &hold, &gold, gs.economyCfg, g, 5) != 5 {
			continue
		}
		proceeds := func(m economy.TownMarket, c economy.CargoHold) int {
			total := 0
			economy.SellToTown(&m, &c, &total, gs.economyCfg, g, 5)
			return total
		}
		cost, bid := budget-gold, proceeds(r.market, hold)
		if found && bid-cost <= best.bid-best.cost {
			continue
		}
		best = freightTip{good: g, cost: cost, bid: bid, rivalBid: bid}
		if n := r.incoming[g].amount; n > 0 {
			m := r.market
			m.SetStock(g, m.Stock(g)+n, gs.economyCfg)
			best.rivalBid = proceeds(m, hold)
		}
		found = true
	}
	return best, found
}

func (gs *GameState) buyerScreen() overlayScreen {
	s := overlayScreen{title: "Nearby buyers", subtitle: "Best five crates to carry to each port"}
	for i, r := range gs.buyers {
		port := gs.towns.GetByID(r.id)
		row := overlayRow{kind: rowCallout, accentColor: colorBrass, text: fmt.Sprintf("%s · %d tiles", port.GetName(), r.steps), subtext: "No five-crate lot fits your hold and budget."}
		tip, ok := gs.freightTip(r)
		switch {
		case gs.portClosed(port):
			row.subtext = gs.portRefusal(port)
		case ok:
			row.text += fmt.Sprintf(" · 5 %s cost %dg, sell for %dg", strings.ToLower(tip.good.Label()), tip.cost, tip.bid)
			row.subtext = "You’d " + profitWord(tip.bid-tip.cost)
			if rival := r.incoming[tip.good]; tip.rivalBid != tip.bid {
				row.subtext += fmt.Sprintf(", or %s if %s lands %d first", profitWord(tip.rivalBid-tip.cost), rival.name, rival.amount)
			}
			row.subtext += "."
			if tip.bid > tip.cost {
				row.accentColor = colorGood
			}
			row.buttons = []overlayAction{{label: fmt.Sprintf("Mark (%d)", i+1), style: btnInfo, do: func() { gs.markBuyer(i) }}}
		}
		s.rows = append(s.rows, row)
	}
	s.rows = append(s.rows, overlayRow{text: "Prices as of your arrival, before wages and food. Marking a buyer picks the goods but doesn’t buy them."},
		overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMerchant) }}}})
	return s
}

func profitWord(gold int) string {
	switch {
	case gold > 0:
		return fmt.Sprintf("make %dg", gold)
	case gold < 0:
		return fmt.Sprintf("lose %dg", -gold)
	}
	return "break even"
}

func (gs *GameState) markBuyer(i int) {
	if i < 0 || i >= len(gs.buyers) {
		return
	}
	r := gs.buyers[i]
	tip, ok := gs.freightTip(r)
	if !ok || gs.portClosed(gs.towns.GetByID(r.id)) {
		return
	}
	quote := fmt.Sprintf("5 %s · Sell for %dg", tip.good.Label(), tip.bid)
	if r.incoming[tip.good].amount > 0 {
		quote += fmt.Sprintf("\n%dg if a rival lands first", tip.rivalBid)
	}
	gs.clearCourse()
	gs.markedLead = tavern.Rumor{TownID: r.id, HeardAt: r.tick, Quote: quote, Text: "Dock report · " + quote}
	gs.merchantSel = slices.Index(economy.AllGoods, tip.good)
	gs.merchantQty = 5
	gs.openDockPage(dockPageMerchant)
}
