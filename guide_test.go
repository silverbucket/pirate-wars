package main

import (
	"strings"
	"testing"

	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestGuidedFirstDelivery(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 43)
	ViewType = world.ViewTypeTitle
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	hint := func(want string) {
		t.Helper()
		title, detail := gs.firstVoyageHint()
		if !gs.showGuide() || !strings.Contains(title+" "+detail, want) {
			t.Fatalf("expected %q in %q %q", want, title, detail)
		}
	}
	keys("F")
	hint("Moon Key")
	keys("Enter")
	hint("Rum Harbour")
	keys("J", "M", "Up")
	hint("Choose rum")
	keys("Down", "1", "B")
	hint("Recruit")
	keys("H", "F", "Escape", "Escape")
	hint("Set course")
	keys("N", "R")
	for range 100 {
		gs.processTick()
	}
	hint("Under way")
	mid := gs.snapshot()
	loaded, err := mid.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = loaded
	hint("paused")
	keys("Space")
	for range 600 {
		if !gs.course.Active {
			break
		}
		gs.processTick()
	}
	hint("Collect your pay")
	keys("Enter")
	hint("11g")
	if gs.hold.Gold != 55 || gs.company.Deliveries != 1 {
		t.Fatal("guide bypassed normal voyage economics")
	}
	keys("Escape")
	if gs.guided {
		t.Fatal("guide still active after delivery")
	}
	gs, err = mid.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	keys("Z")
	if gs.guided || !gs.course.Active || !gs.paused {
		t.Fatal("ending hints changed the crossing")
	}
}
