package game

import (
	"reflect"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"

	"go.uber.org/zap"
)

func TestPassageEstimate(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.player.SetPos(common.Coordinates{X: 10, Y: 10})
	gs.player.SetHeading(common.FacingW)
	gs.sailingCfg = sailing.DefaultConfig()
	gs.sailingCfg.HullSpeed = 0.5
	gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingE, 2)
	path := []common.Coordinates{{X: 11, Y: 10}, {X: 12, Y: 10}, {X: 13, Y: 10}}
	for _, p := range path {
		gs.world.SetPositionType(p, common.TerrainTypeDeepWater)
	}
	gs.world.SetPositionType(path[1], common.TerrainTypeShallowWater)

	// Three ticks turning, then two at full sail, four at half, two at full.
	// Both departures display two days but only one sees the month turn.
	gs.clock = economy.ClockAt(468)
	want := passageEstimate{Days: 2, Steps: 3, Shoals: 1, Valid: true}
	if got := gs.estimatePassage(path); got != want {
		t.Fatalf("before the month turns: %+v", got)
	}
	gs.clock.Tick()
	want.Meals, want.Wages = 1, wages
	if got := gs.estimatePassage(path); got != want {
		t.Fatalf("arriving as the month turns: %+v", got)
	}

	// At a hundredth of the speed the same path takes about 730 ticks.
	gs.sailingCfg.HullSpeed = 0.005
	gs.clock = economy.ClockAt(478)
	gs.stores.Arrears = wages
	gs.company.Hands = maxHands
	gs.stores.Food = 0
	before := gs.snapshot()
	want.Days, want.Meals, want.Wages = 92, 4, wages+2*crewPay(maxHands)
	if got := gs.estimatePassage(path); got != want {
		t.Fatalf("two paydays and existing arrears: %+v", got)
	}
	if !reflect.DeepEqual(gs.snapshot(), before) {
		t.Fatal("estimating a route changed the voyage")
	}

	gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingE, 0)
	if gs.estimatePassage(path).Valid {
		t.Fatal("no arrival estimate in a calm")
	}
	gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingE, 2)
	gs.world.SetPositionType(path[1], common.TerrainTypeRock)
	if gs.estimatePassage(path).Valid || gs.estimatePassage(nil).Valid || gs.estimatePassage(path[2:]).Valid {
		t.Fatal("cannot estimate a blocked, empty or disconnected path")
	}
}
