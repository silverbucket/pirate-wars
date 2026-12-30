package game

import (
	"testing"

	"go.uber.org/zap"
	"pirate-wars/internal/world"
)

func letterCrossing(t *testing.T) *GameState {
	t.Helper()
	old := ViewType
	t.Cleanup(func() { ViewType = old })
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	berthAtFlag(t, gs, "English")
	stageTrader(t, gs, 6).AppointCaptain("Ada Reed")
	gs.company.Hands = 14
	gs.changeStanding("English", 24)
	gs.changeStanding("French", -30)
	return gs
}

func TestPrizeProofOutlivesShip(t *testing.T) {
	gs := letterCrossing(t)
	press(gs, "Enter", "F")
	touch(t, gs, "Take bounty")
	touch(t, gs, "Accept")
	press(gs, "Escape", "Escape", "H", "Down", "Enter")
	if gs.commission != "" || gs.papers.Serial != 1 || gs.standing("French").Score != -40 || len(gs.papers.Receipts) != 1 || gs.papers.Receipts[0].Taken {
		t.Fatal(gs.papers)
	}
	press(gs, "Down", "Enter", "Escape")
	if !gs.bounty.Won || !gs.papers.Receipts[0].Taken {
		t.Fatal("no prize")
	}
	gs.loseTrader(gs.npcs.GetByID(gs.bounty.Ship))
	s := gs.snapshot()
	next, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	ViewType = world.ViewTypeMainMap
	press(next, "Enter", "Escape", "Enter")
	if next.standing("English").Score != 34 || next.hold.Gold != s.Gold+10 || len(next.papers.Receipts) != 0 || next.patents[factionIndex("English")].Service != 1 {
		t.Fatal(next.papers, next.hold.Gold, next.standing("English"))
	}
	s.Papers.Receipts = append(s.Papers.Receipts, s.Papers.Receipts[0])
	if _, err = s.restore(gs.logger); err == nil {
		t.Fatal("duplicate proof accepted")
	}
}

func TestReturnAndReleasePapers(t *testing.T) {
	gs := letterCrossing(t)
	press(gs, "Enter", "F")
	touch(t, gs, "Accept")
	touch(t, gs, "Return")
	touch(t, gs, "Accept")
	if gs.papers.Serial != 2 || gs.standing("French").Score != -50 || !gs.licensed("French") || gs.licensed("Dutch") {
		t.Fatal(gs.papers)
	}
	s := gs.snapshot()
	s.Papers.Enemy = "Dutch"
	if _, err := s.restore(gs.logger); err == nil {
		t.Fatal("wrong front")
	}
	press(gs, "Escape", "Escape", "H", "Down", "Enter", "Up", "Up", "Enter", "Escape", "Enter")
	if len(gs.papers.Receipts) != 0 || gs.standing("English").Score != 24 {
		t.Fatal("credited a release")
	}
}

func TestIssuerAttackedAfterRefusal(t *testing.T) {
	gs := letterCrossing(t)
	gs.company.Hands = 8
	press(gs, "H", "Down", "Enter", "Escape")
	gs.issueLetter("French")
	press(gs, "H", "Down", "Enter")
	if !gs.fighting() || gs.commission != "" || len(gs.papers.Receipts) != 0 {
		t.Fatal("attack retained issuer protection")
	}
}

func TestRegistrationWarnsAboutUninformedPort(t *testing.T) {
	gs := letterCrossing(t)
	for _, p := range gs.towns.GetTowns() {
		if p.GetFlag() == "French" {
			gs.decideStanding("French", -20, p.GetID())
			if !gs.registrationCloses("French") {
				t.Fatal("missed a remaining open port")
			}
			gs.changeStanding("French", -10)
			if gs.registrationCloses("French") {
				t.Fatal("warned twice")
			}
			return
		}
	}
	t.Fatal("missing French port")
}

func TestEarlierCommissionGetsSerialWithoutNewPenalty(t *testing.T) {
	gs := letterCrossing(t)
	s := gs.snapshot()
	s.Commission = "English"
	s.migrateLetters()
	next, err := s.restore(gs.logger)
	if err != nil || !next.licensed("French") || next.papers.Serial != 1 || next.standing("French").Score != -30 {
		t.Fatal("old letter failed", err)
	}
	s = gs.snapshot()
	s.Commission = "Pirate"
	s.migrateLetters()
	next, err = s.restore(gs.logger)
	if err != nil || next.commission != "" {
		t.Fatal("league letter stayed active", err)
	}
}
