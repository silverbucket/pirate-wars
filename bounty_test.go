package main

import (
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/world"
)

func TestBountyFollowsShipmentAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	berthAtFlag(t, gs, "English")
	other := stageTrader(t, gs, 11)
	quarry := stageTrader(t, gs, 14)
	berth := quarry.GetPos()
	quarry.SetPos(gs.world.ReserveDeepWaterSpawn())
	gs.npcs = npc.TestNpcsWith(*other, *quarry)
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
		t.Fatal("expected the largest French shipment at this port")
	}
	if gs.bountyInSight() != nil {
		t.Fatal("quarry should be offshore")
	}
	keys("H", "D", "C", "Escape")
	if gs.bounty.Won || gs.hold.Cargo.Total() != 5 {
		t.Fatal("wrong ship credited")
	}
	restore(gs.snapshot())
	gs.travelRate = 8
	for range 600 {
		gs.processTick()
		if gs.bountyInSight() != nil {
			break
		}
	}
	if gs.bountyInSight() == nil || gs.travelRate != 1 {
		t.Fatal("lookout missed the marked ship")
	}
	// Bring the two ships past one another at adjacent berths. The hail
	// should select the marked trader ahead of the one already contacted.
	for _, pos := range gs.world.GetAdjacentCoords(gs.player.GetPos()) {
		if pos != berth && gs.world.IsPassableByBoat(pos) {
			gs.npcs.GetByID(other.GetID()).SetPos(pos)
			break
		}
	}
	gs.npcs.GetByID(gs.bounty.Ship).SetPos(berth)
	if gs.travelRate != 1 || gs.bountyInSight() == nil || gs.hailTarget() != gs.bountyInSight() {
		t.Fatal("missing lookout alert or wrong hail target")
	}
	before := gs.snapshot()
	for range 3 {
		gs.processTick()
	}
	if gs.bounty != (bounty{}) || gs.hold.Gold != before.Gold {
		t.Fatal("unloading should expire an unclaimed bounty")
	}
	restore(before)
	keys("H", "D")
	boardAndRob(t, gs, 0)
	if !gs.bounty.Won || gs.hold.Gold != before.Gold {
		t.Fatal("claim should secure but not pay the bounty")
	}
	for range 3 {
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
