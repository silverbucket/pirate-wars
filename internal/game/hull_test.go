package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestShoalsRepairOrLoss(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 42)
	gs.flagship.H = 1
	saved := gs.snapshot()
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("S")
	gs.hold.Gold = 9
	gs.handleKeyPress("R")
	if gs.flagship.H != 1 || gs.hold.Gold != 9 {
		t.Fatal("unaffordable repair")
	}
	gs.hold.Gold = 10
	gs.handleKeyPress("R")
	gs.handleKeyPress("R")
	if gs.flagship.H != 100 || gs.hold.Gold != 0 || len(gs.history) != 1 || gs.history[0].Gold != -10 {
		t.Fatal("repair did not settle once")
	}
	for _, key := range []string{"2", "1"} {
		ship, err := saved.restore(logger)
		if err != nil {
			t.Fatal(err)
		}
		ViewType = world.ViewTypeMainMap
		ship.paused = false
		start := ship.player.GetPos()
		next := common.AddDirection(start, common.FacingToDelta(ship.player.GetFacing()))
		ship.world.SetPositionType(next, common.TerrainTypeShallowWater)
		ship.handleKeyPress(key)
		// The next full-sail step lands on payday.
		if key == "1" {
			day := economy.TicksPerMonth
			ship.clock = economy.ClockAt(2*day - 1)
			ship.player.AccumulateSpeed(0.99)
		}
		for range 200 {
			ship.processTick()
			if ship.player.GetPos() != start {
				break
			}
		}
		if ship.player.GetPos() != next {
			t.Fatal("did not reach shoal")
		}
		if key == "2" {
			if ship.flagship.H != 1 || ViewType != world.ViewTypeMainMap {
				t.Fatal("half sail damaged hull")
			}
			continue
		}
		if ship.clock.CurrentTick() != 2*economy.TicksPerMonth || ship.stores != *saved.Stores || ship.hold.Gold != saved.Gold {
			t.Error("charged upkeep after sinking")
		}
		dir := t.TempDir()
		for _, env := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
			t.Setenv(env, dir)
		}
		ship.handleKeyPress("R")
		if ViewType != world.ViewTypeLoss {
			t.Fatal("failed load resumed a lost voyage")
		}
		tick := ship.clock.CurrentTick()
		ship.handleKeyPress("G")
		if ViewType != world.ViewTypeLog {
			t.Fatal("loss log unavailable")
		}
		ship.handleKeyPress("Escape")
		ship.handleKeyPress("Space")
		ship.processTick()
		if ViewType != world.ViewTypeLoss || ship.clock.CurrentTick() != tick || ship.flagship.H != 0 {
			t.Fatal("sailed past loss")
		}
	}
}
