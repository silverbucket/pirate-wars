package game

import (
	"path/filepath"
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

// quayPlayer sends keys to whichever game is current.
type quayPlayer struct {
	t  *testing.T
	gs *GameState
}

func (p *quayPlayer) keys(names ...string) {
	for _, name := range names {
		p.gs.handleKeyPress(name)
	}
}

// sail runs the clock until the course ends.
func (p *quayPlayer) sail() {
	p.t.Helper()
	if !p.gs.course.Active {
		p.t.Fatalf("no course was set: %+v", p.gs.notice)
	}
	if p.gs.paused {
		p.keys("Space")
	}
	for range 3000 {
		if !p.gs.course.Active {
			return
		}
		p.gs.processTick()
	}
	p.t.Fatal("never arrived")
}

// Finish the reveal, then move focus to the desired reply.
func (p *quayPlayer) answer(n int) {
	p.keys("Enter")
	for range n {
		p.keys("Down")
	}
	p.keys("Enter")
}

func (p *quayPlayer) row(focus dockPage) *overlayRow {
	rows := p.gs.quayScreen().rows
	for i := range rows {
		if rows[i].shop == focus && rows[i].cardAction != nil {
			return &rows[i]
		}
	}
	return nil
}

// limits holds the short quay and the helm to the sizes the plan sets.
func (p *quayPlayer) limits() {
	p.t.Helper()
	if ViewType == world.ViewTypeDock {
		rows := 0
		for _, row := range p.gs.quayScreen().rows {
			if row.kind != rowSection && row.kind != rowSpacer {
				rows++
			}
		}
		if rows > quayRows {
			p.t.Fatalf("%d rows on the quay", rows)
		}
		return
	}
	if shown := len(p.gs.buildButtons()); shown > 8 {
		p.t.Fatalf("%d buttons at sea", shown)
	}
}

func startFirstCareer(t *testing.T) *quayPlayer {
	t.Helper()
	old := ViewType
	t.Cleanup(func() { ViewType = old })
	gs := newVoyage(zap.NewNop().Sugar(), 7)
	gs.settings.path = filepath.Join(t.TempDir(), "settings.json")
	ViewType = world.ViewTypeTitle
	p := &quayPlayer{t, gs}
	p.keys("Enter")
	if !gs.creator.first || gs.seed != firstQuaySeed {
		t.Fatal("the first career did not open on the first quay")
	}
	p.keys("2", "Enter")
	if !gs.guided || !gs.settings.Begun || gs.company.Profile.Background != "Merchant" {
		t.Fatalf("career began wrongly: guided %v begun %v %q", gs.guided, gs.settings.Begun, gs.company.Profile.Background)
	}
	if ViewType != world.ViewTypeDock {
		p.keys("Enter")
	}
	return p
}

// Both answers play through on the keyboard and end with the plan's purses.
func TestFirstVoyage(t *testing.T) {
	for _, tc := range []struct {
		name  string
		toast bool
		gold  int
	}{{"rum", true, 60}, {"gold", false, 62}} {
		t.Run(tc.name, func(t *testing.T) {
			p := startFirstCareer(t)
			gs := p.gs
			p.limits()
			purse := gs.hold.Gold
			p.keys("J", "W")
			reward := gs.job.reward
			if reward != 8 {
				t.Fatalf("first letter offers %dg, want 8g", reward)
			}
			if tc.toast {
				reward--
			}
			if w, at := gs.firstWreck(), gs.player.GetPos(); w.pos.X-at.X < 20 || max(w.pos.Y-at.Y, at.Y-w.pos.Y) > 5 {
				t.Fatalf("Hailey says the wreck lies a week east of %v, not %v", at, w.pos)
			}
			if gs.scene.Kind != wordScene {
				t.Fatal("Hailey said nothing")
			}
			if saved, err := gs.snapshot().restore(gs.logger); err != nil || saved.inScene() {
				t.Fatal("saved while Hailey was talking:", err)
			}
			if tc.toast {
				p.answer(1)
			} else {
				p.keys("Enter", "Down", "Down", "Enter")
			}
			h, _ := gs.shipmate()
			if ViewType != world.ViewTypeDock || h.FavorDone != tc.toast {
				t.Fatalf("answer lost: view %v toast %v", ViewType, h.FavorDone)
			}
			if tc.toast && gs.hold.Gold != purse-2 {
				t.Fatalf("rum cost %d", purse-gs.hold.Gold)
			}
			p.keys("N")
			p.limits()
			p.sail()
			w := gs.nearbyWreck()
			if w == nil || w != gs.firstWreck() {
				t.Fatal("Set sail did not reach the wreck")
			}
			gs.salvage(w)
			if !tc.toast {
				if gs.scene.Kind != wreckAsk || w.recovered {
					t.Fatal("no warning before the box")
				}
				p.answer(1)
			}
			if gs.hold.Gold != tc.gold {
				t.Fatalf("purse %d after the box, want %d", gs.hold.Gold, tc.gold)
			}
			if gs.scene.Kind != wreckOpened || !w.recovered || h.AmbitionDone != tc.toast {
				t.Fatalf("box: scene %q recovered %v names %v", gs.scene.Kind, w.recovered, h.AmbitionDone)
			}
			if _, err := gs.snapshot().restore(gs.logger); err != nil {
				t.Fatal("saved beside the box:", err)
			}
			p.answer(1)
			p.sail()
			p.keys("Enter")
			if tick := gs.clock.CurrentTick(); tick > 120 {
				t.Fatalf("the first voyage took %d ticks", tick)
			}
			if gs.company.Deliveries != 1 || gs.hold.Gold != tc.gold+reward {
				t.Fatalf("deliveries %d, purse %d", gs.company.Deliveries, gs.hold.Gold)
			}
			p.limits()
			if tc.toast != (p.row(dockPageWord) != nil) {
				t.Fatal("only the names give Hailey something more to say")
			}
			p.keys("Escape")
			p.limits()
		})
	}
}

func TestFirstHelmKeepsItsSlots(t *testing.T) {
	p := startFirstCareer(t)
	p.keys("Escape")
	gs := p.gs
	before := append(gs.buildButtons(), gs.sideCommands()...)
	p.keys("Enter", "J", "N")
	for _, seen := range []reveal{0, contactReveal, allReveals} {
		gs.quay.Seen = seen
		after := append(gs.buildButtons(), gs.sideCommands()...)
		for _, old := range before {
			for _, b := range after {
				if old.label == b.label && old.rect != b.rect {
					t.Errorf("%s moved from %v to %v", b.label, old.rect, b.rect)
				}
			}
		}
		p.limits()
	}
}

// The crew can be managed at sea from the first day, by pointer as well as K.
func TestCrewButtonShowsAtSeaFromTheStart(t *testing.T) {
	p := startFirstCareer(t)
	gs := p.gs
	p.keys("Escape")
	if gs.quay.Seen != 0 || !gs.shortHelm() {
		t.Fatalf("not a fresh first helm: %b", gs.quay.Seen)
	}
	p.limits()
	for _, b := range gs.buildButtons() {
		if b.label != "Crew (K)" {
			continue
		}
		if b.icon == 0 || !b.enabled {
			t.Errorf("crew button has icon %v, enabled %v", b.icon, b.enabled)
		}
		b.action()
		if ViewType != world.ViewTypeCrew {
			t.Fatal("the crew button did not open the crew")
		}
		if s := gs.crewScreen().subtitle; !strings.Contains(s, "Hire people in port") {
			t.Errorf("crew screen at sea says %q", s)
		}
		return
	}
	t.Fatal("no crew button at sea")
}

func TestWarningBesideTheWreckComesOnce(t *testing.T) {
	p := startFirstCareer(t)
	gs := p.gs
	p.keys("W")
	p.answer(2)
	p.keys("N")
	p.sail()
	w := gs.nearbyWreck()
	gs.salvage(w)
	p.answer(2)
	if gs.scene.Kind != "" || w.recovered || ViewType != world.ViewTypeMainMap {
		t.Fatal("leaving the box alone did something else")
	}
	gs.salvage(w)
	if !w.recovered {
		t.Fatal("asked twice")
	}
}

func TestRumThatCannotBeBought(t *testing.T) {
	p := startFirstCareer(t)
	p.gs.hold.Gold = 0
	p.keys("W")
	page := p.gs.wordPage()
	if page.choices[0].disabled == "" {
		t.Fatal("rum offered to an empty purse")
	}
	p.gs.answerShipmate(true)
	if h, _ := p.gs.shipmate(); h.FavorDone || p.gs.hold.Gold != 0 || p.gs.hold.Cargo.Amount(economy.GoodRum) != 0 {
		t.Fatal("bought rum with nothing")
	}
}

func TestOneNewPageForEachVisit(t *testing.T) {
	p := startFirstCareer(t)
	gs := p.gs
	gs.quay.Seen = 0
	gs.flagship.H, gs.company.Deliveries, gs.hold.Gold = 95, 2, 100
	for visit := 1; visit <= 5; visit++ {
		before := gs.quay.Seen
		gs.meetOnArrival()
		if new := gs.quay.Seen &^ before; new&(new-1) != 0 {
			t.Fatalf("visit %d opened several pages: %b", visit, new)
		}
		p.limits()
	}
	if want := marketReveal | yardReveal | crewReveal | boardReveal; gs.quay.Seen&want != want {
		t.Fatalf("never revealed everything: %b", gs.quay.Seen)
	}
}

func TestMoreShowsTheWholeDock(t *testing.T) {
	p := startFirstCareer(t)
	gs := p.gs
	p.keys("E")
	if gs.shortQuay() {
		t.Fatal("More did nothing")
	}
	full := voyageOn(zap.NewNop().Sugar(), firstQuaySeed, common.WideSea, &firstQuayChart)
	ViewType = world.ViewTypeMainMap
	full.handleKeyPress("Enter")
	has := map[dockPage]bool{}
	for _, row := range gs.dockMenuScreen().rows {
		has[row.shop] = true
	}
	for _, row := range full.dockMenuScreen().rows {
		if !has[row.shop] {
			t.Errorf("page %v missing behind More", row.shop)
		}
	}
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil || loaded.quay != gs.quay {
		t.Fatalf("quay not saved: %v", err)
	}
	p.keys("E")
	if !gs.shortQuay() {
		t.Fatal("Fewer did nothing")
	}
}

func TestFirstQuayIsNotForcedTwice(t *testing.T) {
	p := startFirstCareer(t)
	gs := p.gs
	if !readSettings(filepath.Dir(gs.settings.path)).Begun {
		t.Fatal("a begun career was not remembered")
	}
	ViewType = world.ViewTypeTitle
	gs.beginCareer()
	if gs.creator.first {
		t.Fatal("Hailey's quay forced on a second career")
	}
}

func TestLeavingTheFirstCreatorRestoresTheWorld(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 7)
	ViewType = world.ViewTypeTitle
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("Escape")
	if ViewType != world.ViewTypeTitle || gs.seed != 7 || gs.guided {
		t.Fatalf("view %v seed %d guided %v", ViewType, gs.seed, gs.guided)
	}
}

