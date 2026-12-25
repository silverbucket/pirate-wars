package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"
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
	for range 577 {
		gs.processTick()
	}
	keys("H", "D", "D", "Escape")
	if gs.standing("French").Score != -1 {
		t.Fatal("same demand counted twice")
	}
	for range 361 {
		gs.processTick()
	}
	keys("H", "D", "Escape")
	if gs.standing("French").Reopens != 1418 || gs.standing("English").Score != 0 || gs.notoriety != 2 {
		t.Fatal("expected only French ports to close")
	}
	keys("Enter")
	if ViewType != world.ViewTypeDock {
		t.Fatal("English port refused entry")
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
	if ViewType != world.ViewTypeMainMap || !strings.Contains(gs.activeNotice(), "28 August") || !gs.job.accepted {
		t.Fatal("missing refusal or paid too early")
	}
	for gs.clock.CurrentTick() < 1417 {
		gs.processTick()
	}
	if gs.tryOpenDock() {
		t.Fatal("opened before deadline")
	}
	gs.processTick()
	if !gs.tryOpenDock() || gs.courierPaid != 11 || gs.standing("French").Score != 0 || gs.notoriety != 2 {
		t.Fatal("failed to restore trade after closure")
	}
	save.Relations[factionIndex("French")].Reopens = save.Tick
	if _, err := save.restore(gs.logger); err == nil {
		t.Fatal("invalid closure accepted")
	}
}
