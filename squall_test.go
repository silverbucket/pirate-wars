package main

import (
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestSquallWarningAndReefingAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for range 350 {
		gs.processTick()
	}
	gs.travelRate = 8
	for range 32 {
		gs.processTick()
	}
	if gs.travelRate != 1 || gs.inSquall(gs.player.GetPos(), 0) || !gs.inSquall(gs.player.GetPos(), lookoutRange) {
		t.Fatal("missing advance warning")
	}
	for range 17 {
		gs.processTick()
	}
	before := gs.snapshot()
	gs.handleKeyPress("1")
	gs.processTick()
	if gs.damage != 3 {
		t.Fatalf("full sail damage %d", gs.damage)
	}
	safe, err := before.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	safe.handleKeyPress("Space")
	safe.handleKeyPress("2")
	safe.processTick()
	if safe.squallCenter() != gs.squallCenter() || safe.damage != 0 || safe.player.GetSail() != sailing.SailHalf {
		t.Fatal("storm changed after reload or damaged reefed ship")
	}
	pos := safe.player.GetPos()
	safe.player.SetHeading(common.FacingE)
	safe.steerStep(common.Coordinates{X: pos.X + 1, Y: pos.Y})
	if safe.player.GetSail() != sailing.SailHalf {
		t.Fatal("helmsman set full sail in squall")
	}
}
