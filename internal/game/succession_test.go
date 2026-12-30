package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestCaptainSuccessionAcrossSave(t *testing.T) {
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
	gs.company.Hands = 11
	keys("Enter", "H", "Down", "Enter", "Escape", "Escape")
	for range 577 {
		sailTick(gs)
	}
	stageTrader(t, gs, 11)
	c := &gs.company
	c.Profile.Scars, c.Profile.Health = 1, 50
	h := &c.Officers[1]
	h.XP, h.FavorDone = 3, true
	c.Spyglass = 1
	captain, heir, officer := c.Captain, *h, c.Officers[0]
	portrait := gs.face(heir.Home + 1)
	keys("H", "Down", "Enter")
	boardAndRob(t, gs, 0)
	if !c.Profile.Mortal || c.Profile.TreatBy != 817 {
		t.Fatal("missing captain warning")
	}
	injury := gs.snapshot()
	keys("K", "X", "X", "K")
	for range 240 {
		sailTick(gs)
	}
	if ViewType != world.ViewTypeMainMap || c.Captain != captain || c.Profile.Health != 60 || len(c.Memorial) != 0 {
		t.Fatal("treatment did not save captain")
	}
	reload(injury)
	for range 240 {
		sailTick(gs)
	}
	if ViewType != world.ViewTypeLoss || !gs.captainLost || !strings.Contains(gs.lossScreen().rows[0].text, "died") {
		t.Fatal("missing loss without first mate")
	}
	keys("C")
	if !strings.Contains(gs.careerScreen().subtitle, "Died") {
		t.Fatal("wrong cause in summary")
	}
	reload(injury)
	keys("K", "P", "4", "K")
	for range 180 {
		sailTick(gs)
	}
	reload(gs.snapshot())
	for range 60 {
		sailTick(gs)
	}
	if gs.captainLost || ViewType != world.ViewTypeMainMap {
		t.Fatal("voyage ended with a fit first mate")
	}
	reload(gs.snapshot())
	c = &gs.company
	if c.Captain != heir.Name || c.Profile != heir.Profile || gs.face(c.Command.ID) != portrait || c.captainXP() != 3 || c.favors() != 1 || !c.hasGlass() || gs.canHire(heir) {
		t.Fatal("succession lost identity, gear or XP")
	}
	if c.Officers[0] != officer || c.holder(firstMate) != nil || len(c.Officers) != 1 || gs.hold.Cargo.Total() != 5 || gs.clock.CurrentTick() != 817 || len(c.Memorial) != 1 || c.Memorial[0].Name != captain {
		t.Fatal("succession changed the watch, voyage or memorial")
	}
	keys("Enter", "J", "Escape")
	gs.enterDock(gs.towns.GetByID(gs.job.destination))
	if c.captainXP() != 4 {
		t.Fatal("new captain did not earn delivery XP")
	}
	reload(gs.snapshot())
	if gs.company.captainXP() != 4 {
		t.Fatal("replayed delivery XP")
	}
}

func TestSuccessionRequiresFitMate(t *testing.T) {
	c := shipCompany{Officers: []officer{{Post: firstMate, Profile: character{Health: 30}}}}
	if c.successor() != nil {
		t.Fatal("unfit successor")
	}
	c.Officers[0].Profile.Health++
	if c.successor() != &c.Officers[0] {
		t.Fatal("fit first mate passed over")
	}
}
