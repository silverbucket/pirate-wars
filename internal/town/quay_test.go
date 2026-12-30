package town

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
)

func TestDevelopedWarehouse(t *testing.T) {
	cfg := economy.DefaultConfig()
	p := NewTownForTest(common.Coordinates{X: 1, Y: 1}, cfg)
	i := p.Industry()
	_, capacity := cfg.StockRange(i.Product)
	p.market.SetStock(i.Product, capacity, cfg)
	p.market.SetStock(i.Demand, 0, cfg)
	settle := func(lot int) {
		p.market.AddStock(i.Demand, lot)
		p.SettleMonth(cfg, false)
		if !p.Harbour.Valid() {
			t.Fatalf("invalid harbour after %d: %+v", lot, p.Harbour)
		}
	}
	season := func() {
		for _, n := range []int{5, 0, 5, 0, 5, 0} {
			settle(n)
		}
	}
	settle(180)
	for range 11 {
		settle(0)
	}
	if p.Harbour.Warehouse != Landing || p.Harbour.PreviousGood || p.Harbour.PreviousBad {
		t.Fatal("one bulk sale built a warehouse or fed people were counted as short")
	}
	season()
	for range SeasonMonths {
		p.market.AddStock(i.Demand, 5)
		p.market.RemoveStock(i.Demand, 5)
		settle(0)
	}
	season()
	if p.Harbour.Warehouse != Landing {
		t.Fatal("round trip or interrupted streak built a warehouse")
	}
	season()
	if p.Harbour.Warehouse != Developed || p.market.Stock(i.Product) != capacity+ExtraStorage {
		t.Fatal("two seasons did not expand export storage")
	}
	cost := func(m economy.TownMarket) int {
		h := economy.NewCargoHold(20)
		gold := 500
		if economy.BuyFromTown(&m, &h, &gold, cfg, i.Product, 20) != 20 {
			t.Fatal("could not load a sloop")
		}
		return 500 - gold
	}
	plain := p.market
	plain.SetStock(i.Product, capacity, cfg)
	if cost(p.market) >= cost(plain) {
		t.Fatal("the warehouse made no difference to a returning buyer")
	}
	for range 11 {
		settle(0)
	}
	if p.Harbour.Warehouse != Developed {
		t.Fatal("one poor season closed the warehouse")
	}
	settle(0)
	if p.Harbour.Warehouse != Idle || p.market.Stock(i.Product) != capacity+ExtraStorage {
		t.Fatal("lost the warehouse or discarded surplus")
	}
	p.market.SetStock(i.Product, capacity-2, cfg)
	settle(5)
	if p.market.Stock(i.Product) != capacity {
		t.Fatal("idle warehouse changed basic output")
	}
	for _, n := range []int{0, 5, 0, 5, 0} {
		settle(n)
	}
	if p.Harbour.Warehouse != Developed {
		t.Fatal("trade failed to reopen the warehouse")
	}
}

// Act through market inventory on both sides. A ship buying its own
// delivery back, or reselling the local export, cannot fund a project.
func TestIndependentFacilities(t *testing.T) {
	cfg := economy.DefaultConfig()
	for _, deep := range []bool{false, true} {
		p := NewTownForTest(common.Coordinates{X: 1, Y: 1}, cfg)
		p.deep = deep
		i, h := p.Industry(), &p.Harbour
		_, capacity := cfg.StockRange(i.Product)
		p.market.SetStock(i.Product, capacity, cfg)
		p.market.SetStock(i.Demand, 0, cfg)
		h.ExportOpening = capacity
		season := func(supply, export bool) {
			for range SeasonMonths {
				p.market.AddStock(i.Demand, SupplyLot)
				if !supply {
					p.market.RemoveStock(i.Demand, SupplyLot)
				}
				if p.market.RemoveStock(i.Product, SupplyLot) != SupplyLot {
					t.Fatal("empty export shelf")
				}
				if !export {
					p.market.AddStock(i.Product, SupplyLot)
				}
				p.SettleMonth(cfg, false)
			}
			if !h.Valid() || !h.Facilities.Valid(deep) {
				t.Fatal("invalid harbour", *h)
			}
		}
		season(false, false)
		season(false, false)
		if h.Facilities != (Facilities{}) {
			t.Fatal("circular trade funded construction")
		}
		season(false, true)
		season(false, true)
		if h.Quay != Developed || h.Warehouse != Landing || p.market.Stock(i.Product) != capacity {
			t.Fatal("loading should build only a quay", *h)
		}
		for range 5 {
			season(true, true)
		}
		if h.Warehouse != Developed || h.Boatyard != Developed || h.Quay != Developed || p.market.Stock(i.Product) != capacity+ExtraStorage ||
			(h.DeepQuay == Developed) != deep || (h.Shipyard == Developed) != deep {
			t.Fatal("wrong facilities", *h)
		}
		season(false, true)
		season(false, true)
		if h.Warehouse != Idle || h.Quay != Developed || h.Boatyard != Idle {
			t.Fatal("shortages stopped export work", *h)
		}
		season(true, false)
		season(true, false)
		if h.Warehouse != Developed || h.Quay != Idle || h.Boatyard != Developed {
			t.Fatal("idle wharf closed storage", *h)
		}
		season(true, true)
		if h.Quay != Developed || (h.Shipyard == Developed) != deep {
			t.Fatal("trade failed to reopen the yards", *h)
		}
	}
}
