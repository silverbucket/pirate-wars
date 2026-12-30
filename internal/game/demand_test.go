package game

import (
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestDemandChangesDeliveryOnceAcrossReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	logger := zap.NewNop().Sugar()
	gs := newVoyage(logger, 42)
	stageTrader(t, gs, 11)
	ship := gs.hailTarget()
	if ship == nil || ship.TraderGood() != economy.GoodCloth || ship.TraderAmount() != 11 {
		t.Fatal("missing staged delivery")
	}
	id := ship.GetID()
	dest, _ := ship.DestinationTown()
	restore := func(s voyageSave) *GameState {
		t.Helper()
		g, err := s.restore(logger)
		if err != nil {
			t.Fatal(err)
		}
		g.paused = false
		return g
	}
	deliver := func(g *GameState, want int) {
		t.Helper()
		trader := g.npcs.GetByID(id)
		market := g.towns.GetByID(dest.GetID()).Market()
		stock := market.Stock(economy.GoodCloth)
		// Clear the berth.
		g.handleKeyPress("D")
		g.handleKeyPress("1")
		for range 30 {
			g.processTick()
			if next, _ := trader.DestinationTown(); next.GetID() != dest.GetID() {
				if got := market.Stock(economy.GoodCloth) - stock; got != want || trader.Response() != npc.NoDemand {
					t.Fatalf("delivered %d, want %d and a fresh leg", got, want)
				}
				return
			}
		}
		t.Fatal("no delivery")
	}
	start := gs.snapshot()
	gs.handleKeyPress("H")
	gs.handleKeyPress("Escape")
	deliver(gs, 11)
	gs = restore(start)
	gs.handleKeyPress("H")
	touch(t, gs, "Demand")
	gs.handleKeyPress("Escape")
	gs = restore(gs.snapshot())
	gs.handleKeyPress("H")
	touch(t, gs, "Take cargo")
	gs.handleKeyPress("Escape")
	gs = restore(gs.snapshot())
	gs.handleKeyPress("H")
	if gs.canDemand() || gs.canClaim() {
		t.Fatal("claimed cargo available again after reload")
	}
	if gs.hold.Cargo.Amount(economy.GoodCloth) != 5 || gs.hailedTrader().TraderAmount() != 6 || gs.notoriety != 0 || len(gs.history) != len(start.History)+2 || gs.history[len(gs.history)-1].Quantity != 5 {
		t.Fatalf("replayed demand: %+v", gs.history)
	}
	gs.handleKeyPress("Escape")
	deliver(gs, 6)

	gs = restore(start)
	gs.stores.Morale = 97
	gs.handleKeyPress("H")
	touch(t, gs, "Demand")
	touch(t, gs, "Share")
	gs.handleKeyPress("Escape")
	gs = restore(gs.snapshot())
	gs.handleKeyPress("H")
	if gs.canClaim() || gs.canSharePrize() {
		t.Fatal("shared prize available again after reload")
	}
	last := gs.history[len(gs.history)-1]
	if gs.hold.Cargo.Amount(economy.GoodCloth) != 4 || gs.stores.Morale != 100 || last.Morale != 3 || last.Event != "Crew share · 1 Cloth" || gs.notoriety != 0 {
		t.Fatalf("shared prize after reload: %+v", gs.history)
	}
	gs.handleKeyPress("Escape")
	deliver(gs, 6)
}

func TestDemandRespectsCapacityAndRefusal(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	stageTrader(t, gs, 11)
	gs.handleKeyPress("H")
	gs.hold.Cargo.Add(economy.GoodRum, gs.hold.Cargo.Capacity())
	if gs.notoriety != 0 || gs.canDemand() {
		t.Fatal("demand with full hold")
	}
	gs.hold.Cargo.Remove(economy.GoodRum, 1)
	ship := gs.hailedTrader()
	gs.refreshActionBar()
	touch(t, gs, "Demand")
	if !gs.canClaim() || gs.canSharePrize() {
		t.Fatal("one free slot must preserve the ordinary claim")
	}
	touch(t, gs, "Take cargo")
	if ship.TraderAmount() != 10 || gs.hold.Cargo.Amount(economy.GoodCloth) != 1 {
		t.Fatal("partial prize lost goods")
	}
	gs.handleKeyPress("Escape")
	other := stageTrader(t, gs, 15)
	for _, pos := range gs.world.GetAdjacentCoords(gs.player.GetPos()) {
		if pos != ship.GetPos() && gs.world.IsPassableByBoat(pos) {
			other.SetPos(pos)
			break
		}
	}
	if other.GetPos() == ship.GetPos() {
		t.Fatal("missing second berth")
	}
	gs.npcs = npc.TestNpcsWith(*ship, *other)
	other = gs.npcs.GetByID(other.GetID())
	gs.handleKeyPress("H")
	if gs.hailedTrader() != other {
		gs.handleKeyPress("Right")
	}
	gs.hold.Cargo.Remove(economy.GoodRum, 5)
	gs.refreshActionBar()
	touch(t, gs, "Demand")
	if gs.canClaim() || other.Response() != npc.Refused || other.TraderAmount() != 15 || gs.notoriety != 0 || gs.hold.Cargo.FreeSpace() != 5 {
		t.Fatal("refusal changed cargo or charged the wrong ship")
	}
}
