package game

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/world"
)

func TestAfterWatch(t *testing.T) {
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
	keys("K", "P", "4", "Enter", "Space", "Tab", "Enter", "K")
	c := &gs.company
	h := c.holder(firstMate)
	if c.wantsToTalk(h) || !gs.fulfill(h, findWreck) || !c.wantsToTalk(h) {
		t.Fatal("expected an invitation only after the wreck")
	}
	before := gs.snapshot()
	keys("K", "Right", "Right", "Right", "Enter", "Space", "Escape")
	if h.Supper.Reply != undecided || gs.companyPage != personPage {
		t.Fatal("deferral recorded a reply")
	}
	keys("Space", "1", "2")
	if h.Supper.Reply != undecided {
		t.Fatal("a number selected a personal reply")
	}
	touch(t, gs, "Stay friends")
	keys("Space", "1", "K")
	reload(gs.snapshot())
	c = &gs.company
	h = c.holder(firstMate)
	if h.Supper.Reply != closeFriends || c.partner() != nil || c.wantsToTalk(h) || c.mealHealing(&h.Profile) != 20 {
		t.Fatal("friendship changed after a second answer or reload")
	}
	reload(before)
	keys("K", "Right", "Right", "Right", "Enter", "Space", "Tab", "Enter", "K")
	reload(gs.snapshot())
	c = &gs.company
	h = c.holder(firstMate)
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
	h.Post, c.Officers[0].Post = "", firstMate
	gs.loseCaptain()
	reload(gs.snapshot())
	c = &gs.company
	title, _ := c.Officers[0].supperMemory(c)
	if c.partner() != nil || !strings.Contains(title, "In memory") {
		t.Fatal("successor inherited relationship or lost history")
	}
	before.Company.Officers[1].Supper.Reply = partners
	before.Company.Officers[1].AmbitionDone = false
	if before.Company.valid() {
		t.Fatal("accepted a reply before the ambition")
	}
}
