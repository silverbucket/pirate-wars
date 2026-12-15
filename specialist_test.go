package main

import (
	"testing"

	"pirate-wars/cmd/economy"
)

func TestWatchStationConflicts(t *testing.T) {
	c := shipCompany{Companions: []officer{{}, {}}}
	if !c.validStations() {
		t.Fatal("unassigned companions must load from older saves")
	}
	c.Officer.Station = surgeon
	if c.validStations() {
		t.Fatal("first officer also serving as surgeon")
	}
	c.Officer.Station = ""
	for _, duty := range specialistDuties {
		c.Companions[0].Station = duty
		c.Companions[1].Station = ""
		if !c.validStations() || c.specialist(duty) != &c.Companions[0] {
			t.Fatalf("missing specialist for %s", duty)
		}
		c.Companions[1].Station = duty
		if c.validStations() {
			t.Fatalf("two heroes assigned to %s", duty)
		}
	}
	for _, duty := range []assignment{navigator, quartermaster, "Unrecognized duty"} {
		c.Companions[0].Station = duty
		if c.validStations() {
			t.Fatalf("accepted invalid companion post %s", duty)
		}
	}
}

func TestSpecialistUpkeep(t *testing.T) {
	gs := GameState{
		company: shipCompany{Hands: 12, Companions: []officer{{Station: cook}, {Station: firstMate}, {Station: surgeon}}},
		clock:   economy.ClockAt(240, 480),
		stores:  upkeep{Food: 1, Morale: 60},
	}
	gs.hold.Gold = wages
	gs.upkeepTick()
	if gs.stores != (upkeep{Morale: 69}) || gs.hold.Gold != 0 ||
		len(gs.history) != 2 || gs.history[0].Morale != 1 || gs.history[1].Morale != 8 {
		t.Fatalf("cook and first mate on payday: %+v %+v", gs.stores, gs.history)
	}
	gs.clock = economy.ClockAt(240, 960)
	gs.upkeepTick()
	if gs.stores != (upkeep{Morale: 37, Arrears: wages}) ||
		len(gs.history) != 4 || gs.history[2].Morale != -16 || gs.history[3].Morale != -16 {
		t.Fatalf("surgeon on a hungry, unpaid day: %+v %+v", gs.stores, gs.history)
	}
}

func TestCarpenterQuoteMatchesPayment(t *testing.T) {
	gs := GameState{damage: 28, clock: economy.NewClock(240)}
	if gs.repairCost() != 3 {
		t.Fatal("unexpected baseline repair cost")
	}
	gs.company.Companions = []officer{{Station: carpenter}}
	gs.hold.Gold = 2
	if gs.repairCost() != 2 || gs.repairRow().buttons[0].disabled {
		t.Fatal("missing carpenter discount")
	}
	gs.repairHull()
	if gs.hold.Gold != 0 || gs.damage != 0 || gs.repairCost() != 0 || len(gs.history) != 1 || gs.history[0].Gold != -2 {
		t.Fatal("carpenter repair charged incorrectly")
	}
	gs.damage = 1
	if gs.repairCost() != 1 {
		t.Fatal("carpenter made minor damage free or unrepairable")
	}
}
