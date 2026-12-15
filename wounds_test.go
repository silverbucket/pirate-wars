package main

import (
	"strings"
	"testing"

	"pirate-wars/cmd/world"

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
	keys("Enter", "H", "R", "Escape", "Escape", "K", "A", "Right", "V", "K")
	for _, tick := range []int{577, 864, 938} {
		for range tick - gs.clock.CurrentTick() {
			gs.processTick()
		}
		keys("H", "D", "B", "C", "Escape")
	}
	p := &gs.company.Companions[0].Profile
	if p.Health != 20 || p.TreatBy != 1178 || gs.stores.Food != 1 {
		t.Fatal("missing treatment window")
	}
	wound := gs.snapshot()
	keys("K", "X")
	if !gs.sheetOpen || gs.heroIndex != 1 || gs.stores.Food != 1 {
		t.Fatal("first press must only open the injured hero")
	}
	_, rows := gs.overlayPanel(gs.profileScreen())
	count := 0
	for _, r := range rows {
		if r.kind == rowTableRow {
			count++
		}
	}
	if count != len(attributeNames) {
		t.Fatal("treatment displaced attributes")
	}
	keys("X", "X")
	if p.Health != 50 || p.TreatBy != 0 || gs.stores.Food != 0 || gs.company.Companions[0].afraidOf(0) {
		t.Fatal("treatment should spend one ration once")
	}
	reload(wound)
	for range 179 {
		gs.processTick()
	}
	gs.travelRate = 8
	gs.processTick()
	if gs.travelRate != 1 || !strings.Contains(gs.activeNotice(), "6h") {
		t.Fatal("missed final warning")
	}
	keys("K", "X", "X", "K")
	if gs.company.Companions[0].Profile.TreatBy != 1178 {
		t.Fatal("treated without supplies")
	}
	for range 60 {
		gs.processTick()
	}
	reload(gs.snapshot())
	p = &gs.company.Companions[0].Profile
	if p.Scars != 1 || p.TreatBy != 0 || p.Health != 20 {
		t.Fatal("untreated wound should leave a scar")
	}
	for range 10 {
		gs.recoverLeaders()
	}
	if p.Health != 90 {
		t.Fatal("recovered past scar limit")
	}
	wound.Company.Companions[0].Profile.TreatBy++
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
	gs.company.Companions = []officer{gs.recruits[0]}
	h := &gs.company.Companions[0]
	h.Station = surgeon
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

func TestConfidenceAfterNeglect(t *testing.T) {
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
	keys("Enter", "H", "R", "Escape", "Escape", "K", "A", "Right", "V", "K")
	for range 577 {
		gs.processTick()
	}
	h := &gs.company.Companions[0]
	h.Profile.Health = 60
	keys("H", "D", "B", "C", "Escape")
	for range 287 {
		gs.processTick()
	}
	gs.recoverLeaders()
	keys("H", "D", "B")
	if h.Fear.Remaining != confidenceDistance || h.Profile.Health <= boardingInjury || gs.canBoard() || gs.canClaim() || !strings.Contains(gs.boardRow(gs.hailedTrader()).text, "Afraid") {
		t.Fatal("hero should refuse even when fit")
	}
	keys("Escape")
	branch := gs.snapshot()
	branch.Company.Companions = append(branch.Company.Companions, gs.recruits[0])
	branch.Company.Companions[1].Station = firstMate
	successor, err := branch.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	successor.loseCaptain()
	if successor.company.Companions[0].afraidOf(successor.company.Command.ID) {
		t.Fatal("fear transferred to another captain")
	}
	if _, err := successor.snapshot().restore(gs.logger); err != nil {
		t.Fatal(err)
	}
	ViewType = world.ViewTypeMainMap
	gs.company.Officer.XP = 1
	h.Profile.HelmTiles = helmGoal
	gs.pursuit.Mode = 1
	gs.rebuildConfidence(h)
	gs.pursuit = pursuit{}
	if h.Fear.Remaining != confidenceDistance {
		t.Fatal("pursuit counted toward confidence")
	}
	keys("K", "A", "Right", "E", "K", "Enter", "J", "Escape", "N")
	advance := func(left int) {
		t.Helper()
		for range 500 {
			if gs.company.Companions[0].Fear.Remaining == left {
				return
			}
			gs.processTick()
		}
		t.Fatalf("failed to restore confidence to %d tiles left", left)
	}
	advance(10)
	mid := gs.snapshot()
	reload(mid)
	advance(0)
	if gs.company.Companions[0].Fear != (boardingFear{}) || gs.company.Companions[0].Profile.Scars != 1 {
		t.Fatal("confidence should return without removing scar")
	}
	mid.Company.Companions[0].Fear.Remaining = confidenceDistance + 1
	if _, err := mid.restore(gs.logger); err == nil {
		t.Fatal("accepted impossible recovery distance")
	}
}
