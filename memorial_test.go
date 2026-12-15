package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/world"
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
	keys("Enter", "H", "R", "Escape", "Escape", "K", "A", "Right", "V", "E", "K")
	for range 577 {
		gs.processTick()
	}
	h := &gs.company.Companions[0]
	h.Profile.Scars, h.Profile.Health = 1, 50
	h.FavorDone = true
	gs.company.Spyglass = h.glassID()
	keys("H", "D")
	if !strings.Contains(gs.boardRow(gs.hailedTrader()).subtext, "dies") {
		t.Fatal("missing fatal injury preview")
	}
	keys("B", "C", "Escape")
	injury := gs.snapshot()
	keys("K", "X", "X", "K")
	for range 240 {
		gs.processTick()
	}
	if len(gs.company.Memorial) != 0 || h.Profile.Mortal || h.Profile.Health != 60 || h.Profile.Scars != 1 {
		t.Fatal("treatment did not save the companion")
	}
	reload(injury)
	keys("K", "Right", "Q", "K")
	if gs.company.Officer.Profile.Mortal {
		t.Fatal("promoted a dying companion")
	}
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
	if len(c.Memorial) != 1 || len(c.Companions) != 0 || c.specialist(masterAtArms) != nil || c.helmsman() != nil || c.Spyglass != glassStowed || c.favors() != 1 {
		t.Fatalf("incorrect roster after death: %+v", c)
	}
	keys("K", "Y")
	e := c.Memorial[0]
	if e.Tick != 817 || e.Name != h.Name || e.Home != h.Home || e.XP != 1 || !strings.Contains(e.Post, "Helm") || gs.crewScreen().subtitle != h.Name {
		t.Fatalf("lost service history: %+v", e)
	}
	keys("K", "Enter", "H", "R")
	if gs.canHire(gs.localRecruit()) || len(c.Companions) != 0 {
		t.Fatal("rehired deceased officer")
	}
	bad := gs.snapshot()
	bad.Company.Memorial[0].Home = c.Officer.Home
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
	c.Companions = append(c.Companions, hero)
	gs.loseCompanion(0)
	if c.nextPromotion() != id+1 || !gs.graduateNameTaken(hero.Name) || !c.valid() {
		t.Fatal("lost promotion identity")
	}
	c.Companions = append(c.Companions, gs.recruits[0])
	gs.loseCompanion(0)
	gs.turnMemorial(1)
	if gs.memorialScreen().subtitle != hero.Name {
		t.Fatal("could not revisit first memorial")
	}
	gs.turnMemorial(-1)
	if gs.memorialScreen().subtitle != gs.recruits[0].Name {
		t.Fatal("could not revisit latest memorial")
	}
}
