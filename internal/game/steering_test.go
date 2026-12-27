package game

import (
	"math"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"
)

func TestFineHelmAndRelease(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := mainMapGameState()
	pressSailing(gs, "Left")
	if math.Abs(gs.bearing()-127*math.Pi/64) > 1e-8 {
		t.Fatal("fine port did not wrap north")
	}
	pressSailing(gs, "Right")
	pressSailing(gs, "D")
	for frame := 1; frame <= 32; frame++ {
		before := gs.bearing()
		gs.holdHelm(0, frame)
		if frame > 8 && math.Abs(gs.bearing()-before-math.Pi/128) > 1e-8 {
			t.Fatal("uneven held turn")
		}
	}
	want := math.Pi / 4
	for range 60 {
		gs.holdHelm(0, 0)
	}
	if gs.bearing() != want {
		t.Fatalf("held helm or release left bearing %v", gs.bearing())
	}
	for i := range 256 {
		angle := float64(i) * math.Pi / 128
		var h manualHelm
		var p common.Coordinates
		for range 80 {
			next := common.AddDirection(p, h.step(angle))
			if !common.IsPositionAdjacent(p, next) {
				t.Fatalf("skipped cell at %v", angle)
			}
			p = next
		}
		if math.Abs(math.Remainder(math.Atan2(float64(p.X), -float64(p.Y))-angle, 2*math.Pi)) > .007 {
			t.Fatalf("bearing %v led to %v", angle, p)
		}
	}
}

func TestWindShiftCarriesSpeed(t *testing.T) {
	gs := mainMapGameState()
	gs.sailingCfg = sailing.DefaultConfig()
	gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingSE, 2)
	before := gs.sailingSpeed()
	gs.player.SetLastSpeed(before)
	gs.wind.Facing = common.FacingS
	irons := gs.playerSailing().EffectiveSpeed(common.FacingN, sailing.SailFull, gs.wind)
	for range 10 {
		speed := gs.sailingSpeed()
		if speed >= before || speed <= irons {
			t.Fatalf("speed jumped from %v to %v (target %v)", before, speed, irons)
		}
		gs.player.SetLastSpeed(speed)
		before = speed
	}
	gs.player.SetSail(sailing.SailFurled)
	if gs.sailingSpeed() != 0 {
		t.Fatal("furling must still stop the ship")
	}
}

func TestFineCourseReplay(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 42)
	gs.handleKeyPress("Left")
	gs.handleKeyPress("1")
	for range 5 {
		gs.processTick()
	}
	if gs.helm.ErrorY == 0 {
		t.Fatal("missing fractional course")
	}
	replay, err := gs.snapshot().restore(logger)
	if err != nil {
		t.Fatal(err)
	}
	replay.paused = false
	for range 100 {
		gs.processTick()
		replay.processTick()
		if gs.player.Navigation() != replay.player.Navigation() || gs.helm != replay.helm {
			t.Fatal("fine course diverged on reload")
		}
	}
}

func TestRudderLoadSpendsHeadwayOnlyOnce(t *testing.T) {
	gs := mainMapGameState()
	gs.sailingCfg = sailing.DefaultConfig()
	gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingN, 2)
	gs.player.SetLastSpeed(.4)
	gs.turnMarks(4)
	loaded := gs.sailingSpeed()
	gs.resolvePlayerMovement(nil) // less than a tile, so no collision lookup
	if gs.player.GetLastSpeed() != loaded || gs.helm.Rudder != 0 || gs.sailingSpeed() <= loaded {
		t.Fatal("rudder drag persisted after settling onto the new tack")
	}
	gs.player.SetLastSpeed(.4)
	if loaded >= gs.sailingSpeed() {
		t.Fatal("turning under sail did not cost speed")
	}
}

func TestTurningDoesNotRotatePartialTravel(t *testing.T) {
	gs := mainMapGameState()
	gs.player.SetHeading(common.FacingE)
	gs.player.AccumulateSpeed(.8)
	for range 64 {
		gs.turnMarks(heldTurn)
	}
	x, y := courseVector(gs.bearing())
	if math.Abs(gs.helm.ErrorX+.8*x-.8) > 1e-9 || math.Abs(gs.helm.ErrorY+.8*y) > 1e-9 {
		t.Fatal("turn redirected distance already sailed east")
	}
	if step := gs.helm.step(gs.bearing()); step != (common.Coordinates{X: 1}) {
		t.Fatalf("expected to finish the eastward crossing, got %v", step)
	}
	if math.Abs(gs.helm.ErrorY-.2) > 1e-9 {
		t.Fatal("lost southward part of the bend")
	}
}
