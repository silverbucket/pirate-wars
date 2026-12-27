package game

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/world"
)

func TestRecruitInterview(t *testing.T) {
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
	tap := func(label string) {
		t.Helper()
		for _, b := range gs.buttons {
			if b.enabled && b.label == label {
				gs.tap(b.rect.Min.X+3, b.rect.Min.Y+3)
				return
			}
		}
		t.Fatalf("no button %q", label)
	}
	first := gs.snapshot()
	keys("Enter", "H")
	tap("Meet (Space)")
	tap("Hire and train (2)")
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
	keys("Enter", "H", "Space", "Escape")
	if gs.dockPage != dockPageRecruit || len(gs.company.Officers) != 1 || gs.hold.Gold != 50 {
		t.Fatal("walked away with a hire")
	}
	gs.stores.Reserve = true
	gs.hold.Gold = heroPrice + crewPay(gs.company.Hands)
	keys("Space", "2")
	if gs.dockPage != dockPageInterview || len(gs.company.Officers) != 1 || gs.hold.Gold != heroPrice+wages {
		t.Fatal("spent reserved wages")
	}
	keys("1")
	if gs.hold.Gold != 6 || gs.company.hero(1).XP != 0 || gs.company.hero(1).Sponsored {
		t.Fatal("standard terms changed")
	}
	for goal := earnShare; goal <= teachWatch; goal++ {
		if recruitStories[goal].request == "" || recruitStories[goal].memory == "" {
			t.Fatal("missing interview", goal)
		}
	}
}
