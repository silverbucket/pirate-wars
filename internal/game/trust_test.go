package game

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestHeroesRememberFavorsAndPayAcrossAssignments(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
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
	keys("Enter", "M", "B", "Escape", "H", "Down", "Enter", "K", "Enter", "Tab", "Enter", "F", "K", "Escape", "Escape", "K", "P", "4", "K")
	c := &gs.company
	if len(c.Officers) != 2 || c.Officers[1].trust(0) != 2 || c.Officers[0].trust(0) != 0 {
		t.Fatal("only the officer you helped should trust you more")
	}
	before := gs.snapshot()
	base := c.paydayMorale()
	for range 480 {
		sailTick(gs)
	}
	if c.Officers[1].trust(0) != 3 || c.Officers[0].trust(0) != 1 || gs.stores.Morale != 75+base+2 {
		t.Fatal("loyal First mate did not improve payday morale")
	}
	reload(before)
	keys("Enter", "M", "3", "B", "Escape", "Escape")
	for range 480 {
		sailTick(gs)
	}
	if gs.stores.Arrears == 0 || gs.company.Officers[1].trust(0) != 0 || gs.company.Officers[0].trust(0) != -2 {
		t.Fatal("missed payroll should cost each hero two trust")
	}
	keys("Enter", "M", "3", "V", "Escape", "U", "O", "Escape", "Escape")
	givePost(gs, 1, navigator)
	reload(gs.snapshot())
	if gs.stores.Arrears != 0 || gs.company.Officers[0].trust(0) != -2 || gs.company.Officers[1].trust(0) != 0 {
		t.Fatal("late settlement or reassignment erased pay history")
	}
	gs.company.rememberPay(-2)
	if gs.company.Officers[0].trustMorale(0) != -2 {
		t.Fatal("resentment should reduce morale")
	}
	broken := gs.snapshot()
	broken.Company.Officers[0].PayTrust = 4
	if _, err := broken.restore(gs.logger); err == nil {
		t.Fatal("accepted impossible pay history")
	}
}

func TestTrustInHealer(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ViewType = world.ViewTypeMainMap
	for range economy.TicksPerMonth {
		gs.processTick()
	}
	c := &gs.company
	c.Officers = []officer{c.Officers[0], gs.recruits[0]}
	h := &c.Officers[0]
	h.PayTrust = 2
	gs.companyPage = personPage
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
	doctor := &c.Officers[1]
	doctor.Post = quartermaster
	wound()
	wound()
	if h.trust(0) != 2 || h.trust(doctor.Home+1) != 3 || doctor.trust(h.Home+1) != 0 || gs.guaranteeReason() == "" {
		t.Fatal("care must earn one point only toward the healer")
	}
	doctor.Post = firstMate
	gs.loseCaptain()
	restored, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if restored.guaranteeReason() != "" {
		t.Fatal("officer should vouch for the new captain")
	}
}