func TestOldGuidedSaveSurvivesSavingAgain(t *testing.T) {
	p := startFirstCareer(t)
	save := p.gs.snapshot()
	save.Quay = nil // Written before the short quay existed.
	for range 2 {
		gs, err := save.restore(p.gs.logger)
		if err != nil {
			t.Fatal(err)
		}
		if gs.shortQuay() {
			t.Fatal("an older voyage lost its dock pages")
		}
		save = gs.snapshot()
	}
}

func TestSetSailFollowsTheLetterFromOtherPorts(t *testing.T) {
	p := startFirstCareer(t)
	gs := p.gs
	p.keys("J", "W")
	p.answer(2)
	other := gs.towns.GetByID(gs.job.destination)
	for i := range gs.towns.GetTowns() {
		if town := &gs.towns.GetTowns()[i]; town.GetID() != gs.quay.Home && town.GetID() != gs.job.destination {
			gs.dockTown = town
			break
		}
	}
	if want := "Hailey steers for " + other.GetName() + "."; gs.sailingPlan() != want {
		t.Fatalf("got %q, want %q", gs.sailingPlan(), want)
	}
	p.keys("N")
	if !gs.course.Active || gs.courseLabel() != other.GetName() {
		t.Fatalf("active %v, course %q", gs.course.Active, gs.courseLabel())
	}
}

