package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/world"
)

func TestHomecoming(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := oldSea(42)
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
	sail := func() {
		keys("N")
		for range 500 {
			if !gs.course.Active {
				return
			}
			gs.processTick()
		}
		t.Fatal("failed to arrive")
	}
	open := func(names ...string) {
		keys("K")
		gs.openPerson(1)
		gs.refreshActionBar()
		keys(names...)
	}
	berthByDiver(t, gs)
	recruitedAt := gs.adjacentDockTown().GetName()
	home := gs.player.GetPos()
	keys("Enter", "M", "B", "Escape", "H", "Down", "Enter", "K", "Enter", "Tab", "Enter", "K", "Escape", "Escape", "K", "P", "4", "Enter", "Space", "Escape", "Space")
	if gs.companyPage != supperPage {
		t.Fatal("skipped ambition")
	}
	touch(t, gs, "Invite them")
	keys("K", "Enter", "T", "Right", "Enter", "Escape", "Escape")
	sail()
	keys("Enter")
	open()
	tap("Homecoming (Space)")
	touch(t, gs, "For "+firstName(gs.company.Officers[1].Name))
	touch(t, gs, "For the town")
	if gs.companyPage != homecomingPage || gs.company.Officers[1].Homecoming != noHomecoming || !strings.Contains(gs.homecomingReason(&gs.company.Officers[1]), recruitedAt) {
		t.Fatal("expected a return to the town of recruitment")
	}
	keys("K")
	reload(gs.snapshot())
	gs.addWaypoint(home)
	sail()
	before := gs.snapshot()
	flag := gs.adjacentDockTown().GetFlag()
	open("Space", "Escape", "Space")
	tap("For the town")
	keys("K")
	reload(gs.snapshot())
	h := &gs.company.Officers[1]
	if h.Homecoming != publicLegacy || h.XP != 2 || gs.standing(flag).Score != 1 || !strings.Contains(gs.bondEntries(h)[1].subtext, "quay") {
		t.Fatal("lost public ending")
	}
	reload(before)
	gs.changeStanding(flag, 100)
	open("Space")
	touch(t, gs, "For the town")
	if gs.companyPage != homecomingPage {
		t.Fatal("spent choice at maximum standing")
	}
	tap("For " + firstName(gs.company.Officers[1].Name))
	keys("K")
	reload(gs.snapshot())
	open("Space", "2")
	h = &gs.company.Officers[1]
	if h.Homecoming != personalLegacy || h.XP != 3 || gs.standing(flag).Score != 100 || !strings.Contains(gs.bondEntries(h)[1].subtext, "diver") {
		t.Fatal("lost or repeated personal ending")
	}
	for _, choice := range []homecomingChoice{personalLegacy, publicLegacy + 1} {
		before.Company.Officers[1].Homecoming = choice
		if before.Company.valid() {
			t.Fatal("invalid homecoming accepted")
		}
	}
}
