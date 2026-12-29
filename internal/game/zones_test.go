package game

import (
	"image"
	"testing"

	"pirate-wars/internal/common"

	"go.uber.org/zap"
)

func TestZoneTiesUsePortID(t *testing.T) {
	// Number the ports in reverse ID order. From the central berth the two
	// ends tie for fourth rank, and the west port has the lower ID.
	gs := testChart(t, "5~~~4~~~3~~~2~~~1", "~~~~~~~~P~~~~~~~~")
	gs.startingBerth = gs.player.GetPos()
	if gs.zoneAt(at(0, 0)) != homeWaters || gs.zoneAt(at(16, 0)) != tradeLanes {
		t.Fatal("port rank tie ignored the lower ID")
	}
	// Moving the opening berth to the east puts the west port in the
	// trade lanes. The water between it and port 4 must also favour port 5.
	gs.startingBerth = at(15, 1)
	gs.zones = nil
	if gs.zoneAt(at(2, 1)) != tradeLanes || gs.zoneAt(at(3, 1)) != homeWaters {
		t.Fatal("equidistant water assigned to the wrong port")
	}
}

func TestSeaZonesFollowWaterAroundHeadland(t *testing.T) {
	gs := testChart(t,
		"1#~~~~2~~~~~3~~~~~4~~~~~5",
		"~#~~~~~~~~~~~~~~~~~~~~~P~",
		"~#~~~~~~~~~~~~~~~~~~~~~~~",
		"~#~~~~~~~~~~~~~~~~~~~~~~~",
		"~#~~~~~~~~~~~~~~~~~~~~~~~",
		"~~~~~~~~~~~~~~~~~~~~~~~~~")
	gs.startingBerth = gs.player.GetPos()
	if gs.zoneAt(at(0, 1)) != tradeLanes || gs.zoneAt(at(1, 1)) != unzoned || gs.zoneAt(at(2, 1)) != homeWaters {
		t.Fatal("zone crossed land instead of rounding the headland")
	}
}

func TestSeaZonesSurviveReload(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	var counts [4]int
	for _, p := range gs.towns.GetTowns() {
		counts[gs.zoneAt(p.GetPos())]++
	}
	if counts != [4]int{0, 7, 16, 7} || gs.zoneAt(gs.player.GetPos()) != homeWaters {
		t.Fatalf("port ranks %v", counts)
	}
	for x := range common.WorldRows {
		for y := range common.WorldCols {
			pos := at(x, y)
			if gs.world.InOcean(pos) && gs.zoneAt(pos) == unzoned {
				t.Fatalf("no zone at %v", pos)
			}
		}
	}
	// Move the player before restoring. A chart ranked from the current ship
	// position instead of the original berth would now swap home and pirate.
	occupancy := gs.buildOccupancy()
	for x := range common.WorldRows {
		for y := range common.WorldCols {
			pos := at(x, y)
			if gs.zoneAt(pos) == pirateWaters && gs.world.InOcean(pos) && !occupancy.IsOccupied(pos, gs.player.GetID()) {
				gs.player.SetPos(pos)
				loaded, err := gs.snapshot().restore(gs.logger)
				if err != nil {
					t.Fatal(err)
				}
				if loaded.zoneAt(pos) != pirateWaters || *gs.zones != *loaded.zones {
					t.Fatal("zone boundaries changed at sea")
				}
				return
			}
		}
	}
	t.Fatal("no open water in pirate waters")
}

func TestChartLastPixelSelectsLastTile(t *testing.T) {
	gs := testChart(t, "P~~~1")
	corner := gs.chartWaterBounds().Max.Sub(image.Pt(1, 1))
	gs.tapChart(corner)
	want := common.Coordinates{X: gs.world.Sea().Side - 1, Y: gs.world.Sea().Side - 1}
	if gs.chartCursor == nil || *gs.chartCursor != want {
		t.Fatalf("last pixel selected %v, want %v", gs.chartCursor, want)
	}
}
