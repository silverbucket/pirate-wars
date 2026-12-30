package game

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/world"
)

func TestSharedSupper(t *testing.T) {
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
	keys("Enter", "M", "B", "Escape", "H", "Down", "Enter", "K", "Enter", "Tab", "Enter", "K", "Escape", "Escape")
	gs.company.Profile.Health = 60
	gs.company.Officers[1].Profile.Health = 60
	first := gs.snapshot()
	keys("K", "Enter", "Space", "Escape")
	if gs.companyPage != personPage || gs.stores.Food != 4 {
		t.Fatal("deferral spent the invitation")
	}
	keys("Space", "Tab", "Enter", "Space", "2", "K")
	reload(gs.snapshot())
	for range 240 {
		gs.processTick()
	}
	c := &gs.company
	h := &c.Officers[1]
	if gs.stores.Food != 2 || gs.stores.Morale != 75 || h.Profile.Health != 75 || c.Profile.Health != 75 || c.Officers[0].Profile.Health != 100 || h.affection(c.Command.ID) != 1 {
		t.Fatal("friendship failed across reload or spent twice")
	}
	if !gs.fulfill(h, findWreck) || c.mealHealing(&c.Profile) != 20 || c.mealHealing(&h.Profile) != 20 {
		t.Fatal("ambition did not deepen friendship")
	}
	c.Officers[0].FavorDone = true
	c.Officers[0].Supper = sharedSupper{Choice: privateTable}
	if c.mealHealing(&c.Profile) != 20 || c.mealHealing(&c.Officers[0].Profile) != 15 {
		t.Fatal("stacked friends or credited the wrong hero")
	}
	c.Away = *h
	c.Officers = c.Officers[:1]
	if c.mealHealing(&c.Profile) != 15 {
		t.Fatal("absent friend still helped")
	}
	c.Officers = []officer{c.Officers[0], c.Away}
	c.Away = officer{}
	c.Officers[1].Post = firstMate
	gs.loseCaptain()
	reload(gs.snapshot())
	if gs.company.mealHealing(&gs.company.Profile) != 10 {
		t.Fatal("successor inherited friendship")
	}

	reload(first)
	keys("K", "Enter", "Space")
	touch(t, gs, "Invite them")
	keys("K")
	reload(gs.snapshot())
	for range 240 {
		gs.processTick()
	}
	if gs.stores.Morale != 83 || gs.stores.Food != 2 || gs.company.Profile.Health != 70 || gs.company.Officers[1].Profile.Health != 70 {
		t.Fatal("feast should raise morale once without healing bonus")
	}
	reload(first)
	gs.stores.Food = 1
	keys("K", "Enter", "Space")
	if !strings.Contains(gs.crewScreen().rows[0].text, "next month") {
		t.Fatal("no last ration warning")
	}
	gs.stores.Food = 0
	gs.refreshActionBar()
	touch(t, gs, "Stay and talk")
	touch(t, gs, "Invite them")
	if gs.companyPage != supperPage || gs.stores.Food != 0 || gs.company.Officers[1].Supper.Choice != noSupper {
		t.Fatal("free supper")
	}
	first.Company.Officers[1].Supper = sharedSupper{Captain: 2, Choice: privateTable}
	if _, err := first.restore(gs.logger); err == nil {
		t.Fatal("accepted friendship with unknown captain")
	}
}
