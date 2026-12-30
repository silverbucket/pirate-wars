package game

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestCommissionCoversOnlyOneRivalDemand(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	berthAtFlag(t, gs, "English")
	stageTrader(t, gs, 14)
	keys := func(names ...string) {
		for _, key := range names {
			gs.handleKeyPress(key)
		}
	}
	keys("Enter", "F")
	touch(t, gs, "Accept")
	if gs.commission != "" {
		t.Fatal("neutral captain received a letter of marque")
	}
	gs.changeStanding("English", 20)
	gs.refreshActionBar()
	touch(t, gs, "Accept")
	gs.takeCommission()
	keys("Escape", "Escape")
	if gs.commission != "English" || gs.standing("English").Score != 20 {
		t.Fatal("letter should be free at +20")
	}
	save := gs.snapshot()
	restore := func(s voyageSave) {
		t.Helper()
		g, err := s.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = g
		ViewType = world.ViewTypeMainMap
		keys("Space")
		stageTrader(t, gs, 11)
	}
	restore(save)
	keys("H", "Down", "Enter", "Down", "Enter", "Down", "Enter")
	if gs.commission != "" || gs.notoriety != 0 || gs.standing("French").Score != -10 || gs.mail.Reports[0].Authority != "English" || gs.hold.Cargo.Amount(economy.GoodCloth) != 5 {
		t.Fatal("licensed prize did not consume the commission and cost rival standing")
	}
	keys("Escape")
	stageTrader(t, gs, 14)
	keys("H", "Down", "Enter")
	if gs.notoriety != 0 || gs.mail.Reports[len(gs.mail.Reports)-1].Authority != "" {
		t.Fatal("commission covered a second demand")
	}
	save.Commission = "Dutch"
	save.Papers.Enemy = "Spanish"
	restore(save)
	keys("H", "Down", "Enter")
	if gs.commission != "Dutch" || gs.notoriety != 0 || gs.mail.Reports[len(gs.mail.Reports)-1].Authority != "" {
		t.Fatal("unrelated demand spent a commission")
	}
	save.Commission = "French"
	save.Papers.Enemy = "English"
	restore(save)
	keys("H", "Down", "Enter")
	if gs.commission != "" || gs.notoriety != 0 || gs.mail.Reports[len(gs.mail.Reports)-1].Authority != "" {
		t.Fatal("demand against issuer did not revoke commission")
	}
	save.Commission = "Unknown"
	if _, err := save.restore(gs.logger); err == nil {
		t.Fatal("accepted unknown issuer")
	}
}
