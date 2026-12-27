package game

import (
	"testing"

	"pirate-wars/internal/common"
)

func TestRobberyWinner(t *testing.T) {
	gs := pirateReach(t)
	crane := gs.pirate.Ship
	trader := &gs.npcs.GetList()[0]
	trader.SetPos(at(66, 30))
	trader.SetTestState("Irma", gs.towns.GetTowns()[0], trader.TraderGood(), 8)
	traffic, wind := *gs.traderSource, *gs.windSource
	for _, tc := range []struct {
		craneGuns, traderGuns, want, craneHull, traderHull int
		wind                                               common.Facing
	}{
		{100, 0, 1, 95, 85, common.FacingE},
		{0, 100, -1, 85, 95, common.FacingW},
	} {
		gs.wind.Facing = tc.wind
		crane.SetCondition(100, 80, tc.craneGuns)
		trader.SetCondition(100, 75, tc.traderGuns)
		got := gs.robberyWinner(trader)
		c, tr := crane.Condition(), trader.Condition()
		if got != tc.want || c.H != tc.craneHull || tr.H != tc.traderHull || c.S != 80 || tr.S != 75 || c.G != tc.craneGuns || tr.G != tc.traderGuns || trader.TraderAmount() != 8 {
			t.Fatalf("outcome %d, Crane %+v, trader %+v, cargo %d", got, c, tr, trader.TraderAmount())
		}
	}
	if traffic != *gs.traderSource || wind != *gs.windSource {
		t.Fatal("unattended fight changed travel draws")
	}
}

func TestRobberyWindAndSeparation(t *testing.T) {
	gs := pirateReach(t)
	crane := gs.pirate.Ship
	trader := &gs.npcs.GetList()[0]
	trader.SetPos(at(66, 30))
	trader.SetTestState("Irma", gs.towns.GetTowns()[0], trader.TraderGood(), 8)
	// Find a tie before the weather gauge. Six points of wind advantage
	// then suffice for either side, with no change in the encounter draw.
	fight := func(w common.Facing) int {
		crane.SetCondition(12, 100, 100)
		trader.SetCondition(12, 100, 100)
		gs.wind.Facing = w
		return gs.robberyWinner(trader)
	}
	for gs.seed = 0; gs.seed < 1000; gs.seed++ {
		if fight(common.FacingE) != 1 || fight(common.FacingW) != -1 {
			continue
		}
		if crane.Condition().H != 1 || trader.Condition().H != 7 {
			t.Fatal("a losing ship must stay afloat")
		}
		if fight(common.FacingN) != 0 || crane.Condition().H != 7 || trader.Condition().H != 7 {
			t.Fatal("crosswind should leave both ships equally damaged")
		}
		if fight(common.FacingE) != 1 || trader.Condition().H != 1 {
			t.Fatal("replaying the same encounter changed the outcome")
		}
		return
	}
	t.Fatal("no evenly matched encounter")
}
