package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestUrgentCareAndScars(t *testing.T) {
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
		keys("Space")
	}
	gs.company.Hands = 11
	keys("Enter", "H", "Down", "Enter", "Escape", "Escape", "K", "P", "4", "K")
	for i, tick := range []int{577, 864, 938} {
		for range tick - gs.clock.CurrentTick() {
			sailTick(gs)
		}
		stageTrader(t, gs, []int{11, 7, 14}[i])
		keys("H", "Down", "Enter")
		boardAndRob(t, gs, []int{3, 2, 4}[i])
	}
	p := &gs.company.Officers[1].Profile
	if p.Health != 20 || p.TreatBy != 1178 || gs.stores.Food != 1 {
		t.Fatal("missing treatment window")
	}
	wound := gs.snapshot()
	keys("K", "X")
	if gs.companyPage != personPage || gs.heroIndex != 1 || gs.stores.Food != 1 {
		t.Fatal("first press must only open the injured hero")
	}
	checkChoiceLayout(t, gs, gs.crewScreen())
	keys("X", "X")
	if p.Health != 50 || p.TreatBy != 0 || gs.stores.Food != 0 {
		t.Fatal("treatment should spend one ration once")
	}
	reload(wound)
	for range 179 {
		sailTick(gs)
	}
	gs.travelRate = 8
	sailTick(gs)
	if gs.travelRate != 1 || !strings.Contains(gs.activeNotice(), "One week") {
		t.Fatal("missed final warning")
	}
	keys("K", "X", "X", "K")
	if gs.company.Officers[1].Profile.TreatBy != 1178 {
		t.Fatal("treated without supplies")
	}
	for range 60 {
		sailTick(gs)
	}
	reload(gs.snapshot())
	p = &gs.company.Officers[1].Profile
	if p.Scars != 1 || p.TreatBy != 0 || p.Health != 20 {
		t.Fatal("untreated wound should leave a scar")
	}
	for range 10 {
		gs.recoverLeaders()
	}
	if p.Health != 90 {
		t.Fatal("recovered past scar limit")
	}
	wound.Company.Officers[1].Profile.TreatBy++
	if _, err := wound.restore(gs.logger); err == nil {
		t.Fatal("extended treatment deadline accepted")
	}
}

func TestSurgeonTreatsCaptainWithoutRations(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Profile.Health = 10
	gs.company.Profile.TreatBy = 200
	gs.company.Officers = []officer{gs.company.Officers[0], gs.recruits[0]}
	h := &gs.company.Officers[1]
	h.Post = quartermaster
	h.Profile.Health = 20
	h.Profile.TreatBy = 210
	gs.stores.Food = 0
	for _, key := range []string{"K", "X", "X"} {
		gs.handleKeyPress(key)
	}
	if gs.companyPage != captainPage || gs.company.Profile.Health != 10 {
		t.Fatal("seriously injured surgeon treated the captain")
	}
	h.Profile.TreatBy = 0
	h.Profile.Health = 50
	gs.handleKeyPress("X")
	if gs.company.Profile.Health != 40 || gs.company.Profile.TreatBy != 0 || gs.stores.Food != 0 {
		t.Fatal("surgeon failed to treat the captain")
	}
}
