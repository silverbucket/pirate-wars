package main

import (
	"reflect"
	"strings"
	"testing"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

func TestCompanyPagesAndStaffing(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	c := &gs.company
	c.Companions = []officer{gs.recruits[0], gs.recruits[1]}
	press := func(keys ...string) {
		for _, key := range keys {
			gs.handleKeyPress(key)
		}
	}
	tap := func(label string) {
		t.Helper()
		for _, b := range gs.buttons {
			if b.label == label && b.enabled {
				gs.tap(b.rect.Min.X+3, b.rect.Min.Y+3)
				return
			}
		}
		t.Fatalf("no enabled %q", label)
	}
	press("K")
	tap("Fleet (W)")
	if gs.companyPage != fleetPage || !strings.Contains(gs.crewScreen().rows[0].text, "Buy a sloop") {
		t.Fatal("missing fleet introduction")
	}
	press("G")
	tap("Fleet (W)")
	if ViewType != world.ViewTypeCrew || gs.companyPage != fleetPage {
		t.Fatal("journal did not return to fleet")
	}
	tap("Assignments (A)")
	press("B")
	if !c.validStations() || c.specialist(cook) != nil {
		t.Fatal("first officer also became cook")
	}
	if gs.companyPage != handoffPage {
		t.Fatal("missing replacement choice")
	}
	press("Escape", "A")
	press("Down")
	if gs.menuFocus.Empty() {
		t.Fatal("Down did not focus a crew action")
	}
	tap("Next (→)")
	if gs.heroIndex != 1 || !gs.menuFocus.Empty() {
		t.Fatal("mouse navigation kept the previous hero’s keyboard focus")
	}
	tap("Assign (B)")
	if c.specialist(cook) != c.hero(1) {
		t.Fatal("tap failed to assign cook")
	}
	press("Right", "F", "B")
	if c.specialist(cook) != c.hero(2) || c.specialist(firstMate) != nil || c.hero(1).Station != "" {
		t.Fatal("replacement retained old post")
	}
	press("B", "L", "G")
	if ViewType != world.ViewTypeLog || c.specialist(cook) != nil {
		t.Fatal("relief or journal failed")
	}
	tap("Crew (U)")
	if gs.companyPage != handsPage || ViewType != world.ViewTypeCrew {
		t.Fatal("journal did not return to company")
	}
	press("N", "Q", "L", "S", "P", "B")
	if gs.companyPage != shipPage || gs.sheetOpen || gs.heroIndex != 2 || c.specialist(lookout) != c.hero(2) {
		t.Fatal("hidden controls changed the watch")
	}
	before := gs.snapshot()
	loaded, err := before.restore(gs.logger)
	if err != nil || !reflect.DeepEqual(*c, loaded.company) {
		t.Fatalf("posts changed on load: %v", err)
	}
	press("A", "N")
	if c.Officer.Home != gs.recruits[1].Home || c.specialist(lookout) != nil || !c.valid() {
		t.Fatal("promotion left a second post")
	}
	press("K", "Enter", "J", "Escape", "K", "A", "Right", "D")
	posts := gs.postsScreen()
	if _, shown := gs.overlayPanel(posts); len(shown) != len(posts.rows) {
		t.Fatal("letter hid a post")
	}
	letter := gs.job
	tap("Make Quartermaster (Q)")
	if !letter.accepted || gs.job != letter || c.Officer.Home != gs.recruits[0].Home || c.Duty != quartermaster || c.specialist(surgeon) != nil {
		t.Fatal("promotion changed the letter or retained a specialty")
	}
	xp := c.Officer.XP
	gs.enterDock(gs.towns.GetByID(letter.destination))
	if c.Officer.XP != xp+1 {
		t.Fatal("delivery did not credit the serving officer")
	}
	gs.closeDock()
	press("K", "Right", "P", "L", "Escape", "Escape", "Escape")
	if ViewType != world.ViewTypeMainMap || gs.clock.CurrentTick() != 0 {
		t.Fatal("bad return path or watch changed during profile")
	}
}

func TestLookoutExtendsHunt(t *testing.T) {
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	pos := gs.player.GetPos()
	gs.course = shipCourse{Order: "Hunt", Points: []common.Coordinates{{X: pos.X + 1, Y: pos.Y}}, Active: true}
	gs.npcs.GetList()[0].SetPos(common.Coordinates{X: pos.X + 7, Y: pos.Y})
	gs.checkCourse()
	if !gs.course.Active {
		t.Fatal("ordinary watch spotted distant ship")
	}
	gs.company.Companions = []officer{gs.recruits[0]}
	gs.company.Companions[0].Station = lookout
	gs.checkCourse()
	if gs.course.Active || gs.course.WatchID == "" || !strings.Contains(gs.activeNotice(), "7 tiles") {
		t.Fatalf("lookout missed contact: %s", gs.activeNotice())
	}
	gs.course.Active = true
	gs.checkCourse()
	if !gs.course.Active {
		t.Fatal("same contact stopped resumed passage")
	}
}

func TestPromotingSpecialistHandsBackPortCourse(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.company.Officer.XP = 1
	gs.company.Companions = []officer{gs.recruits[0]}

	gs.handleKeyPress("Enter")
	gs.markedLead = gs.job.mark()
	gs.handleKeyPress("Escape")

	gs.handleKeyPress("N")
	if !gs.course.Active {
		t.Fatal("expected delegated passage")
	}
	for _, key := range []string{"K", "A", "Right", "F"} {
		gs.handleKeyPress(key)
	}
	if !gs.course.Active || gs.company.specialist(firstMate) == nil {
		t.Fatal("staffing a companion interrupted course")
	}
	gs.handleKeyPress("N")
	if gs.course.Active || gs.course.PortID != "" || gs.markedPort() == nil || gs.company.specialist(firstMate) != nil {
		t.Fatal("inexperienced promotion did not release post and return helm")
	}
}
