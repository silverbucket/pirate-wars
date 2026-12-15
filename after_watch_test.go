package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/world"
)

func TestAfterWatch(t *testing.T) {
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
	keys("K", "Right", "Z", "Space", "1", "Escape", "Q", "Escape")
	c := &gs.company
	h := &c.Officer
	if c.wantsToTalk(h) || !gs.fulfill(h, findWreck) || !c.wantsToTalk(h) {
		t.Fatal("expected an invitation only after the wreck")
	}
	before := gs.snapshot()
	keys("K", "Z", "Space", "Escape")
	if h.Supper.Reply != undecided || gs.companyPage != bondsPage {
		t.Fatal("deferral recorded a reply")
	}
	keys("Space", "2", "Space", "1", "K")
	reload(gs.snapshot())
	c = &gs.company
	h = &c.Officer
	if h.Supper.Reply != closeFriends || c.partner() != nil || c.wantsToTalk(h) || c.mealHealing(&h.Profile) != 20 {
		t.Fatal("friendship changed after a second answer or reload")
	}
	reload(before)
	keys("K", "Z", "Space", "1", "K")
	reload(gs.snapshot())
	c = &gs.company
	h = &c.Officer
	if c.partner() != h || c.mealHealing(&h.Profile) != 20 || !strings.Contains(c.partnerEnding(h).subtext, "flowers") {
		t.Fatal("missing partner or ending")
	}
	h.Promise = payPromise{State: resented}
	if c.partner() != nil || h.affection(0) != 0 {
		t.Fatal("betrayal had no effect")
	}
	h.Promise = payPromise{}
	for range 240 {
		gs.processTick()
	}
	c.Companions[0].Station = firstMate
	gs.loseCaptain()
	reload(gs.snapshot())
	c = &gs.company
	title, _ := c.Officer.supperMemory(c)
	if c.partner() != nil || !strings.Contains(title, "In memory") {
		t.Fatal("successor inherited relationship or lost history")
	}
	before.Company.Officer.Supper.Reply = partners
	before.Company.Officer.AmbitionDone = false
	if before.Company.valid() {
		t.Fatal("accepted a reply before the ambition")
	}
}
