package game

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/world"
)

func TestMemorialAcrossReload(t *testing.T) {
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
	keys("Enter", "H", "Down", "Enter", "Escape", "Escape", "K", "P", "4", "K")
	for range 577 {
		gs.processTick()
	}
	stageTrader(t, gs, 11)
	h := &gs.company.Officers[1]
	h.Profile.Scars, h.Profile.Health = 1, 50
	h.FavorDone = true
	gs.company.Spyglass = 1
	keys("H", "Down", "Enter")
	boardAndRob(t, gs, 0)
	if h := gs.company.Officers[1]; !h.Profile.Mortal {
		t.Fatal("leading the boarders at 50 health did not leave a mortal wound")
	}
	injury := gs.snapshot()
	keys("K", "X", "X", "K")
	for range 240 {
		gs.processTick()
	}
	if len(gs.company.Memorial) != 0 || h.Profile.Mortal || h.Profile.Health != 60 || h.Profile.Scars != 1 {
		t.Fatal("treatment did not save the companion")
	}
	reload(injury)
	for range 180 {
		gs.processTick()
	}
	if !strings.Contains(gs.activeNotice(), "will die") {
		t.Fatal("missing final warning")
	}
	for range 60 {
		gs.processTick()
	}
	reload(gs.snapshot())
	c := &gs.company
	if len(c.Memorial) != 1 || len(c.Officers) != 1 || c.holder(firstMate) != nil || !c.hasGlass() || c.favors() != 1 {
		t.Fatalf("incorrect roster after death: %+v", c)
	}
	keys("K", "M")
	e := c.Memorial[0]
	if e.Tick != 817 || e.Name != h.Name || e.Home != h.Home || e.XP != 1 || e.Post != "First mate" || gs.crewScreen().subtitle != h.Name {
		t.Fatalf("lost service history: %+v", e)
	}
	keys("K", "Enter", "H", "Down", "Enter")
	if gs.canHire(gs.localRecruit()) || len(c.Officers) != 1 {
		t.Fatal("rehired deceased officer")
	}
	bad := gs.snapshot()
	bad.Company.Memorial[0].Home = c.Officers[0].Home
	if c.Memorial[0].Home != e.Home || bad.Company.valid() {
		t.Fatal("duplicate identity in memorial")
	}
}

func TestMemorialReservesPromotionIdentity(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	id := c.nextPromotion()
	c.Teacher = c.Captain
	hero := gs.graduate(id)
	c.Teacher = ""
	c.Officers = append(c.Officers, hero)
	gs.loseOfficer(1)
	if c.nextPromotion() != id+1 || !gs.graduateNameTaken(hero.Name) || !c.valid() {
		t.Fatal("lost promotion identity")
	}
	c.Officers = append(c.Officers, gs.recruits[0])
	gs.loseOfficer(1)
	gs.turnMemorial(1)
	if gs.memorialScreen().subtitle != hero.Name {
		t.Fatal("could not revisit first memorial")
	}
	gs.turnMemorial(-1)
	if gs.memorialScreen().subtitle != gs.recruits[0].Name {
		t.Fatal("could not revisit latest memorial")
	}
}
