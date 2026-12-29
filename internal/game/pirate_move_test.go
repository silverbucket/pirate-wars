package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"

	"go.uber.org/zap"
)

func TestPiratePatrolAndFence(t *testing.T) {
	for _, seed := range []uint64{1, 5, 8, 42} {
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		p := gs.pirate
		if p == nil || p.Ports[0] == p.Ports[1] || gs.sheltered(p.Ship.GetPos()) {
			t.Fatalf("seed %d: no patrol outside home harbours", seed)
		}
		for _, port := range p.Ports {
			if gs.zoneAt(gs.towns.GetByID(port).GetPos()) == homeWaters {
				t.Fatalf("seed %d: patrolling a home port", seed)
			}
		}
		home := gs.towns.GetByID(p.Home)
		for _, port := range gs.towns.GetTowns() {
			if port.GetFlag() == "Pirate" && home.GetFlag() != "Pirate" {
				t.Fatal("ignored a Pirate fence")
			}
		}
		// Keep other traffic off the lane so only the wind and coast affect the passage.
		id := p.Ship.GetID()
		occupied := sailing.NewOccupancy(map[string]common.Coordinates{id: p.Ship.GetPos()})
		sailUntil := func(arrived func() bool) {
			t.Helper()
			for range 4000 {
				if arrived() {
					return
				}
				gs.wind.Tick()
				gs.movePirate(occupied)
				if occupied[common.CoordToKey(p.Ship.GetPos())] != id || len(occupied) != 1 {
					t.Fatal("traffic lost the pirate")
				}
			}
			t.Fatalf("seed %d: pirate stuck in %s at %v", seed, p.Mode, p.Ship.GetPos())
		}
		sailUntil(func() bool { return p.Leg == 1 })
		before := home.Market().Stock(economy.GoodRum)
		p.Mode = "return"
		p.Cargo[economy.GoodRum] = 3
		p.Ship.SetCondition(75, 80, 90)
		sailUntil(func() bool { return p.Mode == "cruise" })
		gs.movePirate(occupied)
		if home.Market().Stock(economy.GoodRum) != before+3 || p.Cargo != (economy.Manifest{}) || p.Ship.Condition().Repairs() != 0 {
			t.Fatal("fence failed to unload once and repair")
		}
	}
}

func TestPirateChaseUnderSail(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	p := gs.pirate
	from := p.Ship.GetPos()
	// Choose a straight open reach, well clear of the harbour.
	for _, n := range gs.npcs.GetList() {
		at := n.GetPos()
		if gs.world.InOcean(common.AddDirection(at, common.FacingToDelta(common.FacingE))) && gs.world.InOcean(common.AddDirection(at, common.FacingToDelta(common.FacingW))) {
			from = at
			break
		}
	}
	p.Ship.SetPos(from)
	p.Mode, p.Heading, p.Seen = "close", common.FacingE, from
	p.Seen.X += 4
	p.Ship.SetHeading(common.FacingE)
	gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingE, 2)
	occupied := sailing.NewOccupancy(map[string]common.Coordinates{p.Ship.GetID(): from})
	gs.movePirate(occupied)
	speed := gs.sailingCfg.EffectiveSpeed(common.FacingE, sailing.SailFull, gs.wind)
	if p.Ship.GetLastSpeed() != speed || p.Ship.Navigation().Progress != speed || p.Ship.GetPos() != from {
		t.Fatal("pirate skipped the sailing clock")
	}
	next, ok := gs.huntStep(occupied, gs.sailingCfg)
	if !ok || next.X <= from.X {
		t.Fatal("failed to close")
	}
	occupied[common.CoordToKey(next)] = "traffic"
	if alt, ok := gs.huntStep(occupied, gs.sailingCfg); ok && alt == next {
		t.Fatal("chase crossed an occupied tile")
	}
	p.Mode = "flee"
	if away, ok := gs.huntStep(occupied, gs.sailingCfg); !ok || away.X >= from.X {
		t.Fatal("did not turn away from superior force")
	}
}
