package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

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
	gs.pursuit = pursuit{ID: gs.bounty.Ship, Mode: intercept}
	gs.travelRate = 8
	gs.processTick()
	if gs.pursuit.ID != "" || gs.licensed("French") || gs.bounty.Ship != "" || gs.travelRate != 1 || gs.warStatus("French") != "Truce until September" {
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
	gs.spendCommission()
	gs.changeStanding("English", 20)
	for _, key := range []string{"F", "C", "B"} {
		gs.handleKeyPress(key)
	}
	if gs.dockPage != dockPageFlags || gs.commission != "" || gs.bounty.Ship != "" || gs.standing("English").Score != 40 {
		t.Fatal("truce allowed new work")
	}
}

func TestFortyYearsOfFronts(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for m := 0; m < 40*12; m++ {
		gs.clock = economy.ClockAt(m * economy.TicksPerMonth)
		if partnerFlag("Pirate", m) != "" || rivalFlag("Pirate") != "" || gs.warStatus("Pirate") != "Neutral league" {
			t.Fatal("league took sides")
		}
		for _, flag := range []string{"English", "French", "Dutch", "Spanish"} {
			rival, ally := rivalFlag(flag), partnerFlag(flag, m)
			if rival == ally || rival == flag || ally == flag || rivalFlag(rival) != flag || partnerFlag(ally, m) != flag || partnerFlag(flag, m+6) != rivalFlag(ally) {
				t.Fatalf("month %d, %s against %s with %s", m, flag, rival, ally)
			}
			truce, next := gs.treaty(flag)
			other, date := gs.treaty(rival)
			offset := 0
			if flag == "Dutch" || flag == "Spanish" {
				offset = 1
			}
			if truce != ((m+offset)%6 >= 4) || truce != other || next != date || next <= m || next > m+4 {
				t.Fatalf("front out of step in month %d for %s", m, flag)
			}
		}
	}
	gs.clock = economy.ClockAt(0)
	if !strings.HasSuffix(gs.warNews("English"), "allied with the Dutch until September") {
		t.Fatal(gs.warNews("English"))
	}
	gs.clock = economy.ClockAt(6 * economy.TicksPerMonth)
	if !strings.HasSuffix(gs.warNews("English"), "allied with the Spanish until March") {
		t.Fatal(gs.warNews("English"))
	}
}
