package main

import (
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestSpyglassFollowsWearerAcrossAssignments(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 42)
	keys := func(list ...string) {
		for _, key := range list {
			gs.handleKeyPress(key)
		}
	}
	keys("K", "I", "1", "K")
	if gs.company.Spyglass != glassMissing {
		t.Fatal("equipped an undiscovered spyglass")
	}
	keys("Enter", "T", "I", "I")
	if gs.company.Spyglass != glassStowed || gs.hold.Cargo.Total() != 0 || len(gs.history) != 1 {
		t.Fatal("expected one personal item outside trade cargo")
	}
	keys("H", "R", "Escape", "Escape", "K", "A", "Right", "L", "I", "1")
	if gs.company.Spyglass != glassCaptain || gs.company.specialist(lookout) == nil {
		t.Fatal("captain and lookout setup failed")
	}
	// Probe the actual watch, including the first tile beyond its limit.
	check := func(radius int) {
		t.Helper()
		at := gs.player.GetPos()
		for _, d := range []int{radius + 1, radius} {
			gs.course = shipCourse{Order: "Hunt", Active: true, Points: []common.Coordinates{{X: at.X + 1, Y: at.Y}}}
			gs.npcs.GetList()[0].SetPos(common.Coordinates{X: at.X + d, Y: at.Y})
			gs.checkCourse()
			if (gs.course.WatchID != "") != (d == radius) {
				t.Fatalf("expected Hunt range %d, contact distance %d, wearer %d", radius, d, gs.company.Spyglass)
			}
		}
	}
	check(7)
	keys("2", "2")
	if gs.company.glassHero() != gs.company.specialist(lookout) {
		t.Fatal("transfer missed the lookout")
	}
	check(9)
	keys("K")
	loaded, err := gs.snapshot().restore(logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = loaded
	check(9)
	keys("K", "A", "Right", "B", "I")
	if gs.company.glassHero() != gs.company.specialist(cook) {
		t.Fatal("equipment stayed with the post")
	}
	check(6)
	keys("H", "N")
	if gs.company.glassHero() != &gs.company.Officer {
		t.Fatal("promotion lost the spyglass")
	}
	check(6)
	keys("I", "3")
	check(5)
	if gs.company.Spyglass != glassStowed {
		t.Fatal("failed to stow equipment")
	}
	broken := gs.snapshot()
	broken.Company.Spyglass = glassOwner(lastHeroID + 2)
	if _, err := broken.restore(logger); err == nil {
		t.Fatal("loaded an unknown wearer")
	}
}
