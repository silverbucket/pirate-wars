package game

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/world"
)

func TestHireAndTrainAtPier(t *testing.T) {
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
	first := gs.snapshot()
	keys("Enter", "H")
	keys("R", "Space", "1", "2")
	if len(gs.company.Officers) != 1 {
		t.Fatal("a stray key hired an officer")
	}
	touch(t, gs, "Hire and train")
	touch(t, gs, "Choose a post")
	if gs.companyPage != postPage || gs.heroIndex != 1 {
		t.Fatal("wrong officer at the posts")
	}
	keys("K")
	keys("2", "R", "Escape", "Escape")
	reload(gs.snapshot())
	h := gs.company.hero(1)
	if len(gs.company.Officers) != 2 || gs.hold.Gold != 50-heroPrice-sponsorshipCost || !h.Sponsored || h.XP != 1 || !strings.Contains(gs.bondEntries(h)[1].subtext, "diver") {
		t.Fatal("sponsorship lost or repeated")
	}
	h.XP = 0
	if gs.company.valid() {
		t.Fatal("accepted sponsorship without training")
	}
	reload(first)
	keys("Enter", "H")
	if gs.dockPage != dockPageRecruit || len(gs.company.Officers) != 1 || gs.hold.Gold != 50 {
		t.Fatal("walked away with a hire")
	}
	gs.stores.Reserve = true
	gs.hold.Gold = heroPrice + crewPay(gs.company.Hands)
	gs.refreshActionBar()
	touch(t, gs, "Hire and train")
	if gs.dockPage != dockPageRecruit || len(gs.company.Officers) != 1 || gs.hold.Gold != heroPrice+wages {
		t.Fatal("spent reserved wages")
	}
	keys("Down", "Enter")
	if gs.hold.Gold != 6 || gs.company.hero(1).XP != 0 || gs.company.hero(1).Sponsored {
		t.Fatal("standard terms changed")
	}
}
