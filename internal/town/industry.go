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

// Only ports already buying powder supply a garrison.
func (t *Town) Demand(campaign bool) int {
	if campaign && t.Industry().Demand == economy.GoodPowder {
		return turnover + 7
	}
	return turnover
}

// MonthlyChange reports actual units, including a partial month's output
// near capacity. A delivery above the local production cap stays in port.
func (t *Town) MonthlyChange(cfg economy.Config) (made, used int) {
	return t.monthlyChange(cfg, false)
}

func (t *Town) monthlyChange(cfg economy.Config, campaign bool) (made, used int) {
	industry := t.Industry()
	_, capacity := cfg.StockRange(industry.Product)
	if t.Harbour.Warehouse == Developed {
		capacity += ExtraStorage
	}
	return min(turnover, max(0, capacity-t.market.Stock(industry.Product))), min(t.Demand(campaign), t.market.Stock(industry.Demand))
}

// AdvanceMarket applies the same draw to live markets and reported stock.
// Forecasts without treaty information assume ordinary demand.
func (t *Town) AdvanceMarket(cfg economy.Config, campaign bool) {
	industry := t.Industry()
	made, used := t.monthlyChange(cfg, campaign)
	t.market.AddStock(industry.Product, made)
	t.market.RemoveStock(industry.Demand, used)
	t.advanceFreight(cfg)
	t.market.RecalcBuyPrices(cfg)
}

func (ts *Towns) AdvanceMarkets(cfg economy.Config) {
	for i := range ts.list {
		ts.list[i].AdvanceMarket(cfg, false)
	}
}
