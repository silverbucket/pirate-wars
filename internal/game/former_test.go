package game

import (
	"pirate-wars/internal/npc"
	"pirate-wars/internal/people"
	"pirate-wars/internal/world"
	"testing"

	"go.uber.org/zap"
)

func TestFormerCaptainRemembersService(t *testing.T) {
	view, examine := ViewType, ExamineData
	defer func() { ViewType, ExamineData = view, examine }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	berthByDiver(t, gs)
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
	keys("Enter", "M", "B", "Escape", "H", "Down", "Enter", "K", "Enter", "Tab", "Enter")
	h := gs.company.Officers[1]
	gs.company.Officers[1].Post = bosun
	gs.refreshActionBar()
	keys("L")
	if gs.companyPage != partPage || len(gs.company.Officers) != 2 {
		t.Fatal("parting needs confirmation")
	}
	keys("Down", "Enter")
	if gs.companyPage != personPage || len(gs.company.Officers) != 2 {
		t.Fatal("first choice should keep the companion")
	}
	keys("L")
	touch(t, gs, "Part ways")
	keys("K", "R", "Escape", "Escape")
	if len(gs.company.Officers) != 1 || gs.company.Former.Hero != h || gs.company.captainXP() != 1 {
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
	// The captain can now sail empty. Give both demand cases a divisible cargo.
	for i := range before.Traders {
		if before.Traders[i].Ship.ID == id {
			before.Traders[i].Amount = 4
		}
	}
	morale := gs.stores.Morale
	keys("H", "Escape")
	reload(gs.snapshot())
	keys("H")
	if !gs.company.Former.Met || gs.stores.Morale != morale+10 {
		t.Fatal("expected exactly one reunion toast")
	}
	betrayal := before
	company := *before.Company
	betrayal.Company = &company
	betrayal.Company.Former.Hero.Vouched = true
	betrayal.Company.Former.Hero.Promise = payPromise{State: resented}
	betrayal.People = before.People.Clone()
	betrayal.People.ByID(people.OfficerID(h.Home)).Regard = brokenRegard
	reload(betrayal)
	keys("H", "Down", "Enter")
	if gs.stores.Morale != morale || gs.hailedTrader().Response() != npc.Refused {
		t.Fatal("a broken pledge should outweigh the favor on reunion")
	}
	setTrust(before.Company, &before.Company.Former.Hero, -4)
	reload(before)
	keys("H", "Down", "Enter")
	if gs.stores.Morale != morale || gs.hailedTrader().Response() != npc.Refused || gs.hailedTrader().TraderHands() >= gs.company.readyHands() {
		t.Fatal("missed wages should cause refusal despite a smaller crew")
	}
	before.Company.Officers = []officer{before.Company.Officers[0], h}
	if _, err := before.restore(gs.logger); err == nil {
		t.Fatal("accepted duplicate captain aboard")
	}
}
