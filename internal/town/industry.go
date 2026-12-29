package town

import "pirate-wars/internal/economy"

// Nearby ports share an industry. A boundary should be close enough to
// cross on a provisioning run. Derive it from the chart so loading a voyage
// never needs a new roll or a second copy of local stock.
const regionSize = 36
const turnover = 14

type Industry struct {
	Product, Demand economy.Good
}

func (t *Town) Industry() Industry {
	p := t.GetPos()
	switch (p.X/regionSize + p.Y/regionSize) % 3 {
	case 0:
		return Industry{economy.GoodPowder, economy.GoodRum}
	case 1:
		return Industry{economy.GoodCloth, economy.GoodPowder}
	default:
		return Industry{economy.GoodRum, economy.GoodCloth}
	}
}

// MonthlyChange reports actual units, including a partial month's output
// near capacity. A delivery above the local production cap stays in port.
func (t *Town) MonthlyChange(cfg economy.Config) (made, used int) {
	industry := t.Industry()
	_, capacity := cfg.StockRange(industry.Product)
	return min(turnover, max(0, capacity-t.market.Stock(industry.Product))), min(turnover, t.market.Stock(industry.Demand))
}

func (t *Town) AdvanceMarket(cfg economy.Config) {
	industry := t.Industry()
	made, used := t.MonthlyChange(cfg)
	t.market.AddStock(industry.Product, made)
	t.market.RemoveStock(industry.Demand, used)
	t.advanceFreight(cfg)
	t.market.RecalcBuyPrices(cfg)
}

func (ts *Towns) AdvanceMarkets(cfg economy.Config) {
	for i := range ts.list {
		ts.list[i].AdvanceMarket(cfg)
	}
}
