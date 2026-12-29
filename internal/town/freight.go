package town

import "pirate-wars/internal/economy"

// The chart's placement order survives a reload. Rotate a second product
// and buyer through it, so even the older sixteen-port sea has at least two
// of each. Keep the existing regional industries and opening fleets intact.
func (t *Town) seedFreight(i int, cfg economy.Config) {
	goods := economy.AllGoods[economy.GoodProvisions:]
	t.freight = Industry{goods[i%len(goods)], goods[(i+1)%len(goods)]}
	for _, g := range goods {
		low, high := cfg.StockRange(g)
		stock := (low + high) / 2
		switch g {
		case t.freight.Product:
			stock = high
		case t.freight.Demand:
			stock = low
		}
		t.market.SetStock(g, stock, cfg)
	}
}

func (t *Town) Freight() Industry { return t.freight }

func (t *Town) advanceFreight(cfg economy.Config) {
	export, demand := t.freight.Product, t.freight.Demand
	if export == demand {
		return // Isolated ports without a chart.
	}
	rate := func(g economy.Good) int {
		switch g {
		case economy.GoodTimber:
			return 36
		case economy.GoodIndigo:
			return 3
		}
		return turnover
	}
	_, high := cfg.StockRange(export)
	t.market.AddStock(export, min(rate(export), high-t.market.Stock(export)))
	t.market.RemoveStock(demand, rate(demand))
}
