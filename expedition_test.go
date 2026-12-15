package main

import (
	"testing"

	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestExpeditionBudgetsAndReturn(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	tick := func(n int) {
		for range n {
			gs.processTick()
		}
	}
	sail := func() {
		t.Helper()
		keys("N")
		if !gs.course.Active {
			t.Fatal("no passage")
		}
		for range 500 {
			if !gs.course.Active {
				return
			}
			gs.processTick()
		}
		t.Fatal("failed to arrive")
	}
	reload := func(s voyageSave) {
		t.Helper()
		v, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = v
		ViewType = world.ViewTypeMainMap
		keys("Space")
	}
	keys("Enter", "T", "W", "Escape", "Escape")
	sail()
	keys("Enter", "M", "L")
	sail()
	keys("M", "G", "A", "Right", "Right", "Right", "S", "Down", "Space")
	sail()
	keys("Enter")
	beach := gs.snapshot()
	keys("Enter")
	if !gs.expeditionOpen || gs.trailCost(0) != 1 || gs.trailCost(1) != 3 {
		t.Fatal("missing midnight meal in forecast")
	}
	gs.stores.Food = 2
	keys("2")
	if !gs.expeditionOpen || gs.trip.Due != 0 || gs.stores.Food != 2 {
		t.Fatal("underfunded expedition departed")
	}
	keys("1", "8")
	tick(40)
	if gs.stores.Kits != 1 || gs.stores.Morale != 87 || gs.landing() != nil || gs.travelRate != 1 {
		t.Fatal("spring reward or speed incorrect")
	}
	reload(beach)
	keys("Enter", "1", "2")
	tick(1)
	if gs.trip.Due != 0 || gs.stores.Food != 3 || gs.landing() == nil || gs.stores.Kits != 0 {
		t.Fatal("recall should spend only packed meals")
	}
	reload(beach)
	keys("Enter", "2", "8")
	tick(32)
	if gs.travelRate != 8 || gs.trip.Due != 302 {
		t.Fatal("cannot accelerate while waiting")
	}
	saved := gs.snapshot()
	reload(saved)
	tick(87)
	if gs.hold.Gold != beach.Gold || gs.stores.Food != 1 {
		t.Fatal("early reward or incorrect upkeep")
	}
	tick(1)
	if gs.hold.Gold != beach.Gold+16 || gs.trip.Due != 0 || gs.travelRate != 1 {
		t.Fatal("ridge reward or speed incorrect")
	}
	reload(gs.snapshot())
	keys("Enter")
	if gs.expeditionOpen || gs.landing() != nil {
		t.Fatal("beach paid twice")
	}
	saved.Trip.Route = len(trails)
	if _, err := saved.restore(gs.logger); err == nil {
		t.Fatal("invalid trail restored")
	}
}
