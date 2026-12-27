package game

import (
	"reflect"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// A save stores a seed, not a chart. If this fails, old saves would open on the
// wrong sea: raise voyageVersion, then copy in the new hashes.
func TestChartMatchesVoyageVersion(t *testing.T) {
	const version = 3
	want := map[uint64]string{0: "7a90763009af24d8", 7: "56f2fe098f871454", 42: "9bf1896cbdbe3f3b"}
	if voyageVersion != version {
		t.Errorf("voyageVersion is %d, but these hashes belong to %d", voyageVersion, version)
	}
	for _, seed := range []uint64{0, 7, 42} {
		if got := chartHash(newVoyage(zap.NewNop().Sugar(), seed)); got != want[seed] {
			t.Errorf("seed %d draws chart %s, want %s", seed, got, want[seed])
		}
	}
}

// Sail one voyage on a new chart, then repeat it on the cached copy. Anything
// the first voyage left behind would make them differ.
func TestCachedChartSailsLikeAFreshOne(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	for _, seed := range []uint64{7, 42} {
		var saves [2]voyageSave
		var charts [2]string
		lastChart = nil
		for i := range saves {
			ViewType = world.ViewTypeMainMap
			gs := newVoyage(zap.NewNop().Sugar(), seed)
			gs.handleKeyPress("1")
			start := gs.snapshot()
			for range 500 {
				gs.paused = false
				gs.processTick()
			}
			saves[i], charts[i] = gs.snapshot(), chartHash(gs)
			if gs.clock.CurrentTick() != 500 || saves[i].Player.Position == start.Player.Position || reflect.DeepEqual(saves[i].Markets, start.Markets) {
				t.Fatalf("seed %d: 500 ticks should move the ship and the markets", seed)
			}
		}
		if charts[0] != charts[1] || !reflect.DeepEqual(saves[0], saves[1]) {
			t.Errorf("seed %d: the cached chart gave a different voyage", seed)
		}
	}
}

func TestTraderSailsADrawnChart(t *testing.T) {
	gs := testChart(t,
		"############",
		"1T~~~#~~~~~2",
		"#~~~~#~~~~~#",
		"#~~~~#~~~~~#",
		"#P~~~~~~~~~#",
		"############",
	)
	gs.sailingCfg.NPCSkipPercent = 0
	west, east := gs.towns.GetTowns()[0], gs.towns.GetTowns()[1]
	ship := findShip(t, gs, "an empty hold", func(n *npc.Npc) bool { return n.TraderAmount() == 0 })
	called := map[string]bool{}
	for range 200 {
		gs.resolveSailingTick()
		for _, p := range []town.Town{west, east} {
			if p.Alongside(ship.GetPos()) {
				called[p.GetID()] = true
			}
		}
	}
	if len(called) != 2 {
		t.Fatalf("trader called at %d of 2 ports", len(called))
	}
	stocked := findPort(t, gs, "cloth", func(p *town.Town) bool { return p.Market().Stock(economy.GoodCloth) > 0 })
	if stocked.GetID() != west.GetID() {
		t.Fatal("ports should be searched in chart order")
	}
}
