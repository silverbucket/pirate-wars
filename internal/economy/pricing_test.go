package economy

import "testing"

func TestSellPriceAtBuyIsNinetyPercent(t *testing.T) {
	cfg := DefaultConfig()
	buy := 10
	got := SellPriceAtBuy(buy, cfg.SellPercent)
	if got != 9 {
		t.Fatalf("sell price = %d, want 9", got)
	}
}

func TestBuyPriceAtStockBands(t *testing.T) {
	cfg := DefaultConfig()
	min, max := cfg.StockRange(GoodRum)

	scarce := BuyPriceAtStock(cfg, GoodRum, min, min, max)
	plenty := BuyPriceAtStock(cfg, GoodRum, max, min, max)
	if scarce != 7 || plenty != 2 {
		t.Fatalf("scarce=%d plenty=%d, want 7 and 2 for rum base 5", scarce, plenty)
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
		want := 5
		if g == GoodIndigo {
			want = 2 // Two luxury crates are all a starting purse can afford.
		}
		if bought != want || sold != want {
			t.Fatalf("%s shipment bought %d and sold %d, want %d each", g, bought, sold, want)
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

func TestFreightRace(t *testing.T) {
	cfg := LoadConfig("../../economy.cfg")
	if cfg != DefaultConfig() {
		t.Fatal("packaged and fallback economy differ")
	}
	for _, rival := range []int{0, 8} {
		for _, batch := range []int{1, 5} {
			var seller, buyer TownMarket
			seller.SetStock(GoodCloth, 38, cfg)
			buyer.SetStock(GoodCloth, 12, cfg)
			cargo := NewCargoHold(20)
			gold := 50
			for i := 0; i < 5; i += batch {
				if BuyFromTown(&seller, &cargo, &gold, cfg, GoodCloth, batch) != batch {
					t.Fatal("short purchase")
				}
			}
			if gold != 35 || seller.Stock(GoodCloth) != 33 {
				t.Fatalf("cloth cost %dg", 50-gold)
			}
			buyer.SetStock(GoodCloth, buyer.Stock(GoodCloth)+rival, cfg)
			gold -= 3 // One month's share of the two-month payroll.
			for i := 0; i < 5; i += batch {
				if SellToTown(&buyer, &cargo, &gold, cfg, GoodCloth, batch) != batch {
					t.Fatal("short sale")
				}
			}
			gold -= 2 // Replace the ration.
			want := 67
			if rival != 0 {
				want = 57
			}
			if gold != want || buyer.Stock(GoodCloth) != 17+rival || cargo.Amount(GoodCloth) != 0 {
				t.Fatalf("rival %d, batch %d: %dg, want %dg", rival, batch, gold, want)
			}
		}
	}
}
