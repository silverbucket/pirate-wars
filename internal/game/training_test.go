package game

import (
	"reflect"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestWatchTrialAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := oldSea(42)
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	press("Enter", "H", "Down", "Enter", "Escape", "Escape", "K", "P", "4", "K")
	gs.company.Officers[0].XP = 1
	gs.processTick()
	if gs.company.Training != 0 {
		t.Fatal("trained at anchor")
	}
	press("Enter", "J", "Escape", "N")
	for range 600 {
		if !gs.course.Active {
			break
		}
		gs.processTick()
	}
	c := &gs.company
	if gs.adjacentDockTown() != gs.markedPort() || c.Training != trainingGoal || c.Teacher != c.hero(1).Name || c.Hands != 12 {
		t.Fatal("watch trial did not produce an optional promotion")
	}
	before := gs.snapshot()
	press("K")
	offer := gs.graduate(c.nextPromotion()).Name
	if !reflect.DeepEqual(before, gs.snapshot()) {
		t.Fatal("opening the crew screen changed the voyage")
	}
	restored, err := before.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = restored
	ViewType = world.ViewTypeMainMap
	press("K", "Right", "Right", "Right", "P", "6")
	if gs.company.holder(firstMate) != nil || gs.graduate(gs.company.nextPromotion()).Name != offer {
		t.Fatal("changing mentor or reloading rerolled the offer")
	}
	press("H", "Escape", "H")
	if gs.company.Hands != 11 || len(gs.company.Officers) != 3 || gs.company.Training != 0 || len(gs.history) != len(before.History)+1 {
		t.Fatal("unexpected promotion cost or duplicate")
	}
	graduate := *gs.company.hero(2)
	if graduate.XP != 1 || offer != graduate.Name || graduate.Mentor != before.Company.Teacher {
		t.Fatal("wrong graduate", graduate)
	}
	gs.castPortraits()
	painting := gs.portraits[gs.face(graduate.Home+1)]
	graduate.Post = navigator
	press("P", "1")
	if *gs.company.hero(2) != graduate || gs.company.helmsman() != gs.company.hero(2) || gs.company.hero(0).Post != "" {
		t.Fatal("officer promotion changed identity or lost helm")
	}
	after, err := gs.snapshot().restore(gs.logger)
	if err != nil || *after.company.hero(2) != graduate || after.company.helmsman() != after.company.hero(2) {
		t.Fatal("lost promoted hero on reload", err)
	}
	after.castPortraits()
	if cell, ok := after.portraits[after.face(graduate.Home+1)]; !ok || cell != painting {
		t.Fatal("graduate changed paintings after promotion and reload")
	}
}

func TestTrainingRatesAndPromotionLimit(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	gs.trainHands()
	c.Officers = []officer{c.Officers[0], gs.recruits[0]}
	c.hero(1).Post = firstMate
	gs.trainHands()
	c.hero(1).XP = 1
	gs.trainHands()
	if c.Training != 6 {
		t.Fatal("expected 1 + 2 + 3 practice")
	}
	for id := common.WideSea.Ports + 1; id <= gs.company.lastHero(); id++ {
		for range trainingGoal {
			gs.trainHands()
		}
		gs.companyPage = crewPage
		gs.promoteHand()
		h := c.hero(len(c.Officers) - 1)
		if !c.valid() || h.Home != id {
			t.Fatal("invalid graduate", h)
		}
		if id < gs.company.lastHero() {
			// Four more would not fit aboard, so they wait in port.
			h.Post = ""
			c.Ashore = append(c.Ashore, ashoreOfficer{Officer: *h, Port: gs.towns.GetTowns()[0].GetID()})
			c.Officers = c.Officers[:len(c.Officers)-1]
		}
	}
	gs.trainHands()
	if c.Training != 0 {
		t.Fatal("trained beyond the promotion limit")
	}
	c.Training = trainingGoal
	if c.valid() {
		t.Fatal("accepted a trial with no teacher")
	}
}
