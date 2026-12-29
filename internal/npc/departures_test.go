package npc

import (
	"math/rand/v2"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestStartingFreightComesFromEachPort(t *testing.T) {
	cfg := economy.DefaultConfig()
	logger := zap.NewNop().Sugar()
	chart := world.Init(logger, rand.New(rand.NewPCG(42, 2)), common.WideSea)
	towns := town.Init(chart, logger, cfg, rand.New(rand.NewPCG(42, 3)))
	if towns == nil {
		t.Fatal("missing test chart")
	}
	ports := towns.GetTowns()
	for i, p := range ports {
		product := p.Industry().Product
		low, high := cfg.StockRange(product)
		if i == 0 {
			high = low
		}
		ports[i].Market().SetStock(product, high, cfg)
	}
	opening := towns.Clone()
	var ids ship.Counter
	occupied := map[common.Coordinates]bool{chart.ReserveDeepWaterSpawn(): true}
	ships := Init(towns, chart, logger, cfg, rand.New(rand.NewPCG(42, 4)), &ids).GetList()
	if len(ships) != common.WideSea.Traders {
		t.Fatalf("got %d ships", len(ships))
	}
	for i, n := range ships {
		p := n.Passage()
		if occupied[n.GetPos()] || !chart.SpawnReserved(n.GetPos()) || !chart.IsPassableByBoat(n.GetPos()) {
			t.Fatalf("invalid spawn %+v", p)
		}
		occupied[n.GetPos()] = true
		if i < len(ports) && (p.Origin != ports[i].GetID() || (p.Amount == 0) != (i == 0)) {
			t.Fatalf("incorrect departure from port %d: %+v", i, p)
		}
		from := opening.GetByID(p.Origin)
		if p.Origin == p.Destination || p.Good != from.Industry().Product || p.Amount > n.vessel.Specs().Hold {
			t.Fatalf("bad shipment %+v", p)
		}
		if from.Market().RemoveStock(p.Good, p.Amount) != p.Amount {
			t.Fatalf("created cargo out of thin air: %+v", p)
		}
		from.Market().RecalcBuyPrices(cfg)
	}
	for _, p := range ports {
		if *p.Market() != *opening.GetByID(p.GetID()).Market() {
			t.Fatalf("stock or prices disagree with departing ships at %s", p.GetID())
		}
	}
}

func TestNearestPassageUsesWaterAndBreaksTiesByID(t *testing.T) {
	cfg := economy.DefaultConfig()
	chart := world.Init(zap.NewNop().Sugar(), rand.New(rand.NewPCG(1, 2)), common.WideSea)
	// A one-tile channel. A third buyer two tiles south is across dry land.
	for x := 8; x <= 22; x++ {
		for y := 8; y <= 14; y++ {
			var tile common.TerrainType = common.TerrainTypeBeach
			if y == 10 && x >= 10 && x <= 20 || y == 12 && x == 15 {
				tile = common.TerrainTypeDeepWater
			}
			chart.SetPositionType(common.Coordinates{X: x, Y: y}, tile)
		}
	}
	home := town.NewTownForTest(common.Coordinates{X: 15, Y: 9}, cfg)
	west := town.NewTownForTest(common.Coordinates{X: 9, Y: 10}, cfg)
	east := town.NewTownForTest(common.Coordinates{X: 21, Y: 10}, cfg)
	south := town.NewTownForTest(common.Coordinates{X: 15, Y: 13}, cfg)
	berths := map[common.Coordinates]*town.Town{
		{X: 15, Y: 10}: &home, {X: 10, Y: 10}: &west, {X: 20, Y: 10}: &east, {X: 15, Y: 12}: &south,
	}
	var search passageSearch
	dest, path := search.nearest(&home, chart, berths)
	if dest != &west || len(path) != 6 || path[len(path)/2] != (common.Coordinates{X: 13, Y: 10}) {
		t.Fatalf("wrong route: %v", path)
	}
}
