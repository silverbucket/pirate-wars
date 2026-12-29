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

func TestNewsTravelsWithTheShip(t *testing.T) {
	cfg := economy.DefaultConfig()
	port := func(x int) *town.Town {
		p := town.NewTownForTest(common.Coordinates{X: x, Y: 5}, cfg)
		return &p
	}
	a, b, c := port(5), port(15), port(25)
	news := make(News)
	news.Tell(a.GetID(), Sighting(c, "Ada", 10))
	ship := NewForTest(common.Coordinates{X: 6, Y: 5}, *a, *b)
	ship.hearNews(news, a, 20)
	a.Market().SetStock(economy.GoodRum, 77, cfg) // Changed after they sailed.
	news.Tell(b.GetID(), Sighting(c, "Bess", 15))
	ship.tellNews(news, b.GetID())
	if r := news[b.GetID()][a.GetID()]; r.Tick != 20 || r.Who != ship.GetName() || r.Stock[economy.GoodRum] == 77 {
		t.Fatal("the port should hear what the captain saw", r)
	}
	if r := news[b.GetID()][c.GetID()]; r.Who != "Bess" {
		t.Fatal("older news replaced newer", r)
	}
	if news.Tell(b.GetID(), Sighting(b, "Bess", 99)) {
		t.Fatal("a port took news of itself")
	}
	for x := range 9 {
		news.Tell(b.GetID(), Sighting(port(40+10*x), "Cole", 30+x))
	}
	ship.hearNews(news, b, 50)
	if n := ship.News(); len(n) != 1+carriedNews || n[0].Port != b.GetID() || n[1].Tick != 38 {
		t.Fatal("a ship takes the freshest few reports", n)
	}
}

// A captain trusts the board, even when the port has moved on.
func TestTradersFollowTheBoard(t *testing.T) {
	chart := world.Init(zap.NewNop().Sugar(), rand.New(rand.NewPCG(42, 2)), common.WideSea)
	pos := func(x int) common.Coordinates { return common.Coordinates{X: x, Y: 10} }
	for x := 11; x < 240; x++ {
		chart.SetPositionType(pos(x), common.TerrainTypeDeepWater)
	}
	cfg := economy.DefaultConfig()
	towns := town.TestTownsWith(town.NewChartedTownForTest(pos(10), chart, cfg), town.NewChartedTownForTest(pos(240), chart, cfg))
	a, b := &towns.GetTowns()[0], &towns.GetTowns()[1]
	for _, g := range economy.AllGoods {
		a.Market().SetStock(g, 0, cfg)
	}
	a.Market().SetStock(economy.GoodCloth, 38, cfg)
	b.Market().SetStock(economy.GoodCloth, 0, cfg)
	short := map[string]Report{b.GetID(): Sighting(b, "Ada", 1)}
	b.Market().SetStock(economy.GoodCloth, 99, cfg)
	for name, test := range map[string]struct {
		board  map[string]Report
		loaded bool
	}{"hopeful": {short, true}, "warned": {map[string]Report{b.GetID(): Sighting(b, "Bess", 2)}, false}, "no word": {nil, false}} {
		here := *a
		ship := NewForTest(pos(11), *a, *b)
		next := TestNpcsWith().roam(&ship, &here, towns, test.board, cfg, economy.GoodCloth, 8, chart.IsPassableByBoat)
		if next == nil || next.GetID() != b.GetID() || (ship.TraderAmount() > 0) != test.loaded {
			t.Fatal(name, next, ship.TraderAmount())
		}
	}
}
