package npc

import (
	"math/rand/v2"
	"slices"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestPortCallsAtExchange(t *testing.T) {
	chart := world.Init(zap.NewNop().Sugar(), rand.New(rand.NewPCG(42, 2)), common.WideSea)
	pos := func(x int) common.Coordinates { return common.Coordinates{X: x, Y: 10} }
	for x := 11; x < 30; x++ {
		chart.SetPositionType(pos(x), common.TerrainTypeDeepWater)
	}
	econ := economy.DefaultConfig()
	a, b := town.NewChartedTownForTest(pos(10), chart, econ), town.NewChartedTownForTest(pos(30), chart, econ)
	cfg := sailing.DefaultConfig()
	wind := sailing.NewFixedWind(cfg, common.FacingW, 2)
	for _, reverse := range []bool{false, true} {
		ports := town.TestTownsWith(a, b)
		ships := TestNpcsWith(NewForTest(pos(11), a, b), NewForTest(pos(29), b, a))
		x, y := ships.list[0].GetID(), ships.list[1].GetID()
		want := []PortCall{{Ship: x, Port: a.GetID()}, {Ship: y, Port: b.GetID()}}
		if y < x {
			slices.Reverse(want)
		}
		if reverse {
			slices.Reverse(ships.list)
		}
		occupied := sailing.NewOccupancy(map[string]common.Coordinates{x: pos(11), y: pos(29)})
		step := func(skip int, hold bool) {
			cfg.NPCSkipPercent = skip
			ships.ClearMovedFlags()
			ships.Decide(Contact{}, Engagement{})
			if hold {
				for i := range ships.list {
					ships.list[i].Signal()
				}
			}
			ships.ResolveMovements(cfg, econ, wind, chart, ports, occupied, Engagement{}, make(News), 0)
		}
		step(100, false)
		if len(ships.PortCalls()) != 0 {
			t.Fatal("skipped exchange reported a port call")
		}
		step(0, true)
		if len(ships.PortCalls()) != 0 {
			t.Fatal("signalling ships reported a port call")
		}
		step(0, false)
		if got := ships.PortCalls(); !slices.Equal(got, want) {
			t.Fatalf("reverse=%v calls %+v, want %+v", reverse, got, want)
		}
		step(0, false)
		if len(ships.PortCalls()) != 0 {
			t.Fatal("previous port calls repeated")
		}
	}
}

func TestDivertLoadedTrader(t *testing.T) {
	chart := world.Init(zap.NewNop().Sugar(), rand.New(rand.NewPCG(42, 2)), common.WideSea)
	pos := func(x int) common.Coordinates { return common.Coordinates{X: x, Y: 10} }
	for x := 11; x < 60; x++ {
		chart.SetPositionType(pos(x), common.TerrainTypeDeepWater)
	}
	cfg := economy.DefaultConfig()
	port := func(x int) town.Town { return town.NewChartedTownForTest(common.Coordinates{X: x, Y: 9}, chart, cfg) }
	origin, blocked, near, far := port(12), port(40), port(22), port(55)
	ports := town.TestTownsWith(far, blocked, origin, near)
	trader := NewForTest(pos(34), blocked, origin)
	trader.traderGood, trader.traderAmount = economy.GoodPowder, 7
	before := trader.Passage()
	if !trader.Divert(ports, cfg, chart.IsPassableByBoat) {
		t.Fatal("no diversion")
	}
	got := trader.Passage()
	if got.Origin != before.Origin || got.Destination != near.GetID() || got.Shipment != before.Shipment || got.Amount != before.Amount || got.Good != before.Good {
		t.Fatalf("diversion changed load or selected the wrong buyer: %+v", got)
	}
}
