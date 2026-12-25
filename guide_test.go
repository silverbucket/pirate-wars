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
	purse := gs.hold.Gold
	gs.hold.Gold = 0
	hint("Short")
	_, good := gs.company.Officers[0].favor()
	gs.hold.Gold = gs.dockTown.Market().BuyPrice(good)
	gs.stores.Reserve = true
	hint("Gold set aside for wages")
	gs.stores.Reserve = false
	gs.hold.Gold = purse
	keys("Down", "1", "B")
	hint("Open Crew")
	keys("H", "K", "Enter", "F", "K", "Escape", "Escape")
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

func TestGuideRecoversWatchAfterAcceptingLetter(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	for _, tc := range []struct {
		name       string
		setup, fix []string
		hint       string
		pay        int
	}{
		{"quartermaster", []string{"K", "P", "5", "K"}, []string{"K", "P", "1", "K", "N"}, "Choose a Navigator", 11},
		{"no post", []string{"K", "P", "6", "K"}, []string{"K", "P", "1", "K", "N"}, "Choose a Navigator", 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newVoyage(zap.NewNop().Sugar(), 42)
			ViewType = world.ViewTypeTitle
			keys := func(names ...string) {
				for _, key := range names {
					gs.handleKeyPress(key)
				}
			}
			check := func(want string) {
				t.Helper()
				if title, detail := gs.firstVoyageHint(); title != want {
					t.Fatalf("expected %q, got %q %q", want, title, detail)
				}
			}
			keys("F")
			keys(tc.setup...)
			keys("Enter", "J", "M", "1", "B", "K")
			gs.openPerson(0)
			keys("F", "K", "Escape")
			check(tc.hint)
			keys("Escape")
			loaded, err := gs.snapshot().restore(gs.logger)
			if err != nil {
				t.Fatal(err)
			}
			gs = loaded
			keys("Space", "M", "C", "M")
			check("Find your destination")
			keys("Enter", "J", "Escape")
			check(tc.hint)
			keys(tc.fix...)
			if !gs.course.Active || gs.course.PortID != gs.job.destination {
				t.Fatal("suggested controls did not set a course for the letter")
			}
			for range 600 {
				if !gs.course.Active {
					break
				}
				gs.processTick()
			}
			check("Collect your pay")
			keys("Enter")
			if gs.courierPaid != tc.pay {
				t.Fatalf("reward %d", gs.courierPaid)
			}
		})
	}
}
