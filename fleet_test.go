package main

import (
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestIndependentTradingVoyage(t *testing.T) {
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
	gs.stores.Food = 8
	gs.company.Officer.XP = 1
	keys("Enter", "H", "R", "Escape", "M", "2", "B", "Escape", "Escape", "K", "A", "Right", "E", "K", "Enter", "S", "L", "B")
	if gs.dockTown.GetName() != "Coral Gate" || gs.fleet.Port != gs.dockTown.GetID() {
		t.Fatal("missing sloop")
	}
	for range gs.order.ports {
		if gs.order.ports[gs.order.index].Port.GetName() == "Port Indigo" {
			break
		}
		keys("Left")
	}
	gold := gs.hold.Gold
	speed := gs.watchSailing().HullSpeed
	keys("D")
	if gs.fleet.Destination != "" || gs.hold.Gold != gold {
		t.Fatal("untrusted officer sailed")
	}
	gs.company.helmsman().PayTrust = 3
	hero := *gs.company.helmsman()
	keys("D", "D", "R")
	if gs.fleet.Units != 5 || gs.fleet.Good != economy.GoodRum || gs.hold.Cargo.Total() != 0 || gs.hold.Gold != gold-passageCost || gs.towns.GetByID(gs.fleet.Destination).GetName() != "Port Indigo" {
		t.Fatal("incorrect dispatch")
	}
	if gs.company.Away != hero || gs.company.helmsman() != nil || gs.watchSailing().HullSpeed >= speed || gs.canHire(hero) {
		t.Fatal("command did not vacate the watch")
	}
	keys("Escape", "Escape", "K", "A", "E", "K", "Enter", "J", "Escape", "N", "R")
	for range 497 {
		gs.processTick()
	}
	if port := gs.adjacentDockTown(); port == nil || port.GetName() != "Old Lantern" || len(gs.fleet.Route) == 0 {
		t.Fatal("flagship and sloop should take separate routes")
	}
	mid := gs.snapshot()
	reload(mid)
	dest := gs.towns.GetByID(gs.fleet.Destination)
	for range 3000 {
		market := dest.Market()
		stock, balance := market.Stock(economy.GoodRum), gs.hold.Gold
		gs.processTick()
		if gs.fleet.Delivered {
			if market.Stock(economy.GoodRum) != stock+5 || gs.hold.Gold != balance+gs.fleet.Proceeds || gs.fleet.Proceeds <= 0 {
				t.Fatal("delivery did not settle with the destination market")
			}
			break
		}
	}
	if !gs.fleet.Delivered {
		t.Fatal("no delivery")
	}
	after := gs.snapshot()
	reload(after)
	gs.processTick()
	if gs.hold.Gold != after.Gold || gs.towns.GetByID(gs.fleet.Destination).Market().Stock(economy.GoodRum) != dest.Market().Stock(economy.GoodRum) {
		t.Fatal("duplicate settlement")
	}
	keys("Enter", "S", "L", "R", "Escape", "Escape")
	if gs.company.Away.Name == "" {
		t.Fatal("collected officer in wrong port")
	}
	gs.player.SetPos(gs.fleet.Position)
	keys("Enter", "S", "L", "R", "R")
	hero.XP++
	if gs.fleet.Port != dest.GetID() || gs.company.Away != (officer{}) || len(gs.company.Companions) != 1 || gs.company.Companions[0] != hero {
		t.Fatal("lost officer history or berth")
	}
	for _, departure := range []voyageSave{mid, after} {
		reload(departure)
		keys("Enter", "S", "L")
		home := gs.dockTown.GetID()
		balance := gs.hold.Gold
		commander := gs.company.Away
		keys("C", "C", "R")
		if gs.fleet.ReturnPort != home || len(gs.fleet.Route) < 2 || gs.hold.Gold != balance-passageCost || gs.company.Away != commander {
			t.Fatal("recall should charge once and keep the commander at sea")
		}
		keys("Escape", "Escape")
		gs.fleetTick()
		returning := gs.snapshot()
		reload(returning)
		dest := gs.towns.GetByID(gs.fleet.Destination)
		stock := dest.Market().Stock(economy.GoodRum)
		// Isolate settlement from merchant traffic, payroll and meals.
		for range 5000 {
			gs.fleetTick()
			if gs.fleet.waiting() {
				break
			}
		}
		gs.fleetTick()
		if !gs.fleet.waiting() || gs.hold.Gold != balance-passageCost || dest.Market().Stock(economy.GoodRum) != stock || gs.company.Away != commander {
			t.Fatal("return changed cargo proceeds, market or experience")
		}
		reload(gs.snapshot())
		keys("Enter", "S", "L")
		want := 0
		if !departure.Fleet.Delivered {
			want = departure.Fleet.Units
			gs.hold.Cargo.Add(economy.GoodCloth, gs.hold.Cargo.Capacity())
			keys("R")
			if gs.company.Away != commander || gs.hold.Cargo.Amount(economy.GoodRum) != 0 {
				t.Fatal("unloaded without room")
			}
			gs.hold.Cargo.Remove(economy.GoodCloth, gs.hold.Cargo.Capacity())
		}
		keys("R", "R")
		if gs.fleet.Port != home || gs.company.Away != (officer{}) || len(gs.company.Companions) != 1 || gs.company.Companions[0] != commander || gs.hold.Cargo.Amount(economy.GoodRum) != want {
			t.Fatal("wrong cargo or officer after recall")
		}
		returning.Fleet.ReturnPort = "unknown"
		if _, err := returning.restore(gs.logger); err == nil {
			t.Fatal("accepted unknown return port")
		}
	}
	mid.Fleet.Route[0] = mid.Fleet.Position
	if _, err := mid.restore(gs.logger); err == nil {
		t.Fatal("accepted invalid sailing step")
	}
	after.Company.Companions = append(after.Company.Companions, hero)
	if _, err := after.restore(gs.logger); err == nil {
		t.Fatal("accepted duplicate commander")
	}
}
