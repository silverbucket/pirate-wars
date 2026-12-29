package town

import (
	"math/rand/v2"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestPortApproaches(t *testing.T) {
	logger := zap.NewNop().Sugar()
	chart := world.Init(logger, rand.New(rand.NewPCG(42, 2)), common.WideSea)
	cfg := economy.DefaultConfig()
	ports := Init(chart, logger, cfg, rand.New(rand.NewPCG(42, 3)))
	if ports == nil || len(ports.list) != common.WideSea.Ports {
		t.Fatal("missing ports")
	}
	for i, p := range ports.list {
		c := p.GetPos()
		for _, other := range ports.list[:i] {
			q := other.GetPos()
			if max(q.X-c.X, c.X-q.X, q.Y-c.Y, c.Y-q.Y) < 26 {
				t.Fatalf("ports too close at %v and %v", c, q)
			}
		}
		exits := 0
		for _, d := range common.Directions {
			clear := true
			for step := 1; step <= 6; step++ {
				at := common.Coordinates{X: c.X + d.X*step, Y: c.Y + d.Y*step}
				if !chart.InOcean(at) || !chart.IsPassableByBoat(at) {
					clear = false
					break
				}
			}
			if clear {
				exits++
			}
		}
		if exits < 3 {
			t.Fatalf("port %s has only %d clear approaches", p.GetName(), exits)
		}
	}
}

func TestNoCoastExhaustsPlacementBudget(t *testing.T) {
	logger := zap.NewNop().Sugar()
	chart := world.Init(logger, rand.New(rand.NewPCG(42, 2)), common.WideSea)
	for x := range common.WorldRows {
		for y := range common.WorldCols {
			chart.SetPositionType(common.Coordinates{X: x, Y: y}, common.TerrainTypeRock)
		}
	}
	source, want := rand.NewPCG(42, 3), rand.NewPCG(42, 3)
	if Init(chart, logger, economy.DefaultConfig(), rand.New(source)) != nil {
		t.Fatal("returned a partial chart")
	}
	rng := rand.New(want)
	for range 20000 {
		common.RandomPosition(rng, common.WideSea.Side)
	}
	if source.Uint64() != want.Uint64() {
		t.Fatal("placement did not stop after 20,000 candidates")
	}
}
