package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestSpyglassServesTheWholeShip(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	// Probe the actual watch, including the first tile beyond its limit.
	check := func(radius int) {
		t.Helper()
		at := gs.player.GetPos()
		for _, d := range []int{radius + 1, radius} {
			gs.course = shipCourse{Order: "Hunt", Active: true, Points: []common.Coordinates{{X: at.X + 1, Y: at.Y}}}
			gs.npcs.GetList()[0].SetPos(common.Coordinates{X: at.X + d, Y: at.Y})
			gs.checkCourse()
			if (gs.course.WatchID != "") != (d == radius) {
				t.Fatalf("expected Hunt range %d, contact distance %d", radius, d)
			}
		}
		gs.course = shipCourse{}
	}
	check(7)
	for _, key := range []string{"Enter", "T", "Left", "Enter", "Enter", "Escape", "Escape"} {
		gs.handleKeyPress(key)
	}
	if !gs.company.hasGlass() || gs.hold.Cargo.Total() != 0 || len(gs.history) != 1 {
		t.Fatal("expected one spyglass outside trade cargo")
	}
	check(8)
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = loaded
	check(8)
	gs.company.Officers[0].Post = ""
	check(6)
	gs.company.Spyglass = 0
	check(5)
}
