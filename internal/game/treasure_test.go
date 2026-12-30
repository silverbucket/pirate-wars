package game

import (
	"fmt"
	"strings"
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestTreasureClueAndSinglePayment(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	sail := func() {
		t.Helper()
		keys("N")
		if !gs.course.Active {
			t.Fatal("no course")
		}
		for range 500 {
			if !gs.course.Active {
				return
			}
			gs.processTick()
		}
		t.Fatal("failed to arrive")
	}
	reload := func() {
		t.Helper()
		v, err := gs.snapshot().restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = v
		ViewType = world.ViewTypeMainMap
		keys("Space")
	}
	keys("Enter", "T", "Right", "Enter", "Escape", "Escape")
	sail()
	keys("Enter", "M", "L")
	if gs.treasureClue() != nil {
		t.Fatal("clue before visiting light")
	}
	sail()
	reload()
	l := gs.treasureClue()
	plotClue(t, gs)
	if !l.cache.marked || len(gs.course.Points) == 0 {
		t.Fatal("exact solution did not plot approach")
	}
	keys("C")
	if !gs.tapChart(gs.chartPoint(gs.chartWaterBounds(), l.cache.pos)) || len(gs.course.Points) == 0 {
		t.Fatal("pointer missed treasure")
	}
	reload()
	sail()
	gold := gs.hold.Gold
	checkDiscoveryPrompt(t, gs, "dig")
	keys("Enter", "Enter")
	reload()
	keys("Enter")
	if gs.hold.Gold != gold+chestGold || gs.nearbyChest() != nil || gs.treasureClue() != nil {
		t.Fatal("expected a single payment")
	}
	s := gs.snapshot()
	s.Lights = nil
	if _, err := s.restore(gs.logger); err == nil {
		t.Fatal("accepted treasure without a clue")
	}
}

// Solve the written clue with the same keys a captain would use. Stop
// short once to make sure the last tile still matters.
func plotClue(t testing.TB, gs *GameState) {
	t.Helper()
	l := gs.treasureClue()
	if l == nil {
		t.Fatal("lost the clue")
	}
	gs.handleKeyPress("M")
	gs.handleKeyPress("G")
	var moves []string
	for _, part := range strings.Split(l.directions(), " · ") {
		var count int
		var direction string
		_, err := fmt.Sscan(part, &count, &direction)
		key := map[string]string{"west": "Left", "east": "Right", "north": "Up", "south": "Down"}[direction]
		if err != nil || count <= 0 || key == "" {
			t.Fatalf("bad clue %q", l.directions())
		}
		for range count {
			moves = append(moves, key)
		}
	}
	for _, move := range moves[:len(moves)-1] {
		gs.handleKeyPress(move)
	}
	gs.handleKeyPress("Space")
	if l.cache.marked {
		t.Fatal("one tile short")
	}
	gs.handleKeyPress(moves[len(moves)-1])
	gs.handleKeyPress("Space")
}
