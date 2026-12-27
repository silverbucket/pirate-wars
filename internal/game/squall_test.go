package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestSquallWarningAndReefingAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 18)
	gs.travelRate = 8
	for range 4 * economy.TicksPerMonth {
		gs.processTick()
		if gs.inSquall(gs.player.GetPos(), lookoutRange) {
			break
		}
	}
	if gs.travelRate != 1 || gs.inSquall(gs.player.GetPos(), 0) || !gs.inSquall(gs.player.GetPos(), lookoutRange) {
		t.Fatal("missing advance warning")
	}
	for range 4 * economy.TicksPerMonth {
		if gs.inSquall(gs.player.GetPos(), 0) && (gs.clock.CurrentTick()+1)%squallDamageTicks == 0 {
			break
		}
		gs.processTick()
	}
	before := gs.snapshot()
	gs.handleKeyPress("1")
	gs.processTick()
	if gs.flagship.H != 97 {
		t.Fatalf("full sail damage %d", gs.flagship.Damage())
	}
	safe, err := before.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	safe.handleKeyPress("Space")
	safe.handleKeyPress("2")
	safe.processTick()
	if safe.squallCenter() != gs.squallCenter() || safe.flagship.H != 100 || safe.player.GetSail() != sailing.SailHalf {
		t.Fatal("storm changed after reload or damaged reefed ship")
	}
	pos := safe.player.GetPos()
	safe.player.SetHeading(common.FacingE)
	safe.steerStep(common.Coordinates{X: pos.X + 1, Y: pos.Y})
	if safe.player.GetSail() != sailing.SailHalf {
		t.Fatal("helmsman set full sail in squall")
	}
}

func TestStormEscort(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 18)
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
	gs.stores.Food = 8
	keys("Enter", "H", "R")
	gs.company.Officers[1].PayTrust = 3
	keys("Escape", "M", "2", "B", "Escape", "Escape", "K", "P", "1", "K", "Enter", "S", "L", "N", "N", "B", "Escape", "Escape")
	start := gs.snapshot()
	sail := func(order string) int {
		t.Helper()
		keys("Enter", "S", "L", order, "D", "Escape", "Escape")
		for range 4 * economy.TicksPerMonth {
			if gs.inSquall(gs.player.GetPos(), lookoutRange*2+5) {
				break
			}
			gs.processTick()
		}
		keys("2")
		gs.travelRate = 8
		warning := 0
		for range 4 * economy.TicksPerMonth {
			if gs.inSquall(gs.player.GetPos(), 0) && (gs.clock.CurrentTick()+1)%squallDamageTicks == 0 {
				break
			}
			gs.processTick()
			if warning == 0 && gs.travelRate == 1 {
				warning = gs.clock.CurrentTick()
			}
		}
		if warning == 0 || !gs.fleet.AtSea || !gs.inSquall(gs.player.GetPos(), 0) {
			t.Fatal("expected a warning followed by a squall at sea")
		}
		return warning
	}
	early := sail("E")
	if !gs.escortInRange() || gs.hold.Cargo.Total() != 5 || gs.fleet.Units != 0 {
		t.Fatal("escort took cargo or fell behind")
	}
	before := gs.snapshot()
	reload(before)
	keys("1")
	gs.processTick()
	if gs.flagship.H != 99 {
		t.Fatal("missing escort after reload")
	}
	reload(before)
	keys("2")
	gs.processTick()
	if gs.flagship.H != 100 {
		t.Fatal("half sail unsafe")
	}
	reload(before)
	gs.fleet.Position = gs.player.GetPos()
	gs.fleet.Position.X += escortRange
	if !gs.escortInRange() {
		t.Fatal("escort excluded at limit")
	}
	gs.fleet.Position.X++
	if gs.escortInRange() || gs.squallWarningRange() != lookoutRange {
		t.Fatal("distant escort still on watch")
	}
	keys("1")
	gs.processTick()
	if gs.flagship.H != 97 {
		t.Fatal("distant escort helped")
	}
	reload(before)
	gs.fleet.ReturnPort = gs.fleet.Port
	if gs.escortInRange() {
		t.Fatal("recalled escort still on watch")
	}
	before.Fleet.Units = 1
	if _, err := before.restore(gs.logger); err == nil {
		t.Fatal("accepted cargo on escort")
	}
	reload(start)
	ordinary := sail("F")
	keys("1")
	gs.processTick()
	if gs.flagship.H != 97 || ordinary <= early || gs.fleet.Units != 5 {
		t.Fatalf("follow warning %d, escort %d, damage %d", ordinary, early, gs.flagship.Damage())
	}
}
