package main

import (
	"testing"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestTruceSuspendsLettersAndEndsOnlyUnwonBounties(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	berthAtFlag(t, gs, "English")
	stageTrader(t, gs, 14)
	day := economy.TicksPerMonth
	gs.changeStanding("English", 20)
	gs.clock = economy.ClockAt(4*day - 1)
	for _, key := range []string{"Enter", "F", "C", "B", "Escape", "Escape"} {
		gs.handleKeyPress(key)
	}
	if !gs.licensed("French") || gs.bounty.Ship == "" || gs.warStatus("Dutch") != "Truce until August" {
		t.Fatal("wrong front or offers on the eve of truce")
	}
	before := gs.snapshot()
	gs.travelRate = 8
	gs.processTick()
	if gs.licensed("French") || gs.bounty.Ship != "" || gs.travelRate != 1 || gs.warStatus("French") != "Truce until September" {
		t.Fatal("truce failed to suspend letter, cancel bounty and slow travel")
	}
	restored, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if restored.licensed("French") {
		t.Fatal("reload reactivated suspended letter")
	}
	restored.clock = economy.ClockAt(6*day - 1)
	ViewType = world.ViewTypeMainMap
	restored.paused = false
	restored.processTick()
	if !restored.licensed("French") {
		t.Fatal("letter failed to reactivate")
	}
	before.Bounty.Won = true
	gs, err = before.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	ViewType = world.ViewTypeMainMap
	gs.paused = false
	gs.processTick()
	gold := gs.hold.Gold
	gs.handleKeyPress("Enter")
	if gs.hold.Gold != gold+bountyPay {
		t.Fatal("truce forfeited an earned bounty")
	}
	gs.commission = ""
	gs.changeStanding("English", 20)
	for _, key := range []string{"F", "C", "B"} {
		gs.handleKeyPress(key)
	}
	if gs.dockPage != dockPageFlags || gs.commission != "" || gs.bounty.Ship != "" || gs.standing("English").Score != 40 {
		t.Fatal("truce allowed new work")
	}
}
