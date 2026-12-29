package game

import (
	"math"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestWreckageSalvageAcrossReload(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	initial := gs.hold.Gold
	for good, n := range (economy.Manifest{3, 6, 10}) {
		gs.hold.Cargo.Add(economy.Good(good), n)
	}
	gs.leaveWreck()
	if gs.wreckage.Goods != (economy.Manifest{0, 2, 2}) || !gs.nearWreckage() {
		t.Fatalf("lost track of mixed cargo: %+v", gs.wreckage)
	}
	reload := func() {
		t.Helper()
		next, err := gs.snapshot().restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		gs = next
		ViewType = world.ViewTypeMainMap
	}
	gs.hold.Cargo = economy.NewCargoHold(gs.hold.Cargo.Capacity())
	gs.hold.Cargo.Add(economy.GoodRum, gs.hold.Cargo.Capacity()-1)
	reload()
	gs.player.SetSail(sailing.SailFull)
	press(gs, "Enter")
	if gs.wreckage.crates() != 4 {
		t.Fatal("salvaged under sail")
	}
	press(gs, "3", "Enter")
	if gs.wreckage.crates() != 3 || gs.hold.Cargo.Amount(economy.GoodPowder) != 1 {
		t.Fatal("spare berth did not bring up exactly one crate")
	}
	reload()
	press(gs, "Enter")
	if gs.dockTown == nil {
		t.Fatal("a full hold blocked docking")
	}
	press(gs, "Escape")
	gs.hold.Cargo.Remove(economy.GoodRum, 4)
	press(gs, "Enter")
	reload()
	if gs.wreckage.Present || gs.hold.Cargo.Amount(economy.GoodPowder) != 2 || gs.hold.Cargo.Amount(economy.GoodCloth) != 2 || gs.hold.Gold != initial {
		t.Fatal("wrong goods, second recovery possible, or paid out a tavern strongbox")
	}
}

func TestWreckageValidation(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.leaveWreck()
	if !gs.wreckage.Present || !gs.validWreckage() {
		t.Fatal("no marker for empty wreck")
	}
	s := gs.snapshot()
	for _, w := range []lostCargo{
		{Goods: economy.Manifest{2}},
		{Present: true, Pos: common.Coordinates{X: -1}},
		{Present: true, Pos: gs.towns.GetTowns()[0].GetPos()},
		{Present: true, Pos: gs.player.GetPos(), Goods: economy.Manifest{-1}},
		{Present: true, Pos: gs.player.GetPos(), Goods: economy.Manifest{math.MaxInt, 1}},
	} {
		s.Wreckage = w
		if _, err := s.restore(gs.logger); err == nil {
			t.Fatalf("accepted impossible wreck: %+v", w)
		}
	}
}
