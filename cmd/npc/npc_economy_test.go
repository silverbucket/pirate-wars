package npc

import (
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/town"
)

func TestTraderDumpsOneGoodAtTown(t *testing.T) {
	cfg := economy.DefaultConfig()
	marketTown := town.NewTownForTest(common.Coordinates{X: 3, Y: 4}, cfg)
	startStock := marketTown.Market().Stock(economy.GoodPowder)

	n := &Npc{}
	n.SetTestState("Trader", marketTown, economy.GoodPowder, 9)

	n.dumpCargoAtTown(&marketTown, cfg)

	if n.TraderAmount() != 0 {
		t.Fatalf("trader cargo = %d, want 0 after dump", n.TraderAmount())
	}
	if got := marketTown.Market().Stock(economy.GoodPowder); got != startStock+9 {
		t.Fatalf("town stock = %d, want %d", got, startStock+9)
	}
}

func TestTradeRouteNeedsSeparateBerths(t *testing.T) {
	cfg := economy.DefaultConfig()
	a := town.NewTownForTest(common.Coordinates{X: 3, Y: 4}, cfg)
	b := town.NewTownForTest(common.Coordinates{X: 5, Y: 4}, cfg)
	shared := common.Coordinates{X: 4, Y: 4}
	if separatePorts(a, b, func(p common.Coordinates) bool { return p == shared }) {
		t.Fatal("trader could unload at both towns from one berth")
	}
	if !separatePorts(a, b, func(p common.Coordinates) bool { return p.X != 4 }) {
		t.Fatal("shared land is not a berth")
	}
}

func TestTradeAtUsesLocalSurplusAndMarginalPrices(t *testing.T) {
	cfg := economy.DefaultConfig()
	a := town.NewTownForTest(common.Coordinates{X: 1, Y: 1}, cfg)
	b := town.NewTownForTest(common.Coordinates{X: 20, Y: 1}, cfg)
	for _, g := range economy.AllGoods {
		lo, hi := cfg.StockRange(g)
		a.Market().SetStock(g, hi, cfg)
		b.Market().SetStock(g, lo, cfg)
	}
	before := *b.Market()
	n := Npc{traderGood: economy.GoodPowder, traderAmount: 6, response: Claimed}
	n.tradeAt(&a, &b, cfg, economy.GoodRum, 15)
	if n.Shipment() != 1 || n.Response() != NoDemand || n.TraderGood() != economy.GoodCloth || n.TraderAmount() != 10 {
		t.Fatalf("unexpected return shipment %d %s", n.TraderAmount(), n.TraderGood())
	}
	if *b.Market() != before || a.Market().Stock(economy.GoodPowder) != 41 || a.Market().Stock(economy.GoodRum) != 40 || a.Market().Stock(economy.GoodCloth) != 28 {
		t.Fatalf("expected one delivery and one purchase, got %+v and %+v", a.Market(), b.Market())
	}
	n.tradeAt(&b, &a, cfg, economy.GoodRum, 15)
	if n.Shipment() != 2 || n.TraderAmount() != 0 || b.Market().Stock(economy.GoodCloth) != 22 {
		t.Fatal("expected an empty return from a shortage")
	}
}

func TestMerchantAnticipatesDemandWithoutChangingDestination(t *testing.T) {
	cfg := economy.DefaultConfig()
	a := town.NewTownForTest(common.Coordinates{X: 1, Y: 1}, cfg)
	b := town.NewTownForTest(common.Coordinates{X: 241, Y: 1}, cfg)
	a.Market().SetStock(economy.GoodRum, 30, cfg)
	b.Market().SetStock(economy.GoodRum, 22, cfg)
	for _, g := range []economy.Good{economy.GoodPowder, economy.GoodCloth} {
		a.Market().SetStock(g, 0, cfg)
	}
	before := *b.Market()
	n := Npc{}
	n.tradeAt(&a, &b, cfg, economy.GoodPowder, 2)
	if *b.Market() != before || n.TraderAmount() != 2 || n.TraderGood() != economy.GoodRum || a.Market().Stock(economy.GoodRum) != 28 {
		t.Fatalf("expected two rum for future demand, got %d %s", n.TraderAmount(), n.TraderGood())
	}
}
