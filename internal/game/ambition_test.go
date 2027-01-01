package game

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestAmbitionCreditsOnlyTheDiverYouHelped(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := oldSea(42)
	berthByDiver(t, gs)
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
		keys("Enter", "T", "Right", "Enter", "Escape", "Escape", "N")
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
	keys("Enter", "M", "B", "Escape", "H", "Down", "Enter", "K", "Enter", "Tab", "Enter", "K", "Escape", "Escape")
	wreckRun()
	h := *gs.company.hero(1)
	if gs.company.hero(0).AmbitionDone || !h.AmbitionDone || gs.company.regard(&h) != 30 || h.XP != 2 || gs.fulfill(gs.company.hero(1), findWreck) {
		t.Fatal("expected one reward, for the diver the captain helped")
	}
	keys("K", "P", "4", "K")
	h.Post = firstMate
	reload(gs.snapshot())
	if *gs.company.hero(1) != h {
		t.Fatal("reassignment or reload erased ambition")
	}
	broken := gs.snapshot()
	broken.Company.Officers[1].FavorDone = false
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
		h := &gs.company.Officers[0]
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
	gs.company.Officers = []officer{gs.company.Officers[0], {Background: "Deckhand", Post: firstMate, FavorDone: true, XP: 2}}
	mentor := gs.company.hero(1)
	for range teachingDistance - 1 {
		gs.mentorWatch()
	}
	mentor.Post = ""
	gs.mentorWatch()
	if mentor.AmbitionDone || mentor.Taught != teachingDistance-1 {
		t.Fatal("credited off-duty mentor")
	}
	mentor.Post = firstMate
	gs.mentorWatch()
	gs.mentorWatch()
	if !mentor.validAmbition() || !mentor.AmbitionDone || mentor.XP != 3 {
		t.Fatal("lost mentoring progress")
	}
	gs.company.Officers[0].Background = "Former smuggler"
	gs.company.Officers[0].AmbitionDone = false
	gs.company.Officers[0].Post = quartermaster
	gs.job = gs.newLetter(gs.dockTown.GetID(), 50, navigator)
	gs.job.accepted = true
	gs.updateCourier()
	if gs.company.Officers[0].AmbitionDone {
		t.Fatal("earned a share on a navigator's letter")
	}
	gs.job = gs.newLetter(gs.dockTown.GetID(), 50, quartermaster)
	gs.job.accepted = true
	gs.company.Officers[0].Post = navigator
	gs.updateCourier()
	if !gs.company.Officers[0].AmbitionDone {
		t.Fatal("missing share credit")
	}
	gs.company.Officers[0].Background = "Reef pilot"
	gs.company.Officers[0].AmbitionDone = false
	gs.wrecks[0].light = &lighthouse{pos: gs.dockTown.GetPos(), name: "Test Light"}
	gs.sightLights()
	if !gs.company.Officers[0].AmbitionDone {
		t.Fatal("missing survey credit")
	}
}

// Keep two other local identities free for the succession story.
func berthByDiver(t testing.TB, gs *GameState) {
	t.Helper()
	occupied := gs.buildOccupancy()
	ports := gs.towns.GetTowns()
	findPort(t, gs, "a pearl diver and rum for a toast", func(p *town.Town) bool {
		for i := 2; i < len(ports); i++ {
			if &ports[i] != p || gs.recruits[i].goal() != findWreck || p.Market().Stock(economy.GoodRum) < 1 {
				continue
			}
			for _, tile := range p.GetPositions() {
				for _, pos := range gs.world.GetAdjacentCoords(tile) {
					if gs.world.InOcean(pos) && !occupied.IsOccupied(pos, gs.player.GetID()) {
						gs.player.SetPos(pos)
						return true
					}
				}
			}
		}
		return false
	})
}
