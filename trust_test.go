package main

import (
	"testing"

	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestHeroesRememberFavorsAndPayAcrossAssignments(t *testing.T) {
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
	keys("Enter", "M", "B", "Escape", "H", "R", "C", "F", "F", "Escape", "Escape", "K", "Right", "Q", "Escape")
	c := &gs.company
	if len(c.Companions) != 1 || c.Officer.trust(0) != 2 || c.Companions[0].trust(0) != 0 {
		t.Fatal("favor should follow only the promoted recruit")
	}
	before := gs.snapshot()
	base := c.paydayMorale()
	for range 480 {
		gs.processTick()
	}
	if c.Officer.trust(0) != 3 || c.Companions[0].trust(0) != 1 || gs.stores.Morale != 75+base+2 {
		t.Fatal("loyal officer did not improve payday morale")
	}
	reload(before)
	keys("Enter", "M", "3", "B", "Escape", "Escape")
	for range 480 {
		gs.processTick()
	}
	if gs.stores.Arrears == 0 || gs.company.Officer.trust(0) != 0 || gs.company.Companions[0].trust(0) != -2 {
		t.Fatal("missed payroll should cost each hero two trust")
	}
	keys("Enter", "M", "3", "V", "Escape", "U", "O", "Escape", "Escape", "K", "Right", "N", "Escape")
	reload(gs.snapshot())
	if gs.stores.Arrears != 0 || gs.company.Officer.Home != 0 || gs.company.Officer.trust(0) != -2 || gs.company.Companions[0].trust(0) != 0 {
		t.Fatal("late settlement or reassignment erased pay history")
	}
	gs.company.rememberPay(-2)
	if gs.company.Officer.trustMorale(0) != -2 {
		t.Fatal("resentment should reduce morale")
	}
	broken := gs.snapshot()
	broken.Company.Officer.PayTrust = 4
	if _, err := broken.restore(gs.logger); err == nil {
		t.Fatal("accepted impossible pay history")
	}
}

func TestTrustInHealer(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ViewType = world.ViewTypeMainMap
	for range gs.clock.TicksPerDay() {
		gs.processTick()
	}
	c := &gs.company
	c.Companions = []officer{gs.recruits[0]}
	h := &c.Officer
	h.PayTrust = 2
	gs.sheetOpen = true
	gs.companyPage = heroesPage
	wound := func() {
		h.Profile.Health = 20
		h.Profile.TreatBy = gs.clock.CurrentTick() + 1
		gs.treatWound()
	}
	gs.stores.Food = 0
	wound()
	if h.trust(0) != 2 {
		t.Fatal("unpaid treatment granted trust")
	}
	doctor := &c.Companions[0]
	doctor.Station = surgeon
	wound()
	wound()
	if h.trust(0) != 2 || h.trust(doctor.Home+1) != 3 || doctor.trust(h.Home+1) != 0 || gs.guaranteeReason() == "" {
		t.Fatal("care must earn one point only toward the healer")
	}
	doctor.Station = firstMate
	gs.loseCaptain()
	restored, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if restored.guaranteeReason() != "" {
		t.Fatal("officer should vouch for the new captain")
	}
}
