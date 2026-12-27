package game

import (
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// A merchant coming the other way used to hold the flagship in a one-tile
// channel for good. The course sails by. A captain at the wheel gets to hail.
func TestFlagshipPassesMerchantInStrait(t *testing.T) {
	for _, plotted := range []bool{true, false} {
		gs := signedCrossing(t, 38)
		route := gs.shortPortRoute(gs.markedPort().GetID(), false)
		i := 1
		for i < len(route)-1 && !(gs.strait(route[i-1]) && gs.strait(route[i])) {
			i++
		}
		from, at := route[i-1], route[i]
		ship := &gs.npcs.GetList()[0]
		gs.player.SetPos(from)
		ship.SetPos(at)
		occupied := gs.buildOccupancy()
		id := ship.GetID()
		gs.course.Active = plotted
		if got := gs.squeezePast(id, occupied); got != plotted {
			t.Fatalf("plotted %t: first contact passed %t", plotted, got)
		}
		gs.alongsideNpcID = id
		if !plotted && !gs.squeezePast(id, occupied) {
			t.Fatal("captain could not pass after coming alongside")
		}
		if ship.GetPos() != from || occupied[common.CoordToKey(from)] != id || occupied.IsOccupied(at, "") {
			t.Fatal("merchant did not give up the channel")
		}
		// A quarry doesn't make way.
		ship.SetPos(at)
		gs.pursuit.ID = id
		if gs.squeezePast(id, gs.buildOccupancy()) {
			t.Fatal("quarry made way")
		}
	}
}

// The merchant keeps the tile you gave up, so the next ship in line can't take it.
func TestPassedMerchantKeepsItsTile(t *testing.T) {
	gs := signedCrossing(t, 38)
	route := gs.shortPortRoute(gs.markedPort().GetID(), false)
	i := 1
	for i < len(route)-1 && !(gs.strait(route[i-1]) && gs.strait(route[i])) {
		i++
	}
	from, at := route[i-1], route[i]
	ship := &gs.npcs.GetList()[0]
	gs.player.SetPos(from)
	ship.SetPos(at)
	facing, _ := common.FacingFromDelta(at.X-from.X, at.Y-from.Y)
	gs.player.SetHeading(facing)
	gs.course.Active = true
	gs.player.SetSail(sailing.SailFull)
	gs.wind = sailing.NewFixedWind(gs.sailingCfg, facing, 2)
	occupied := gs.buildOccupancy()
	for range 100 {
		if gs.resolvePlayerMovement(occupied); gs.player.GetPos() == at {
			break
		}
	}
	if gs.player.GetPos() != at || ship.GetPos() != from {
		t.Fatal("the ships did not pass", gs.player.GetPos(), ship.GetPos())
	}
	if occupied[common.CoordToKey(from)] != ship.GetID() || occupied[common.CoordToKey(at)] != gs.player.GetID() {
		t.Fatal("a passed ship lost its tile")
	}
}

// Ten merchants once waited at a river mouth for the flagship to come out,
// and she had no course through them (chart 13).
func TestCourseThroughCrowdedRiverMouth(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 13)
	onlyPirate(gs, nil)
	gs.pirate = nil
	ships := gs.npcs.GetList()
	for i, at := range []common.Coordinates{{X: 0, Y: 230}, {X: 1, Y: 230}, {X: 2, Y: 230}, {X: 3, Y: 230}, {X: 0, Y: 231}, {X: 0, Y: 232}, {X: 1, Y: 232}, {X: 0, Y: 233}, {X: 1, Y: 233}, {X: 0, Y: 234}} {
		ships[i].SetPos(at)
	}
	gs.player.SetPos(common.Coordinates{X: 3, Y: 229})
	gs.company.Officers[0].XP = 1
	gs.pinPort(gs.towns.GetByID("t020241"))
	if gs.startCourse(); !gs.course.Active {
		t.Fatal("no course through the merchants: ", gs.activeNotice())
	}
	for range 400 {
		gs.worldTick()
		if gs.player.GetPos().Y > 235 {
			return
		}
		if !gs.course.Active {
			gs.startCourse()
		}
	}
	t.Fatal("still in the river mouth at", gs.player.GetPos())
}

// Nobody should meet the same captains on the same line all career.
func TestTradersRoam(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 1)
	gs.months.remaining = 1 << 20
	ports := map[string]map[string]bool{}
	still := map[string]int{}
	for range 2880 {
		gs.worldTick()
		for _, c := range gs.npcs.PortCalls() {
			if ports[c.Ship] == nil {
				ports[c.Ship] = map[string]bool{}
			}
			ports[c.Ship][c.Port] = true
		}
		ships := gs.npcs.GetList()
		for i := range ships {
			id := ships[i].GetID()
			still[id]++
			if ships[i].MovedThisTick() {
				still[id] = 0
			}
			if still[id] > 200 {
				t.Fatalf("%s is stuck at %v", id, ships[i].GetPos())
			}
		}
	}
	wide := 0
	for _, seen := range ports {
		if len(seen) >= 4 {
			wide++
		}
	}
	if n := len(gs.npcs.GetList()); wide*2 < n {
		t.Fatalf("only %d of %d traders called at four ports in a year", wide, n)
	}
}
