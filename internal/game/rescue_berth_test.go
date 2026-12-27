package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/town"

	"go.uber.org/zap"
)

func TestRescueBerthAcrossCharts(t *testing.T) {
	logger := zap.NewNop().Sugar()
	for seed := uint64(1); seed <= 200; seed++ {
		gs := newVoyage(logger, seed)
		original := gs.player.GetID()
		gs.player.SetSail(sailing.SailFull)
		gs.player.AccumulateSpeed(.5)
		gs.player.SetLastSpeed(.5)
		gs.course = shipCourse{Active: true, Order: "Avoid"}
		gs.waitPort, gs.retryDue = "old", 3
		gs.helm.Rudder = 8
		gs.lastHailedNpcID = "gone"
		for _, flag := range common.Flags {
			gs.changeStanding(flag.Name, -100)
		}
		want, at := gs.rescueBerth()
		port := gs.moorAfterLoss()
		if port == nil || port != want || gs.player.GetPos() != at || gs.adjacentDockTown() != port || !gs.world.InOcean(at) || gs.trafficBlocks(at) || gs.portClosed(port) || gs.portScore(port) != -30 {
			t.Fatalf("seed %d: no safe open berth at %v", seed, at)
		}
		if gs.zoneAt(port.GetPos()) != homeWaters {
			t.Fatalf("seed %d: outside home waters", seed)
		}
		if gs.player.GetID() == original || !gs.shipIDs.Issued(gs.player.GetID()) {
			t.Fatalf("seed %d: reused the lost ship", seed)
		}
		if gs.player.GetSail() != sailing.SailFurled || gs.player.MovedThisTick() || gs.player.GetLastSpeed() != 0 || gs.player.Navigation().Progress != 0 {
			t.Fatalf("seed %d: replacement moving at anchor", seed)
		}
		if gs.helm.Rudder != 0 || gs.course.Active || gs.waitPort != "" || gs.retryDue != 0 || gs.lastHailedNpcID != "" {
			t.Fatalf("seed %d: old ship state carried over", seed)
		}
		exit := common.AddDirection(at, common.FacingToDelta(gs.player.GetFacing()))
		if !gs.world.InOcean(exit) || gs.trafficBlocks(exit) {
			t.Fatalf("seed %d: no immediate exit from %v", seed, at)
		}
	}
}

func TestRescueBerthPrefersFriendlyPortAndAvoidsTraffic(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 3)
	home := gs.adjacentDockTown()
	other := findPort(t, gs, "a second flag at home", func(p *town.Town) bool {
		return p.GetFlag() != home.GetFlag() && gs.zoneAt(p.GetPos()) == homeWaters
	})
	gs.changeStanding(other.GetFlag(), 1)
	port, at := gs.rescueBerth()
	if port == nil || port.GetFlag() != other.GetFlag() {
		t.Fatal("ignored a friendly harbour")
	}
	// During time ashore, another ship can occupy the lost ship's tile.
	gs.player.SetPos(at)
	gs.npcs.GetList()[0].SetPos(at)
	_, next := gs.rescueBerth()
	if next == at {
		t.Fatal("returned on top of a trader")
	}
	gs.changeStanding(other.GetFlag(), -51)
	before := gs.relations
	if p := gs.moorAfterLoss(); p == nil || p.GetFlag() == other.GetFlag() || before != gs.relations {
		t.Fatal("reopened a closed port despite an open alternative")
	}
}
