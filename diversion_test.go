package main

import (
	"slices"
	"strings"
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"
)

func TestSixTrafficRetriesPreserveOrders(t *testing.T) {
	gs := signedCrossing(t, 38)
	gs.sailingCfg.NPCSkipPercent = 100
	pos, job, mark := gs.player.GetPos(), gs.job, gs.markedLead
	gs.handleKeyPress("N")
	gs.handleKeyPress("R")
	for i := 1; i <= passageWait; i++ {
		gs.processTick()
		if gs.clock.CurrentTick() != i || (i < passageWait && ViewType != world.ViewTypeMainMap) {
			t.Fatalf("unexpected stop at %d", i)
		}
	}
	if ViewType != world.ViewTypeDiversion || gs.course.Active || gs.player.GetPos() != pos || gs.job != job || gs.markedLead != mark || gs.retryDue != 0 {
		t.Fatal("traffic did not pause with the original orders")
	}
	gs.processTick()
	if gs.clock.CurrentTick() != passageWait {
		t.Fatal("time ran through the choice")
	}
	checkChoiceLayout(t, gs, gs.diversionScreen())
}

func TestDiversionRechecksAccessAndOmitsIndefiniteWait(t *testing.T) {
	gs := closedBuyerOnThree(t)
	port := gs.markedPort()
	gs.relations[factionIndex(port.GetFlag())].Reopens = 0
	for _, row := range gs.diversionScreen().rows {
		for _, b := range row.buttons {
			if strings.Contains(b.label, "Wait") {
				t.Fatal("offered an indefinite wait")
			}
		}
	}
	gs.handleKeyPress("W")
	alt := gs.towns.GetByID(gs.diversion.alternate)
	gs.changeStanding(alt.GetFlag(), -2)
	gs.handleKeyPress("D")
	if ViewType != world.ViewTypeDiversion || gs.diversion.alternate == alt.GetID() || gs.markedPort() != port || gs.course.Active {
		t.Fatal("sailed on stale advice")
	}
}

func TestPortWaitReload(t *testing.T) {
	for _, key := range []string{"W", "R"} {
		var gs *GameState
		if key == "W" {
			gs = closedBuyerOnThree(t)
		} else {
			gs = signedCrossing(t, 38)
			gs.handleKeyPress("N")
		}
		gs.handleKeyPress(key)
		gs.processTick()
		s := gs.snapshot()
		loaded, err := s.restore(gs.logger)
		if err != nil || loaded.waitPort == "" || loaded.waitPort != gs.waitPort || loaded.retryDue != gs.retryDue {
			t.Fatalf("%s lost order on reload: %v", key, err)
		}
		s.RetryDue = s.Tick + passageWait + 1
		if _, err := s.restore(gs.logger); err == nil {
			t.Fatal("accepted a retry beyond the deadline")
		}
	}
}

func TestTrafficRetryKeepsRoutePreference(t *testing.T) {
	keepView(t)
	for _, short := range []bool{true, false} {
		ViewType = world.ViewTypeMainMap
		gs := testChart(t, "##########", "#P~~~~~~~#", "#~~~~~~~~#", "#~~~~~~~~#", "#~~~~~~~~#", "#~~~~~~~~#", "#~~~~~~~~#", "#~~~~~~~~#", "#~~~~~~~~#", "#########1")
		gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingNW, 2)
		gs.company.Officers[0].XP = 1
		port := &gs.towns.GetTowns()[0]
		gs.pinPort(port)
		gs.course.Short = short
		want := gs.plannedRoute(port.GetID())
		gs.offerDiversion(port.GetID())
		gs.retryTraffic()
		for range passageRetry {
			gs.processTick()
		}
		if !gs.course.Active || gs.course.Short != short || !slices.Equal(gs.course.Route, want) {
			t.Errorf("short=%t: expected %v, got %v", short, want, gs.course.Route)
		}
	}
}

func TestChangingMarkCancelsTrafficRetry(t *testing.T) {
	gs := signedCrossing(t, 38)
	gs.handleKeyPress("N")
	gs.handleKeyPress("R")
	if gs.retryDue == 0 {
		t.Fatal("retry did not start")
	}
	gs.pinPort(gs.adjacentDockTown())
	if gs.waitPort != "" || gs.retryDue != 0 || gs.travelRate != 1 {
		t.Fatal("old retry survived a new chart mark")
	}
}
