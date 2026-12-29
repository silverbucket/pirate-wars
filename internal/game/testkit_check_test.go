package game

import (
	"reflect"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// A save stores a seed, not a chart. If this fails, old saves would open on the
// wrong sea: add a common.Sea with a new chart version and its own hashes.
func TestChartsMatchTheirVersions(t *testing.T) {
	for chart, want := range map[int]map[uint64]string{
		3: {0: "7a90763009af24d8", 7: "56f2fe098f871454", 42: "9bf1896cbdbe3f3b"},
		4: {0: "3c6d8488b7ba6651", 7: "64fe777fd0f531db", 42: "9478d9f683afc678"},
	} {
		sea, _ := common.SeaFor(chart)
		for seed, hash := range want {
			if got := chartHash(voyageOn(zap.NewNop().Sugar(), seed, sea, nil)); got != hash {
				t.Errorf("chart %d, seed %d draws %s, want %s", chart, seed, got, hash)
			}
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
