package main

import (
	"testing"

	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestTreasureClueAndSinglePayment(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	sail := func() {
		t.Helper()
		keys("N")
		if !gs.course.Active {
			t.Fatal("no course")
		}
		for range 500 {
			if !gs.course.Active {
				return
			}
			gs.processTick()
		}
		t.Fatal("failed to arrive")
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
	keys("Enter", "T", "W", "Escape", "Escape")
	sail()
	keys("Enter", "M", "L")
	if gs.treasureClue() != nil {
		t.Fatal("clue before visiting light")
	}
	sail()
	reload()
	l := gs.treasureClue()
	if l == nil || l.directions() != "7 west · 11 south" {
		t.Fatal("lost or incorrect clue")
	}
	keys("M", "G", "A", "Right", "Right", "Right", "S", "Space")
	if l.cache.marked {
		t.Fatal("one tile short")
	}
	keys("Down", "Space")
	if !l.cache.marked || len(gs.course.Points) == 0 {
		t.Fatal("exact solution did not plot approach")
	}
	keys("C")
	if !gs.tapChart(chartPoint(gs.chartWaterBounds(), l.cache.pos)) || len(gs.course.Points) == 0 {
		t.Fatal("pointer missed treasure")
	}
	reload()
	sail()
	gold := gs.hold.Gold
	keys("1", "Enter")
	if gs.hold.Gold != gold {
		t.Fatal("dug under sail")
	}
	keys("3", "Enter", "Enter")
	reload()
	keys("Enter")
	if gs.hold.Gold != gold+chestGold || gs.nearbyChest() != nil || gs.treasureClue() != nil {
		t.Fatal("expected a single payment")
	}
	s := gs.snapshot()
	s.Lights = nil
	if _, err := s.restore(gs.logger); err == nil {
		t.Fatal("accepted treasure without a clue")
	}
}
