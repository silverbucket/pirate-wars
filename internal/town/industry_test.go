package town

import (
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"testing"
)

func TestRegionalIndustry(t *testing.T) {
	cfg := economy.DefaultConfig()
	ports := TestTownsWith(
		NewTownForTest(common.Coordinates{X: 1, Y: 1}, cfg),
		NewTownForTest(common.Coordinates{X: 35, Y: 35}, cfg),
		NewTownForTest(common.Coordinates{X: 36, Y: 1}, cfg),
		NewTownForTest(common.Coordinates{X: 36, Y: 36}, cfg))
	for i := range ports.list {
		p := &ports.list[i]
		for _, g := range economy.AllGoods {
			p.market.SetStock(g, 16, cfg)
		}
	}
	ports.AdvanceMarkets(cfg)
	for i, want := range [][3]int{{2, 30, 16}, {2, 30, 16}, {16, 2, 30}, {30, 16, 2}} {
		m := ports.list[i].Market()
		for g, n := range want {
			good := economy.Good(g)
			lo, hi := cfg.StockRange(good)
			if m.Stock(good) != n || m.BuyPrice(good) != economy.BuyPriceAtStock(cfg, good, n, lo, hi) {
				t.Fatalf("port %d %s: %v", i, good, m)
			}
		}
	}
	m := ports.list[0].Market()
	m.SetStock(economy.GoodPowder, cfg.PowderStockMax-1, cfg)
	m.SetStock(economy.GoodRum, 2, cfg)
	ports.AdvanceMarkets(cfg)
	if m.Stock(economy.GoodPowder) != cfg.PowderStockMax || m.Stock(economy.GoodRum) != 0 {
		t.Fatal("failed to limit local output or consumption")
	}
	m.SetStock(economy.GoodPowder, cfg.PowderStockMax+5, cfg)
	ports.AdvanceMarkets(cfg)
	if m.Stock(economy.GoodPowder) != cfg.PowderStockMax+5 || m.Stock(economy.GoodRum) != 0 {
		t.Fatal("lost delivered surplus or consumed nonexistent stock")
	}
}
