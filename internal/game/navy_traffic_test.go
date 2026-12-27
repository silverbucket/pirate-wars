package game

import (
	"slices"
	"testing"

	"pirate-wars/internal/town"
)

func TestNavyReservesFleetDetour(t *testing.T) {
	gs := pirateReach(t)
	port := findPort(t, gs, "naval station", func(p *town.Town) bool { return p.GetFlag() != "Pirate" })
	f := &gs.fleet
	f.AtSea, f.Position, f.Mission = true, at(64, 30), followMission
	f.Route = gs.followDetour()
	if len(f.Route) < 3 {
		t.Fatal("missing initial wake")
	}
	blocked := f.Route[0]
	gs.navy = newNavalPatrol(port, blocked)
	if !gs.trafficBlocks(blocked) || !gs.buildOccupancy().IsOccupied(blocked, "") {
		t.Fatal("flagship failed to see patrol")
	}
	gs.course.Order = "Avoid"
	if !gs.trafficBlocks(f.Route[1]) {
		t.Fatal("avoid order failed to give patrol sea room")
	}
	for range 3 {
		if gs.clearSloopPassage() {
			t.Fatal("sloop sailed onto patrol")
		}
	}
	if !gs.clearSloopPassage() || slices.Contains(f.Route, blocked) {
		t.Fatalf("missing detour around patrol at %v, got %v", blocked, f.Route)
	}
}

func TestNavyOccupiesRescueBerth(t *testing.T) {
	gs := pirateReach(t)
	port, berth := gs.rescueBerth()
	if port == nil {
		t.Fatal("no rescue berth")
	}
	gs.navy = newNavalPatrol(port, berth)
	gs.passMonths(1, "Rescue")
	if !gs.sloopBlocked(berth) || !gs.buildOccupancy().IsOccupied(berth, "") {
		t.Fatal("time ashore dropped the naval patrol")
	}
	gs.months.remaining = 0
	if gs.moorAfterLoss() == nil || gs.player.GetPos() == berth {
		t.Fatal("rescued onto occupied berth")
	}
}
