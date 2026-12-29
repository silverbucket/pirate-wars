package game

import (
	"slices"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
)

func robberyCrossing(t *testing.T, units int, reverse bool) *GameState {
	t.Helper()
	return stageRobbery(t, pirateReach(t), units, reverse)
}

func stageRobbery(t *testing.T, gs *GameState, units int, reverse bool) *GameState {
	t.Helper()
	gs.hold.Cargo.Set(economy.GoodRum, 0)
	gs.hold.Cargo.Set(economy.GoodCloth, 0)
	gs.pirate.Ship.SetPos(at(61, 30))
	s := gs.snapshot()
	for i, n := range s.Traders {
		if n.Destination != gs.pirate.Home {
			s.Traders[0], s.Traders[i] = s.Traders[i], s.Traders[0]
			break
		}
	}
	s.Traders = s.Traders[:2]
	s.Traders[0].Ship.Position = at(62, 30)
	s.Traders[0].Amount = units
	s.Traders[0].Good = economy.GoodCloth
	if reverse {
		slices.Reverse(s.Traders)
	}
	next, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	next.paused = false
	next.pirateOrder(npc.Contact{})
	next.traderContact()
	if next.pirate.Mode != "signal" {
		t.Fatalf("missed pair %+v", next.pirate)
	}
	return next
}

func TestRobberyDelivery(t *testing.T) {
	gs := robberyCrossing(t, 6, false)
	id := gs.pirate.Target
	for range 7 {
		gs.processTick()
	}
	n := gs.npcs.GetByID(id)
	if n.GetPos() != at(62, 30) || n.TraderAmount() != 6 || gs.pirate.Ship.GetPos() != at(61, 30) {
		t.Fatal("moved before commitment")
	}
	s := gs.snapshot()
	next, err := s.restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	s.Pirate.ResolveTick = s.Tick
	if _, err := s.restore(gs.logger); err == nil {
		t.Fatal("accepted expired lock")
	}
	gs = next
	gs.paused = false
	gs.processTick()
	n = gs.npcs.GetByID(id)
	p := gs.pirate
	good := economy.GoodCloth
	if n.Response() != npc.Robbed || n.TraderAmount() != 3 || p.Cargo[good] != 3 || p.Mode != "return" || n.PayPirate(20) != 0 {
		t.Fatalf("wrong split %d %+v", n.TraderAmount(), p)
	}
	dest, _ := n.DestinationTown()
	buyer, fence := gs.towns.GetByID(dest.GetID()), gs.towns.GetByID(p.Home)
	// Observe actual stock changes on arrival, between market days.
	sold, delivered := false, false
	for i := 0; i < 4000 && (!sold || !delivered); i++ {
		a, b := buyer.Market().Stock(good), fence.Market().Stock(good)
		gs.resolveSailingTick()
		if !delivered && n.Response() == npc.NoDemand {
			delivered = true
			if buyer.Market().Stock(good)-a != 3 {
				t.Fatal("wrong buyer delivery")
			}
		}
		if !sold && p.Cargo[good] == 0 {
			sold = true
			if fence.Market().Stock(good)-b != 3 {
				t.Fatal("wrong fence delivery")
			}
		}
	}
	if !sold || !delivered {
		t.Fatalf("sold %t delivered %t", sold, delivered)
	}
}

func TestRobberyReplay(t *testing.T) {
	for _, units := range []int{6, 12} {
		a, b := robberyCrossing(t, units, false), robberyCrossing(t, units, true)
		a.player.SetSail(sailing.SailFull)
		b.player.SetSail(sailing.SailFull)
		id := a.pirate.Target
		for range signalTicks {
			a.processTick()
		}
		b.travelRate = 64
		b.advanceTravel(32)
		if a.clock.CurrentTick() != 8 || b.clock.CurrentTick() != 8 {
			t.Fatalf("ticks %d/%d", a.clock.CurrentTick(), b.clock.CurrentTick())
		}
		if a.pirate.Cargo != b.pirate.Cargo || a.pirate.Ship.Condition() != b.pirate.Ship.Condition() {
			t.Fatal("different pirate outcome")
		}
		for _, n := range a.npcs.GetList() {
			if n.GetID() != id {
				continue
			}
			m := b.npcs.GetByID(n.GetID())
			if n.TraderAmount() != m.TraderAmount() || n.Condition() != m.Condition() || n.TraderAmount()+a.pirate.Cargo[economy.GoodCloth] != units {
				t.Fatal("different trader outcome")
			}
		}
	}
}

func TestWeakHunterTakesAThirdOfATrader(t *testing.T) {
	gs := robberyCrossing(t, 6, false)
	gs.pirate.Way = prefersWeak
	n := gs.npcs.GetByID(gs.pirate.Target)
	for range signalTicks {
		gs.processTick()
	}
	if n.Response() != npc.Robbed || n.TraderAmount() != 4 || gs.pirate.Cargo[economy.GoodCloth] != 2 {
		t.Fatalf("took %v and left %d of 6 (%v)", gs.pirate.Cargo, n.TraderAmount(), n.Response())
	}
}
