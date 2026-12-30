package game

import (
	"image"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"
)

func TestTownLandmarks(t *testing.T) {
	gs := powderCrossing(t)
	press(gs, "Enter")
	seen := map[landmarks]bool{}
	for _, size := range windowSizes {
		resizeFor(t, gs, size)
		for _, flag := range common.Flags {
			gs.dockTown.Occupy(flag.Name)
			for range 8 {
				gs.seed++
				gs.refreshActionBar()
				scene, tile := gs.backdrop()
				skull := scene == "harbor" && tile == 1 || scene == "island" && tile != 1
				if skull != (flag.Name == "Pirate") {
					t.Fatalf("%s port got %s painting %d", flag.Name, scene, tile)
				}
				seen[gs.townLandmarks()] = true
				checkWaterfront(t, gs)
				gs.dockPage = dockPageTavern
				if _, inn := gs.backdrop(); inn == 0 && flag.Name != "Pirate" {
					t.Fatalf("skull flag in a %s tavern", flag.Name)
				}
				gs.dockPage = dockPageMenu
			}
		}
	}
	if len(seen) != len(harbours) {
		t.Fatal("some harbours were not visited")
	}
}

func checkWaterfront(t *testing.T, gs *GameState) {
	t.Helper()
	if len(gs.auxTargets) > 0 {
		t.Fatal("invisible landing page targets")
	}
	bounds := image.Rect(0, 0, canvas.Width, canvas.Height)
	for i, b := range gs.buttons {
		if !b.rect.In(bounds) || b.action == nil {
			t.Fatalf("unreachable %s at %s", b.label, b.rect)
		}
		for _, c := range gs.buttons[:i] {
			if b.rect.Overlaps(c.rect) {
				t.Fatalf("overlap in %v: %s %v and %s %v", gs.townLandmarks(), b.label, b.rect, c.label, c.rect)
			}
		}
	}
	for _, s := range gs.waterfront.stops {
		w := canvas.Width - 540
		if gfx.TextWidthFace(s.title, menuHeadingSmall) > w || 25*len(wrapTextPixels(s.story, w, gfx.FaceStory()))+19*len(wrapTextPixels(s.detail, w, gfx.FaceHeading())) > 103 {
			t.Fatalf("too long for the quay: %s / %s / %s", s.title, s.story, s.detail)
		}
	}
}

func TestTownCampaignByMouse(t *testing.T) {
	gs := powderCrossing(t)
	press(gs, "Enter")
	if s := gs.waterfront.stops[gs.waterfront.selected]; s.page != dockPageFlags || !strings.Contains(s.title, "Ada Reed") || !strings.Contains(s.story, "gunpowder") {
		t.Fatal("no reason to call at the office", s)
	}
	touch(t, gs, "Port Office")
	touch(t, gs, "Mediate")
	touch(t, gs, "Back to town")
	if !strings.Contains(gs.waterfront.stops[gs.waterfront.selected].story, "promise") {
		t.Fatal("no guidance on keeping the peace")
	}
	touch(t, gs, "Leave dock")
	if ViewType != world.ViewTypeMainMap || !gs.pledged("English") {
		t.Fatal("not at sea with a pledge")
	}
}

func TestTownVisits(t *testing.T) {
	gs := powderCrossing(t)
	press(gs, "Enter")
	for _, stop := range []struct {
		name string
		page dockPage
	}{
		{"Market", dockPageMerchant}, {"Pay & orders", dockPageStores}, {"Hiring Pier", dockPageRecruit}, {"Tavern", dockPageTavern}, {"Shipyard", dockPageShipwright}, {"Port Office", dockPageFlags},
	} {
		touch(t, gs, stop.name)
		if gs.dockPage != stop.page {
			t.Fatalf("%s went to %d", stop.name, gs.dockPage)
		}
		for _, b := range gs.buttons {
			if b.rect.Overlaps(actionBarRect) {
				t.Fatal("stray footer", b.label)
			}
		}
		press(gs, "Escape")
	}
	touch(t, gs, "Post House")
	first := gs.job.destination
	touch(t, gs, "Other letter")
	if gs.job.accepted || gs.job.destination == first {
		t.Fatal("could not compare offers before signing")
	}
	touch(t, gs, "Take letter")
	if !gs.job.accepted || gs.markedLead.TownID != gs.job.destination {
		t.Fatal("the selected letter was not marked")
	}
	for _, name := range []string{"Crew", "Log", "Options", "Quit"} {
		touch(t, gs, name)
		if ViewType == world.ViewTypeDock {
			t.Fatal("inert tool", name)
		}
		press(gs, "Escape")
		if !gs.atTownPage(dockPageMenu) {
			t.Fatal("lost the quay after", name)
		}
	}
}

func TestTownGuidedVisit(t *testing.T) {
	p := startFirstCareer(t)
	gs := p.gs
	checkWaterfront(t, gs)
	touch(t, gs, "Explore town")
	checkWaterfront(t, gs)
	touch(t, gs, "First steps")
	touch(t, gs, "Post House")
	if gs.job.accepted {
		t.Fatal("visiting the post signed a letter")
	}
	touch(t, gs, "Take letter")
	touch(t, gs, "Hailey")
	if gs.scene.Kind != wordScene {
		t.Fatal("lost the conversation by the wreck")
	}
}

func TestTownSiegeTakesPriority(t *testing.T) {
	gs := powderCrossing(t)
	gs.siege = portSiege{Port: gs.adjacentDockTown().GetID(), Deadline: gs.clock.CurrentTick() + 100}
	press(gs, "Enter")
	s := gs.waterfront.stops[gs.waterfront.selected]
	if s.page != dockPageMerchant || !strings.Contains(s.story, "fort") || !strings.Contains(s.detail, "powder") {
		t.Fatal("missing siege orders", s)
	}
	checkWaterfront(t, gs)
}

func TestTownPointerInspection(t *testing.T) {
	gs := powderCrossing(t)
	press(gs, "Enter")
	point := gs.townLandmarks().position(dockPageMenu)
	gs.focusPointer = image.Pt(-100, -100)
	gs.pointAtTown(point)
	if gs.dockFocus != dockPageFlags {
		t.Fatal("crossing the post house changed a decision")
	}
	for range 15 {
		gs.pointAtTown(point)
	}
	if gs.dockFocus != dockPageMenu || gs.job.accepted {
		t.Fatal("inspection must preview a letter without signing")
	}
	press(gs, "Tab")
	if gs.dockFocus != dockPageRecruit {
		t.Fatal("no keyboard focus after inspecting the post")
	}
	press(gs, "Shift+Tab")
	if gs.dockFocus != dockPageMenu {
		t.Fatal("could not return to the letter")
	}
}
