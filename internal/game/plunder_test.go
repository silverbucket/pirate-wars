package game

import (
	"math"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"
)

// sinkAt sends the ship you're fighting down in shoal or deep water, leaves you
// beside her, and lets the two days pass.
func sinkAt(t *testing.T, gs *GameState, shoal bool) {
	t.Helper()
	home := gs.player.GetPos()
	var at common.Coordinates
	best := math.Inf(1)
	for y := range common.WorldRows {
		for x := range common.WorldCols {
			p := common.Coordinates{X: x, Y: y}
			d := math.Hypot(float64(x-home.X), float64(y-home.Y))
			if d < best && d > 12 && gs.world.IsPassableByBoat(p) && gs.world.InOcean(p) && gs.shoalWater(p) == shoal {
				at, best = p, d
			}
		}
	}
	endBattle(gs, func(you, them *rules.After) {
		them.Position = battlePoint(at)
		for _, p := range gs.world.GetAdjacentCoords(at) {
			if gs.world.IsPassableByBoat(p) && gs.world.InOcean(p) {
				you.Position = battlePoint(p)
			}
		}
		them.Outcome, them.H = rules.Sunk, 0
	})
	gs.advanceTravel(60)
	if gs.resting() || !common.IsPositionAdjacent(gs.player.GetPos(), at) {
		t.Fatal("not beside her after the two days")
	}
}

func reloaded(t *testing.T, gs *GameState) *GameState {
	t.Helper()
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	ViewType = world.ViewTypeMainMap
	return next
}

func TestSunkTraderLeavesWreckInShallows(t *testing.T) {
	gs := seaBattle(t)
	good, n := gs.quarry().TraderGood(), gs.quarry().TraderAmount()
	want := (n + 3) / 4
	sinkAt(t, gs, true)
	if len(gs.sunk) != 1 || gs.sunk[0].Adrift || gs.sunk[0].crates() != want || want >= n/2 {
		t.Fatalf("%d crates left %+v, want %d and less than a toll", n, gs.sunk, want)
	}
	if told := gs.activeNotice(); !strings.Contains(told, crates(want)) || !strings.Contains(told, dueDate(gs.sunk[0].Until)) {
		t.Fatalf("didn't say what she left: %q", told)
	}
	gs = reloaded(t, gs)
	gs.player.SetSail(sailing.SailHalf)
	press(gs, "Enter")
	if gs.hold.Cargo.Total() != 0 {
		t.Fatal("dived under sail")
	}
	press(gs, "3", "Enter")
	if gs.hold.Cargo.Amount(good) != want || gs.hold.Cargo.Stolen(good) != want || len(gs.sunk) != 0 || gs.nearWreckage() {
		t.Fatalf("salvaged %d, %d stolen, %+v left", gs.hold.Cargo.Amount(good), gs.hold.Cargo.Stolen(good), gs.sunk)
	}
	reloaded(t, gs)
}

func TestSunkTraderLeavesCratesInDeepWater(t *testing.T) {
	gs := seaBattle(t)
	good, n := gs.quarry().TraderGood(), gs.quarry().TraderAmount()
	want := (n + 7) / 8
	gs.hold.Cargo.Add(good, gs.hold.Cargo.Capacity())
	sinkAt(t, gs, false)
	if len(gs.sunk) != 1 || !gs.sunk[0].Adrift || gs.sunk[0].crates() != want || gs.nearWreckage() {
		t.Fatalf("%d crates left %+v, want %d afloat", n, gs.sunk, want)
	}
	gs = reloaded(t, gs)
	gs.player.SetSail(sailing.SailFurled)
	gs.hold.Cargo.Remove(good, 5)
	gs.worldTick()
	if gs.sunk[0].crates() != want {
		t.Fatal("picked up crates from the next tile")
	}
	gs.hold.Cargo.Add(good, 5)
	gs.player.SetPos(gs.sunk[0].Pos)
	gs.worldTick()
	if gs.sunk[0].crates() != want {
		t.Fatal("a full hold took more")
	}
	gs.hold.Cargo.Remove(good, 5)
	gs.worldTick()
	if len(gs.sunk) != 0 || gs.hold.Cargo.Stolen(good) != want || !strings.Contains(gs.activeNotice(), "stolen") {
		t.Fatalf("picked up %d stolen, %+v left, said %q", gs.hold.Cargo.Stolen(good), gs.sunk, gs.activeNotice())
	}
}

func TestPiratePlunderIsYours(t *testing.T) {
	gs := pirateDuel(t)
	gs.pirate.Cargo = economy.Manifest{3, 0, 2}
	sinkAt(t, gs, true)
	if len(gs.sunk) != 1 || gs.sunk[0].Stolen || gs.sunk[0].crates() != 2 {
		t.Fatalf("a pirate with 5 crates left %+v", gs.sunk)
	}

	gs = pirateDuel(t)
	gs.pirate.Cargo = economy.Manifest{}
	sinkAt(t, gs, true)
	if len(gs.sunk) != 0 || strings.Contains(gs.activeNotice(), "wreck") {
		t.Fatalf("an empty pirate left %+v, said %q", gs.sunk, gs.activeNotice())
	}
}

func TestPlunderDoesNotLast(t *testing.T) {
	for _, shoal := range []bool{true, false} {
		gs := seaBattle(t)
		sinkAt(t, gs, shoal)
		until := gs.sunk[0].Until
		for gs.clock.CurrentTick() < until-1 {
			gs.calendarAndMarkets()
		}
		if len(gs.sunk) != 1 {
			t.Fatal("gone early")
		}
		gs.calendarAndMarkets()
		if len(gs.sunk) != 0 {
			t.Fatal("still there after its date")
		}
	}
}

func TestPlunderValidation(t *testing.T) {
	gs := seaBattle(t)
	sinkAt(t, gs, true)
	good := gs.sunk[0]
	for name, spoil := range map[string]func(*lostCargo){
		"ashore":     func(w *lostCargo) { w.Pos = gs.towns.GetTowns()[0].GetPos() },
		"empty":      func(w *lostCargo) { w.Goods = economy.Manifest{} },
		"negative":   func(w *lostCargo) { w.Goods[economy.GoodRum] = -1 },
		"no hull":    func(w *lostCargo) { w.Hull = 99 },
		"no date":    func(w *lostCargo) { w.Until = 0 },
		"not marked": func(w *lostCargo) { w.Present = false },
	} {
		s := gs.snapshot()
		s.Sunk[0] = good
		spoil(&s.Sunk[0])
		if _, err := s.restore(gs.logger); err == nil {
			t.Fatalf("accepted a wreck that is %s", name)
		}
	}
	s := gs.snapshot()
	s.Wreckage = good
	if _, err := s.restore(gs.logger); err == nil {
		t.Fatal("took another ship's wreck for your own")
	}
}
