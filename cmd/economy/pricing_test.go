package economy

import "testing"

func TestSellPriceAtBuyIsEightyPercent(t *testing.T) {
	cfg := DefaultConfig()
	buy := 10
	got := SellPriceAtBuy(buy, cfg.SellPercent)
	if got != 8 {
		t.Fatalf("sell price = %d, want 8", got)
	}
}

func TestBuyPriceAtStockBands(t *testing.T) {
	cfg := DefaultConfig()
	min, max := cfg.StockRange(GoodRum)

	scarce := BuyPriceAtStock(cfg, GoodRum, min, min, max)
	plenty := BuyPriceAtStock(cfg, GoodRum, max, min, max)
	if scarce != 6 || plenty != 3 {
		t.Fatalf("scarce=%d plenty=%d, want 6 and 3 for rum base 5", scarce, plenty)
	}
}

func TestShortageRoutesRewardSmallShipments(t *testing.T) {
	cfg := LoadConfig("../../economy.cfg")
	for _, g := range AllGoods {
		lo, hi := cfg.StockRange(g)
		var origin, dest TownMarket
		origin.SetStock(g, hi-2, cfg)
		dest.SetStock(g, lo+cfg.ShortStockSlack, cfg)
		cargo := NewCargoHold(cfg.CargoCapacity)
		gold := cfg.StartingGold
		bought := BuyFromTown(&origin, &cargo, &gold, cfg, g, 5)
		sold := SellToTown(&dest, &cargo, &gold, cfg, g, 5)
		if bought != 5 || sold != 5 {
			t.Fatalf("%s shipment bought %d and sold %d, want five each", g, bought, sold)
		}
		if gold <= cfg.StartingGold {
			t.Errorf("%s shipment earned %d gold", g, gold-cfg.StartingGold)
		}
	}
}

func TestBulkTradesCannotProfitAtSamePort(t *testing.T) {
	cfg := DefaultConfig()
	for _, g := range AllGoods {
		lo, hi := cfg.StockRange(g)
		for stock := lo; stock <= hi; stock++ {
			var market TownMarket
			market.SetStock(g, stock, cfg)
			cargo := NewCargoHold(cfg.CargoCapacity)
			gold := cfg.StartingGold
			bought := BuyFromTown(&market, &cargo, &gold, cfg, g, cargo.Capacity())
			sold := SellToTown(&market, &cargo, &gold, cfg, g, bought)
			if bought == 0 || sold != bought || gold > cfg.StartingGold {
				t.Errorf("%s at stock %d: bought %d sold %d, gold %d", g, stock, bought, sold, gold)
				break
			}
		}
	}
}
