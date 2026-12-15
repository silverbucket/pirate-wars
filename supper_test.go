package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/world"
)

func TestSharedSupper(t *testing.T) {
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
	keys("Enter", "M", "B", "Escape", "H", "R", "C", "F", "Escape", "Escape")
	gs.company.Profile.Health = 60
	gs.company.Companions[0].Profile.Health = 60
	first := gs.snapshot()
	keys("K", "Right", "Z", "Space", "Escape")
	if gs.companyPage != bondsPage || gs.stores.Food != 4 {
		t.Fatal("deferral spent the invitation")
	}
	keys("Space", "1", "Space", "2", "K")
	reload(gs.snapshot())
	for range 240 {
		gs.processTick()
	}
	c := &gs.company
	h := &c.Companions[0]
	if gs.stores.Food != 2 || gs.stores.Morale != 75 || h.Profile.Health != 75 || c.Profile.Health != 75 || c.Officer.Profile.Health != 100 || h.affection(c.Command.ID) != 1 {
		t.Fatal("friendship failed across reload or spent twice")
	}
	if !gs.fulfill(h, findWreck) || c.mealHealing(&c.Profile) != 20 || c.mealHealing(&h.Profile) != 20 {
		t.Fatal("ambition did not deepen friendship")
	}
	c.Officer.FavorDone = true
	c.Officer.Supper = sharedSupper{Choice: privateTable}
	if c.mealHealing(&c.Profile) != 20 || c.mealHealing(&c.Officer.Profile) != 15 {
		t.Fatal("stacked friends or credited the wrong hero")
	}
	c.Away = *h
	c.Companions = nil
	if c.mealHealing(&c.Profile) != 15 {
		t.Fatal("absent friend still helped")
	}
	c.Companions = []officer{c.Away}
	c.Away = officer{}
	c.Companions[0].Station = firstMate
	gs.loseCaptain()
	reload(gs.snapshot())
	if gs.company.mealHealing(&gs.company.Profile) != 10 {
		t.Fatal("successor inherited friendship")
	}

	reload(first)
	keys("K", "Right", "Z", "Space", "2", "K")
	reload(gs.snapshot())
	for range 240 {
		gs.processTick()
	}
	if gs.stores.Morale != 83 || gs.stores.Food != 2 || gs.company.Profile.Health != 70 || gs.company.Companions[0].Profile.Health != 70 {
		t.Fatal("feast should raise morale once without healing bonus")
	}
	reload(first)
	gs.stores.Food = 1
	keys("K", "Right", "Z", "Space")
	if !strings.Contains(gs.crewScreen().rows[0].text, "tonight") {
		t.Fatal("no last ration warning")
	}
	gs.stores.Food = 0
	keys("1", "2")
	if gs.companyPage != supperPage || gs.stores.Food != 0 || gs.company.Companions[0].Supper.Choice != noSupper {
		t.Fatal("free supper")
	}
	first.Company.Companions[0].Supper = sharedSupper{Captain: 2, Choice: privateTable}
	if _, err := first.restore(gs.logger); err == nil {
		t.Fatal("accepted friendship with unknown captain")
	}
}
