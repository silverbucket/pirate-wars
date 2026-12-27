package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestCrewPassage(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	for _, seed := range []uint64{42, 0} {
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		ViewType = world.ViewTypeMainMap
		for _, key := range []string{"Enter", "J", "Escape", "M", "N"} {
			gs.handleKeyPress(key)
		}
		if gs.course.Active || gs.markedPort() == nil || ViewType != world.ViewTypeMiniMap {
			t.Fatal("untrained navigator accepted port order")
		}
		gs.company.Officers[0].XP = 1
		gs.handleKeyPress("N")
		if !gs.course.Active {
			t.Fatal(gs.activeNotice())
		}
		gs.handleKeyPress("R")
		if gs.travelRate != 64 {
			t.Fatal("run failed")
		}
		route := len(gs.course.Route)
		for range 5000 {
			gs.advanceTravel(60)
			if !gs.course.Active {
				break
			}
		}
		t.Logf("seed %d: %s %d steps, tick %d, hull %d, %s", seed, gs.courseLabel(), route, gs.clock.CurrentTick(), gs.flagship.H, gs.activeNotice())
		if gs.adjacentDockTown() != gs.markedPort() || gs.course.Active || gs.travelRate != 1 || gs.flagship.H != 100 || gs.player.GetSail() != sailing.SailFurled {
			t.Fatal("did not stop safely")
		}
	}
}

func TestCrewWaypointOverrideAndTraffic(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.sailingCfg.NPCSkipPercent = 100
	pos := gs.player.GetPos()
	step := common.FacingToDelta(gs.player.GetFacing())
	first := common.AddDirection(pos, step)
	end := common.AddDirection(first, step)
	gs.addWaypoint(first)
	gs.addWaypoint(end)
	gs.handleKeyPress("N")
	gs.handleKeyPress("R")
	gs.handleKeyPress("A")
	if gs.course.Active || len(gs.course.Points) != 2 || gs.travelRate != 1 {
		t.Fatal("helm override should retain orders and brake")
	}
	gs.handleKeyPress("N")
	gs.handleKeyPress("B")
	gs.npcs.GetList()[0].SetPos(end)
	gs.processTick()
	if gs.course.Active || gs.player.GetPos() != pos || gs.player.GetSail() != sailing.SailFurled {
		t.Fatal("Avoid should stop short of traffic")
	}
	gs.handleKeyPress("B")
	gs.handleKeyPress("N")
	gs.handleKeyPress("R")
	before := gs.clock.CurrentTick()
	gs.advanceTravel(4)
	if gs.course.Active || gs.course.WatchID == "" || gs.clock.CurrentTick() != before+1 || gs.notoriety != 0 {
		t.Fatal("Hunt should report one sighting and interrupt the batch")
	}
	gs.npcs.GetList()[0].SetPos(common.AddDirection(end, step))
	gs.handleKeyPress("N")
	for range 100 {
		gs.processTick()
		if !gs.course.Active {
			break
		}
	}
	if gs.player.GetPos() != end || len(gs.course.Points) != 0 || gs.course.Active {
		t.Fatal("did not finish remaining waypoints", gs.activeNotice())
	}
}

func TestWaypointRoundTripUnlocksNavigation(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	home := gs.adjacentDockTown().GetID()
	for _, key := range []string{"Enter", "J", "Escape"} {
		gs.handleKeyPress(key)
	}
	// Plot one waypoint at each turn of the shortest water passage.
	route := gs.shortPortRoute(gs.markedPort().GetID(), false)
	prev := gs.player.GetPos()
	for i, p := range route {
		if i+1 == len(route) || route[i+1].X-p.X != p.X-prev.X || route[i+1].Y-p.Y != p.Y-prev.Y {
			gs.addWaypoint(p)
		}
		prev = p
	}
	for _, key := range []string{"N", "R"} {
		gs.handleKeyPress(key)
	}
	for range 12 {
		gs.advanceTravel(60)
	}
	gs.handleKeyPress("D")
	gs.handleKeyPress("N")
	gs.handleKeyPress("R")
	save := gs.snapshot()
	loaded, err := save.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	loaded.handleKeyPress("Space")
	for _, crew := range []*GameState{gs, loaded} {
		for range 1000 {
			if !crew.course.Active {
				break
			}
			crew.processTick()
		}
		if crew.adjacentDockTown() == nil || crew.adjacentDockTown() != crew.markedPort() || crew.flagship.H != 100 {
			t.Fatalf("tick %d at %v, damage %d, course %+v, notice %s, nearby %v", crew.clock.CurrentTick(), crew.player.GetPos(), crew.flagship.Damage(), crew.course, crew.activeNotice(), len(crew.nearbyShips()))
		}
	}
	if gs.clock.CurrentTick() != loaded.clock.CurrentTick() {
		t.Fatal("reload changed arrival tick")
	}
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("Escape")
	gs.pinPort(gs.towns.GetByID(home))
	gs.handleKeyPress("N")
	if !gs.course.Active || gs.course.PortID != home || !gs.canPlotPort() {
		t.Fatal("delivery did not unlock a return passage", gs.course.Active, gs.course.PortID, home, gs.canPlotPort(), gs.activeNotice())
	}
}

func TestReassignNavigatorAtSea(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	press("Enter", "H", "R")
	_, good := gs.company.hero(1).favor()
	gs.hold.Cargo.Add(good, 1)
	press("K", "Enter", "F", "K", "Escape", "Escape", "K", "P", "1", "K", "M", "P", "P", "N", "R")
	if !gs.course.Active {
		t.Fatal("experienced recruit could not plot a passage", gs.activeNotice())
	}
	port := gs.markedPort()
	for range 40 {
		gs.processTick()
	}
	press("K", "P", "1", "K")
	if gs.course.Active || gs.player.GetSail() != sailing.SailFurled || gs.travelRate != 1 || gs.markedPort() != port {
		t.Fatal("untrained relief should stop safely and preserve the port mark")
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = loaded
	press("Space", "K", "P", "1", "K", "N")
	if !gs.course.Active || gs.course.PortID != port.GetID() {
		t.Fatal("experienced officer could not resume after reload")
	}
	givePost(gs, 1, quartermaster)
	if gs.course.Active || !gs.validCourse(gs.course) {
		t.Fatal("Quartermaster kept the Navigator’s course")
	}
}
