package main

import (
	"testing"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestBoardingLeadershipAndConsentAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 42)
	gs.company.Hands = 11
	keys := func(list ...string) {
		for _, key := range list {
			gs.handleKeyPress(key)
		}
	}
	restore := func(save voyageSave) {
		t.Helper()
		loaded, err := save.restore(logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = loaded
		gs.paused = false
	}
	keys("Enter", "H", "R", "Escape", "Escape")
	for range 577 {
		gs.processTick()
	}
	keys("H", "B", "D", "Escape")
	if gs.company.Wounded != 0 || gs.notoriety != 1 || gs.damage != 0 {
		t.Fatal("attempt before demand or dismissal started a fight")
	}
	refusal := gs.snapshot()
	keys("H", "B")
	if gs.company.Profile.Health != 70 || gs.company.Companions[0].Profile.Health != 100 || !gs.canClaim() || gs.company.Wounded != 4 || gs.damage != 0 || gs.notoriety != 3 {
		t.Fatalf("captain boarding left %d wounded, %d hull damage and %d notoriety", gs.company.Wounded, gs.damage, gs.notoriety)
	}
	keys("Escape")

	restore(refusal)
	gs.company.Profile.Health = 30
	keys("H", "B")
	if gs.canBoard() || gs.canClaim() || gs.company.Profile.Health != 30 || gs.company.Wounded != 0 || gs.notoriety != 1 {
		t.Fatal("unfit leader boarded")
	}
	keys("Escape")

	// Replay the same refusal with a companion leading the boarding party.
	restore(refusal)
	keys("K", "A", "Right", "V", "K", "H")
	if gs.company.specialist(masterAtArms) == nil || !gs.canClash() || gs.company.Wounded != 0 {
		t.Fatal("expected a staffed but unresolved encounter")
	}
	keys("B")
	wounded := gs.company.Wounded
	if wounded < 1 || wounded >= 4 || !gs.canClaim() || gs.canClash() || gs.hold.Cargo.Total() != 0 {
		t.Fatalf("expected fewer wounds and an unclaimed surrender, got %d wounded and %d cargo", wounded, gs.hold.Cargo.Total())
	}
	keys("B", "J", "Escape")
	restore(gs.snapshot())
	keys("H", "B", "J")
	if !gs.canClaim() || gs.hold.Cargo.Total() != 0 {
		t.Fatal("reload lost or automatically collected the prize")
	}
	keys("C", "Escape")
	restore(gs.snapshot())
	keys("H", "C", "B", "J")
	hero := gs.company.specialist(masterAtArms)
	if hero == nil || hero.Profile.Health != 70 || gs.company.Profile.Health != 100 || hero.XP != 1 || gs.company.Wounded != wounded || gs.company.Hands != 11 || gs.notoriety != 3 || gs.damage != 0 {
		t.Fatal("boarding costs, assignment or experience changed across reloads")
	}
	ship := gs.hailedTrader()
	if ship == nil || ship.Response() != npc.Claimed || ship.TraderAmount() != 6 || gs.hold.Cargo.Amount(economy.GoodCloth) != 5 {
		t.Fatal("expected one claim of five cloth, leaving six aboard the trader")
	}
}

func TestBoardingKeepsAWatchOnDuty(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	for range 577 {
		gs.processTick()
	}
	c := &gs.company
	c.Wounded = c.Hands - 1
	gs.handleKeyPress("H")
	gs.handleKeyPress("D")
	gs.handleKeyPress("B")
	if gs.hailedTrader().Response() != npc.Refused || gs.canBoard() || c.readyHands() != 1 || gs.notoriety != 1 {
		t.Fatal("wounded hands counted toward demand or boarding")
	}
	gs.handleKeyPress("Escape")
	c.Training, c.Teacher = trainingGoal, c.Captain
	gs.handleKeyPress("K")
	gs.handleKeyPress("U")
	gs.handleKeyPress("M")
	if c.readyHands() != 1 || c.Training != trainingGoal {
		t.Fatal("promoted the last ready hand")
	}
	for _, invalid := range []int{-1, c.Hands, c.Hands + 1} {
		c.Wounded = invalid
		if c.valid() {
			t.Fatal("accepted invalid wounded count", invalid)
		}
	}
}

func TestAllSpecialistPostsVisible(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeCrew
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Companions = []officer{gs.recruits[0]}
	gs.heroIndex = 1
	s := gs.postsScreen()
	if _, rows := gs.overlayPanel(s); len(rows) != len(s.rows) {
		t.Fatalf("assignments clipped: %d of %d rows", len(rows), len(s.rows))
	}
}
