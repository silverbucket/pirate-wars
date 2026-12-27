package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/world"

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
	gs.handleKeyPress("8")
	if gs.travelRate != 8 {
		t.Fatal("shortcut did not accelerate")
	}
	gs.handleKeyPress("8")
	if gs.travelRate != 1 {
		t.Fatal("shortcut did not brake")
	}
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
	for range 45 {
		gs.advanceTravel(60)
	}
	gs.handleKeyPress("F")
	if gs.travelRate != 2 {
		t.Fatal("failed to accelerate")
	}
	gs.sailingCfg.NPCSkipPercent = 100
	pos := gs.player.GetPos()
	delta := common.FacingToDelta(gs.player.GetFacing())
	gs.npcs.GetList()[0].SetPos(common.AddDirection(common.AddDirection(pos, delta), delta))
	before := gs.clock.CurrentTick()
	gs.advanceTravel(4)
	if gs.travelRate != 1 || gs.clock.CurrentTick() != before+1 || !common.IsPositionAdjacent(gs.player.GetPos(), gs.npcs.GetList()[0].GetPos()) {
		t.Fatal("did not stop acceleration on the tick the ship came alongside")
	}
}

func TestShortTicksAndHelmBrake(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := testChart(t, "P~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~")
	gs.player.SetHeading(common.FacingE)
	gs.sailingCfg.TickMS = 1
	gs.handleKeyPress("1")
	for range 3 {
		gs.advanceTravel(60)
	}
	if got := gs.clock.CurrentTick(); got != 50 {
		t.Errorf("expected 50 one-millisecond ticks, got %d", got)
	}
	heading := gs.bearing()
	gs.handleKeyPress("A")
	gs.handleKeyPress("F")
	if gs.travelRate != 2 {
		t.Fatal("did not accelerate")
	}
	gs.handleKeyPress("D")
	if gs.travelRate != 1 || gs.bearing() != heading {
		t.Fatal("opposite helm order should brake and correct immediately")
	}
}
