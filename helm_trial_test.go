package main

import (
	"go.uber.org/zap"
	"pirate-wars/cmd/world"
	"testing"
)

func TestWatchRivals(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	reload := func(save voyageSave) {
		t.Helper()
		v, err := save.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = v
		ViewType = world.ViewTypeMainMap
	}
	run := func(tiles int) {
		t.Helper()
		for range 1200 {
			if gs.company.Trials[0].total() >= tiles {
				return
			}
			gs.advanceTravel(60)
		}
		t.Fatalf("trial stalled at %+v", gs.company.Trials[0])
	}
	keys("Enter", "M", "B", "Escape", "H", "C", "F", "H", "R", "Escape", "J", "Escape", "K", "A", "3", "Enter")
	if len(gs.company.Trials) != 0 {
		t.Fatal("challenged own watch")
	}
	keys("Escape", "Right", "3", "Enter", "Enter", "K")
	c := &gs.company
	if len(c.Trials) != 1 || c.helmsman() != &c.Officer {
		t.Fatal("trial must keep helm and start once")
	}
	a, b := c.helmBonus(c.hero(0)), c.helmBonus(c.hero(1))
	c.Officer.Profile.HelmTiles = helmGoal
	gs.pursuit.Mode = intercept
	gs.practiceHelm()
	gs.pursuit = pursuit{}
	if c.Trials[0].total() != 0 {
		t.Fatal("pursuit counted")
	}
	keys("N", "R")
	run(10)
	if !gs.paused || gs.travelRate != 1 || c.Trials[0].Tiles != [2]int{10, 0} {
		t.Fatal("missed halfway watch change")
	}
	half := gs.snapshot()
	keys("Space")
	run(20)
	if c.helmBonus(c.hero(0)) != a+6 || c.helmBonus(c.hero(1)) != b || half.Company.Trials[0].total() != 10 {
		t.Fatal("incorrect solo award or snapshot alias")
	}
	reload(half)
	keys("K", "A", "Right", "E", "K", "Space")
	run(20)
	reload(gs.snapshot())
	c = &gs.company
	if c.helmBonus(c.hero(0)) != a+4 || c.helmBonus(c.hero(1)) != b+4 || half.Company.Trials[0].total() != 10 {
		t.Fatal("draw or reload mutated an earlier result")
	}
	c.Away = c.Companions[0]
	c.Companions = nil
	if c.trialBonus(&c.Officer) != 0 || c.trialBonus(&c.Away) != 0 {
		t.Fatal("separated rivals still received a shared bonus")
	}
	half.Company.Trials[0].Tiles = [2]int{20, 1}
	if _, err := half.restore(gs.logger); err == nil {
		t.Fatal("accepted impossible score")
	}
	half.Company.Trials[0].Tiles = [2]int{}
	half.Company.Trials = append(half.Company.Trials, half.Company.Trials[0])
	if _, err := half.restore(gs.logger); err == nil {
		t.Fatal("accepted second trial for the same pair")
	}
}
