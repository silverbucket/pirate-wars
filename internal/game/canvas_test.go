package game

import (
	"image"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/window"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

var windowSizes = []image.Point{{1280, 800}, {1512, 875}, {1920, 1080}, {1280, 1400}, {2560, 1440}, {3440, 1440}, {1024, 640}}

// The views share package globals, so every test here puts the window back.
func resizeFor(t *testing.T, gs *GameState, size image.Point) {
	t.Helper()
	view := ViewType
	t.Cleanup(func() {
		ViewType = world.ViewTypeMainMap
		gs.Layout(window.Page.Width, window.Page.Height)
		ViewType = view
	})
	gs.Layout(size.X, size.Y)
}

func TestSeaFillsTheWindowBesideTheHelm(t *testing.T) {
	for _, size := range windowSizes {
		ViewType = world.ViewTypeMainMap
		gs := mainMapGameState()
		resizeFor(t, gs, size)
		w, h := gs.Layout(size.X, size.Y)
		screen := image.Rect(0, 0, w, h)
		if actionBarRect.Dx() != w || actionBarRect.Max.Y != h || sidePanelRect.Max.X != w || sidePanelRect.Max.Y != actionBarRect.Min.Y || viewportRect.Max.X != sidePanelRect.Min.X {
			t.Errorf("%v: the deck does not frame a %dx%d canvas", size, w, h)
		}
		if sidePanelRect.Dx() != 232 || actionBarRect.Dy() != 76 {
			t.Errorf("%v: the instruments changed size", size)
		}
		if got := window.ViewPort.Dimensions; got.Width != viewportRect.Dx() || got.Height != viewportRect.Dy() {
			t.Errorf("%v: the lookout sees %v but the sea is drawn at %v", size, got, viewportRect)
		}
		for i, b := range gs.buttons {
			if !b.rect.In(screen) || i > 0 && b.rect.Overlaps(gs.buttons[i-1].rect) {
				t.Errorf("%v: button %q is misplaced at %v", size, b.label, b.rect)
			}
		}
		for _, b := range gs.sideCommands() {
			if strings.HasPrefix(b.label, " (") {
				t.Errorf("%v: a side button shows only its key, %q", size, b.label)
			}
			if b.rect.Min.X < sidePanelRect.Min.X || b.rect.Max.X > sidePanelRect.Max.X {
				t.Errorf("%v: %q left the side panel", size, b.label)
			}
		}
	}
}

func TestSeaStaysInsideTheLookoutsRange(t *testing.T) {
	gs := mainMapGameState()
	ViewType = world.ViewTypeMainMap
	resizeFor(t, gs, image.Pt(5120, 2880))
	at := common.Coordinates{X: 140, Y: 140}
	r := window.GetViewportRegion(at, common.WideSea.Side)
	for _, corner := range []common.Coordinates{{X: r.X, Y: r.Y}, {X: r.X + r.Cols - 1, Y: r.Y + r.Rows - 1}} {
		if d := tilesApart(at, corner); d > sailRange {
			t.Errorf("the view reaches %d tiles, past the lookout's %d", d, sailRange)
		}
	}
}

func TestChartFitsBetweenItsColumns(t *testing.T) {
	for _, size := range windowSizes {
		ViewType = world.ViewTypeMiniMap
		gs := mainMapGameState()
		resizeFor(t, gs, size)
		chart, column := gs.minimapBounds(), gs.portRow(5)
		if !chart.In(overlayRegion()) || column.Min.X < 0 || column.Max.X >= chart.Min.X || sidePanelRect.Min.X-chart.Max.X < chartColumn-1 {
			t.Errorf("%v: chart %v crowds the port list %v or the course", size, chart, column)
		}
	}
}

// Battles, scenes and the title are painted at one size. Opening one must not
// change what the ship can see, or a chase could end behind it.
func TestFullWindowPagesKeepTheSeaView(t *testing.T) {
	gs := mainMapGameState()
	ViewType = world.ViewTypeMainMap
	resizeFor(t, gs, image.Pt(1920, 1080))
	sea := window.GetViewportRegion(common.Coordinates{X: 140, Y: 140}, common.WideSea.Side)
	for _, view := range []int{world.ViewTypeTitle, world.ViewTypeBattle, world.ViewTypeScene, world.ViewTypeShips} {
		ViewType = view
		if canvas == gs.wantedCanvas() {
			t.Fatal("drew a page on the sea's canvas")
		}
		canvas = window.Page // Skip the buttons, which need a battle or a scene.
		if w, h := gs.Layout(1920, 1080); w != 1280 || h != 800 {
			t.Errorf("view %d is laid out at %dx%d", view, w, h)
		}
		if got := window.GetViewportRegion(common.Coordinates{X: 140, Y: 140}, common.WideSea.Side); got != sea {
			t.Errorf("view %d changed the sea view from %v to %v", view, sea, got)
		}
		ViewType = world.ViewTypeMainMap
		gs.Layout(1920, 1080)
	}
}

func TestTheQuayFillsItsPage(t *testing.T) {
	keepView(t)
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ViewType = world.ViewTypeMainMap
	gs.enterDock(gs.adjacentDockTown())
	gs.openFleet()
	resizeFor(t, gs, image.Pt(1920, 1080))
	if canvas != window.Page {
		t.Fatalf("the quay is painted for %v but laid out at %v", window.Page, canvas)
	}
	gs.openDockPage(dockPageMenu)
	if gs.Layout(1920, 1080); canvas == window.Page {
		t.Fatal("the harbour kept the quay's canvas")
	}
}

func TestTheTavernFillsItsPage(t *testing.T) {
	gs := tavernVisit(t)
	resizeFor(t, gs, image.Pt(1920, 1080))
	if canvas != window.Page {
		t.Fatalf("the tavern is painted for %v but laid out at %v", window.Page, canvas)
	}
	gs.openDockPage(dockPageMenu)
	if gs.Layout(1920, 1080); canvas == window.Page {
		t.Fatal("the harbour kept the tavern's canvas")
	}
}

func TestResizingKeepsTheKeyboardOnItsButton(t *testing.T) {
	ViewType = world.ViewTypeQuitConfirm
	gs := mainMapGameState()
	gs.Layout(1280, 800)
	gs.refreshActionBar()
	gs.menuFocus = gs.buttons[0].rect
	resizeFor(t, gs, image.Pt(1920, 1080))
	if gs.menuFocus != gs.buttons[0].rect {
		t.Fatalf("focus stayed at %v while the button moved to %v", gs.menuFocus, gs.buttons[0].rect)
	}
}

// A larger screen shows more sea but tells no more about it.
func TestExamineRangeIgnoresTheWindow(t *testing.T) {
	for _, size := range windowSizes {
		gs, ship := openSea(t)
		resizeFor(t, gs, size)
		for _, tc := range []struct {
			glass, tiles int
			reach        bool
		}{{0, 8, true}, {0, 9, false}, {1, 10, true}, {1, 11, false}} {
			gs.company.Spyglass = tc.glass
			at := gs.player.GetPos()
			for _, pos := range []common.Coordinates{{X: at.X + tc.tiles, Y: at.Y}, {X: at.X, Y: at.Y - tc.tiles}} {
				ship.SetPos(pos)
				ViewType = world.ViewTypeMainMap
				gs.openExamine()
				found := false
				for range ExamineData.Count() { // Ports in range are listed too.
					found = found || ExamineData.GetFocusedEntity().GetID() == ship.GetID()
					ExamineData.FocusRight()
				}
				if found != tc.reach {
					t.Errorf("%v: glass %d examined a ship at %d tiles: %v", size, tc.glass, tc.tiles, found)
				}
				gs.closeExamine()
				gs.pursuit = pursuit{ID: ship.GetID()}
				gs.bounty = bounty{Ship: ship.GetID()}
				if (gs.quarry() != nil) != tc.reach || (gs.bountyInSight() != nil) != tc.reach {
					t.Errorf("%v: a chase or bounty reaches a different distance at %d tiles", size, tc.tiles)
				}
				gs.pursuit, gs.bounty = pursuit{}, bounty{}
			}
		}
	}
}

// Past hullRange a pirate, a patrol and a merchant must look the same: an
// unmarked hull under a board that says only a sail.
func TestLargeWindowKeepsFarShipsUnknown(t *testing.T) {
	gs, ship := openSea(t)
	resizeFor(t, gs, image.Pt(1920, 1080))
	at := gs.player.GetPos()
	for i, p := range gs.pirates {
		p.Ship.SetPos(common.Coordinates{X: at.X + hullRange + 1, Y: at.Y + i})
	}
	ship.SetPos(common.Coordinates{X: at.X - hullRange - 1, Y: at.Y})
	look(gs, 1)
	if s := gs.sighted.sails; len(s) != 1 || s[0].title != "A sail" {
		t.Fatalf("the merchant's board reads %+v", s)
	}
	if title, _ := gs.pirateReport(gs.pirateRange()); title != "A sail" {
		t.Fatalf("the pirate's board reads %q", title)
	}
	plain := map[string]bool{}
	for _, n := range gs.visibleNPCs() {
		_, plain[n.GetID()] = n.(world.Distant)
	}
	if !plain[ship.GetID()] {
		t.Fatal("drew a merchant's flag past the lookout's range")
	}
	for _, p := range gs.pirates {
		if !plain[p.Ship.GetID()] {
			t.Fatalf("%s is missing or shows a flag past the lookout's range", p.Ship.GetName())
		}
	}
	ship.SetPos(common.Coordinates{X: at.X - nakedEye, Y: at.Y})
	look(gs, 1)
	if len(gs.sighted.sails) != 0 {
		t.Fatal("kept the board on a ship close enough to examine")
	}
}

func TestOldSaveDropsAChaseOutOfRange(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ship := &gs.npcs.GetList()[0]
	gs.pursuit = pursuit{ID: ship.GetID()}
	if tilesApart(gs.player.GetPos(), ship.GetPos()) <= nakedEye {
		t.Fatal("setup: the first trader starts too close")
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil || loaded.pursuit.ID != "" {
		t.Fatalf("chase %+v, error %v", loaded, err)
	}
}
