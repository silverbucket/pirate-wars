package game

import (
	"path/filepath"
	"testing"

	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestRetireAndStartAnotherCareer(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	start := gs.player.GetPos()
	keys("Enter", "M", "B", "Escape", "Escape")
	purse := gs.hold.Gold
	path := filepath.Join(t.TempDir(), "voyage.sav")
	if err := gs.saveVoyage(path); err != nil {
		t.Fatal(err)
	}
	keys("V", "C", "N", "S")
	if gs.ending != sailingCareer || ViewType != world.ViewTypeCareer || gs.hold.Gold != purse {
		t.Fatal("preview replaced an active career")
	}
	keys("Escape", "Escape", "Enter", "T", "Right", "Enter", "Escape", "Escape", "N")
	for range 20 {
		gs.processTick()
	}
	keys("V", "C", "Y")
	if gs.ending != sailingCareer || gs.retirementReason() == "" {
		t.Fatal("retired away from port")
	}
	if err := gs.loadVoyage(path); err != nil {
		t.Fatal(err)
	}
	ViewType = world.ViewTypeMainMap
	keys("V", "C", "Y")
	gs.sceneAge = gs.currentScenePage().revealed()
	keys("Up", "Up", "Enter")
	gs.sceneAge = gs.currentScenePage().revealed()
	keys("Down", "Enter", "Y", "G", "Escape", "Escape")
	gs.processTick()
	if gs.ending != retiredCareer || ViewType != world.ViewTypeCareer || len(gs.history) != 2 || gs.history[1].PortID == "" || gs.clock.CurrentTick() != 0 {
		t.Fatal("retirement did not close the career once")
	}
	keys("S")
	if ViewType != world.ViewTypeCreator || gs.seed != 42 || gs.player.GetPos() != start || len(gs.history) != 0 || gs.hold.Gold != gs.economyCfg.StartingGold || gs.ending != sailingCareer {
		t.Fatal("replay did not reset the career")
	}
	keys("B", "Enter")
	if err := gs.loadVoyage(path); err != nil || gs.hold.Gold != purse || len(gs.history) != 1 {
		t.Fatal("manual save unavailable after retirement")
	}
	gs.flagship.H = 0
	gs.checkLoss()
	keys("C", "Y", "G", "Escape", "Escape")
	if ViewType != world.ViewTypeLoss || gs.ending != lostCareer {
		t.Fatal("loss summary bypassed defeat")
	}
	keys("C", "N")
	if ViewType != world.ViewTypeCreator || gs.ending != sailingCareer || gs.flagship.H != 100 {
		t.Fatal("new career retained loss")
	}
}
