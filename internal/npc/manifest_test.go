package npc

import (
	"math/rand/v2"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestManifestDepartureAndDelivery(t *testing.T) {
	cfg := economy.DefaultConfig()
	chart := world.Init(zap.NewNop().Sugar(), rand.New(rand.NewPCG(42, 2)), common.WideSea)
	pos := func(x int) common.Coordinates { return common.Coordinates{X: x, Y: 10} }
	for x := 11; x < 36; x++ {
		chart.SetPositionType(pos(x), common.TerrainTypeDeepWater)
	}
	towns := town.TestTownsWith(town.NewChartedTownForTest(pos(10), chart, cfg), town.NewChartedTownForTest(pos(36), chart, cfg))
	a, b := &towns.GetTowns()[0], &towns.GetTowns()[1]
	for _, g := range economy.AllGoods {
		low, high := cfg.StockRange(g)
		a.Market().SetStock(g, high, cfg)
		b.Market().SetStock(g, low, cfg)
	}
	board := map[string]Report{b.GetID(): Sighting(b, "Ada", 1)}
	seals := map[string]int{}
	for voyage := range 120 {
		from, to := *a, *b
		n := NewForTest(pos(11), from, to)
		n.shipment = voyage
		next := TestNpcsWith().roam(&n, &from, towns, board, cfg, economy.GoodCloth, 15, chart.IsPassableByBoat)
		if next != b || n.extra == (economy.Manifest{}) || n.LoadSize() > n.vessel.Specs().Hold {
			t.Fatal("missed a paying lot or overloaded the ship", n.Manifest(), n.Parcel())
		}
		n.agenda = Agenda{tradeRoute: []town.Town{to, from}}
		seals[n.Parcel().Kind]++
		if TestNpcsWith(n).departed(&from, &to) != n.Manifest() {
			t.Fatal("next captain ignored freight already underway")
		}
		for g, units := range n.Manifest() {
			good := economy.Good(g)
			if from.Market().Stock(good)+units != a.Market().Stock(good) {
				t.Fatal("cargo was not paid out of local stock", n.Manifest())
			}
		}
		n.AnswerDemand(99)
		hold := economy.NewCargoHold(2)
		var order economy.Manifest
		order[n.TraderGood()] = 1
		for g, units := range n.extra {
			if units > 0 {
				order[g] = 1
			}
		}
		bad := CargoOrder{Goods: order}
		bad.Goods[n.TraderGood()]++
		before := n.Manifest()
		if n.TransferManifest(&hold, bad, false, true) || n.Manifest() != before || hold.Total() != 0 || n.Response() != Yielded {
			t.Fatal("an oversized claim partially settled")
		}
		if !n.TransferManifest(&hold, CargoOrder{Goods: order}, false, true) || hold.TotalStolen() != 2 {
			t.Fatal("failed to rob both lots")
		}
		want := n.Manifest()
		n.dumpCargoAtTown(&to, cfg)
		n.dumpCargoAtTown(&to, cfg)
		for g, units := range want {
			good := economy.Good(g)
			if to.Market().Stock(good) != b.Market().Stock(good)+units || n.LoadSize() != 0 {
				t.Fatal("delivered missing or duplicate cargo")
			}
		}
	}
	t.Log("Seals on 120 paying passages", seals)
	if len(seals) != 4 || seals[""] < 90 {
		t.Fatal("private consignments should be occasional", seals)
	}
}