func TestShortHandedQuayOffersCrew(t *testing.T) {
	p := startFirstCareer(t)
	p.gs.company.Hands = 3
	p.gs.meetOnArrival()
	if p.gs.job.destination == "" || p.row(dockPageRecruit) == nil {
		t.Fatal("no way to hire beside an open letter")
	}
	p.limits()
}

func TestTitleOffersOneWayIn(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 7)
	for _, key := range []string{"Space", "F"} {
		ViewType = world.ViewTypeTitle
		gs.handleKeyPress(key)
		if ViewType != world.ViewTypeTitle || gs.guided {
			t.Fatalf("%s skipped the first career", key)
		}
	}
	gs.settings.Begun = true
	gs.handleKeyPress("Space")
	if ViewType != world.ViewTypeMainMap || gs.roundsAboard() != 36 || gs.hold.Cargo.Used() != 1 {
		t.Fatal("quick voyage should start with one open crate")
	}
}

func TestNamesFoundElsewhereAreNotFoundTwice(t *testing.T) {
	p := startFirstCareer(t)
	gs := p.gs
	p.keys("W")
	p.answer(1)
	gs.achieve(findWreck) // They found them at another wreck.
	p.keys("N")
	gs.player.SetPos(gs.firstWreck().pos)
	gs.player.SetSail(sailing.SailFurled)
	gs.salvage(gs.firstWreck())
	if gs.inScene() {
		t.Fatal("found the same names again")
	}
}

