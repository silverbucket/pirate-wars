package main

import (
	"strings"
	"testing"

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
