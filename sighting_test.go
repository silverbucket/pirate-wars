package main

import (
	"reflect"
	"strings"
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/town"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
	"go.uber.org/zap"
)

// openSea gives one merchant to look for and nothing else within 25 tiles.
func openSea(t *testing.T) (*GameState, *npc.Npc) {
	t.Helper()
	old := ViewType
	t.Cleanup(func() { ViewType = old })
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.paused = false
	at := common.Coordinates{X: 400, Y: 400}
	for x := at.X - 25; x <= at.X+25; x++ {
		for y := at.Y - 25; y <= at.Y+25; y++ {
			gs.world.SetPositionType(common.Coordinates{X: x, Y: y}, common.TerrainTypeDeepWater)
		}
	}
	gs.player.SetPos(at)
	ships := gs.npcs.GetList()
	for i := range ships {
		ships[i].SetPos(common.Coordinates{X: 1, Y: 1})
	}
	return gs, &ships[0]
}

func south(gs *GameState, tiles int) common.Coordinates {
	at := gs.player.GetPos()
	at.Y += tiles
	return at
}

func look(gs *GameState, frames int) {
	for range frames {
		gs.tickSightings()
	}
}

func TestSailMarkerNeedsDistanceAndClearWater(t *testing.T) {
	gs, ship := openSea(t)
	for tiles, want := range map[int]int{1: 0, 5: 0, 7: 1, 14: 1, 15: 0} {
		ship.SetPos(south(gs, tiles))
		look(gs, 1)
		if len(gs.sighted.sails) != want {
			t.Errorf("%d tiles: %d markers, want %d", tiles, len(gs.sighted.sails), want)
		}
	}
	ship.SetPos(south(gs, 12))
	gs.world.SetPositionType(south(gs, 6), common.TerrainTypeHighland)
	look(gs, 1)
	if len(gs.sighted.sails) != 0 {
		t.Error("saw a sail through an island")
	}
}

