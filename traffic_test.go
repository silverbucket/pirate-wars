package main

import (
	"testing"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestFleetPassesOccupiedBerth(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ships := gs.npcs.GetList()
	idle := make([]int, len(ships))
	incoming := inboundCloth(t, gs)
	port, _ := incoming.DestinationTown()
	delivered := false
	for range 2000 {
		gs.processTick()
		for i := range ships {
			if ships[i].MovedThisTick() {
				idle[i] = 0
				continue
			}
			idle[i]++
			// Even sailing directly into a light wind takes under 70 ticks.
			if idle[i] >= 150 {
				t.Fatalf("%s stalled at %v for %d ticks", ships[i].GetID(), ships[i].GetPos(), idle[i])
			}
		}
		if next, _ := incoming.DestinationTown(); next.GetID() != port.GetID() {
			delivered = true
		}
	}
	if !delivered {
		t.Fatalf("delivery to %s blocked by the captain's ship", port.GetName())
	}
}

func inboundCloth(t *testing.T, gs *GameState) *npc.Npc {
	t.Helper()
	home := gs.adjacentDockTown()
	return findShip(t, gs, "eleven cloth inbound to the starting berth", func(n *npc.Npc) bool {
		dest, ok := n.DestinationTown()
		return ok && dest.GetID() == home.GetID() && n.TraderGood() == economy.GoodCloth && n.TraderAmount() == 11
	})
}
