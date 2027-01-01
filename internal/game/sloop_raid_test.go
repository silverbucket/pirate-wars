package game

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"
)

func TestSloopRaid(t *testing.T) {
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
		keys("Space")
	}
	gs.hold.Gold = 120
	gs.company.Hands = 8
	gs.stores.Food = 8
	keys("Enter", "H", "Down", "Enter")
	setTrust(&gs.company, &gs.company.Officers[1], 3)
	keys("Escape", "M", "Right", "Right", "Right", "Right", "B", "Escape", "Escape", "K", "P", "1", "K", "Enter", "S", "L", "N", "N", "B", "O")
	keys("Left") // Longest passage from the home port.
	keys("A", "D")
	if gs.fleet.Destination != "" {
		t.Fatal("unlicensed dispatch")
	}
	gs.issueLetter("French")
	keys("Space", "Space", "D", "Escape", "Escape")
	if gs.fleet.Mission != raidMission || gs.hold.Cargo.Total() != 5 || gs.fleet.Units != 0 {
		t.Fatal("raid loaded trade cargo")
	}
	// Meet a merchant whose watch can resist only the hired hands.
	for range 60 {
		gs.fleetTick()
	}
	if len(gs.fleet.Route) < 4 {
		t.Fatal("raid needs four more open-water steps")
	}
	target := gs.towns.GetByID(gs.fleet.Destination)
	stageShipment(t, gs, target, gs.fleet.Route[3], "English", economy.GoodRum, 13)
	gs.fleet.Progress = .999
	before := gs.snapshot()
	if before.Fleet.RaidShip != "" || before.Commission != "French" {
		t.Fatal("early demand")
	}
	gs.processTick()
	after := gs.snapshot()
	ship := gs.npcs.GetByID(after.Fleet.RaidShip)
	if ship == nil || ship.GetFlag() != "English" || ship.Response() != npc.Claimed || ship.TraderAmount() != 8 || after.Fleet.Units != 5 || after.Fleet.Good != economy.GoodRum || gs.commission != "" || gs.notoriety != 0 || gs.standing("English").Score != 0 {
		t.Fatal("expected a single licensed demand on the first English shipment")
	}
	if len(after.Mail.Reports) != 1 || after.Mail.Reports[0].Authority != "French" || after.Mail.Reports[0].At != gs.fleet.Position || after.Mail.Reports[0].Victim != ship.GetID() {
		t.Fatal("missing testimony from commissioned raid")
	}
	fightAway(t, after, ship.GetID(), true).raidReport(0)
	reload(after)
	// Hold other traffic and prices still during the sale.
	market := *gs.towns.GetByID(gs.fleet.Destination).Market()
	expected := 0
	for range after.Fleet.Units {
		expected += market.SellPrice(after.Fleet.Good, gs.economyCfg)
		market.SetStock(after.Fleet.Good, market.Stock(after.Fleet.Good)+1, gs.economyCfg)
	}
	for range 2400 {
		if gs.fleet.Delivered {
			break
		}
		gs.fleetTick()
	}
	if !gs.fleet.Delivered || gs.fleet.Proceeds != expected || gs.company.Away.XP != 1 || gs.hold.Gold != after.Gold+gs.fleet.Proceeds {
		t.Fatal("missing prize proceeds", gs.fleet.Proceeds, gs.company.Away.XP, gs.hold.Gold)
	}
	reload(gs.snapshot())
	gs.processTick()
	if gs.hold.Gold != after.Gold+gs.fleet.Proceeds || gs.company.Away.XP != 1 {
		t.Fatal("repeated settlement")
	}
	reload(after)
	keys("Enter", "S", "L", "C", "Escape", "Escape")
	for range 2400 {
		if gs.fleet.waiting() {
			break
		}
		gs.processTick()
	}
	keys("Enter", "S", "L", "R", "R")
	if gs.hold.Cargo.Amount(economy.GoodRum) != 10 || gs.fleet.Destination != "" {
		t.Fatal("recalled prize must unload once")
	}
	if r := gs.papers.Receipts; len(r) != 1 || r[0].Told {
		t.Fatal("an ordinary raid should earn renown", r)
	}
	reload(before)
	gs.skipper(gs.npcs.GetByID(after.Fleet.RaidShip)).Released = gs.clock.CurrentTick() + 1
	gs.processTick()
	if r := gs.papers.Receipts; len(r) != 1 || !r[0].Told {
		t.Fatal("raiding a ship you just let go should earn none", r)
	}
	reload(before)
	gs.company.SloopHands = 0
	gs.processTick()
	if gs.fleet.RaidShip == "" || gs.fleet.Units != 0 || gs.commission != "" || gs.npcs.GetByID(gs.fleet.RaidShip).Response() != npc.Refused {
		t.Fatal("refusal must consume the letter")
	}
	reload(gs.snapshot())
	gs.issueLetter("French")
	gs.raidMerchant()
	if gs.commission == "" {
		t.Fatal("repeated demand")
	}
	reload(before)
	gs.spendCommission()
	gs.issueLetter("French")
	reload(gs.snapshot())
	gs.processTick()
	if gs.fleet.RaidShip != "" || gs.commission == "" {
		t.Fatal("replacement letter reactivated a cancelled raid")
	}
	reload(before)
	protected := gs.npcs.GetByID(after.Fleet.RaidShip)
	protected.AnswerDemand(20)
	protected.GrantPassage(gs.company.Command.ID)
	gs.processTick()
	if gs.fleet.RaidShip != "" || gs.commission == "" {
		t.Fatal("broke safe passage")
	}
	reload(before)
	gs.diplomacy.Channel.Proof = true
	advanceTreaties(gs, 12)
	reload(gs.snapshot())
	gs.processTick()
	if gs.fleet.RaidShip != "" || gs.commission == "" {
		t.Fatal("ignored truce")
	}
	advanceTreaties(gs, gs.diplomacy.Channel.Next)
	reload(gs.snapshot())
	gs.raidMerchant()
	if gs.fleet.RaidShip != after.Fleet.RaidShip || gs.commission != "" {
		t.Fatal("the same dispatch failed to resume under its original letter")
	}
	for _, id := range []string{"", "missing"} {
		invalid := after
		invalid.Fleet.RaidShip = id
		if _, err := invalid.restore(gs.logger); err == nil {
			t.Fatal("accepted prize without a valid target")
		}
	}
}
