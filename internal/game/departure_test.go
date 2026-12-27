package game

import (
	"path/filepath"
	"reflect"
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/world"
)

func TestAlternateStarts(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.settings.Begun = true
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	ViewType = world.ViewTypeTitle
	original := gs.snapshot()
	keys("Enter", "S", "4")
	if !gs.creator.choosingStart || gs.creator.departure != standardStart {
		t.Fatal("locked start bypassed")
	}
	keys("2", "Escape")
	if !reflect.DeepEqual(original, gs.snapshot()) {
		t.Fatal("preview changed voyage")
	}
	for _, tc := range []struct {
		key                string
		hands, gold, meals int
	}{
		{"2", 8, 46, 9}, {"3", 16, 34, 3},
	} {
		gs = newVoyage(gs.logger, 42)
		gs.settings.Begun = true
		ViewType = world.ViewTypeTitle
		keys("Enter", "S", tc.key, "Enter")
		got := gs.snapshot()
		if gs.company.Hands != tc.hands || gs.hold.Gold != tc.gold || gs.mealsLeft() != tc.meals {
			t.Fatal("wrong departure budget")
		}
		if !reflect.DeepEqual(original.Markets, got.Markets) || !reflect.DeepEqual(original.Traders, got.Traders) || got.Wind != original.Wind || got.Player != original.Player || original.Company.Profile != got.Company.Profile {
			t.Fatal("start changed world or captain")
		}
	}
}

func TestEarnedChallengeSurvivesOlderSaveAndRestart(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	dir := t.TempDir()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.unlocks = readUnlocks(dir)
	path := filepath.Join(dir, "before.sav")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	gs.company.Profile.setBackground(0)
	gs.company.Deliveries = 3
	gs.recognizeAmbition(2)
	if err := gs.loadVoyage(path); err != nil || !gs.unlocks.hardship {
		t.Fatal("older save removed unlock")
	}
	gs = newVoyage(gs.logger, 42)
	gs.settings.Begun = true
	gs.unlocks = readUnlocks(dir)
	ViewType = world.ViewTypeTitle
	for _, key := range []string{"Enter", "S", "4", "Enter"} {
		gs.handleKeyPress(key)
	}
	if ViewType != world.ViewTypeMainMap || gs.hold.Gold != 0 || gs.flagship.H != 60 || gs.company.Hands != 6 || gs.mealsLeft() != 2 {
		t.Fatal("wrong challenge resources after restart")
	}
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	if err := gs.loadVoyage(path); err != nil || gs.hold.Gold != 0 || gs.flagship.H != 60 || gs.mealsLeft() != 2 || !gs.unlocks.hardship {
		t.Fatal("challenge reset on reload")
	}
}
