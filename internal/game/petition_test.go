package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestBuoyPetition(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	p := gs.adjacentDockTown()
	flag := p.GetFlag()
	gs.changeStanding(flag, -100)
	gs.relations[factionIndex(flag)].Infamy = 22
	gs.totalInfamy()
	gs.hold.Gold = 12
	targets := gs.bannerAuxTargets()
	if len(targets) != 1 {
		t.Fatal("missing buoy banner")
	}
	targets[0].action()
	if ViewType != world.ViewTypePetition {
		t.Fatal("cannot signal")
	}
	checkChoiceLayout(t, gs, gs.petitionScreen())
	gs.refreshActionBar()
	press(gs, "Down", "Enter", "P")
	if ViewType != world.ViewTypeMainMap || gs.portClosed(p) || gs.portScore(p) != -30 || gs.notoriety != 7 || gs.hold.Gold != 0 {
		t.Fatal("failed restitution")
	}
}

func TestApologyBetweenClosedPorts(t *testing.T) {
	keepView(t)
	for seed := uint64(1); seed <= 32; seed++ {
		ViewType = world.ViewTypeMainMap
		gs := newVoyage(zap.NewNop().Sugar(), seed)
		for _, flag := range common.Flags {
			gs.changeStanding(flag.Name, -100)
		}
		gs.hold.Gold = 0
		gs.hold.Cargo.Add(economy.GoodCloth, gs.hold.Cargo.FreeSpace())
		cargo := gs.hold.Cargo
		start := gs.adjacentDockTown()
		press(gs, "P", "G", "Down", "Enter")
		q := gs.petition
		if q.Origin != start.GetID() || q.Flag != start.GetFlag() || !gs.validPetition() || gs.markedPort() == nil || q.Destination != gs.markedPort().GetID() {
			t.Fatalf("seed %d missing free passage %+v", seed, q)
		}
		snap := gs.snapshot()
		next, err := snap.restore(gs.logger)
		if err != nil || next.petition != q {
			t.Fatalf("seed %d lost petition %v", seed, err)
		}
		gs.cancelPetition(q.Flag)
		if gs.petition != (petition{}) {
			t.Fatal("new attack did not end passage")
		}
		end := next.towns.GetByID(q.Destination)
		for _, at := range next.world.GetAdjacentCoords(end.GetPos()) {
			if next.world.IsPassableByBoat(at) {
				next.player.SetPos(at)
				break
			}
		}
		next.checkPatrol(next.buildOccupancy())
		next.checkPatrol(next.buildOccupancy())
		if next.cutter != nil {
			t.Fatal("patrol violated safe passage")
		}
		press(next, "P", "Down", "Enter")
		if next.petition != (petition{}) || next.standing(q.Flag).Score != -30 || next.hold.Gold != 0 || next.hold.Cargo != cargo {
			t.Fatalf("seed %d delivery failed %+v", seed, next.petition)
		}
		snap.Petition.Destination = q.Origin
		if _, err := snap.restore(gs.logger); err == nil {
			t.Fatal("accepted same-port delivery")
		}
	}
}
