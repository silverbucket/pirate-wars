package main

import (
	"testing"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestAmbitionCreditsOnlyTheLeadingDiver(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	reload := func(s voyageSave) {
		t.Helper()
		g, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = g
		ViewType = world.ViewTypeMainMap
		keys("Space")
	}
	wreckRun := func() {
		t.Helper()
		keys("Enter", "T", "W", "Escape", "Escape", "N")
		for range 500 {
			if !gs.course.Active {
				break
			}
			gs.processTick()
		}
		if gs.nearbyWreck() == nil {
			t.Fatal("failed to reach wreck")
		}
		keys("Enter")
	}
	keys("Enter", "M", "B", "Escape", "H", "R", "C", "F", "Escape", "Escape")
	before := gs.snapshot()
	wreckRun()
	if gs.company.Officer.AmbitionDone || gs.company.hero(1).AmbitionDone {
		t.Fatal("wrong hero credited")
	}
	reload(before)
	keys("K", "Right", "Q", "Escape")
	wreckRun()
	h := gs.company.Officer
	if !h.AmbitionDone || h.trust(0) != 3 || h.XP != 2 || gs.fulfill(&gs.company.Officer, findWreck) {
		t.Fatal("expected one reward for the leading diver")
	}
	keys("K", "Right", "N", "Escape")
	reload(gs.snapshot())
	if *gs.company.hero(1) != h {
		t.Fatal("reassignment or reload erased ambition")
	}
	broken := gs.snapshot()
	broken.Company.Companions[0].FavorDone = false
	if _, err := broken.restore(gs.logger); err == nil {
		t.Fatal("accepted ambition without favor")
	}
}

func TestAmbitionTasks(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.handleKeyPress("Enter")
	for _, tc := range []struct {
		background string
		good       economy.Good
	}{{"Sailmaker", economy.GoodCloth}, {"Packet runner", economy.GoodRum}} {
		h := &gs.company.Officer
		h.Background, h.FavorDone, h.AmbitionDone = tc.background, true, false
		gs.hold.Cargo.Add(tc.good, 4)
		gs.merchantQty = 1
		gs.sellGoodAtDock(tc.good)
		if h.AmbitionDone {
			t.Fatal("small sale completed ambition")
		}
		gs.merchantQty = 5
		gs.sellGoodAtDock(tc.good)
		if !h.AmbitionDone {
			t.Fatal(tc.background)
		}
	}
	gs.company.Companions = []officer{{Background: "Deckhand", Station: firstMate, FavorDone: true, XP: 2}}
	mentor := gs.company.hero(1)
	for range teachingDistance - 1 {
		gs.mentorWatch()
	}
	mentor.Station = ""
	gs.mentorWatch()
	if mentor.AmbitionDone || mentor.Taught != teachingDistance-1 {
		t.Fatal("credited off-duty mentor")
	}
	mentor.Station = firstMate
	gs.mentorWatch()
	gs.mentorWatch()
	if !mentor.validAmbition() || !mentor.AmbitionDone || mentor.XP != 3 {
		t.Fatal("lost mentoring progress")
	}
	gs.company.Officer.Background = "Former smuggler"
	gs.company.Officer.AmbitionDone = false
	gs.company.Duty = quartermaster
	gs.job = gs.newLetter(gs.dockTown.GetID(), 50, navigator)
	gs.job.accepted = true
	gs.updateCourier()
	if gs.company.Officer.AmbitionDone {
		t.Fatal("earned a share on a navigator's letter")
	}
	gs.job = gs.newLetter(gs.dockTown.GetID(), 50, quartermaster)
	gs.job.accepted = true
	gs.company.Duty = navigator
	gs.updateCourier()
	if !gs.company.Officer.AmbitionDone {
		t.Fatal("missing share credit")
	}
	gs.company.Officer.Background = "Reef pilot"
	gs.company.Officer.AmbitionDone = false
	gs.wrecks[0].light = &lighthouse{pos: gs.dockTown.GetPos(), name: "Test Light"}
	gs.sightLights()
	if !gs.company.Officer.AmbitionDone {
		t.Fatal("missing survey credit")
	}
}
