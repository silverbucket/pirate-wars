package main

import (
	"reflect"
	"strings"
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestWatchTrialAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	press("Enter", "H", "R", "Escape", "Escape", "K", "A", "Right", "F", "K")
	gs.company.Officer.XP = 1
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
	press("K", "U")
	before := gs.snapshot()
	offer := gs.trainingRow().text
	if !reflect.DeepEqual(before, gs.snapshot()) {
		t.Fatal("preview changed voyage")
	}
	restored, err := before.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	gs = restored
	ViewType = world.ViewTypeMainMap
	press("K", "A", "Right", "F", "U")
	if gs.trainingRow().text != offer {
		t.Fatal("changing mentor or reloading rerolled the offer")
	}
	press("M", "U", "M")
	if gs.company.Hands != 11 || len(gs.company.Companions) != 2 || gs.company.Training != 0 || len(gs.history) != len(before.History)+1 {
		t.Fatal("unexpected promotion cost or duplicate")
	}
	graduate := *gs.company.hero(2)
	if graduate.XP != 1 || !strings.Contains(offer, graduate.Name) || graduate.Mentor != before.Company.Teacher {
		t.Fatal("wrong graduate", graduate)
	}
	gs.castPortraits()
	painting := gs.portraits[gs.face(graduate.Home+1)]
	press("A", "E", "K", "Enter", "Escape", "K", "Right", "Right", "N")
	if gs.company.Officer != graduate || gs.company.helmsman() != &gs.company.Officer {
		t.Fatal("officer promotion changed identity or lost helm")
	}
	after, err := gs.snapshot().restore(gs.logger)
	if err != nil || after.company.Officer != graduate || after.company.helmsman() != &after.company.Officer {
		t.Fatal("lost promoted hero on reload", err)
	}
	after.castPortraits()
	if cell, ok := after.portraits[after.face(after.company.Officer.Home+1)]; !ok || cell != painting {
		t.Fatal("graduate changed paintings after promotion and reload")
	}
}

func TestTrainingRatesAndPromotionLimit(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	gs.trainHands()
	c.Companions = []officer{gs.recruits[0]}
	c.hero(1).Station = firstMate
	gs.trainHands()
	c.hero(1).XP = 1
	gs.trainHands()
	if c.Training != 6 {
		t.Fatal("expected 1 + 2 + 3 practice")
	}
	gs.companyPage = handsPage
	for id := common.TotalTowns + 1; id <= lastHeroID; id++ {
		for range trainingGoal {
			gs.trainHands()
		}
		gs.companyPage = handsPage
		gs.promoteHand()
		h := c.hero(len(c.Companions))
		if !c.valid() || h.Home != id {
			t.Fatal("invalid graduate", h)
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
