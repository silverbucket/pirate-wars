package game

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"
)

func TestMerchantRemembersRelease(t *testing.T) {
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
		keys("Space", "H")
	}
	gs.company.Hands = 16
	gs.stores.Food = 4
	home := berthAtFlag(t, gs, "English")
	n := stageFreight(t, gs, economy.GoodRum, 14)
	home.Market().SetStock(economy.GoodCloth, 38, gs.economyCfg)
	// Leave cloth as the only possible return freight.
	for _, g := range economy.AllGoods {
		if g != economy.GoodRum && g != economy.GoodCloth {
			home.Market().SetStock(g, 0, gs.economyCfg)
		}
	}
	gs.towns.GetByID(n.Passage().Origin).Market().SetStock(economy.GoodCloth, 0, gs.economyCfg)
	spreadNews(gs)
	keys("H", "Down", "Enter")
	ship := gs.hailedTrader()
	if ship == nil || ship.Response() != npc.Yielded || ship.TraderAmount() != 14 {
		t.Fatal("missing inbound rum")
	}
	id := ship.GetID()
	gs.bounty = bounty{Ship: id}
	touch(t, gs, "Release")
	keys("Escape")
	if gs.bounty != (bounty{}) || gs.notoriety != 0 || gs.hold.Cargo.Total() != 0 || ship.Response() != npc.SafePassage || ship.TraderAmount() != 14 {
		t.Fatal("release did not protect delivery or clear bounty")
	}
	reload(gs.snapshot())
	if gs.canClaim() || gs.canGrantPassage() {
		t.Fatal("released shipment still available after reload")
	}
	keys("Escape")
	port := gs.adjacentDockTown()
	stock := port.Market().Stock(economy.GoodRum)
	gs.economyCfg.TraderCargoMin, gs.economyCfg.TraderCargoMax = 7, 7
	gs.processTick()
	if port.Market().Stock(economy.GoodRum) != stock+14 {
		t.Fatal("merchant failed to deliver full shipment")
	}
	offer := gs.snapshot()
	reload(offer)
	ship = gs.hailedTrader()
	if ship == nil || ship.GetID() != id || ship.TraderGood() != economy.GoodCloth || ship.TraderAmount() != 7 || !gs.canGrantPassage() || ship.RemembersRelease(gs.company.Command.ID+1) {
		t.Fatal("offer lost or credited to a different captain", offer.Traders)
	}
	share := ship.TraderAmount() / 2
	gs.stores.Food = maxFood
	gs.refreshActionBar()
	touch(t, gs, "Agree")
	if ship.Response() != npc.NoDemand {
		t.Fatal("full locker consumed offer")
	}
	gs.stores.Food = 4
	gs.refreshActionBar()
	touch(t, gs, "Agree")
	keys("Escape")
	reload(gs.snapshot())
	if gs.canGrantPassage() || gs.canClaim() || gs.canDemand() {
		t.Fatal("safe passage offered again")
	}
	if gs.stores.Food != 5 || gs.notoriety != 10 || gs.hailedTrader().Response() != npc.SafePassage || gs.hailedTrader().RemembersRelease(gs.company.Command.ID) {
		t.Fatal("safe passage repeated or allowed another demand")
	}
	reload(offer)
	touch(t, gs, "Demand")
	touch(t, gs, "Take cargo")
	if gs.notoriety != 10 || gs.hold.Cargo.Amount(economy.GoodCloth) != share || gs.hailedTrader().RemembersRelease(gs.company.Command.ID) {
		t.Fatal("new demand should cancel the favor")
	}
	reload(offer)
	// This is a new shipment. A remembered favor alone keeps it off the
	// sloop's list until the merchant changes captains.
	gs.npcs = npc.TestNpcsWith(*gs.hailedTrader())
	gs.issueLetter("English")
	gs.fleet = tradeSloop{Mission: raidMission, RaidIssuer: gs.commission, RaidSerial: gs.papers.Serial, OrderedBy: gs.company.Command.ID, Position: gs.player.GetPos()}
	gs.raidMerchant()
	if gs.fleet.RaidShip != "" || gs.commission == "" || !gs.canGrantPassage() {
		t.Fatal("sloop took the new shipment from a captain who owed a favor")
	}
	gs.hailedTrader().AppointCaptain("Another captain")
	if gs.canGrantPassage() {
		t.Fatal("new captain inherited a favor")
	}
	gs.raidMerchant()
	if gs.fleet.RaidShip != id || gs.commission != "" || gs.fleet.Units != share {
		t.Fatal("new captain incorrectly protected from the sloop")
	}
	for i, p := range offer.Traders {
		if p.SparedBy == 0 {
			continue
		}
		offer.Traders[i].SparedBy = len(portraitStyles) + 1
		if _, err := offer.restore(gs.logger); err == nil {
			t.Fatal("unknown captain accepted")
		}
		offer.Traders[i] = p
		offer.Traders[i].Response = npc.Claimed
		if _, err := offer.restore(gs.logger); err == nil {
			t.Fatal("claimed cargo with an outstanding favor accepted")
		}
	}
}
