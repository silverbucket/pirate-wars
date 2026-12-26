package npc

import (
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/town"
)

// Sell the incoming shipment, then take the most profitable single load.
// Simulate both ends one unit at a time. Only the purchase happens now.
// Captains sail empty when there's no margin, keeping the route open.
func (n *Npc) tradeAt(port, destination *town.Town, cfg economy.Config, preferred economy.Good, limit int) {
	if port == nil {
		return
	}
	incoming, unloading := n.traderGood, n.traderAmount > 0
	n.dumpCargoAtTown(port, cfg)
	n.shipment++
	n.response = NoDemand
	if destination == nil {
		return
	}
	// For a long leg, price in up to three nights of local production and demand.
	// Later deliveries and changes of wind are unknown.
	forecast := *destination
	a, b := port.GetPos(), destination.GetPos()
	for range min(3, max(a.X-b.X, b.X-a.X, a.Y-b.Y, b.Y-a.Y)/80) {
		forecast.AdvanceMarket(cfg)
	}
	best := 0
	for i := range economy.AllGoods {
		g := economy.AllGoods[(int(preferred)+i)%len(economy.AllGoods)]
		if unloading && g == incoming {
			continue
		}
		from, to := *port.Market(), *forecast.Market()
		profit := 0
		for qty := 1; qty <= limit && !economy.IsShortOnGood(cfg, from.Stock(g), g); qty++ {
			cost := from.BuyPrice(g)
			margin := to.SellPrice(g, cfg) - cost
			if cost <= 0 || margin <= 0 || from.Stock(g) == 0 {
				break
			}
			profit += margin
			if profit > best {
				best, n.traderGood, n.traderAmount = profit, g, qty
			}
			from.SetStock(g, from.Stock(g)-1, cfg)
			to.SetStock(g, to.Stock(g)+1, cfg)
		}
	}
	if best > 0 {
		market := port.Market()
		market.SetStock(n.traderGood, market.Stock(n.traderGood)-n.traderAmount, cfg)
	}
}
