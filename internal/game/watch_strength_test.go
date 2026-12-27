package game

import (
	"math"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/world"
)

func TestShortWatchSlowsBothHelmsUntilRecovery(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officers[0].XP = 1
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("J")
	gs.handleKeyPress("Escape")
	path := gs.plannedRoute(gs.job.destination)
	normal := gs.estimatePassage(path)
	manual, watch := gs.playerSailing().HullSpeed, gs.watchSailing().HullSpeed
	check := func(factor float64) {
		t.Helper()
		if math.Abs(gs.playerSailing().HullSpeed/manual-factor) > 1e-9 || math.Abs(gs.watchSailing().HullSpeed/watch-factor) > 1e-9 {
			t.Fatalf("%d ready hands should give %.2f of normal speed on either helm", gs.company.readyHands(), factor)
		}
	}
	gs.company.Wounded = 11
	check(.125)
	if slow := gs.estimatePassage(path); !normal.Valid || !slow.Valid || slow.Days <= normal.Days {
		t.Fatalf("forecast failed to reflect short watch: %+v vs %+v", slow, normal)
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = loaded
	check(.125)
	gs.company.Wounded = 5
	check(.875)
	gs.recoverHands()
	check(1)
	gs.recoverHands()
	check(1)
}
