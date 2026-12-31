package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func dutchQuay(t *testing.T) *GameState {
	t.Helper()
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.guided = false
	berthAtFlag(t, gs, "Dutch")
	gs.player.SetHeading(common.FacingNE)
	gs.player.SetSail(sailing.SailFurled)
	gs.paused = true
	gs.hold.Cargo.Add(economy.GoodRum, 12)
	gs.changeStanding("Dutch", protectorStanding)
	return gs
}

func TestDutchWatch(t *testing.T) {
	gs := dutchQuay(t)
	press(gs, "Enter", "F")
	checkAudienceFit(t, gs)
	home := gs.dockTown
	gold := gs.hold.Gold
	touch(t, gs, sendWatch+"north-east")
	checkAudienceFit(t, gs)
	if gs.navy == nil || gs.navy.Sweep == nil || !home.Alongside(gs.navy.GetPos()) || gs.dockTown != home || gs.hold.Gold != gold {
		t.Fatal("expected a single patrol alongside and the captain still ashore")
	}
	turn := *gs.navy.Sweep
	if bearingWords(home.GetPos(), turn) != "north-east" {
		t.Fatal("wrong order", turn)
	}
	touch(t, gs, "Take the helm")
	if gs.dockTown != nil {
		t.Fatal("still ashore")
	}
	reloadBlockade(t, gs)
	if gs.navy == nil || gs.navy.Sweep == nil || *gs.navy.Sweep != turn {
		t.Fatal("lost patrol on reload")
	}
	reached := false
	for i := 0; i < 220 && gs.navy != nil; i++ {
		if tilesApart(gs.navy.GetPos(), turn) <= 1 {
			reached = true
		}
		gs.navyTick()
	}
	if !reached || gs.navy != nil {
		t.Fatal("patrol did not make its promised pass and dock", reached, gs.navy)
	}
}

func TestDutchWatchRescue(t *testing.T) {
	gs := dutchQuay(t)
	press(gs, "Enter", "F")
	gs.changeStanding("Dutch", -1)
	if gs.watchVisit() {
		t.Fatal("an unrecognised ally could give orders")
	}
	gs.changeStanding("Dutch", 1)
	touch(t, gs, sendWatch+"north")
	n := gs.navy
	touch(t, gs, "Take the helm")
	p := gs.pirates[0]
	p.Ship.SetPos(*n.Sweep)
	p.Mode, p.Target, p.Seen, p.Heading = "close", gs.player.GetID(), gs.player.GetPos(), gs.player.GetFacing()
	gs.navyTick()
	if gs.navy != n || n.Sweep != nil || n.Escort != gs.player.GetID() || p.Target != "" {
		t.Fatal("patrol ignored a ship in danger", n)
	}
	press(gs, "Enter", "F")
	if gs.watchVisit() || gs.navy != n {
		t.Fatal("the office diverted an escort")
	}
}
