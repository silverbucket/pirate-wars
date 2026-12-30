package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/world"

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
	keys("Enter", "T", "Right", "Enter")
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
	checkDiscoveryPrompt(t, gs, "salvage")
	keys("Enter", "Enter")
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

// Check the banner before the next tick, including after a blocked attempt.
func checkDiscoveryPrompt(t *testing.T, gs *GameState, verb string) {
	t.Helper()
	gold := gs.hold.Gold
	ready := func() {
		t.Helper()
		if hint := gs.activeNotice(); strings.Contains(hint, "Furl") || !strings.Contains(hint, "Enter to "+verb) || gs.newShipStatus().Speed != 0 {
			t.Fatalf("furled at %v tiles/tick with hint %q", gs.newShipStatus().Speed, hint)
		}
	}
	ready()
	gs.handleKeyPress("1")
	gs.handleKeyPress("Enter")
	if hint := gs.activeNotice(); !strings.Contains(hint, "Furl") || gs.hold.Gold != gold {
		t.Fatalf("attempted %s under sail: %q, gold %d", verb, hint, gs.hold.Gold)
	}
	gs.handleKeyPress("3")
	ready()
}
