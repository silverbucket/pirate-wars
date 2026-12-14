package main

import (
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/sailing"

	"go.uber.org/zap"
)

func TestSeededVoyagesStayInStep(t *testing.T) {
	logger := zap.NewNop().Sugar()
	a, b := newVoyage(logger, 42), newVoyage(logger, 42)
	for x := range common.WorldRows {
		for y := range common.WorldCols {
			pos := common.Coordinates{X: x, Y: y}
			if a.world.GetPositionType(pos) != b.world.GetPositionType(pos) {
				t.Fatalf("terrain differs at %v", pos)
			}
		}
	}
	if len(a.buildOccupancy()) != common.TotalNpcs+1 {
		t.Fatal("ships share a starting cell or ID")
	}
	a.sailingCfg.NPCSkipPercent, b.sailingCfg.NPCSkipPercent = 25, 25
	start := a.player.GetPos()
	a.player.SetSail(sailing.SailHalf)
	b.player.SetSail(sailing.SailHalf)
	for tick := 0; tick <= a.sailingCfg.WindDriftTicks+1; tick++ {
		if a.wind.Facing != b.wind.Facing || a.wind.Strength != b.wind.Strength || a.player.GetPos() != b.player.GetPos() {
			t.Fatalf("player or wind diverged at tick %d", tick)
		}
		for i, town := range a.towns.GetTowns() {
			other := b.towns.GetTowns()[i]
			if town.GetID() != other.GetID() || *town.Market() != *other.Market() {
				t.Fatalf("town %d diverged at tick %d", i, tick)
			}
		}
		for i, n := range a.npcs.GetList() {
			m := b.npcs.GetList()[i]
			dest, _ := n.DestinationTown()
			other, _ := m.DestinationTown()
			if n.GetID() != m.GetID() || n.GetName() != m.GetName() || n.GetFlag() != m.GetFlag() ||
				n.GetPos() != m.GetPos() || n.GetFacing() != m.GetFacing() || dest.GetID() != other.GetID() ||
				n.TraderGood() != m.TraderGood() || n.TraderAmount() != m.TraderAmount() {
				t.Fatalf("trader %d diverged at tick %d", i, tick)
			}
		}
		if tick == 10 {
			tackPlayerStarboard(a)
			tackPlayerStarboard(b)
		}
		a.resolveSailingTick()
		b.resolveSailingTick()
	}
	if a.player.GetPos() == start {
		t.Fatal("replay never left the starting cell")
	}
}
