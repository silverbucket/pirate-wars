package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"
)

func TestFlagClosesPortsAndReopensWithoutLosingDispatch(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officers[0].XP = 1
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	keys("Enter", "J", "U", "B", "B", "B", "Escape", "Escape")
	stageTrader(t, gs, 10)
	keys("H", "D", "D", "Escape")
	if gs.standing("French").Score != -1 {
		t.Fatal("same demand counted twice")
	}
	stageTrader(t, gs, 10)
	keys("H", "D", "Escape")
	reopens := gs.clock.CurrentTick() + embargoMonths*economy.TicksPerMonth
	reward := gs.job.reward
	if gs.standing("French").Reopens != reopens || gs.standing(gs.adjacentDockTown().GetFlag()).Score != 0 || gs.notoriety != 2 {
		t.Fatal("expected only French ports to close")
	}
	keys("Enter")
	if ViewType != world.ViewTypeDock {
		t.Fatal("Neutral port refused entry")
	}
	keys("Escape", "N")
	for range 500 {
		if !gs.course.Active {
			break
		}
		gs.processTick()
	}
	save := gs.snapshot()
	loaded, err := save.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = loaded
	keys("Space", "Enter")
	if ViewType != world.ViewTypeDiversion || !strings.Contains(gs.diversionScreen().rows[0].text, dueDate(reopens)) || !gs.job.accepted {
		t.Fatal("missing refusal or paid too early")
	}
	keys("W")
	for i := 0; i < reopens && gs.clock.CurrentTick() < reopens-1; i++ {
		gs.processTick()
	}
	if gs.clock.CurrentTick() != reopens-1 || gs.tryOpenDock() {
		t.Fatal("opened before deadline")
	}
	keys("W")
	gs.processTick()
	if !gs.paused || !gs.tryOpenDock() || gs.courierPaid != reward || gs.standing("French").Score != 0 || gs.notoriety != 2 {
		t.Fatal("failed to restore trade after closure")
	}
	save.Relations[factionIndex("French")].Reopens = save.Tick
	if _, err := save.restore(gs.logger); err == nil {
		t.Fatal("invalid closure accepted")
	}
}
