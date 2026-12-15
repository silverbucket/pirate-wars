package main

import (
	"strings"
	"testing"

	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/world"

	"go.uber.org/zap"
)

// Measure the same text and button rectangles as the menu, including disabled actions.
func checkChoiceLayout(t *testing.T, gs *GameState, s overlayScreen) {
	t.Helper()
	panel, rows := gs.overlayPanel(s)
	if len(rows) != len(s.rows) {
		t.Errorf("%s %s lost rows: %d/%d", s.title, s.subtitle, len(rows), len(s.rows))
	}
	_, buttons := gs.overlayLayout(s)
	for _, r := range rows {
		w := panel.Dx() - 2*overlayPadding
		for _, b := range buttons[:len(r.buttons)] {
			if !b.rect.In(panel) {
				t.Errorf("%s escapes %s", b.label, s.title)
			}
			w = min(w, b.rect.Min.X-panel.Min.X-overlayPadding-6)
		}
		buttons = buttons[len(r.buttons):]
		if r.kind == rowNormal && gfx.TextWidthFace(r.text, gfx.FaceBody()) > w {
			t.Errorf("wide line on %s: %s", s.title, r.text)
		}
		if r.kind == rowTableRow && len(r.cols) == 3 && !r.cols[2].right && gfx.TextWidthFace(r.cols[1].text, gfx.FaceBody()) > r.cols[2].x-r.cols[1].x-10 {
			t.Errorf("wide column on %s: %s", s.title, r.cols[1].text)
		}
		if r.kind != rowCallout || r.subtext == "" {
			continue
		}
		textWidth := w
		w -= 18
		h := overlayRowHeight(r) - overlayRowGap
		if r.icon >= portraitIcon {
			w -= min(108, h-4) + 8
		} else if r.icon != 0 {
			w -= min(50, h-8) + 8
		}
		face := gfx.FaceTitle()
		if gs.scenicPage() || r.icon >= portraitIcon {
			face = menuLabel
		}
		if width := gfx.TextWidthFace(r.text, face); width > w {
			t.Errorf("%s title %d > %d: %s", s.title, width, w, r.text)
		}
		detailWidth := w
		// Details start 34 pixels above the bottom and can extend below centered buttons.
		if (h+buttonHeight)/2 <= h-34 {
			detailWidth = panel.Dx() - 2*overlayPadding - (textWidth - w)
		}
		if width := gfx.TextWidthFace(r.detail, gfx.FaceHeading()); width > detailWidth {
			t.Errorf("%s detail %d > %d: %s", s.title, width, detailWidth, r.detail)
		}
		if width := gfx.TextWidthFace(r.subtext, gfx.FaceBody()); width > w {
			t.Errorf("%s %d > %d: %s", s.title, width, w, r.subtext)
		}
	}
}

func TestPlayerChoiceLayouts(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	check := func(s overlayScreen) { checkChoiceLayout(t, gs, s) }
	ViewType = world.ViewTypeCreator
	gs.openCreator()
	gs.creator.stats = gs.creator.profile.Attributes
	check(gs.creatorStats())
	check(gs.departureScreen())
	ViewType = world.ViewTypeMainMap
	keys := func(seq ...string) {
		for _, k := range seq {
			gs.handleKeyPress(k)
		}
	}
	keys("Enter")
	check(gs.dockMenuScreen())
	keys("H")
	check(gs.recruitScreen())
	gs.stores.Reserve = true
	gs.hold.Gold = gs.company.heroCost()
	check(gs.recruitScreen())
	gs.stores.Reserve = false
	gs.hold.Gold = 50
	keys("Space")
	check(gs.interviewScreen())
	keys("1", "M")
	check(gs.dockMerchantScreen(gs.dockTown))
	keys("T")
	check(gs.dockTavernScreen())
	keys("S")
	check(gs.dockShipwrightScreen())
	keys("L")
	check(gs.fleetScreen())
	gs.company.Helm = gs.company.hero(1).Home + 1
	gs.company.hero(1).PayTrust = 3
	gs.hold.Cargo.Add(gs.order.good, 3)
	keys("B")
	for _, key := range []string{"P", "X", "F", "E", "A", "1"} {
		keys(key)
		check(gs.fleetScreen())
	}
	if gs.order.mission != tradeMission {
		t.Fatal("Trade did not restore cargo orders")
	}
	keys("Escape", "Escape", "K", "Right")
	check(gs.crewScreen())
	check(gs.postsScreen())
	gs.heroIndex = 0
	check(gs.postsScreen())
	gs.heroIndex = 1
	check(gs.handsScreen())
	check(gs.shipScreen())
	gs.company.hero(gs.heroIndex).Profile.HelmTiles = helmGoal
	check(gs.profileScreen())
	gs.company.hero(1).Profile.TreatBy = gs.clock.TicksPerDay()
	check(gs.profileScreen())
	gs.company.hero(1).Profile.TreatBy = 0
	gs.company.hero(gs.heroIndex).FavorDone = true
	check(gs.supperScreen())
	check(gs.homecomingScreen())
	ViewType = world.ViewTypeVoyage
	check(gs.watchScreen())
	gs.course.Order = "Avoid"
	check(gs.watchScreen())
	ViewType = world.ViewTypeMutiny
	gs.company.Officer.PayTrust = 3
	gs.stores.Morale = 12
	check(gs.mutinyScreen())
	gs.stores.Arrears = 18
	gs.hold.Gold = 0
	check(gs.mutinyScreen())
	ViewType = world.ViewTypeVoyage
	check(gs.expeditionScreen())
}

func TestTavernOfferWarnings(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.handleKeyPress("Enter")
	good := gs.dockTown.Industry().Demand
	gs.hold.Cargo.Add(good, 4)
	gs.contrabandOpen = true
	if gs.losesBuyer(good, 1) || !gs.losesBuyer(good, 2) {
		t.Fatal("warn only when fewer than three goods would remain")
	}
	gs.home.Port = gs.dockTown.GetID()
	gs.openDockPage(dockPageHome)
	hasWarning := func() bool {
		for _, r := range gs.homeScreen().rows {
			if strings.Contains(r.text, "ends the tavern offer") {
				return true
			}
		}
		return false
	}
	if hasWarning() {
		t.Fatal("safe transfer warned")
	}
	gs.hold.Cargo.Remove(good, 1)
	if !hasWarning() {
		t.Fatal("missing warning before closing the deal")
	}
	gs.hold.Cargo.Remove(good, 1)
	gs.checkContrabandLot()
	if hasWarning() {
		t.Fatal("warning remains after buyer leaves")
	}
}
