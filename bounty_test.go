package main

import (
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/world"
)

func TestBountyFollowsShipmentAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	restore := func(s voyageSave) {
		t.Helper()
		g, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = g
		ViewType = world.ViewTypeMainMap
		keys("Space")
	}
	keys("Enter", "F", "B", "Escape", "Escape")
	if gs.bounty.Ship == "" || gs.npcs.GetByID(gs.bounty.Ship).TraderAmount() != 14 {
		t.Fatal("expected the largest French shipment inbound to Moon Key")
	}
	for range 577 {
		gs.processTick()
	}
	keys("H", "D", "C", "Escape")
	if gs.bounty.Won || gs.hold.Cargo.Total() != 5 {
		t.Fatal("wrong ship credited")
	}
	restore(gs.snapshot())
	gs.travelRate = 8
	for range 361 {
		gs.processTick()
	}
	if gs.travelRate != 1 || gs.bountyInSight() == nil || gs.hailTarget() != gs.bountyInSight() {
		t.Fatal("missing lookout alert or wrong hail target")
	}
	before := gs.snapshot()
	for range 10 {
		gs.processTick()
	}
	if gs.bounty != (bounty{}) || gs.hold.Gold != before.Gold {
		t.Fatal("unloading should expire an unclaimed bounty")
	}
	restore(before)
	keys("H", "D", "B", "C", "Escape")
	if !gs.bounty.Won || gs.hold.Gold != before.Gold {
		t.Fatal("claim should secure but not pay the bounty")
	}
	for range 10 {
		gs.processTick()
	}
	restore(gs.snapshot())
	gold := gs.hold.Gold
	keys("Enter", "Escape", "Enter")
	if gs.bounty != (bounty{}) || gs.hold.Gold != gold+bountyPay {
		t.Fatal("expected exactly one payment after the target left")
	}
	before.Bounty.Ship = "unknown"
	if _, err := before.restore(gs.logger); err == nil {
		t.Fatal("accepted invalid ship")
	}
}
