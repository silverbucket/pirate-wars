package game

import (
	"math"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestNavigatorHasTheHelm(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	c.Officers = append(c.Officers, gs.recruits[0])
	first, hero := c.hero(0), c.hero(1)
	manual := gs.playerSailing()
	if c.helmsman() != first {
		t.Fatal("starting officer should steer")
	}
	for _, key := range []string{"K", "P", "1", "K"} {
		gs.handleKeyPress(key)
	}
	if c.helmsman() != hero || first.Post != "" {
		t.Fatal("new Navigator did not take the helm")
	}
	hero.XP = 8
	if got := c.helmBonus(hero); got != 20 {
		t.Fatalf("five credited XP got %d%%, want 20%%", got)
	}
	manual.PointOfSailClose = gs.playerSailing().PointOfSailClose
	if gs.playerSailing() != manual {
		t.Fatal("a Navigator sped up manual sailing")
	}
	checkSpeed := func() {
		t.Helper()
		if got, want := gs.playerSailing().HullSpeed, manual.HullSpeed*1.2; math.Abs(got-want) > 1e-9 {
			t.Fatalf("delegated hull speed %f, want %f", got, want)
		}
	}
	gs.course.Active = true
	checkSpeed()
	gs.course.Active = false
	gs.pursuit = pursuit{ID: gs.npcs.GetList()[0].GetID(), Mode: intercept}
	checkSpeed()
	gs.pursuit.Mode = 0
	if gs.playerSailing() != manual {
		t.Fatal("tracking without delegating must keep manual speed")
	}
}

func TestGreenWatchHoldsHeadingUntilLand(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for _, key := range []string{"K", "P", "6", "K", "2", "N"} {
		gs.handleKeyPress(key)
	}
	if gs.company.helmsman() != nil || !gs.course.Active {
		t.Fatal("green hands did not accept a heading", gs.activeNotice())
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = loaded
	if gs.company.helmsman() != nil || !gs.course.Active || gs.player.GetSail() != sailing.SailHalf {
		t.Fatal("heading order changed on reload")
	}
	gs.handleKeyPress("Space")
	heading := gs.player.GetFacing()
	step := common.FacingToDelta(heading)
	water := common.AddDirection(gs.player.GetPos(), step)
	gs.world.SetPositionType(water, common.TerrainTypeDeepWater)
	gs.world.SetPositionType(common.AddDirection(water, step), common.TerrainTypeRock)
	gs.wind = sailing.NewFixedWind(gs.sailingCfg, heading, 2)
	for range 50 {
		gs.processTick()
		if !gs.course.Active {
			break
		}
		if gs.player.GetSail() != sailing.SailHalf || gs.player.GetFacing() != heading {
			t.Fatal("green hands changed heading or sail setting")
		}
	}
	if gs.course.Active || gs.player.GetPos() != water || !strings.Contains(gs.activeNotice(), "Land ahead") || gs.player.GetSail() != sailing.SailFurled || gs.flagship.H != 100 {
		t.Fatal("watch failed to stop safely before land", gs.activeNotice())
	}
}

func TestGreenWatchStopsForShoalsAndTurns(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officers[0].Post = ""
	from := gs.player.GetPos()
	ahead := common.AddDirection(from, common.FacingToDelta(gs.player.GetFacing()))
	gs.world.SetPositionType(ahead, common.TerrainTypeShallowWater)
	gs.handleKeyPress("1")
	gs.handleKeyPress("N")
	gs.processTick()
	if gs.course.Active || gs.player.GetSail() != sailing.SailFurled || gs.player.GetPos() != from {
		t.Fatal("entered shoals at full sail")
	}
	turn := common.AddDirection(from, common.FacingToDelta(common.TackStarboard(gs.player.GetFacing())))
	gs.world.SetPositionType(turn, common.TerrainTypeDeepWater)
	gs.addWaypoint(turn)
	gs.handleKeyPress("2")
	gs.handleKeyPress("N")
	gs.processTick()
	if gs.course.Active || len(gs.course.Points) != 1 || gs.player.GetPos() != from || gs.player.GetSail() != sailing.SailFurled || !strings.Contains(gs.activeNotice(), "Turn "+common.FacingLabel(common.TackStarboard(gs.player.GetFacing()))) {
		t.Fatal("watch attempted turn or discarded orders")
	}
}

func TestRelievingHelmStopsPassage(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officers[0].XP = 1
	for _, key := range []string{"Enter", "J", "Escape", "N", "R", "K", "P", "6", "K", "N"} {
		gs.handleKeyPress(key)
	}
	if gs.course.Active || gs.markedPort() == nil || gs.travelRate != 1 || gs.player.GetSail() != sailing.SailFurled {
		t.Fatal("green hands took a port order or lost the destination")
	}
	for _, key := range []string{"K", "P", "1", "K", "N"} {
		gs.handleKeyPress(key)
	}
	if !gs.course.Active || len(gs.course.Route) == 0 {
		t.Fatal("could not resume after choosing a Navigator")
	}
}

func TestGreenWatchExplainsShoalCostAndSafeOrder(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	for _, manual := range []bool{false, true} {
		ViewType = world.ViewTypeMainMap
		gs := newVoyage(zap.NewNop().Sugar(), 42)
		from := gs.player.GetPos()
		ahead := common.AddDirection(from, common.FacingToDelta(gs.player.GetFacing()))
		gs.world.SetPositionType(ahead, common.TerrainTypeShallowWater)
		for _, key := range []string{"K", "P", "6", "K", "1", "N", "R"} {
			gs.handleKeyPress(key)
		}
		gs.advanceTravel(4)
		if gs.course.Active || gs.travelRate != 1 || gs.player.GetPos() != from || !strings.Contains(gs.activeNotice(), "1 hull per tile") || len(gs.history) == 0 || string(gs.history[len(gs.history)-1].Event) != gs.activeNotice() {
			t.Fatal("missing shoal warning or unsafe movement", gs.activeNotice())
		}
		want := 0
		if manual {
			gs.handleKeyPress("1")
			want = 1
		} else {
			gs.handleKeyPress("2")
			gs.handleKeyPress("N")
		}
		for range 100 {
			gs.processTick()
			if gs.player.GetPos() != from {
				break
			}
		}
		if gs.player.GetPos() != ahead || gs.flagship.Damage() != want {
			t.Fatalf("manual=%v: position %v, damage %d", manual, gs.player.GetPos(), gs.flagship.Damage())
		}
	}
}

func TestGreenWatchWaitsForTraffic(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	from := gs.player.GetPos()
	ahead := common.AddDirection(from, common.FacingToDelta(gs.player.GetFacing()))
	gs.world.SetPositionType(ahead, common.TerrainTypeDeepWater)
	gs.npcs.GetList()[0].SetPos(ahead)
	gs.company.Officers[0].Post = ""
	gs.handleKeyPress("2")
	gs.handleKeyPress("N")
	gs.processTick()
	if gs.course.Active || gs.player.GetPos() != from || !strings.Contains(gs.activeNotice(), "Traffic ahead") {
		t.Fatal("missing traffic warning", gs.activeNotice())
	}
}

func TestGreenWatchResumesAtManuallyReachedWaypoint(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	for _, another := range []bool{false, true} {
		ViewType = world.ViewTypeMainMap
		gs := newVoyage(zap.NewNop().Sugar(), 42)
		gs.company.Officers[0].Post = ""
		from := gs.player.GetPos()
		delta := common.FacingToDelta(gs.player.GetFacing())
		first := common.AddDirection(from, delta)
		last := common.AddDirection(first, delta)
		gs.world.SetPositionType(first, common.TerrainTypeDeepWater)
		gs.world.SetPositionType(last, common.TerrainTypeDeepWater)
		gs.addWaypoint(first)
		if another {
			gs.addWaypoint(last)
		}
		gs.handleKeyPress("2")
		for range 100 {
			gs.processTick()
			if gs.player.GetPos() != from {
				break
			}
		}
		if gs.player.GetPos() != first {
			t.Fatal("manual approach missed waypoint")
		}
		entries := len(gs.history)
		gs.handleKeyPress("2")
		gs.handleKeyPress("N")
		for range 100 {
			gs.processTick()
			if !gs.course.Active {
				break
			}
		}
		want := first
		if another {
			want = last
		}
		if gs.player.GetPos() != want || len(gs.course.Points) != 0 || gs.player.GetSail() != sailing.SailFurled || gs.activeNotice() != "Final waypoint reached" || len(gs.history) != entries {
			t.Fatalf("resume at waypoint (another=%v): pos %v, queued %v, notice %q", another, gs.player.GetPos(), gs.course.Points, gs.activeNotice())
		}
	}
}
