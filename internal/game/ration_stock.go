package game

import "pirate-wars/internal/economy"

// Issued food from the opening outfit, older saves or gifts is already in
// the galley. Only unopened cargo can be traded. Never count a barrel twice.
func (gs *GameState) rations() int {
	return gs.stores.Food + gs.hold.Cargo.Amount(economy.GoodProvisions)
}

func (gs *GameState) rationRoom() int {
	return gs.hold.Cargo.Fits(economy.GoodProvisions)
}

// A positive change loads a whole gift. A negative change draws from
// the galley first, then opens as many barrels as the cook needs.
func (gs *GameState) changeRations(delta int) bool {
	if delta < -gs.rations() || delta > gs.rationRoom() {
		return false
	}
	if delta > 0 {
		gs.hold.Cargo.Add(economy.GoodProvisions, delta)
		return true
	}
	n := -delta
	issued := min(n, gs.stores.Food)
	gs.stores.Food -= issued
	if n > issued {
		gs.hold.Cargo.Remove(economy.GoodProvisions, n-issued)
		if gs.dockTown != nil {
			gs.checkContrabandLot()
		}
	}
	return true
}

func (gs *GameState) openProvisions() {
	gs.openDockPage(dockPageMerchant)
	gs.chooseGoods(int(economy.GoodProvisions))
	gs.merchantQty = 1
}

// Estimate replacement value at the quay. A sold-out market still has a
// scarcity price, even though its merchant cannot fill an order today.
func (gs *GameState) rationCost(n int) int {
	const g = economy.GoodProvisions
	if gs.dockTown == nil {
		return gs.economyCfg.Price(g) * n
	}
	return gs.rationCostFrom(gs.dockTown.Market().Stock(g), n)
}

func (gs *GameState) rationCostFrom(stock, n int) int {
	const g = economy.GoodProvisions
	var m economy.TownMarket
	m.SetStock(g, stock, gs.economyCfg)
	cost := 0
	for range n {
		cost += m.BuyPrice(g)
		m.SetStock(g, m.Stock(g)-1, gs.economyCfg)
	}
	return cost
}

// Preview on copies so an order respects the same changing prices, hold
// and stock as a manual purchase, with a separate departure budget.
func (gs *GameState) rationQuote(want, budget int) (buy, cost int) {
	if gs.dockTown == nil || want <= 0 || budget <= 0 {
		return 0, 0
	}
	m, hold, gold := *gs.dockTown.Market(), gs.hold.Cargo, budget
	buy = economy.BuyFromTown(&m, &hold, &gold, gs.economyCfg, economy.GoodProvisions, want)
	return buy, budget - gold
}

func (gs *GameState) purchaseRations(n int, event logEvent) bool {
	buy, cost := gs.rationQuote(n, gs.spendableGold())
	if n <= 0 || buy != n {
		return false
	}
	economy.BuyFromTown(gs.dockTown.Market(), &gs.hold.Cargo, &gs.hold.Gold, gs.economyCfg, economy.GoodProvisions, n)
	gs.record(logEntry{Event: event, Gold: -cost})
	return true
}
