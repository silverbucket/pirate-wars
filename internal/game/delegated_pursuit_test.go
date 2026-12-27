package game

import (
	"testing"

	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// Open the spyglass on a merchant four tiles east of Coral Gate while
// the crew has an active course to Port Indigo.
func examineMerchantAtSea(t *testing.T) *GameState {
	t.Helper()
	view, examine := ViewType, ExamineData
	t.Cleanup(func() { ViewType, ExamineData = view, examine })
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officers[0].XP = 1
	for _, key := range []string{"Enter", "J", "Escape", "N", "R"} {
		gs.handleKeyPress(key)
	}
	if !gs.course.Active || gs.course.PortID == "" {
		t.Fatal(gs.activeNotice())
	}
	ship := &gs.npcs.GetList()[0]
	pos := gs.player.GetPos()
	pos.X += 4
	ship.SetPos(pos)
	gs.handleKeyPress("X")
	for range ExamineData.Count() {
		if ExamineData.GetFocusedEntity().GetID() == ship.GetID() {
			return gs
		}
		gs.handleKeyPress("Right")
	}
	t.Fatal("merchant missing from spyglass")
	return nil
}

func TestInterceptStopsForCaptainAfterReload(t *testing.T) {
	gs := examineMerchantAtSea(t)
	port := gs.course.PortID
	id := ExamineData.GetFocusedEntity().GetID()
	gs.handleKeyPress("I")
	if gs.pursuit.Mode != intercept || gs.pursuit.ID != id || gs.course.Active || gs.travelRate != 1 || ViewType != world.ViewTypeMainMap {
		t.Fatalf("interception did not take over: %+v, %s", gs.pursuit, gs.activeNotice())
	}
	gs.processTick()
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.pursuit != gs.pursuit || loaded.course.Active || loaded.course.PortID != port {
		t.Fatal("lost interception or original destination on reload")
	}
	loaded.handleKeyPress("Space")
	loaded.sailingCfg.NPCSkipPercent = 100
	for range 150 {
		loaded.processTick()
		if loaded.pursuit.Mode == 0 {
			break
		}
	}
	if loaded.pursuit.Mode != 0 || loaded.pursuit.ID != id || loaded.hailTarget() != loaded.quarry() || loaded.quarry() == nil || loaded.player.GetSail() != sailing.SailFurled {
		t.Fatalf("failed to stop in hail range: %+v, %s", loaded.pursuit, loaded.activeNotice())
	}
	if !loaded.paused || ViewType != world.ViewTypeMainMap || loaded.notoriety != 0 || loaded.course.Active {
		t.Fatal("the crew must wait for the captain")
	}
	loaded.handleKeyPress("H")
	if loaded.hailData.NpcID != id {
		t.Fatal("hail missed the selected merchant")
	}
}

func TestShadowFollowsUntilDismissed(t *testing.T) {
	gs := examineMerchantAtSea(t)
	port := gs.course.PortID
	gs.sailingCfg.NPCSkipPercent = 100
	gs.handleKeyPress("S")
	ship := &gs.npcs.GetList()[0]
	for leg := range 2 {
		if leg == 1 {
			pos := ship.GetPos()
			pos.X += 2
			ship.SetPos(pos)
		}
		start := gs.player.GetPos()
		for range 80 {
			gs.processTick()
		}
		if d := gs.rangeTo(ship); gs.player.GetPos() == start || gs.pursuit.Mode != shadow || d < 2 || d > 3 || gs.course.Active || gs.player.GetSail() != sailing.SailFurled {
			t.Fatalf("failed to shadow merchant at range %.1f: %+v", d, gs.pursuit)
		}
	}
	gs.handleKeyPress("T")
	if gs.pursuit.ID != "" || gs.pursuit.Mode != 0 || gs.course.Active {
		t.Fatal("breaking off should return the helm to the captain")
	}
	gs.handleKeyPress("N")
	if !gs.course.Active || gs.course.PortID != port {
		t.Fatal("original course could not be resumed")
	}
}

func TestManualHelmCancelsInterception(t *testing.T) {
	gs := examineMerchantAtSea(t)
	gs.handleKeyPress("I")
	gs.processTick()
	if gs.pursuit.Mode != intercept {
		t.Fatal("expected an active interception")
	}
	gs.handleKeyPress("A")
	if gs.pursuit.Mode != 0 || gs.course.Active {
		t.Fatal("manual steering failed to take over")
	}
}

func TestPursuitLostFromSight(t *testing.T) {
	gs := examineMerchantAtSea(t)
	gs.handleKeyPress("I")
	gs.handleKeyPress("8")
	if gs.travelRate != 1 {
		t.Fatal("accelerated during interception")
	}
	ship := gs.quarry()
	pos := ship.GetPos()
	pos.X += 50
	ship.SetPos(pos)
	gs.processTick()
	if gs.pursuit.ID != "" || gs.player.GetSail() != sailing.SailFurled || gs.course.Active {
		t.Fatal("continued sailing after losing sight")
	}
}
