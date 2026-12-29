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

// A sloop has just unloaded inside a single-file harbour. The arriving
// ship must leave the approach clear even when first in movement order.
func TestDepartureHasPriorityInChannel(t *testing.T) {
	chart := world.Init(zap.NewNop().Sugar(), rand.New(rand.NewPCG(42, 2)), common.WideSea)
	pos := func(x int) common.Coordinates { return common.Coordinates{X: x, Y: 10} }
	for x := range common.WorldRows {
		for y := range common.WorldCols {
			terrain := common.TerrainType(common.TerrainTypeHighland)
			if x >= 11 && x <= 60 && (y == 10 || x >= 40 && y >= 7 && y <= 13) {
				terrain = common.TerrainTypeDeepWater
			}
			chart.SetPositionType(common.Coordinates{X: x, Y: y}, terrain)
		}
	}
	econ := economy.DefaultConfig()
	home := town.NewChartedTownForTest(pos(10), chart, econ)
	other := town.NewChartedTownForTest(pos(61), chart, econ)
	cfg := sailing.DefaultConfig()
	wind := sailing.NewFixedWind(cfg, common.FacingW, 2)
	for _, first := range []bool{true, false} {
		for _, start := range []int{12, 25, 39, 40} {
			ports := town.TestTownsWith(home, other)
			ships := TestNpcsWith(NewForTest(pos(start), home, other), NewForTest(pos(11), home, other))
			in, out := ships.list[0].GetID(), ships.list[1].GetID()
			if !first {
				slices.Reverse(ships.list)
			}
			occupied := sailing.NewOccupancy(map[string]common.Coordinates{in: pos(start), out: pos(11)})
			incoming, outgoing := ships.GetByID(in), ships.GetByID(out)
			left := false
			for range 2500 {
				a, b := incoming.GetPos(), outgoing.GetPos()
				ships.ClearMovedFlags()
				ships.Decide(Contact{}, Engagement{})
				ships.ResolveMovements(cfg, econ, wind, chart, ports, occupied, Engagement{}, make(News), 0)
				c, d := incoming.GetPos(), outgoing.GetPos()
				if c == d || a != c && !common.IsPositionAdjacent(a, c) || b != d && !common.IsPositionAdjacent(b, d) {
					t.Fatal("overlap or jump")
				}
				left = left || outgoing.GetPos().X >= 40
				if home.Alongside(incoming.GetPos()) {
					if !left {
						t.Fatal("ship entered before departure")
					}
					break
				}
			}
			if !home.Alongside(incoming.GetPos()) {
				t.Errorf("incoming first %v starting at %d: jam at %v", first, start, occupied)
			}
		}
	}
}

// Roaming captains can meet head-on in a strait. Queues on both sides must
// still get through, in either wind (chart 38 jammed for good).
func TestHeadOnTradersPassInStrait(t *testing.T) {
	chart := world.Init(zap.NewNop().Sugar(), rand.New(rand.NewPCG(42, 2)), common.WideSea)
	pos := func(x int) common.Coordinates { return common.Coordinates{X: x, Y: 10} }
	for x := range common.WorldRows {
		for y := range common.WorldCols {
			terrain := common.TerrainType(common.TerrainTypeHighland)
			if x >= 11 && x <= 60 && (y == 10 || (x <= 25 || x >= 45) && y >= 7 && y <= 13) {
				terrain = common.TerrainTypeDeepWater
			}
			chart.SetPositionType(common.Coordinates{X: x, Y: y}, terrain)
		}
	}
	econ := economy.DefaultConfig()
	west := town.NewChartedTownForTest(pos(10), chart, econ)
	east := town.NewChartedTownForTest(pos(61), chart, econ)
	cfg := sailing.DefaultConfig()
	for i := range 8 {
		facing, pair, reverse := []common.Facing{common.FacingW, common.FacingE}[i&1], i&2 != 0, i&4 != 0
		wind := sailing.NewFixedWind(cfg, facing, 2)
		ports := town.TestTownsWith(west, east)
		at := []int{33, 34, 35, 36}
		ships := TestNpcsWith(NewForTest(pos(at[0]), east, west), NewForTest(pos(at[1]), east, west), NewForTest(pos(at[2]), west, east), NewForTest(pos(at[3]), west, east))
		if pair { // With nobody queued behind, a passed ship has open water ahead.
			at, ships.list = at[1:3], ships.list[1:3]
		}
		berths := map[string]common.Coordinates{}
		for i, x := range at {
			berths[ships.list[i].GetID()] = pos(x)
		}
		if reverse {
			slices.Reverse(ships.list)
		}
		occupied := sailing.NewOccupancy(berths)
		arrived := map[string]bool{}
		for range 1500 {
			ships.ClearMovedFlags()
			ships.Decide(Contact{}, Engagement{})
			before := map[string]common.Coordinates{}
			for i := range ships.list {
				before[ships.list[i].GetID()] = ships.list[i].GetPos()
			}
			ships.ResolveMovements(cfg, econ, wind, chart, ports, occupied, Engagement{}, make(News), 0)
			seen := map[common.Coordinates]bool{}
			for i := range ships.list {
				p := ships.list[i].GetPos()
				if was := before[ships.list[i].GetID()]; p != was && !common.IsPositionAdjacent(was, p) {
					t.Fatalf("a ship sailed from %v to %v in one tick", was, p)
				}
				if seen[p] || occupied[common.CoordToKey(p)] != ships.list[i].GetID() {
					t.Fatal("ships share a tile")
				}
				seen[p] = true
			}
			for _, c := range ships.PortCalls() {
				arrived[c.Ship] = true
			}
		}
		if len(arrived) != len(at) {
			t.Fatalf("%d of %d ships got through", len(arrived), len(at))
		}
	}
}
