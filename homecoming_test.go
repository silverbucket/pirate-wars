package main

import (
	"strings"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/cmd/world"
)

func TestHomecoming(t *testing.T) {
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
	home := gs.player.GetPos()
	keys("Enter", "M", "B", "Escape", "H", "R", "C", "F", "Escape", "Escape", "K", "Right", "Z", "4")
	if gs.companyPage != bondsPage {
		t.Fatal("skipped ambition")
	}
	keys("Escape", "Q", "Escape", "Enter", "T", "W", "Escape", "Escape")
	sail()
	keys("Enter", "K", "Z")
	tap("Homecoming (4)")
	keys("1", "2")
	if gs.companyPage != homecomingPage || gs.company.Officer.Homecoming != noHomecoming || !strings.Contains(gs.homecomingReason(&gs.company.Officer), "Moon Key") {
		t.Fatal("expected a return to the town of recruitment")
	}
	keys("K")
	reload(gs.snapshot())
	gs.addWaypoint(home)
	sail()
	before := gs.snapshot()
	flag := gs.adjacentDockTown().GetFlag()
	keys("K", "Z", "4", "Escape", "4")
	tap("Town (2)")
	keys("K")
	reload(gs.snapshot())
	h := &gs.company.Officer
	if h.Homecoming != publicLegacy || h.XP != 2 || gs.standing(flag).Score != 1 || !strings.Contains(gs.bondEntries(h)[1].subtext, "quay") {
		t.Fatal("lost public ending")
	}
	reload(before)
	gs.changeStanding(flag, 3)
	keys("K", "Z", "4", "2")
	if gs.companyPage != homecomingPage {
		t.Fatal("spent choice at maximum standing")
	}
	keys("1", "K")
	reload(gs.snapshot())
	keys("K", "Z", "4", "2")
	h = &gs.company.Officer
	if h.Homecoming != personalLegacy || h.XP != 3 || gs.standing(flag).Score != 3 || !strings.Contains(gs.bondEntries(h)[1].subtext, "diver") {
		t.Fatal("lost or repeated personal ending")
	}
	for _, choice := range []homecomingChoice{personalLegacy, publicLegacy + 1} {
		before.Company.Officer.Homecoming = choice
		if before.Company.valid() {
			t.Fatal("invalid homecoming accepted")
		}
	}
}
