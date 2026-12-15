package main

import (
	"go.uber.org/zap"
	"pirate-wars/cmd/common"
	"pirate-wars/cmd/world"
	"testing"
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
	gs.player.SetPos(common.Coordinates{X: 192, Y: 157})
	gs.hold.Gold = 120
	gs.company.Hands = 8
	gs.stores.Food = 8
	keys("Enter", "H", "R")
	gs.company.Companions[0].PayTrust = 3
	keys("Escape", "M", "2", "B", "Escape", "Escape", "K", "A", "Right", "E", "K", "Enter", "S", "L", "B")
	for range gs.order.ports {
		if gs.order.ports[gs.order.index].Port.GetName() == "Port Indigo" {
			break
		}
		keys("Left")
	}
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
