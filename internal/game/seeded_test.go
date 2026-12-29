package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"

	"go.uber.org/zap"
)

func TestSeededVoyagesStayInStep(t *testing.T) {
	logger := zap.NewNop().Sugar()
	lastChart = nil
	a := newVoyage(logger, 42)
	lastChart = nil // Generate the second chart from scratch too.
	b := newVoyage(logger, 42)
	for x := range common.WorldRows {
		for y := range common.WorldCols {
			pos := common.Coordinates{X: x, Y: y}
			if a.world.GetPositionType(pos) != b.world.GetPositionType(pos) {
				t.Fatalf("terrain differs at %v", pos)
			}
		}
	}
	if a.pirate == nil || len(a.buildOccupancy()) != common.WideSea.Traders+1+a.pirateStretches() {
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

// Walk actual sailing steps from the player, independently of generation and
// trader heat maps. A shared berth only counts for the town Enter opens.
func TestVoyageConnectedByWater(t *testing.T) {
	for _, seed := range []uint64{0, 1, 13, 42} {
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		start := gs.player.GetPos()
		var seen [common.WorldRows][common.WorldCols]bool
		seen[start.X][start.Y] = true
		queue := []common.Coordinates{start}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			for _, d := range common.Directions {
				q := common.AddDirection(p, d)
				if common.Inbounds(q) && !seen[q.X][q.Y] && gs.world.IsPassableByBoat(q) {
					seen[q.X][q.Y] = true
					queue = append(queue, q)
				}
			}
		}
		for _, ship := range gs.npcs.GetList() {
			if p := ship.GetPos(); !seen[p.X][p.Y] {
				t.Errorf("seed %d: trader at %v cut off from player at %v", seed, p, start)
				break
			}
		}
		ports := gs.towns.GetTowns()
		for i := range ports {
			port := &ports[i]
			reachable := false
			for _, quay := range port.GetPositions() {
				for _, p := range gs.world.GetAdjacentCoords(quay) {
					if seen[p.X][p.Y] && gs.towns.AdjacentTown(p, gs.world) == port {
						reachable = true
					}
				}
			}
			if !reachable {
				t.Errorf("seed %d: %s has no reachable berth", seed, port.GetName())
			}
		}
	}
}

func BenchmarkVoyageOpening(b *testing.B) {
	logger := zap.NewNop().Sugar()
	b.ReportAllocs()
	for b.Loop() {
		lastChart = nil
		_ = newVoyage(logger, 42)
	}
}
