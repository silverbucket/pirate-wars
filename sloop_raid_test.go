package main

import (
	"go.uber.org/zap"
	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/world"
	"testing"
)

func TestSloopRaid(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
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
	gs.player.SetPos(common.Coordinates{X: 192, Y: 157})
	gs.hold.Gold = 120
	gs.company.Hands = 8
	gs.stores.Food = 8
	keys("Enter", "H", "R")
	gs.company.Officers[1].PayTrust = 3
	keys("Escape", "M", "2", "B", "Escape", "Escape", "K", "P", "1", "K", "Enter", "S", "L", "B")
	for range gs.order.ports {
		if gs.order.ports[gs.order.index].Port.GetName() == "Port Indigo" {
			break
		}
		keys("Left")
	}
	keys("A", "D")
	if gs.fleet.Destination != "" {
		t.Fatal("unlicensed dispatch")
	}
	gs.commission = "French"
	keys("Space", "Space", "D", "Escape", "Escape")
	if gs.fleet.Mission != raidMission || gs.hold.Cargo.Total() != 5 || gs.fleet.Units != 0 {
		t.Fatal("raid loaded trade cargo")
	}
	for range 799 {
		gs.processTick()
	}
	before := gs.snapshot()
	if before.Fleet.RaidShip != "" || before.Commission != "French" {
		t.Fatal("early demand")
	}
	gs.processTick()
	after := gs.snapshot()
	ship := gs.npcs.GetByID(after.Fleet.RaidShip)
	if ship == nil || ship.GetFlag() != "English" || ship.Response() != npc.Claimed || ship.TraderAmount() != 8 || after.Fleet.Units != 5 || after.Fleet.Good != economy.GoodRum || gs.commission != "" || gs.notoriety != 0 || gs.standing("English").Score != -1 {
		t.Fatal("expected a single licensed demand on the first English shipment")
	}
	reload(after)
	for range 2400 {
		if gs.fleet.Delivered {
			break
		}
		gs.processTick()
	}
	if !gs.fleet.Delivered || gs.fleet.Proceeds != 20 || gs.company.Away.XP != 1 || gs.hold.Gold != 69 {
		t.Fatal("missing prize proceeds", gs.fleet.Proceeds, gs.company.Away.XP, gs.hold.Gold)
	}
	reload(gs.snapshot())
	gs.processTick()
	if gs.hold.Gold != 69 || gs.company.Away.XP != 1 {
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
	reload(before)
	gs.company.SloopHands = 0
	gs.processTick()
	if gs.fleet.RaidShip == "" || gs.fleet.Units != 0 || gs.commission != "" || gs.npcs.GetByID(gs.fleet.RaidShip).Response() != npc.Refused {
		t.Fatal("refusal must consume the letter")
	}
	reload(gs.snapshot())
	gs.commission = "French"
	gs.raidMerchant()
	if gs.commission == "" {
		t.Fatal("repeated demand")
	}
	reload(before)
	gs.spendCommission()
	gs.commission = "French"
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
	gs.clock = economy.ClockAt(gs.clock.TicksPerDay(), 4*gs.clock.TicksPerDay())
	gs.processTick()
	if gs.fleet.RaidShip != "" || gs.commission == "" {
		t.Fatal("ignored truce")
	}
	for _, id := range []string{"", "missing"} {
		invalid := after
		invalid.Fleet.RaidShip = id
		if _, err := invalid.restore(gs.logger); err == nil {
			t.Fatal("accepted prize without a valid target")
		}
	}
}
