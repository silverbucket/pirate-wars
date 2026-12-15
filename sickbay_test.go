package main

import (
	"strings"
	"testing"

	"pirate-wars/cmd/economy"
)

func TestSickbayRecovery(t *testing.T) {
	gs := GameState{
		company: shipCompany{Hands: 11, Wounded: 6},
		stores:  upkeep{Morale: 60, Food: 4},
		clock:   economy.ClockAt(240, 239),
	}
	c := &gs.company
	gs.upkeepTick()
	if c.Wounded != 6 || c.recoveryRate() != 1 || len(gs.history) != 0 {
		t.Fatal("treatment before midnight")
	}
	gs.clock.Tick()
	gs.upkeepTick()
	if c.Wounded != 5 || c.readyHands() != 6 || c.Hands != 11 || len(gs.history) != 1 {
		t.Fatal("unassisted recovery should restore one hand")
	}
	c.Companions = []officer{{Name: "Anne", Station: surgeon}}
	row := c.sickbayRow()
	if c.recoveryRate() != 2 || !strings.Contains(row.subtext, "Anne") || !strings.HasSuffix(row.subtext, "3") {
		t.Fatalf("expected three midnights with Anne: %s", row.subtext)
	}
	gs.clock = economy.ClockAt(240, 480)
	gs.hold.Gold = wages
	gs.upkeepTick()
	if c.Wounded != 3 || !strings.Contains(string(gs.history[len(gs.history)-1].Event), "Anne · 2 back on duty") {
		t.Fatalf("missing treatment report: %+v", gs.history)
	}
	hero := c.specialist(surgeon)
	hero.Profile.Attributes = startingAttributes("Shipwreck survivor")
	if c.recoveryRate() != 3 {
		t.Fatal("skilled surgeon should restore three hands")
	}
	hero.Profile.Attributes = startingAttributes("Merchant")
	hero.XP = 1
	if c.recoveryRate() != 3 {
		t.Fatal("experienced surgeon should restore three hands")
	}
	c.Wounded = 2
	gs.clock = economy.ClockAt(240, 720)
	gs.upkeepTick()
	if c.Wounded != 0 || c.readyHands() != 11 || !strings.Contains(string(gs.history[len(gs.history)-1].Event), "2 back on duty") {
		t.Fatal("treatment must be limited to remaining injuries")
	}
	count := len(gs.history)
	gs.recoverHands()
	if len(gs.history) != count {
		t.Fatal("empty sickbay reported a recovery")
	}
}