func TestBoxWithoutALetterLeadsHome(t *testing.T) {
	p := startFirstCareer(t)
	gs := p.gs
	p.keys("W")
	p.answer(1)
	if gs.dockFocus != dockPageMenu {
		t.Fatal("the letter was passed over")
	}
	p.keys("N")
	if gs.courseLabel() != "Wreck" {
		t.Fatalf("course reads %q", gs.courseLabel())
	}
	p.sail()
	gs.salvage(gs.nearbyWreck())
	p.answer(1)
	p.sail()
	if port := gs.adjacentDockTown(); port == nil || port.GetID() != gs.quay.Home {
		t.Fatal("the way back did not reach the first port")
	}
}

func TestPracticeBattleKeepsTheFirstQuay(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	gs := newVoyage(zap.NewNop().Sugar(), 7)
	gs.careers = []careerEntry{{loads: true}}
	if gs.firstCareer() {
		t.Fatal("a captain from an earlier build is not a first career")
	}
	gs.careers = nil
	ViewType = world.ViewTypeTitle
	gs.beginBattleVoyage()
	gs.careers = []careerEntry{{loads: true}}
	if !gs.firstCareer() {
		t.Fatal("the practice battle used up Hailey's quay")
	}
}

func TestShipmateWaitsForAReply(t *testing.T) {
	p := startFirstCareer(t)
	p.keys("W")
	readScene(p.gs)
	p.keys("1", "2")
	if p.gs.scene.Kind != wordScene {
		t.Fatal("a stray number answered the shipmate")
	}
	for _, b := range p.gs.buttons {
		if _, _, bound := splitButtonLabel(b.label); bound {
			t.Fatal("shortcut on reply", b.label)
		}
	}
	touch(t, p.gs, "Buy the rum")
	if p.gs.inScene() || !p.gs.company.Officers[0].FavorDone {
		t.Fatal("could not answer by clicking")
	}
}
