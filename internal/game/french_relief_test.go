package game

import (
	"os"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
)

func sailmakersVoyage(t *testing.T, local bool) *GameState {
	t.Helper()
	gs := powderCrossing(t)
	gs.changeStanding("French", 40)
	gs.hold.Cargo.Add(economy.GoodCloth, 1)
	gs.history, gs.progress.Fame = nil, fame{}
	gs.clock = economy.ClockAt(9 * economy.TicksPerMonth)
	goal := gs.reliefPort()
	layAlongside(gs, goal)
	stageFreight(t, gs, economy.GoodCloth, 2).AppointCaptain("Rose Vale")
	from := findPort(t, gs, "a second French port", func(p *town.Town) bool { return p.GetFlag() == "French" && p != goal })
	report := npc.Sighting(goal, "Rose Vale", gs.clock.CurrentTick()-5*economy.TicksPerDay)
	report.Stock[economy.GoodCloth] = 0
	gs.news.Tell(from.GetID(), report)
	if !local {
		layAlongside(gs, from)
	}
	s := gs.snapshot()
	s.Traders[0].Origin = from.GetID()
	gs, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	return gs
}

func TestFrenchRelief(t *testing.T) {
	gs := sailmakersVoyage(t, true)
	if dir := os.Getenv("SAILS_DIR"); dir != "" {
		if err := gs.saveVoyage(dir + "/cf-3-sails.sav"); err != nil {
			t.Fatal(err)
		}
	}
	press(gs, "Enter", "F")
	checkAudienceFit(t, gs)
	m, g := gs.dockTown.Market(), economy.GoodCloth
	stock, gold := m.Stock(g), gs.hold.Gold
	_, cost, _ := gs.quoteBuy(m, g, 2)
	buy := touch(t, gs, buySails)
	checkAudienceFit(t, gs)
	if gs.missingCloth() != 0 || gs.hold.Gold != gold-cost || m.Stock(g) != stock-2 || gs.diplomacy.Channel.Relief || buy.rect.Overlaps(gs.buttons[0].rect) {
		t.Fatal("a quoted purchase must not give cloth away or leave the gift under a second click")
	}
	press(gs, "L", "Escape")
	touch(t, gs, reliefReply)
	if gs.hold.Cargo.Amount(g) != 0 || !gs.diplomacy.Channel.Relief || gs.audience&giftShown == 0 {
		t.Fatal("missing gift or outcome")
	}
	checkAudienceFit(t, gs)
	touch(t, gs, "Other business")
	if gs.audience&giftShown != 0 {
		t.Fatal("other business must leave the receipt")
	}
	press(gs, "Escape", "Escape")
	reloadBlockade(t, gs)
	press(gs, "Enter", "F")
	if gs.sailmakersVisit() || gs.audienceSpeech().title != "A new sail" {
		t.Fatal("the office forgot the sail on return")
	}
}

func TestFrenchReliefReports(t *testing.T) {
	gs := sailmakersVoyage(t, false)
	if dir := os.Getenv("SAILS_DIR"); dir != "" {
		if err := gs.saveVoyage(dir + "/cf-3-relief.sav"); err != nil {
			t.Fatal(err)
		}
	}
	press(gs, "Enter", "F")
	checkAudienceFit(t, gs)
	stock, loads := gs.sailmakersReport()
	if !strings.Contains(stock, "no cloth") || !strings.Contains(stock, "November") || !strings.Contains(loads, "Rose Vale") || !strings.Contains(loads, "2 bales") || gs.reliefPort().Market().Stock(economy.GoodCloth) == 0 {
		t.Fatal("expected dated stock and separate cargo", stock, loads)
	}
	touch(t, gs, markSails)
	if gs.markedPort() != gs.reliefPort() || gs.dockTown == nil || gs.missingCloth() != 2 {
		t.Fatal("marking must not buy cloth or cast off")
	}
	for i := range gs.buyers {
		gs.buyers[i].word.Tick = 0
	}
	if a, _ := gs.sailmakersReport(); !strings.Contains(a, "no recent") {
		t.Fatal("relied on stale stock", a)
	}
	gs.changeStanding("French", -1)
	gs.decideStanding("French", 1, "another office")
	if gs.sailmakersVisit() {
		t.Fatal("the local collector does not yet know the captain is an ally")
	}
}

func TestFrenchReliefShortfall(t *testing.T) {
	gs := sailmakersVoyage(t, true)
	gs.hold.Cargo.SetStolen(economy.GoodCloth, 1)
	gs.hold.Gold = 0
	press(gs, "Enter", "F")
	if gs.missingCloth() != 3 || touch(t, gs, buySails).enabled || gs.hold.Cargo.Amount(economy.GoodCloth) != 1 {
		t.Fatal("stolen cloth cannot count, a partial order cannot spend money")
	}
	touch(t, gs, "Other business")
	checkAudienceFit(t, gs)
	if gs.sailmakersVisit() || touch(t, gs, reliefReply).enabled {
		t.Fatal("bypassed the terms at the ordinary office")
	}
}
