package game

import (
	"testing"

	"go.uber.org/zap"

	"pirate-wars/internal/world"
)

func TestSloopLoyalty(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	reload := func(save voyageSave) {
		t.Helper()
		v, err := save.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = v
		if gs.fleet.MissedPay == 1 {
			gs.sailingCfg.HullSpeed *= .2
		}
		ViewType = world.ViewTypeMainMap
		keys("Space")
	}
	gs.hold.Gold = 120
	gs.company.Hands = 8
	gs.stores.Food = 8
	keys("Enter", "H", "Down", "Enter")
	setTrust(&gs.company, &gs.company.Officers[1], 3)
	keys("Escape", "M", "Right", "Right", "Right", "Right", "B", "Escape", "Escape", "K", "P", "1", "K", "Enter", "S", "L", "N", "N", "B", "O")
	keys("Left") // Longest passage from the home port.
	keys("Space", "Space", "D", "Escape", "Escape")
	// A slow ship is still on passage after three missed paydays.
	gs.sailingCfg.HullSpeed *= .2
	gs.hold.Gold = 0
	for range 480 {
		sailTick(gs)
	}
	warn := gs.snapshot()
	if gs.fleet.MissedPay != 1 || gs.sloopClaimed() || gs.stores.Arrears != 4 {
		t.Fatal("missing grace period")
	}
	reload(warn)
	gs.hold.Gold = 20
	keys("Enter", "U", "O", "Escape", "Escape")
	if gs.fleet.MissedPay != 0 || gs.hold.Gold != 16 {
		t.Fatal("late pay failed")
	}
	for range 480 {
		sailTick(gs)
	}
	if gs.fleet.ReturnPort != "" || gs.hold.Gold != 12 {
		t.Fatal("paid mission ended early")
	}

	reload(warn)
	for range 480 {
		sailTick(gs)
	}
	if !gs.sloopClaimed() || gs.fleet.ReturnPort != gs.fleet.Port || len(gs.fleet.Route) == 0 {
		t.Fatal("did not sail home")
	}
	claimed := gs.snapshot()
	reload(claimed)
	gs.hold.Gold = 40
	for range 3000 {
		if gs.fleet.waiting() && gs.stores.Arrears == 0 {
			break
		}
		sailTick(gs)
	}
	reload(gs.snapshot())
	keys("Enter", "S", "L", "R", "C")
	if !gs.sloopClaimed() || gs.hold.Gold != 28 || gs.fleet.Delivered || gs.company.readyHands() != 6 {
		t.Fatal("bypassed claim or traded on return", gs.sloopClaimed(), gs.hold.Gold, gs.fleet.Delivered, gs.company.readyHands(), gs.clock.CurrentTick(), gs.stores.Arrears)
	}
	keys("T")
	if gs.dockPage != dockPageTavern || !gs.sloopClaimed() || gs.hold.Gold != 28 {
		t.Fatal("visiting the tavern must not buy back the sloop")
	}
	gs.hold.Gold = 5
	keys("S", "L", "B")
	if !gs.sloopClaimed() {
		t.Fatal("free buyback")
	}
	gs.hold.Gold = 28
	keys("B", "B")
	reload(gs.snapshot())
	if gs.hold.Gold != 22 || gs.hold.Cargo.Total() != 5 || gs.company.readyHands() != 8 || gs.company.Away.Name != "" || gs.company.regard(&gs.company.Officers[1]) != 10 || gs.fleet.Destination != "" {
		t.Fatal("buyback must restore crew and cargo once")
	}
	for _, misses := range []int{-1, 2, 3} {
		broken := warn
		broken.Fleet.MissedPay = misses
		if _, err := broken.restore(gs.logger); err == nil {
			t.Fatalf("accepted %d missed paydays", misses)
		}
	}
	reload(warn)
	gs.fleet.Patience = sloopPatience(patientAt)
	for range 480 {
		sailTick(gs)
	}
	if gs.sloopClaimed() || gs.fleet.MissedPay != 2 {
		t.Fatal("trusted captain gave no extra time")
	}
	for range 480 {
		sailTick(gs)
	}
	if !gs.sloopClaimed() {
		t.Fatal("third payday never triggered claim")
	}
}
