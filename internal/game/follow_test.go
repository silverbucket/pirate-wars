package game

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/common"
	"pirate-wars/internal/world"
)

func TestFollowFlagship(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	reload := func(save voyageSave) {
		t.Helper()
		v, err := save.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = v
		ViewType = world.ViewTypeMainMap
		keys("Space")
	}
	gs.hold.Gold = 120
	gs.company.Officers[0].XP = 1
	keys("Enter", "H", "Down", "Enter", "Escape", "M", "Right", "Right", "Right", "Right", "B", "Escape", "Escape", "K", "P", "1", "K", "Enter")
	setTrust(&gs.company, gs.company.helmsman(), 3)
	keys("S", "L", "N", "N", "B")
	keys("F", "D", "Escape", "Escape")
	if !gs.fleet.following() || gs.fleet.Units != 5 || gs.hold.Cargo.Total() != 0 {
		t.Fatal("failed to load convoy")
	}
	reload(gs.snapshot())
	keys("K", "P", "1", "K", "Enter", "J", "Escape", "N", "R")
	for range 23 {
		gs.processTick()
	}
	reload(gs.snapshot())
	for range 500 {
		if !gs.course.Active {
			break
		}
		gs.processTick()
		if gs.fleet.AtSea && gs.fleet.Position == gs.player.GetPos() {
			t.Fatal("overlap")
		}
	}
	port := gs.adjacentDockTown()
	if port == nil || port != gs.markedPort() || !gs.fleet.AtSea || len(gs.fleet.Route) < 2 {
		t.Fatal("sloop should still be following")
	}
	lag := gs.snapshot()
	if g := fightAway(t, lag, "", false); !g.fleet.following() {
		t.Fatal("a fight lost the sloop")
	}
	keys("Enter", "S", "L")
	gs.stores.Reserve = true
	gs.hold.Gold = gs.payDue()
	keys("C")
	if !gs.fleet.following() || gs.hold.Gold != gs.payDue() || !strings.Contains(gs.activeNotice(), "Wages reserved") {
		t.Fatal("recall should explain the protected payroll and leave the convoy intact")
	}
	reload(lag)
	keys("Enter", "S", "L", "R", "Escape", "Escape")
	if !gs.fleet.following() {
		t.Fatal("unloaded distant sloop")
	}
	for range 240 {
		if len(gs.fleet.Route) == 1 {
			break
		}
		gs.processTick()
	}
	if !strings.Contains(gs.activeNotice(), "Sloop alongside") || !common.IsPositionAdjacent(gs.fleet.Position, gs.player.GetPos()) {
		t.Fatal("no rendezvous")
	}
	reload(gs.snapshot())
	gold := gs.hold.Gold
	keys("Enter", "S", "L", "C", "R", "R")
	if gs.hold.Gold != gold || gs.hold.Cargo.Total() != 5 || gs.fleet.Port != port.GetID() || gs.company.Away.Name != "" {
		t.Fatal("wrong transfer or duplicate charge")
	}
	reload(lag)
	keys("Enter", "S", "L", "C", "Escape", "Escape")
	if gs.fleet.following() || gs.fleet.ReturnPort != port.GetID() {
		t.Fatal("recall did not replace follow order")
	}
	reload(gs.snapshot())
	for range 500 {
		if gs.fleet.waiting() {
			break
		}
		gs.processTick()
	}
	keys("Enter", "S", "L", "R")
	if gs.hold.Cargo.Total() != 5 || gs.company.Away.Name != "" {
		t.Fatal("recall lost the cargo or crew")
	}
	reload(lag)
	ship := &gs.npcs.GetList()[0]
	next := gs.fleet.Route[0]
	ship.SetPos(next)
	for range 4 {
		gs.fleetTick()
	}
	if gs.fleet.Position == next || gs.fleet.Route[0] == next || gs.fleet.Route[len(gs.fleet.Route)-1] != gs.player.GetPos() {
		t.Fatal("failed to reroute around trader")
	}
	lag.Fleet.Route = lag.Fleet.Route[:len(lag.Fleet.Route)-1]
	if _, err := lag.restore(gs.logger); err == nil {
		t.Fatal("accepted wake ending away from flagship")
	}
}
