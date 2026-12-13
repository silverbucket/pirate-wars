package main

import (
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestPauseAndMenusHoldVoyageTime(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.handleKeyPress("1")
	gs.handleKeyPress("Space")
	start := gs.player.GetPos()
	for range 600 {
		gs.advanceTravel(60)
	}
	gs.handleKeyPress("Space")
	for _, view := range []int{world.ViewTypeDock, world.ViewTypeHail, world.ViewTypeMiniMap, world.ViewTypeHelp} {
		ViewType = view
		for range 600 {
			gs.advanceTravel(60)
		}
	}
	ViewType = world.ViewTypeMainMap
	if gs.clock.CurrentTick() != 0 || gs.player.GetPos() != start {
		t.Fatal("voyage progressed while reading")
	}
	for range 15 {
		gs.advanceTravel(60)
	}
	if gs.clock.CurrentTick() != 1 {
		t.Fatal("resume should advance exactly one tick in a quarter second")
	}
}

func TestFastTravelStopsAtCoast(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.handleKeyPress("1")
	for range 30 {
		gs.advanceTravel(60)
	}
	delta := common.FacingToDelta(gs.player.GetFacing())
	start := gs.player.GetPos()
	first := common.AddDirection(start, delta)
	coast := common.AddDirection(common.AddDirection(first, delta), delta)
	gs.world.SetPositionType(coast, common.TerrainTypeBeach)
	for range 3 {
		gs.handleKeyPress("F")
	}
	if gs.travelRate != 8 {
		t.Fatalf("expected 8x in clear water, got %d", gs.travelRate)
	}
	// One slow update could cover eight sailing ticks. Stop on the first approach.
	gs.advanceTravel(4)
	if gs.travelRate != 1 || gs.player.GetPos() != first {
		t.Fatalf("missed coast at %v, now %v rate %d", coast, gs.player.GetPos(), gs.travelRate)
	}
}

func TestShipAlongsideInterruptsFastTravel(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.handleKeyPress("1")
	for range 30 {
		gs.advanceTravel(60)
	}
	gs.handleKeyPress("F")
	if gs.travelRate != 2 {
		t.Fatal("failed to accelerate")
	}
	gs.sailingCfg.NPCSkipPercent = 100
	pos := gs.player.GetPos()
	gs.npcs.GetList()[0].SetPos(common.AddDirection(pos, common.FacingToDelta(common.FacingE)))
	for range 8 {
		gs.advanceTravel(60)
	}
	if gs.travelRate != 1 {
		t.Fatal("passed an adjacent ship at accelerated speed")
	}
}
