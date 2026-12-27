package game

import (
	"reflect"
	"slices"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func TestPortRoute(t *testing.T) {
	// Both ports share the berth at (8,4).
	gs := testChart(t,
		"##########",
		"#~~~~~~~~#",
		"#~~~~~~~~#",
		"#~~~~~~~~1",
		"#P~~T~~~~2",
		"#~~~~~~~~#",
		"#~~~~~~~~#",
		"#~~~~~~~~#",
		"##########",
	)
	start, ship := at(1, 4), at(4, 4)
	target := &gs.towns.GetTowns()[1]
	gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingE, 2)
	for _, avoid := range []bool{false, true} {
		route := gs.portRoute(target.GetID(), avoid)
		if len(route) == 0 || route[len(route)-1] != at(8, 5) {
			t.Fatalf("avoid=%t, want unambiguous berth (8,5), got %v", avoid, route)
		}
		if !slices.Equal(route, gs.portRoute(target.GetID(), avoid)) {
			t.Fatal("identical conditions produced different courses")
		}
		from := start
		for _, p := range route {
			if !common.IsPositionAdjacent(from, p) || !gs.world.IsPassableByBoat(p) || p == ship || (avoid && common.IsPositionAdjacent(ship, p)) {
				t.Fatalf("avoid=%t, unsafe step %v to %v", avoid, from, p)
			}
			from = p
		}
	}

	gs.npcs.GetList()[0].SetPos(at(7, 5))
	if gs.portRoute(target.GetID(), true) != nil || gs.portRoute(target.GetID(), false) == nil {
		t.Fatal("only Avoid should rule out the berth next to the ship")
	}
	// With the wind blowing west, tack diagonally rather than sailing in
	// irons. Leave a deep passage on both sides of a shallow tile.
	gs.npcs = npc.TestNpcsWith()
	gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingW, 2)
	shoal := at(3, 4)
	gs.world.SetPositionType(shoal, common.TerrainTypeShallowWater)
	route := gs.portRoute(target.GetID(), false)
	if len(route) == 0 || slices.Contains(route, shoal) {
		t.Fatalf("expected a deep-water route, got %v", route)
	}
	from := start
	for _, p := range route {
		if p.Y == from.Y && p.X > from.X {
			t.Fatalf("steered straight into the wind on route %v", route)
		}
		from = p
	}
	for y := 1; y <= 7; y++ {
		gs.world.SetPositionType(at(5, y), common.TerrainTypeRock)
	}
	if gs.portRoute(target.GetID(), false) != nil {
		t.Fatal("plotted a passage across land")
	}
	gs.player.SetPos(at(8, 5))
	if route := gs.portRoute(target.GetID(), false); route == nil || len(route) != 0 {
		t.Fatalf("already dockable, got %v", route)
	}
}

func TestShortestPassageKeepsClearance(t *testing.T) {
	gs := testChart(t,
		"##########",
		"#P~~~~~~~#",
		"#~~~~~~~~#",
		"#~~~~~~~~#",
		"#~~~~~~~~#",
		"#~~~~~~~~#",
		"#~~~~~~~~#",
		"#~~~~~~~~#",
		"#~~~~~~~~#",
		"#########1",
	)
	port := &gs.towns.GetTowns()[0]
	gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingNW, 2)

	// Seven diagonal steps sail straight into the wind. Tacking is faster.
	short := gs.shortPortRoute(port.GetID(), false)
	tacks := gs.portRoute(port.GetID(), false)
	if len(short) != 7 || len(tacks) <= len(short) || gs.passageTicks(short) <= gs.passageTicks(tacks) {
		t.Fatalf("want shorter and slower direct route, got %v versus %v", short, tacks)
	}

	gs.company.Officers[0].XP = 1
	gs.course = shipCourse{Active: true, Short: true, PortID: port.GetID(), Route: slices.Clone(short)}
	gs.revisePassage()
	if !slices.Equal(gs.course.Route, short) {
		t.Fatal("navigator overrode the captain's choice of the shortest route")
	}

	// To pass the trader, the two axes must diverge by one tile in
	// Passage or three under Avoid. Each costs one extra step.
	gs.npcs = npc.TestNpcsWith(npc.Npc{})
	gs.npcs.GetList()[0].SetPos(at(4, 4))
	if path := gs.shortPortRoute(port.GetID(), false); len(path) != 8 {
		t.Fatalf("expected one step around traffic, got %v", path)
	}
	if path := gs.shortPortRoute(port.GetID(), true); len(path) != 10 {
		t.Fatalf("expected three steps for clearance, got %v", path)
	}
}

