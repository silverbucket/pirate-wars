package main

import (
	"strings"
	"testing"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"
)

func TestDivertPirateBeforeRobbery(t *testing.T) {
	gs := pirateReach(t)
	p := gs.pirate
	merchant := stageShipment(t, gs, &gs.towns.GetTowns()[0], at(61, 31), "English", economy.GoodRum, 6)
	gs.pirate = p
	gs.npcs.SetPirate(p.Ship)
	p.Mode, p.Target = "close", merchant.GetID()
	p.Ship.SetPos(at(62, 30))
	gs.traderContact()
	if gs.contactByID(merchant.GetID()) != nil || gs.tryHailAdjacent() {
		t.Fatal("merchant answered while under threat or pirate answered from two tiles away")
	}
	_, detail := gs.pirateReport(gs.pirateRange())
	if !strings.Contains(detail, "Demanding cargo") {
		t.Fatal("no signal visible", detail)
	}
	p.Ship.SetPos(at(61, 30))
	if gs.hailTarget() != p.Ship || gs.barDisplayLabel(keyItem{label: "Hail"}) != "Fight pirate (H)" {
		t.Fatal("hail did not warn of battle")
	}
	press(gs, "H")
	if ViewType != world.ViewTypeBattle || gs.quarry() != p.Ship || p.Mode != "fight" || p.Target != gs.player.GetID() || p.ResolveTick != 0 || gs.notoriety != 0 {
		t.Fatal("hail did not divert the pirate into a lawful duel")
	}
	if merchant.TraderAmount() != 6 || p.Ignore[merchant.GetID()] <= gs.clock.CurrentTick() {
		t.Fatal("intervention failed to protect the shipment")
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil || !next.fighting() || next.pirate.Mode != "fight" || next.npcs.GetByID(merchant.GetID()).TraderAmount() != 6 {
		t.Fatalf("lost rescue duel on restore: %v", err)
	}
}

func TestPirateSignalRangeAndDeadline(t *testing.T) {
	gs, merchant := openSea(t)
	p := gs.pirate
	p.Mode, p.Target, p.ResolveTick = "signal", merchant.GetID(), gs.clock.CurrentTick()+signalTicks
	p.Ship.SetPos(south(gs, hullRange+1))
	title, detail := gs.pirateReport(gs.pirateRange())
	if title != "A sail" || strings.Contains(detail, "cargo") {
		t.Fatal("demand visible beyond hull range")
	}
	p.Ship.SetPos(south(gs, 1))
	p.ResolveTick = gs.clock.CurrentTick()
	if gs.tryHailAdjacent() {
		t.Fatal("diverted after the deadline")
	}
}

func TestSignalInExamine(t *testing.T) {
	gs := robberyCrossing(t, 6, false)
	press(gs, "X")
	_, detail := gs.pirateReport(1)
	if ViewType != world.ViewTypeExamine || !strings.Contains(detail, "X to exit") {
		t.Fatalf("Examine prompt: %q", detail)
	}
	press(gs, "H", "X")
	_, detail = gs.pirateReport(1)
	if ViewType != world.ViewTypeMainMap || detail != "H · Fight for trader" {
		t.Fatal("lost the intervention on leaving Examine")
	}
	press(gs, "H")
	if !gs.fighting() {
		t.Fatal("H did not intervene from sea")
	}
}
