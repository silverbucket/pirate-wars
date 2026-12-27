package game

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestEscapeCustomsAcrossWind(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 1)
	gs.company.Hands = 11
	stageTrader(t, gs, 10)
	start := gs.snapshot()
	restore := func(s voyageSave) *GameState {
		t.Helper()
		loaded, err := s.restore(logger)
		if err != nil {
			t.Fatal(err)
		}
		loaded.handleKeyPress("Space")
		return loaded
	}
	play := func(g *GameState, keys ...string) {
		for _, key := range keys {
			g.handleKeyPress(key)
		}
	}
	play(gs, "H", "Escape")
	for range chaseLimit {
		gs.processTick()
	}
	if gs.cutter != nil || gs.notoriety != 0 || len(gs.history) != len(start.History) {
		t.Fatal("peaceful crossing disturbed")
	}
	gs = restore(start)
	play(gs, "H", "D")
	boardAndRob(t, gs, 0)
	gs.flagship.H = 86
	gs.addInfamy("French", 20)
	gs.launchCustoms()
	play(gs, "8")
	if gs.cutter == nil || gs.travelRate != 1 || !slices.ContainsFunc(gs.history, func(e logEntry) bool { return strings.Contains(string(e.Event), "Infamy ") }) {
		t.Fatalf("missing warning: %+v", gs.history)
	}
	wanted := gs.snapshot()
	gs.course.Active = true
	play(gs, "R")
	if gs.travelRate != 1 {
		t.Fatal("accelerated through a customs pursuit")
	}
	// Starting north, compare a short turn and a longer turn toward the cutter.
	for _, route := range []struct{ turns, fine int }{{4, 0}, {12, cutterFine}} {
		g := restore(wanted)
		for range route.turns {
			play(g, "A")
			g.processTick()
		}
		play(g, "1")
		for range 4 {
			g.processTick()
		}
		replay := restore(g.snapshot())
		for range chaseLimit {
			if g.cutter == nil {
				break
			}
			g.processTick()
			replay.processTick()
		}
		if g.cutter != nil || !reflect.DeepEqual(g.snapshot(), replay.snapshot()) {
			t.Fatal("chase changed on reload")
		}
		if g.hold.Gold != wanted.Gold-route.fine || g.history[len(g.history)-1].Gold != -route.fine {
			t.Fatalf("after %d turns expected fine %d, got %d gold", route.turns, route.fine, g.hold.Gold)
		}
	}
}
