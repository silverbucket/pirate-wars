package main

import (
	"path/filepath"
	"testing"

	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func crownReefBattle(t *testing.T) *GameState {
	t.Helper()
	old := ViewType
	t.Cleanup(func() { ViewType = old })
	ViewType = world.ViewTypeTitle
	gs := &GameState{logger: zap.NewNop().Sugar()}
	gs.handleKeyPress("B")
	gs.handleKeyPress("O")
	if !gs.fighting() || !gs.paused || gs.notoriety != 3 || gs.nearFort(gs.quarry()).side != -1 {
		t.Fatal("expected paused battle under hostile fort")
	}
	gs.handleKeyPress("Space")
	return gs
}

func TestBattlePassesResumeAndClaim(t *testing.T) {
	gs := crownReefBattle(t)
	gs.handleKeyPress("F")
	if gs.pursuit.Battle.Volley != 0 {
		t.Fatal("fired without making way")
	}
	for i := 0; i < 37; i++ {
		switch i {
		case 8, 18, 28:
			for range 16 {
				gs.handleKeyPress("Left")
			}
		case 5:
			before := gs.pursuit
			if before.Battle.Volley == 0 || before.Battle.Enemy.Ticks == 0 || before.Battle.Shore.Ticks == 0 {
				t.Fatal(before)
			}
			path := filepath.Join(t.TempDir(), "battle")
			if err := gs.saveVoyage(path); err != nil {
				t.Fatal(err)
			}
			if err := gs.loadVoyage(path); err != nil {
				t.Fatal(err)
			}
			gs.processTick()
			if !gs.paused || gs.pursuit != before {
				t.Fatal("changed exchange on load")
			}
			gs.handleKeyPress("Space")
		}
		switch i {
		case 4, 18, 26, 34:
			gs.handleKeyPress("F")
		}
		gs.processTick()
	}
	if !gs.paused || ViewType != world.ViewTypeScene || gs.flagship.H == 100 || gs.fighting() || gs.pursuit != (pursuit{}) {
		t.Fatalf("expected surrender after four passes, got %+v", gs.pursuit)
	}
	before := gs.hold.Cargo.Total()
	readScene(gs)
	gs.handleKeyPress("1")
	if gs.hold.Cargo.Total() != before+gs.scene.Battle.Share || gs.scene.Page != 2 {
		t.Fatal("could not claim surrendered shipment")
	}
}

func TestBattleMovementAndWithdrawal(t *testing.T) {
	gs := crownReefBattle(t)
	for range 4 {
		gs.processTick()
	}
	gs.handleKeyPress("R")
	if gs.pursuit.Battle.Volley == 0 {
		t.Fatal("missed opening")
	}
	for range volleyTicks {
		gs.processTick()
	}
	if gs.engagement().Pace >= .63 || gs.pursuit.Battle.Resolve != 8 {
		t.Fatal("rigging hit did not slow merchant")
	}
	gs.handleKeyPress("3")
	for range reloadTicks {
		gs.processTick()
		gs.handleKeyPress("F")
	}
	if gs.pursuit.Battle.Resolve != 8 || gs.flagship.H == 100 {
		t.Fatal("stationary exchange", gs.pursuit)
	}
	gs.handleKeyPress("T")
	if gs.pursuit != (pursuit{}) || gs.engagement().ID != "" {
		t.Fatal("did not release trader")
	}
}

func TestBattleFortAllegiance(t *testing.T) {
	gs := crownReefBattle(t)
	ship := gs.quarry()
	flag := ship.GetFlag()
	gs.changeStanding(flag, 2) // The demand already cost one point.
	if gs.nearFort(ship).active() {
		t.Fatal("fort chose between two friends")
	}
	gs.pursuit.Battle.Resolve = 1
	gs.pursuit.Battle.Shore = danger{At: ship.GetPos(), Ticks: 1, Ally: true}
	gs.battleTick()
	if !gs.fighting() {
		t.Fatal("fort forced surrender on its own")
	}
}

func TestBattleAtFriendlyPort(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 8)
	berthAtFlag(t, gs, "English")
	stageTrader(t, gs, 15)
	gs.changeStanding("English", 1)
	for _, key := range []string{"H", "D", "F"} {
		gs.handleKeyPress(key)
	}
	if !gs.fighting() || !gs.engagement().AvoidFort {
		t.Fatal("foreign trader failed to avoid friendly port")
	}
	gs.processTick()
	gs.processTick()
	if d := gs.pursuit.Battle.Shore; !d.Ally || d.At != gs.quarry().GetPos() {
		t.Fatal("fort failed to back captain", d)
	}
	gs.changeStanding("English", -3)
	if !gs.engagement().SeekFort {
		t.Fatal("embargoed port failed to intervene")
	}
}
