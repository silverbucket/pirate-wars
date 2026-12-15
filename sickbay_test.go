package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"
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

func TestIllnessAcrossMeals(t *testing.T) {
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 42)
	gs.company.Hands, gs.company.Wounded, gs.stores.Food = 8, 1, 0
	midnight := func(gs *GameState, day int) {
		gs.clock = economy.ClockAt(240, day*240)
		gs.upkeepTick()
	}
	midnight(gs, 1)
	if !gs.company.MissedMeal || gs.company.readyHands() != 7 || gs.company.Sick != 0 || !strings.Contains(gs.activeNotice(), "Illness") {
		t.Fatal("first missed meal should pause treatment and warn")
	}
	first := gs.snapshot()
	resume := func(s voyageSave) *GameState {
		t.Helper()
		restored, err := s.restore(logger)
		if err != nil {
			t.Fatal(err)
		}
		return restored
	}
	gs = resume(first)
	midnight(gs, 2)
	if gs.company.Sick != 2 || gs.company.readyHands() != 5 || gs.company.nightsToRecover(0) != 3 || gs.company.watchPenalty(gs.company.readyHands()) != 24 {
		t.Fatal("illness did not reduce watch strength")
	}
	sick := gs.snapshot()
	gs = resume(sick)
	gs.stores.Food = 1
	midnight(gs, 3)
	if gs.company.MissedMeal || gs.company.Sick != 1 || gs.company.Wounded != 1 {
		t.Fatal("one meal should restore one sick hand and reset hunger")
	}
	midnight(gs, 4)
	if gs.company.Sick != 1 || gs.company.Wounded != 1 {
		t.Fatal("hunger streak survived a full meal")
	}
	gs = resume(first)
	gs.stores.Food = 1
	midnight(gs, 2)
	if gs.company.readyHands() != 8 || gs.company.MissedMeal {
		t.Fatal("restocking after the warning should prevent illness and heal wounds")
	}
	for _, invalid := range []int{-1, 7} {
		sick.Company.Sick = invalid
		if _, err := sick.restore(logger); err == nil {
			t.Fatal("invalid sick count accepted")
		}
	}
}

func TestLastHandAndSharedTreatment(t *testing.T) {
	gs := GameState{company: shipCompany{Hands: 5, Wounded: 2, MissedMeal: true}, stores: upkeep{Morale: 100}}
	gs.company.Companions = []officer{{Name: "Anne", Station: surgeon, XP: 1}}
	for _, tick := range []int{240, 480} {
		gs.clock = economy.ClockAt(240, tick)
		gs.upkeepTick()
		if gs.company.readyHands() != 1 || gs.company.Sick != 2 {
			t.Fatal("last hand must stay on watch")
		}
	}
	gs.stores.Food = 1
	gs.clock = economy.ClockAt(240, 720)
	gs.upkeepTick()
	if gs.company.Sick != 0 || gs.company.Wounded != 1 {
		t.Fatal("surgeon must share three treatments across sick and wounded")
	}
}

func TestLeaderRecoveryFollowsPerson(t *testing.T) {
	gs := GameState{company: shipCompany{Hands: 8, Profile: character{Health: 70}, Officer: officer{Profile: character{Health: 85}}, Companions: []officer{{Name: "Anne", Profile: character{Health: 70}, Station: masterAtArms}}}, stores: upkeep{Morale: 100}}
	gs.clock = economy.ClockAt(240, 240)
	gs.upkeepTick()
	c := &gs.company
	if c.Profile.Health != 70 || c.Companions[0].Profile.Health != 70 {
		t.Fatal("recovered without food")
	}
	c.Companions[0].Station = surgeon
	gs.stores.Food = 1
	gs.clock = economy.ClockAt(240, 480)
	gs.upkeepTick()
	if c.Profile.Health != 90 || c.Officer.Profile.Health != 100 || c.Companions[0].Profile.Health != 90 {
		t.Fatal("reassignment lost injury or treatment rate")
	}
}
