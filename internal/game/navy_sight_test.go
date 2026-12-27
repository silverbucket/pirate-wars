package game

import (
	"testing"

	"pirate-wars/internal/common"
)

func TestNavyLookout(t *testing.T) {
	gs, _ := openSea(t)
	station := berthAtFlag(t, gs, "English")
	from := gs.player.GetPos()
	for d := 1; d <= 14; d++ {
		gs.world.SetPositionType(south(gs, d), common.TerrainTypeDeepWater)
	}
	gs.changeStanding("Dutch", 60)
	if gs.navyHint() == "" {
		t.Fatal("no course to a nearby allied station")
	}
	gs.navy = newNavalPatrol(station, south(gs, 14))
	for _, tc := range []struct {
		d    int
		name string
		help bool
	}{
		{15, "", false}, {14, "A sail", false}, {10, "Navy patrol", false}, {7, "Navy patrol", false}, {3, "English navy", true},
	} {
		gs.navy.SetPos(south(gs, tc.d))
		name, hint := gs.navyReport(gs.navyRange())
		if name != tc.name || (hint != "") != tc.help {
			t.Fatalf("%d from %v: %q %q", tc.d, from, name, hint)
		}
	}
	gs.changeStanding("Dutch", -1)
	if gs.navyHint() != "" {
		t.Fatal("promised help after losing ally standing")
	}
	gs.world.SetPositionType(south(gs, 2), common.TerrainTypeHighland)
	if gs.navyRange() <= sailRange {
		t.Fatal("sighted a patrol through land")
	}
}
