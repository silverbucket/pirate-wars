package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestHelmPracticeFollowsActiveSteerer(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	c := &gs.company
	c.Profile.HelmTiles = helmGoal - 1
	press("K", "C", "1", "Escape", "K")
	gs.processTick()
	if c.Profile.HelmTiles != helmGoal-1 || c.Profile.HelmPerk != noHelmPerk {
		t.Fatal("earned a perk without steering")
	}
	press("2")
	for range 100 {
		gs.processTick()
		if gs.player.MovedThisTick() {
			break
		}
	}
	if c.Profile.HelmTiles != helmGoal || c.Officers[0].Profile.HelmTiles != 0 || len(gs.history) != 1 {
		t.Fatal("manual practice credited to wrong person")
	}
	press("K", "C", "2", "1")
	if c.Profile.HelmPerk != noHelmPerk {
		t.Fatal("a sail key spent the captain's skill")
	}
	touch(t, gs, "Half sail +40%")
	press("Escape", "K")
	base := gs.sailingCfg
	if c.Profile.HelmPerk != halfSailPerk || gs.playerSailing().SailHalf != base.SailHalf*1.4 || gs.watchSailing().SailHalf != base.SailHalf || len(gs.history) != 2 {
		t.Fatal("captain bonus leaked or applied twice")
	}
	c.Officers[0].Profile.HelmTiles = helmGoal - 1
	gs.addWaypoint(common.AddDirection(gs.player.GetPos(), common.FacingToDelta(gs.player.GetFacing())))
	press("N")
	for range 100 {
		gs.processTick()
		if !gs.course.Active {
			break
		}
	}
	if gs.course.Active || c.Officers[0].Profile.HelmTiles != helmGoal {
		t.Fatal("final waypoint failed to credit helmsman")
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = loaded
	press("K", "Enter", "1", "2")
	touch(t, gs, "Full sail +10%")
	press("Escape", "K")
	if gs.watchSailing().SailFull != base.SailFull*1.1 || gs.playerSailing().SailFull != base.SailFull || len(gs.history) != 4 {
		t.Fatal("helm bonus missing after reload or credited twice")
	}
	save := gs.snapshot()
	replay, err := save.restore(gs.logger)
	if err != nil || replay.watchSailing() != gs.watchSailing() {
		t.Fatal("lost specialization", err)
	}
	save.Company.Officers[0].Profile.HelmTiles--
	if _, err := save.restore(gs.logger); err != errInvalidVoyage {
		t.Fatal("accepted unearned perk")
	}
}

func TestHelmPracticePursuitAndForecast(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	c.Officers[0].Post = ""
	gs.course.Active = true
	gs.practiceHelm()
	if c.Profile.HelmTiles != 0 || c.Officers[0].Profile.HelmTiles != 0 {
		t.Fatal("green hands credited an officer")
	}
	gs.course.Active = false
	c.Officers[0].Post = navigator
	gs.pursuit.Mode = shadow
	gs.practiceHelm()
	if c.Officers[0].Profile.HelmTiles != 1 {
		t.Fatal("shadowing failed to train helmsman")
	}
	gs.pursuit = pursuit{}
	gs.sailingCfg = sailing.DefaultConfig()
	gs.sailingCfg.HullSpeed = 0.1
	gs.wind = sailing.NewFixedWind(gs.sailingCfg, gs.player.GetFacing(), 2)
	next := common.AddDirection(gs.player.GetPos(), common.FacingToDelta(gs.player.GetFacing()))
	gs.world.SetPositionType(next, common.TerrainTypeShallowWater)
	path := []common.Coordinates{next}
	before := gs.passageTicks(path)
	c.Officers[0].Profile.HelmTiles = helmGoal
	c.Officers[0].Profile.HelmPerk = halfSailPerk
	if gs.passageTicks(path) >= before {
		t.Fatal("chart ignored half sail bonus")
	}
	c.Officers[0].Profile.HelmPerk = fullSailPerk
	if gs.passageTicks(path) != before {
		t.Fatal("full sail perk applied in shoals")
	}
}