func TestNavigatorAdaptsToWindAfterReload(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	// Seed 0 benefits from changing tack after the save.
	gs := newVoyage(zap.NewNop().Sugar(), 0)
	mate := &gs.company.Officers[0]
	mate.XP = 1
	for _, key := range []string{"Enter", "J", "Escape", "N"} {
		gs.handleKeyPress(key)
	}
	if !gs.course.Active {
		t.Fatal(gs.activeNotice())
	}
	for range 12 {
		gs.processTick()
	}
	save := gs.snapshot()
	restore := func() *GameState {
		g, err := save.restore(gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		g.handleKeyPress("Space")
		return g
	}
	replay, ordinary := restore(), restore()
	// Same ship and Navigator, but nobody reads the wind shifts.
	ordinary.company.CaptainPlots = true
	if ordinary.playerSailing() != gs.playerSailing() {
		t.Fatal("different sailing conditions")
	}
	for _, g := range []*GameState{gs, replay, ordinary} {
		for range 1000 {
			if !g.course.Active {
				break
			}
			g.processTick()
		}
		if g.course.Active || g.adjacentDockTown() != g.markedPort() || g.flagship.H != 100 {
			t.Fatal("unsafe arrival")
		}
	}
	if gs.clock.CurrentTick() >= ordinary.clock.CurrentTick() || !reflect.DeepEqual(gs.snapshot(), replay.snapshot()) {
		t.Fatalf("arrival ticks: reader %d, replay %d, ordinary %d", gs.clock.CurrentTick(), replay.clock.CurrentTick(), ordinary.clock.CurrentTick())
	}
}

func TestPortCourseLooksAheadAndWaitsForBerth(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	// Three traders wait out of the way until the test needs them.
	gs := testChart(t,
		"##########",
		"#T~~~~~~~#",
		"#~~~~~~~~#",
		"#~~~~~~~~#",
		"#P~~~~~~~1",
		"#~~~~~~~~#",
		"#~~~~~~~~#",
		"#T~~~~~~T#",
		"##########",
	)
	gs.company.Officers[0].XP = 1
	gs.sailingCfg.NPCSkipPercent = 100
	gs.wind = sailing.NewFixedWind(gs.sailingCfg, common.FacingE, 2)
	port := &gs.towns.GetTowns()[0]
	ships := gs.npcs.GetList()
	path := gs.portRoute(port.GetID(), false)
	gs.course = shipCourse{PortID: port.GetID(), Route: path, Active: true}
	ships[0].SetPos(path[2])
	if !gs.clearPassage() || slices.Contains(gs.course.Route, path[2]) {
		t.Fatal("missed traffic three tiles ahead")
	}
	ships[0].SetPos(gs.course.Route[len(gs.course.Route)-1])
	gs.player.SetPos(at(7, 4))
	gs.course.Route = []common.Coordinates{ships[0].GetPos()}
	if !gs.clearPassage() || gs.course.Route[0] == ships[0].GetPos() {
		t.Fatal("failed to choose a free berth")
	}
	for i := range 3 {
		ships[i].SetPos(at(8, 3+i))
	}
	gs.processTick()
	if !gs.course.Active || gs.course.Waiting != 1 || gs.player.GetSail() != sailing.SailFurled {
		t.Fatal("did not wait safely with all berths occupied")
	}
	ships[1].SetPos(at(4, 4))
	for range 20 {
		if !gs.course.Active {
			break
		}
		gs.processTick()
	}
	if gs.course.Active || gs.player.GetPos() != at(8, 4) || gs.flagship.H != 100 {
		t.Fatal("did not resume into the free berth", gs.player.GetPos())
	}
}
