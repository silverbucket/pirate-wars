package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

func TestPirateSightingLadder(t *testing.T) {
	gs, _ := openSea(t)
	p := gs.pirate
	if p == nil {
		t.Fatal("missing pirate on seed 42")
	}
	p.Ship.SetHeading(common.FacingN)
	p.Cargo[economy.GoodRum] = 5
	for _, tc := range []struct {
		tiles int
		title string
		load  bool
	}{
		{15, "", false}, {14, "A sail", false}, {11, "A sail", false}, {10, "Pirate sloop", false}, {9, "Pirate sloop", false}, {8, "Pirate sloop", true}, {7, "Pirate sloop", true}, {6, "Silas Crane", true},
	} {
		p.Ship.SetPos(south(gs, tc.tiles))
		title, detail := gs.pirateReport(gs.pirateRange())
		if title != tc.title || strings.Contains(detail, "Laden") != tc.load || strings.Contains(detail, "Rum") || strings.Contains(detail, "Hook") != (tc.tiles <= hullRange) {
			t.Errorf("at %d tiles, got %q %q", tc.tiles, title, detail)
		}
	}
	for units, band := range map[int]int{0: 0, 1: 1, 4: 1, 5: 2, 9: 2, 10: 3, 20: 3} {
		p.Cargo[economy.GoodRum] = units
		if gs.pirateBand() != band {
			t.Errorf("wrong waterline at %d units", units)
		}
	}
}

func TestPirateLookoutLosesSight(t *testing.T) {
	gs, merchant := openSea(t)
	p := gs.pirate
	if p == nil {
		t.Fatal("missing pirate on seed 42")
	}
	p.Ship.SetPos(south(gs, 8))
	gs.openExamine()
	if strings.Contains(gs.actionBarCaption(), "Silas") {
		t.Fatal("examine named a captain beyond flag range")
	}
	gs.closeExamine()
	p.Ship.SetPos(south(gs, 6))
	gs.pirateContact()
	at, tick := p.LastSight, p.SightTick
	if at != p.Ship.GetPos() || tick != gs.clock.CurrentTick() {
		t.Fatal("lookout failed to mark sighting")
	}
	p.Mode, p.Target = "close", merchant.GetID()
	if gs.pirateClosing() {
		t.Fatal("another captain's chase raised the alarm")
	}
	p.Target = gs.player.GetID()
	gs.openExamine()
	if ViewType != world.ViewTypeExamine || ExamineData.GetFocusedEntity().GetID() != p.Ship.GetID() || gs.selectedContact() != nil {
		t.Fatal("spyglass missed pirate or offered merchant actions")
	}
	title, detail, note := gs.pirateLookout()
	if title != "Silas Crane" || !strings.Contains(detail, "Hook") || !strings.Contains(note, "your cargo") {
		t.Fatal(title, detail, note)
	}
	gs.closeExamine()
	gs.world.SetPositionType(south(gs, 2), common.TerrainTypeHighland)
	gs.clock.Tick()
	p.Ship.SetPos(south(gs, 5))
	gs.pirateContact()
	if gs.pirateRange() <= sailRange || p.LastSight != at || p.SightTick != tick {
		t.Fatal("tracked a pirate through land")
	}
	for _, n := range gs.visibleNPCs() {
		if n.GetID() == p.Ship.GetID() {
			t.Fatal("showed a pirate behind an island")
		}
	}
}
