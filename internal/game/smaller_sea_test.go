package game

import (
	"reflect"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/dock"
	"pirate-wars/internal/economy"

	"go.uber.org/zap"
)

func TestSmallSeaStarts(t *testing.T) {
	logger := zap.NewNop().Sugar()
	for seed := range uint64(100) {
		v := newVoyage(logger, seed)
		home := v.adjacentDockTown()
		if home == nil || len(v.towns.GetTowns()) != 30 || len(v.npcs.GetList()) != 105 || v.company.lastHero()-common.WideSea.Ports != 4 {
			t.Fatalf("seed %d: invalid starting roster or berth", seed)
		}
		seen := map[common.Coordinates]bool{v.player.GetPos(): true}
		for _, ship := range v.npcs.GetList() {
			p := ship.GetPos()
			if seen[p] || !v.world.InOcean(p) {
				t.Fatalf("seed %d: invalid spawn %v", seed, p)
			}
			seen[p] = true
		}
		routes := dock.ReachablePorts(v.startingBerth, v.world, v.towns, home.GetID(), 30)
		products := map[economy.Good]bool{}
		for _, p := range routes {
			products[p.Port.Industry().Product] = true
		}
		if len(routes) != 29 || len(products) < 2 {
			t.Fatalf("seed %d: %d routes to %d industries", seed, len(routes), len(products))
		}
		if seed%10 == 0 {
			lastChart = nil
			if !reflect.DeepEqual(v.snapshot(), newVoyage(logger, seed).snapshot()) {
				t.Fatalf("seed %d did not replay", seed)
			}
			loaded, err := v.snapshot().restore(logger)
			if err != nil || chartHash(v) != chartHash(loaded) {
				t.Fatalf("seed %d changed chart on load: %v", seed, err)
			}
		}
	}
}

func TestZoneOriginMustBeABerth(t *testing.T) {
	v := newVoyage(zap.NewNop().Sugar(), 42)
	s := v.snapshot()
	for _, ship := range v.npcs.GetList() {
		if v.towns.AdjacentTown(ship.GetPos(), v.world) == nil {
			s.StartingBerth = ship.GetPos()
			if _, err := s.restore(v.logger); err != errInvalidVoyage {
				t.Fatal("accepted a zone origin at sea")
			}
			return
		}
	}
	t.Fatal("no ship away from port")
}
