package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestCaptainCareerAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.settings.Begun = true
	ViewType = world.ViewTypeTitle
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	keys("Enter")
	for range backgrounds {
		if gs.creator.profile.Background == "Naval officer" {
			break
		}
		keys("B")
	}
	keys("Enter", "Enter", "M", "B", "Up", "B", "Escape", "H", "K", "Enter", "Tab", "Enter", "K", "Escape", "Escape")
	for i := 1; i <= 3; i++ {
		keys("Enter", "J", "Escape", "N", "R")
		for range 1000 {
			if !gs.course.Active {
				break
			}
			gs.processTick()
		}
		keys("Enter", "Escape")
		if gs.careerProgress() != i {
			t.Fatalf("delivery %d: %s", i, gs.nextAim())
		}
		save := gs.snapshot()
		// Existing voyages may have the old narrative ambition.
		save.Company.Profile.Ambition = "Command a fleet under my own flag."
		loaded, err := save.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = loaded
		ViewType = world.ViewTypeMainMap
		keys("Space")
		if gs.careerProgress() != i {
			t.Fatal("lost service on reload")
		}
	}
	keys("Enter", "Escape", "V")
	if row := gs.fameCard(); !strings.Contains(row.subtext, "carried three sealed letters") || gs.renown() < 10 {
		t.Fatal(row.text, row.subtext)
	}
	gs.voyageScreen()
	gs.captainScreen()
	earned := 0
	for _, e := range gs.history {
		if strings.HasPrefix(string(e.Event), "You carried three sealed letters safely") {
			earned++
		}
	}
	if earned != 1 {
		t.Fatalf("told the first deed %d times", earned)
	}
}

func TestCareerProgressCountsDistinctAchievements(t *testing.T) {
	sales := []logEntry{
		{Event: soldCargo, PortID: "a", Quantity: 2},
		{Event: soldCargo, PortID: "a", Quantity: 1},
		{Event: soldCargo, PortID: "b", Quantity: 3},
		{Event: smuggledCargo, PortID: "c", Quantity: 2 * contrabandLot},
	}
	gs := &GameState{wrecks: []wreck{{recovered: true, light: &lighthouse{visited: true}}, {recovered: true, light: &lighthouse{}}}}
	for _, e := range sales {
		gs.progress.trade(e)
	}
	for _, tc := range []struct {
		background string
		want       int
	}{
		{"Merchant", 2}, {"Smuggler", 2}, {"Explorer", 1}, {"Shipwreck survivor", 2},
	} {
		gs.company.Profile.Background = tc.background
		if got := gs.careerProgress(); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.background, got, tc.want)
		}
	}
}
