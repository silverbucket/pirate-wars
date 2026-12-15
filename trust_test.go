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
	keys("Enter", "M", "B", "Escape", "H", "R", "F", "F", "Escape", "Escape", "K", "Right", "Q", "Escape")
	c := &gs.company
	if len(c.Companions) != 1 || c.Officer.trust() != 2 || c.Companions[0].trust() != 0 {
		t.Fatal("favor should follow only the promoted recruit")
	}
	before := gs.snapshot()
	base := c.paydayMorale()
	for range 480 {
		gs.processTick()
	}
	if c.Officer.trust() != 3 || c.Companions[0].trust() != 1 || gs.stores.Morale != 75+base+2 {
		t.Fatal("loyal officer did not improve payday morale")
	}
	reload(before)
	keys("Enter", "M", "3", "B", "Escape", "Escape")
	for range 480 {
		gs.processTick()
	}
	if gs.stores.Arrears == 0 || gs.company.Officer.trust() != 0 || gs.company.Companions[0].trust() != -2 {
		t.Fatal("missed payroll should cost each hero two trust")
	}
	keys("Enter", "M", "3", "V", "Escape", "U", "O", "Escape", "Escape", "K", "Right", "N", "Escape")
	reload(gs.snapshot())
	if gs.stores.Arrears != 0 || gs.company.Officer.Home != 0 || gs.company.Officer.trust() != -2 || gs.company.Companions[0].trust() != 0 {
		t.Fatal("late settlement or reassignment erased pay history")
	}
	gs.company.rememberPay(-2)
	if gs.company.Officer.trustMorale() != -2 {
		t.Fatal("resentment should reduce morale")
	}
	broken := gs.snapshot()
	broken.Company.Officer.PayTrust = 4
	if _, err := broken.restore(gs.logger); err == nil {
		t.Fatal("accepted impossible pay history")
	}
}
