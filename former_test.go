package main

import (
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/world"
	"testing"

	"go.uber.org/zap"
)

func TestFormerCaptainRemembersService(t *testing.T) {
	view, examine := ViewType, ExamineData
	defer func() { ViewType, ExamineData = view, examine }()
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
	keys("Enter", "M", "B", "Escape", "H", "R", "C", "F", "H")
	h := gs.company.Companions[0]
	gs.company.Helm = h.Home + 1
	keys("L")
	if len(gs.company.Companions) != 1 {
		t.Fatal("helmsman left while assigned")
	}
	gs.company.Helm = 0
	gs.refreshActionBar()
	keys("Down", "Enter")
	if gs.dockPage != dockPagePartWays || len(gs.company.Companions) != 1 {
		t.Fatal("parting needs confirmation")
	}
	keys("Down", "Enter")
	if gs.dockPage != dockPageRecruit || len(gs.company.Companions) != 1 {
		t.Fatal("first choice should keep the companion")
	}
	keys("L", "Y", "R", "Escape", "Escape")
	if len(gs.company.Companions) != 0 || gs.company.Former.Hero != h || gs.company.captainXP() != 1 {
		t.Fatal("departure lost service history or let the same recruit sign on twice")
	}
	reload(gs.snapshot())
	for range 239 {
		gs.processTick()
	}
	if gs.company.Former.Ship != "" {
		t.Fatal("early appointment")
	}
	gs.processTick()
	id := gs.company.Former.Ship
	if id == "" || gs.npcs.GetByID(id).GetName() != h.Name {
		t.Fatal("appointment missing")
	}
	reload(gs.snapshot())
	for range 670 {
		if gs.company.Former.Sighted {
			break
		}
		gs.processTick()
	}
	keys("X")
	for range ExamineData.Count() {
		if ExamineData.GetFocusedEntity().GetID() == id {
			break
		}
		keys("Right")
	}
	keys("I")
	for range 80 {
		if gs.paused {
			break
		}
		gs.processTick()
	}
	if !gs.paused || gs.contactByID(id) == nil || gs.contactByID(id).GetName() != h.Name {
		t.Fatal("captain never came alongside after reload")
	}
	before := gs.snapshot()
	morale := gs.stores.Morale
	keys("H", "Escape")
	reload(gs.snapshot())
	keys("H")
	if !gs.company.Former.Met || gs.stores.Morale != morale+10 {
		t.Fatal("expected exactly one reunion toast")
	}
	betrayal := before
	betrayal.Company.Former.Hero.Vouched = true
	betrayal.Company.Former.Hero.Promise = payPromise{State: resented}
	reload(betrayal)
	keys("H", "D")
	if gs.stores.Morale != morale || gs.hailedTrader().Response() != npc.Refused {
		t.Fatal("a broken pledge should outweigh the favor on reunion")
	}
	before.Company.Former.Hero.PayTrust = -4
	reload(before)
	keys("H", "D")
	if gs.stores.Morale != morale || gs.hailedTrader().Response() != npc.Refused || gs.hailedTrader().TraderHands() >= gs.company.readyHands() {
		t.Fatal("missed wages should cause refusal despite a smaller crew")
	}
	before.Company.Companions = []officer{h}
	if _, err := before.restore(gs.logger); err == nil {
		t.Fatal("accepted duplicate captain aboard")
	}
}
