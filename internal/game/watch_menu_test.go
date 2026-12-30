package game

import (
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/world"
)

func TestWatchOrdersControls(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.handleKeyPress("V")
	touch(t, gs, "Watch orders")
	touch(t, gs, "Ignore")
	if gs.watch[watchTraders] != watchIgnore {
		t.Fatal("cannot silence a merchant sighting in one order")
	}
	press(gs, "Right", "Down", "Right", "Enter", "Escape")
	if gs.watchOpen || ViewType != world.ViewTypeVoyage {
		t.Fatal("back should return to quarters")
	}
	press(gs, "W")
	if gs.watch != (watchSettings{watchTraders: watchIgnore, watchPrizes: watchPause}) {
		t.Fatalf("changed another order: %v", gs.watch)
	}
	press(gs, "Escape", "Escape")
	if ViewType != world.ViewTypeMainMap || gs.watchOpen || gs.clock.CurrentTick() != 0 {
		t.Fatal("leaving watch orders did not return to sea at the same tick")
	}
}
