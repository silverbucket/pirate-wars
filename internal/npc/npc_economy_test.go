package npc

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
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

func TestBestLoadUsesLocalSurplusAndMarginalPrices(t *testing.T) {
	cfg := economy.DefaultConfig()
	a := town.NewTownForTest(common.Coordinates{X: 1, Y: 1}, cfg)
	b := town.NewTownForTest(common.Coordinates{X: 20, Y: 1}, cfg)
	for _, g := range economy.AllGoods {
		lo, hi := cfg.StockRange(g)
		a.Market().SetStock(g, hi, cfg)
		b.Market().SetStock(g, lo, cfg)
	}
	before, far := *a.Market(), *b.Market()
	// Only the original three prices were observed in a legacy report.
	legacy := Report{}.Goods()
	got := bestLoad(&a, &b, economy.Manifest{}, 19, cfg, economy.GoodRum, economy.GoodPowder, 15, legacy)
	if got.good != economy.GoodCloth || got.amount < 5 || got.profit < leastMargin*got.amount {
		t.Fatalf("unexpected load %+v", got)
	}
	// A load already bound there leaves less room for the next captain.
	if after := bestLoad(&a, &b, economy.Manifest{economy.GoodCloth: 10}, 19, cfg, economy.GoodRum, economy.GoodPowder, 15, legacy); after.profit >= got.profit {
		t.Fatalf("ignored the ship ahead: %+v after %+v", after, got)
	}
	if empty := bestLoad(&b, &a, economy.Manifest{}, 19, cfg, economy.GoodRum, -1, 15, legacy); empty.amount != 0 {
		t.Fatalf("bought from a shortage: %+v", empty)
	}
	// A fresh report opens new trades. A limit of five spaces allows
	// at most two heavy cases, even when shelves and margin allow more.
	medicine := economy.GoodMedicine
	if fresh := bestLoad(&a, &b, economy.Manifest{}, 19, cfg, medicine, -1, 5, []economy.Good{medicine}); fresh.good != medicine || fresh.amount != 2 {
		t.Fatalf("wrong medicine load: %+v", fresh)
	}
	if *a.Market() != before || *b.Market() != far {
		t.Fatal("weighing a load changed a market")
	}
}
