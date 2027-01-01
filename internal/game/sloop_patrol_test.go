package game

import (
	"testing"

	"go.uber.org/zap"

	"pirate-wars/internal/world"
)

func TestPatrolPayment(t *testing.T) {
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
	keys("P", "D", "Escape", "Escape")
	if gs.fleet.Mission != patrolMission || gs.hold.Cargo.Total() != 5 {
		t.Fatal("patrol took goods")
	}
	for range 2000 {
		gs.processTick()
		if gs.fleet.Sightings.count() >= 2 {
			break
		}
	}
	mid := gs.snapshot()
	if mid.Fleet.Sightings.count() != 2 {
		t.Fatal("missing traffic")
	}
	fightAway(t, mid, mid.Fleet.Sightings[1], true).sloopReport()
	reload(mid)
	gs.sightTraders()
	if gs.fleet.Sightings != mid.Fleet.Sightings {
		t.Fatal("duplicate sighting after reload")
	}
	keys("Enter", "S", "L", "C", "Escape", "Escape")
	for range 3000 {
		if gs.fleet.waiting() {
			break
		}
		gs.processTick()
	}
	if !gs.fleet.waiting() || gs.fleet.Sightings != mid.Fleet.Sightings || gs.company.Away.XP != 0 || gs.fleet.Proceeds != 0 {
		t.Fatal("credited a recalled patrol")
	}
	reload(mid)
	for range 3000 {
		if gs.fleet.waiting() {
			break
		}
		gs.processTick()
	}
	if !gs.fleet.Delivered || gs.fleet.Sightings.count() != 5 || gs.fleet.Proceeds != 10 || gs.company.Away.XP != 1 {
		t.Fatal("incorrect patrol reward")
	}
	paid := gs.snapshot()
	balance := gs.hold.Gold
	reload(paid)
	gs.processTick()
	if gs.hold.Gold != balance || gs.company.Away.XP != 1 {
		t.Fatal("repeated patrol reward")
	}
	paid.Fleet.Proceeds++
	if _, err := paid.restore(gs.logger); err == nil {
		t.Fatal("accepted false payment")
	}
	for _, bad := range []patrolReport{{"unknown"}, {mid.Fleet.Sightings[0], mid.Fleet.Sightings[0]}, {"", mid.Fleet.Sightings[1]}} {
		invalid := mid
		invalid.Fleet.Sightings = bad
		if _, err := invalid.restore(gs.logger); err == nil {
			t.Fatal("accepted false sighting")
		}
	}
}
