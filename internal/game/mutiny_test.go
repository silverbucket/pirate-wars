package game

import (
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestMutinyChoicesAndRecovery(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	reload := func(s voyageSave) {
		t.Helper()
		v, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = v
		ViewType = world.ViewTypeMainMap
		keys("Space")
	}
	for range 239 {
		gs.processTick()
	}
	gs.stores.Morale = 32
	gs.stores.Food = 0
	before := gs.snapshot()
	gs.travelRate = 8
	gs.processTick()
	keys("G", "Escape", "V")
	gs.processTick()
	if ViewType != world.ViewTypeMutiny || gs.clock.CurrentTick() != 240 || gs.travelRate != 1 || gs.stores.Morale != 12 {
		t.Fatalf("meeting should pause travel and reject neutral officer: view %d, tick %d, rate %d, stores %+v", ViewType, gs.clock.CurrentTick(), gs.travelRate, gs.stores)
	}
	keys("P")
	if ViewType != world.ViewTypeMainMap || gs.hold.Gold != 44 || gs.stores.Morale != 40 || gs.stores.Heard {
		t.Fatalf("payment: %dg, %+v", gs.hold.Gold, gs.stores)
	}

	reload(before)
	gs.processTick()
	keys("R")
	reload(gs.snapshot())
	for range 240 {
		gs.processTick()
	}
	if ViewType != world.ViewTypeBrawl || gs.clock.CurrentTick() != 480 {
		t.Fatal("refusal must survive reload until the crew rises")
	}

	reload(before)
	gs.company.Officers[0].PayTrust = 3
	gs.hold.Gold = 0
	gs.processTick()
	keys("P", "V")
	reload(gs.snapshot())
	if !gs.company.Officers[0].Vouched || !gs.stores.Heard || gs.stores.Morale != 32 || gs.hold.Gold != 0 {
		t.Fatalf("officer guarantee: %+v", gs.stores)
	}
	gs.stores.Morale = 40
	gs.processTick()
	gs.stores.Morale = 20
	gs.processTick()
	keys("V")
	if ViewType != world.ViewTypeMutiny || gs.stores.Morale != 20 {
		t.Fatal("recovery should allow another hearing but no second guarantee")
	}
	keys("R")
	gs.flagship.H = 0
	gs.stores.Heard = false
	gs.processTick()
	if ViewType != world.ViewTypeLoss {
		t.Fatal("sinking must take precedence")
	}
}

func TestMutinyOnPayday(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for range 479 {
		gs.processTick()
	}
	gs.stores.Morale = 10
	gs.stores.Food = 0
	gs.hold.Gold = 11
	gs.processTick()
	gs.handleKeyPress("P")
	if ViewType != world.ViewTypeMutiny || gs.stores.Morale != 0 || gs.stores.Arrears != 6 || gs.hold.Gold != 11 {
		t.Fatalf("must cover bonus and wages: %+v, %dg", gs.stores, gs.hold.Gold)
	}
	gs.hold.Gold = 12
	gs.handleKeyPress("P")
	if gs.stores.Morale != 40 || gs.stores.Arrears != 0 || gs.hold.Gold != 0 || ViewType != world.ViewTypeMainMap {
		t.Fatalf("settlement: %+v, %dg", gs.stores, gs.hold.Gold)
	}
}

func TestPaydayPromise(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	reload := func(save voyageSave) {
		t.Helper()
		v, err := save.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = v
		ViewType = world.ViewTypeMainMap
		gs.handleKeyPress("Space")
	}
	for range 239 {
		gs.processTick()
	}
	gs.company.Officers[0].PayTrust = 3
	gs.stores.Morale, gs.stores.Food, gs.hold.Gold = 32, 0, 8
	gs.processTick()
	gs.handleKeyPress("V")
	gs.buyFood()
	first := gs.snapshot()
	if first.Company.Officers[0].Promise.State != promised {
		t.Fatal("missing guarantee")
	}
	reload(first)
	for range 240 {
		gs.processTick()
	}
	if gs.company.Officers[0].Promise.State != respected || gs.stores.Morale != 41 || gs.hold.Gold != 0 {
		t.Fatal("keeping the promise should boost payday morale", gs.stores.Morale)
	}
	reload(first)
	gs.buyFood()
	for range 240 {
		gs.processTick()
	}
	reload(gs.snapshot())
	h := &gs.company.Officers[0]
	if !h.Promise.betrayed(0) || h.trustLabel(0) != "Betrayed" || gs.stores.Arrears != 6 {
		t.Fatal("broken promise lost on reload")
	}
	gs.hold.Gold = 6
	gs.payArrears()
	if gs.stores.Morale != 15 || !h.Promise.betrayed(0) {
		t.Fatal("late pay erased resentment", gs.stores.Morale)
	}
	reload(first)
	gs.company.Officers = []officer{gs.company.Officers[0], gs.recruits[0]}
	gs.company.Officers[1].Post = firstMate
	gs.loseCaptain()
	reload(gs.snapshot())
	if gs.company.Officers[0].Promise.State != noPromise || !gs.company.Officers[0].Vouched {
		t.Fatal("succession should release the promise without restoring the guarantee")
	}
	first.Company.Officers[0].Vouched = false
	if _, err := first.restore(gs.logger); err == nil {
		t.Fatal("accepted a promise without an officer guarantee")
	}
}
