package game

import (
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
)

func TestDuelSailPreviewAndSteerage(t *testing.T) {
	gs := startDuel(t)
	d := gs.duel
	if got := battleSpeed(d.now.Foe.Speed); got != "8.6 kn" {
		t.Fatalf("brig speed %q", got)
	}
	gs.tap(632, 702) // half sail, while paused
	if d.sailStatus() != "Target 5.0 kn" || battleSpeed(d.now.You.Speed) != "9.0 kn" {
		t.Fatalf("half sail preview changed actual speed or missed target: %s, %v", d.sailStatus(), d.now.You.Speed)
	}
	gs.handleKeyPress("Space")
	runDuel(gs, 80)
	if got := battleSpeed(d.now.You.Speed); got != "5.0 kn" {
		t.Fatalf("settled at %q", got)
	}
	gs.handleKeyPress("3")
	if d.sailStatus() != "Coasting" || !strings.Contains(d.advice(), "coasting") {
		t.Fatalf("just furled: %q, %q", d.sailStatus(), d.advice())
	}
	runDuel(gs, 40)
	if d.sailStatus() != "No steerage" || !strings.Contains(d.advice(), "Press 2") {
		t.Fatalf("helm lost: %q, %q", d.sailStatus(), d.advice())
	}
	before := d.now.You.Heading
	gs.handleKeyPress("D")
	runDuel(gs, 8)
	if d.now.You.Heading != before {
		t.Fatal("turned without steerage")
	}
	gs.handleKeyPress("2")
	runDuel(gs, 8)
	if d.now.You.Heading == before || d.sailStatus() == "No steerage" {
		t.Fatal("half sail failed to take up the waiting helm order")
	}
}

func TestDuelSailPreviewUsesOrderedCourse(t *testing.T) {
	gs := startDuel(t)
	d := gs.duel
	d.steer(270) // straight into the wind
	if got := d.sailStatus(); got != "Target 0.0 kn" {
		t.Fatalf("in irons: %q", got)
	}
	d.steer(0)
	d.now.You.S = 60
	if got := d.sailStatus(); got != "Target 5.1 kn" {
		t.Fatalf("torn rig: %q", got)
	}
	d.now.You.S = 100
	d.now.Sea = rules.Sea{At: rules.Vec{X: -4}, Rows: []string{"~"}}
	if got := d.sailStatus(); got != "Target 7.9 kn" {
		t.Fatalf("shoal cap: %q", got)
	}
}

func TestDuelSailGuideFits(t *testing.T) {
	gs := startDuel(t)
	for i, opening := range openings {
		gs.openDuel(i, 0)
		d := gs.duel
		r := d.sailGuideRect()
		if r.Empty() || !r.In(duelWater) || r.Overlaps(d.shotGuideRect()) || d.coversShip(r) {
			t.Errorf("%s: misplaced sail guide %v", opening.name, r)
		}
	}
}