func TestAtMostThreeNearestSails(t *testing.T) {
	gs, _ := openSea(t)
	ships := gs.npcs.GetList()
	for i, tiles := range []int{14, 9, 12, 8, 10} {
		ships[i].SetPos(south(gs, tiles))
	}
	look(gs, 1)
	var got []string
	for _, s := range gs.sighted.sails {
		got = append(got, s.id)
	}
	if want := []string{ships[3].GetID(), ships[1].GetID(), ships[4].GetID()}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestLadderTellsMoreAsTheyClose(t *testing.T) {
	gs, ship := openSea(t)
	ship.SetTestState("Crowther", gs.towns.GetTowns()[0], economy.GoodRum, gs.economyCfg.TraderCargoMax)
	for _, rung := range []struct {
		tiles int
		want  string
	}{{14, "A sail"}, {11, "A sail"}, {10, "A merchant"}, {8, "Merchant, sits low"}, {6, ship.GetFlag() + " merchant"}} {
		ship.SetPos(south(gs, rung.tiles))
		look(gs, 1)
		if got := gs.sighted.sails[0].title; got != rung.want {
			t.Errorf("%d tiles: %q, want %q", rung.tiles, got, rung.want)
		}
	}
	look(gs, nameDelay)
	if got := gs.sighted.sails[0].title; got != "Crowther" {
		t.Errorf("no name after a second look: %q", got)
	}
	ship.SetTestState("Crowther", gs.towns.GetTowns()[0], economy.GoodRum, 0)
	ship.SetPos(south(gs, 8))
	look(gs, 1)
	if got := gs.sighted.sails[0].title; got != "Merchant, rides high" {
		t.Errorf("empty hold: %q", got)
	}
}

func TestLookoutKeepsQuiet(t *testing.T) {
	gs, ship := openSea(t)
	ship.SetPos(south(gs, 9))
	look(gs, 1000)
	if gs.sighted.line != "" {
		t.Fatalf("spoke of a stranger: %s", gs.sighted.line)
	}

	// A bounty is worth a word, once between ports.
	gs.bounty = bounty{Ship: ship.GetID()}
	ship.SetPos(south(gs, 11))
	look(gs, 1)
	if gs.sighted.line != "" {
		t.Fatal("named a captain from too far away")
	}
	ship.SetPos(south(gs, 9))
	look(gs, 1)
	if !strings.Contains(gs.sighted.line, ship.GetName()) || !strings.Contains(gs.sighted.line, "south") {
		t.Fatalf("line %q", gs.sighted.line)
	}
	gs.sighted.line = ""
	for range 3 {
		ship.SetPos(south(gs, 20))
		look(gs, speechGap)
		ship.SetPos(south(gs, 9))
		look(gs, 1)
	}
	if gs.sighted.line != "" {
		t.Fatal("announced the same ship twice in one crossing")
	}

	// Hunting, a second ship waits its turn.
	other := &gs.npcs.GetList()[1]
	gs.course.Active, gs.course.Order = true, "Hunt"
	gs.sighted = sightings{}
	look(gs, 1)
	other.SetPos(south(gs, 12))
	gs.sighted.line = ""
	look(gs, speechGap-1)
	if gs.sighted.line != "" {
		t.Fatal("two lines within ten seconds")
	}
	look(gs, 1)
	if gs.sighted.line == "" {
		t.Fatal("the second hunted sail never got its line")
	}

	ViewType = world.ViewTypeDock
	look(gs, 1)
	if len(gs.sighted.spoken) != 0 {
		t.Fatal("a new crossing should start fresh")
	}
}

// The same orders must give the same voyage whether or not anyone looks.
func TestSightingsNeverChangeTheVoyage(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	spoke := false
	sail := func(watching bool) (voyageSave, int) {
		ViewType = world.ViewTypeMainMap
		gs := newVoyage(zap.NewNop().Sugar(), 42)
		gs.paused = false
		// Pay attention to every ship, so the voice is part of the check.
		gs.course.Order = "Hunt"
		gs.bounty = bounty{Ship: gs.npcs.GetList()[0].GetID()}
		gs.player.SetSail(sailing.SailHalf)
		sails := 0
		for tick := range 400 {
			if tick%40 == 0 { // Bring a ship over the horizon.
				at := gs.player.GetPos()
				at.Y -= 9
				if gs.world.IsPassableByBoat(at) {
					gs.npcs.GetList()[tick/40].SetPos(at)
				}
			}
			gs.resolveSailingTick()
			gs.clock.Tick()
			if watching {
				before := gs.travelRate
				gs.course.Active = true
				look(gs, 15)
				gs.course.Active = false
				spoke = spoke || gs.sighted.line != ""
				sails += len(gs.sighted.sails)
				if gs.travelRate != before || gs.paused {
					t.Fatal("a sail changed the speed of the voyage")
				}
			}
		}
		return gs.snapshot(), sails
	}
	with, seen := sail(true)
	without, _ := sail(false)
	if seen == 0 || !spoke {
		t.Fatal("setup: no sail came near, or nobody spoke")
	}
	if !reflect.DeepEqual(with, without) {
		t.Fatal("looking changed the voyage")
	}
}

func TestSailBoardsStayReadable(t *testing.T) {
	gs, _ := openSea(t)
	ships := gs.npcs.GetList()
	gs.settings.ReducedMotion = true
	for _, bearing := range []common.Coordinates{{X: 0, Y: 9}, {X: 0, Y: -9}, {X: 13, Y: 0}, {X: -13, Y: 0}, {X: 13, Y: 13}} {
		at := gs.player.GetPos()
		for i := range maxSails {
			ships[i].SetPos(common.Coordinates{X: at.X + bearing.X, Y: at.Y + bearing.Y})
			ships[i].AppointCaptain(longestCaptains(1)[0])
		}
		gs.bounty = bounty{Ship: ships[0].GetID()}
		gs.sighted = sightings{}
		look(gs, 1)
		strip, _, _ := gs.lookoutStrip()
		boards := gs.sailBoards()
		if len(boards) != maxSails || strip.Empty() != (bearing.X != 0) {
			t.Fatalf("setup: %d boards, strip %v at %v", len(boards), strip, bearing)
		}
		for i, r := range boards {
			if !r.In(overlayRegion()) || r.Overlaps(strip) {
				t.Errorf("%v: board %v leaves the view or covers the words", bearing, r)
			}
			for _, other := range boards[:i] {
				if r.Overlaps(other) {
					t.Errorf("%v: boards overlap", bearing)
				}
			}
		}
	}
}

// aim points the camera at the player, as one drawn frame would.
func aim(gs *GameState) {
	dst := ebiten.NewImage(viewportRect.Dx(), viewportRect.Dy())
	defer dst.Deallocate()
	gs.world.Draw(dst, gs.player, nil, ExamineData.GetFocusedEntity(), world.Motion{})
}

func TestBoardsPointTheRightWay(t *testing.T) {
	gs, ship := openSea(t)
	aim(gs)
	gs.settings.ReducedMotion = true
	mid := overlayRegion().Max.Div(2)
	for _, want := range []struct{ dx, dy int }{{0, -9}, {0, 9}, {12, 0}, {-12, 0}} {
		at := gs.player.GetPos()
		ship.SetPos(common.Coordinates{X: at.X + want.dx, Y: at.Y + want.dy})
		look(gs, 1)
		got := gs.sighted.sails[0].at.Sub(mid)
		if want.dx*got.X < 0 || want.dy*got.Y < 0 || want.dx != 0 && max(got.X, -got.X) < 300 || want.dy != 0 && max(got.Y, -got.Y) < 200 {
			t.Errorf("ship at %+v has its board at %v from the centre", want, got)
		}
		if board := gs.sailBoards()[0]; !board.In(overlayRegion()) {
			t.Errorf("board %v runs off the view", board)
		}
	}
}

func TestHuntedAcquaintanceKeepsTheirLine(t *testing.T) {
	gs, ship := openSea(t)
	gs.course.Active, gs.course.Order = true, "Hunt"
	gs.bounty = bounty{Ship: ship.GetID()}
	ship.SetPos(south(gs, 13))
	look(gs, 1)
	if gs.sighted.line != "" {
		t.Fatalf("spent the bounty's line on a stranger's: %s", gs.sighted.line)
	}
	ship.SetPos(south(gs, 9))
	look(gs, 1)
	if !strings.Contains(gs.sighted.line, ship.GetName()) {
		t.Fatalf("bounty not named: %q", gs.sighted.line)
	}
}

func TestReleasedShipIsNotGreetedAtOnce(t *testing.T) {
	gs := strike(t)
	readScene(gs)
	gs.handleKeyPress("3")
	readScene(gs)
	rival := gs.npcs.GetByID(func() string {
		for i, s := range gs.npcs.GetList() {
			if s.Response() == npc.SafePassage {
				return gs.npcs.GetList()[i].GetID()
			}
		}
		return ""
	}())
	if rival == nil || !rival.RemembersRelease(gs.company.Command.ID) {
		t.Fatal("setup: nobody was released")
	}
	if gs.acquaintance(rival) {
		t.Fatal("greets a ship that has only just left")
	}
}

func TestNoWordsAreLostBesideAPort(t *testing.T) {
	gs, ship := openSea(t)
	at := gs.player.GetPos()
	port := town.NewTownForTest(common.Coordinates{X: at.X, Y: at.Y - 1}, gs.economyCfg)
	towns := gs.towns
	gs.towns = town.TestTownsWith(port)
	gs.bounty = bounty{Ship: ship.GetID()}
	ship.SetPos(south(gs, 9))
	if gs.adjacentDockTown() == nil {
		t.Fatal("setup: not beside a port")
	}
	look(gs, 1)
	if gs.sighted.line != "" {
		t.Fatal("spoke where nobody could see it")
	}
	gs.towns = towns
	look(gs, 1)
	if gs.sighted.line == "" {
		t.Fatal("the line was lost beside the port")
	}
}

func TestGuideCoversNothing(t *testing.T) {
	gs, ship := openSea(t)
	aim(gs)
	gs.guided = true
	gs.settings.ReducedMotion = true
	gs.bounty = bounty{Ship: ship.GetID()}
	at := gs.player.GetPos()
	ship.SetPos(common.Coordinates{X: at.X - 5, Y: at.Y + 9})
	look(gs, 1)
	strip, _, _ := gs.lookoutStrip()
	if !gs.showGuide() || strip.Empty() {
		t.Fatal("setup: no guide or no words")
	}
	if strip.Overlaps(gs.guideRect()) || gs.sailBoards()[0].Overlaps(gs.guideRect()) || gs.sailBoards()[0].Overlaps(strip) {
		t.Fatal("the guide hides a sail or the lookout")
	}
}

func TestBoardsKeepTheirOrder(t *testing.T) {
	gs, a := openSea(t)
	b := &gs.npcs.GetList()[1]
	a.SetPos(south(gs, 9))
	b.SetPos(south(gs, 11))
	look(gs, 1)
	a.SetPos(south(gs, 12))
	look(gs, 1)
	if gs.sighted.sails[0].id != a.GetID() {
		t.Fatal("boards swapped places")
	}
}
