package player

import (
	"math/rand/v2"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// The final fallback must provide a dock and an escape for every wind.
func TestFallbackDeparture(t *testing.T) {
	logger := zap.NewNop().Sugar()
	chart := world.Init(logger, rand.New(rand.NewPCG(42, 2)), common.WideSea)
	ports := town.Init(chart, logger, economy.DefaultConfig(), rand.New(rand.NewPCG(42, 3)))
	if ports == nil || !chart.HasDeepSpawns(common.WideSea.Traders+1) {
		t.Fatal("fallback cannot place fleet")
	}
	for wind := common.FacingN; wind <= common.FacingNW; wind++ {
		pos, heading, ok := Departure(chart, ports, wind)
		if !ok || ports.AdjacentTown(pos, chart) == nil || !clearDeparture(chart, pos, common.FacingToDelta(heading)) {
			t.Fatalf("no opening for wind %v", wind)
		}
	}
}

func TestDepartureRejectsSingleChannel(t *testing.T) {
	cfg := economy.DefaultConfig()
	home := town.NewTownForTest(common.Coordinates{X: 10, Y: 9}, cfg)
	a := town.NewTownForTest(common.Coordinates{X: 90, Y: 9}, cfg)
	b := town.NewTownForTest(common.Coordinates{X: 165, Y: 9}, cfg)
	start := common.Coordinates{X: 10, Y: 10}
	ports := town.TestTownsWith(home, a, b)
	// A one-tile channel splits into two lanes after the first step.
	water := func(p common.Coordinates) bool {
		return p.X >= 10 && p.X <= 165 && (p.Y == 10 || p.Y == 11 && p.X > 11)
	}
	if independentExits(water, ports, start, home.GetID()) {
		t.Fatal("one ship could seal the berth")
	}
	open := func(p common.Coordinates) bool { return water(p) || p == (common.Coordinates{X: 11, Y: 11}) }
	if !independentExits(open, ports, start, home.GetID()) {
		t.Fatal("rejected second lane")
	}
	c := town.NewTownForTest(common.Coordinates{X: 105, Y: 9}, cfg)
	if independentExits(open, town.TestTownsWith(home, a, c), start, home.GetID()) {
		t.Fatal("both ports produce the same goods")
	}
}
