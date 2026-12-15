package main

import (
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestTavernWreckPaysOnceAfterFurling(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	reload := func() {
		t.Helper()
		v, err := gs.snapshot().restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = v
		ViewType = world.ViewTypeMainMap
		keys("Space")
	}
	gold := gs.hold.Gold
	keys("Enter", "T", "W")
	w := gs.localWreck()
	if w == nil || !w.known || len(gs.course.Points) == 0 {
		t.Fatal("missing wreck clue or waypoints")
	}
	keys("Escape", "Escape")
	reload()
	keys("N")
	for range 500 {
		if !gs.course.Active {
			break
		}
		gs.processTick()
	}
	if found := gs.nearbyWreck(); found == nil || !found.known || found.pos != w.pos || !common.IsPositionAdjacent(found.pos, gs.player.GetPos()) {
		t.Fatal("course did not end beside the marked wreck")
	}
	keys("1", "Enter")
	if gs.hold.Gold != gold {
		t.Fatal("salvaged under sail")
	}
	keys("3", "Enter", "Enter")
	if gs.hold.Gold != gold+wreckGold || gs.nearbyWreck() != nil {
		t.Fatal("strongbox did not pay exactly once")
	}
	reload()
	keys("Enter")
	if gs.hold.Gold != gold+wreckGold || gs.nearbyWreck() != nil {
		t.Fatal("wreck refilled after reload")
	}
	s := gs.snapshot()
	s.Wrecks["missing"] = true
	if _, err := s.restore(gs.logger); err == nil {
		t.Fatal("accepted unknown wreck")
	}
}
