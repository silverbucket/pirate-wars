package game

import (
	"strings"
	"testing"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

func backAtSea(gs *GameState) {
	gs.dockTown, gs.scene, gs.paused, ViewType = nil, scene{}, false, world.ViewTypeMainMap
}

func settledLife() [decades]milestone {
	return [decades]milestone{{knownFace, 0}, {teacher, badKnee}, {longMemory, dimEyes}, {0, oldFever}}
}

func TestOffersComeFromPeopleYouEarned(t *testing.T) {
	gs := agedVoyage(t, 41)
	c := &gs.company
	c.Profile.Decades = settledLife()
	c.Profile.Decades[0].Gift, c.Profile.Decades[2], c.Profile.Decades[3] = weatherEye, milestone{}, milestone{}
	dock := func() offer {
		backAtSea(gs)
		if !gs.tryOpenDock() {
			t.Fatal("could not dock")
		}
		if gs.scene.Kind != offerScene {
			return offer{}
		}
		return c.Profile.Offer
	}
	if o := dock(); o.Kind != noOffer {
		t.Fatalf("a stranger made an offer: %+v", o)
	}
	trader, rival := &gs.npcs.GetList()[0], &gs.npcs.GetList()[1]
	gs.skipper(trader).Feel(closeRegard)
	gs.skipper(rival).Feel(rivalScore)
	o := dock()
	if o.Kind != yardOffer || o.From != trader.GetName() {
		t.Fatalf("the friend's offer: %+v", o)
	}
	for _, line := range append(gs.currentScenePage().lines, gs.offerLine(o)) {
		if unfilled.MatchString(line) {
			t.Fatalf("%q", line)
		}
	}
	chooseDecade(t, gs, "later")
	if ViewType != world.ViewTypeDock || dock().Kind != noOffer {
		t.Fatal("refusing lost the harbour, or the offer came again at once")
	}
	next, err := gs.snapshot().restore(gs.logger)
	if err != nil || next.standingOffer() != o {
		t.Fatalf("the offer did not reload: %v", err)
	}
	// It stands two years, and a different one comes after three.
	made := gs.month()
	advanceTreaties(gs, made+24)
	gs.pirate, gs.pirates, gs.navy = nil, nil, nil
	if gs.standingOffer().Kind != noOffer || dock().Kind != noOffer {
		t.Fatal("the offer outlived two years")
	}
	advanceTreaties(gs, made+36)
	if o := dock(); o.Kind != rivalOffer || o.From != rival.GetName() {
		t.Fatalf("three years on: %+v", o)
	}
}

func TestANationOffersADesk(t *testing.T) {
	gs := agedVoyage(t, 42)
	gs.company.Profile.Decades = [decades]milestone{{knownFace, 0}, {teacher, badKnee}}
	gs.changeStanding("English", protectorStanding)
	ports := gs.towns.GetTowns()
	for i := range ports {
		want := offer{}
		if ports[i].GetFlag() == "English" {
			want = offer{postOffer, "English", ports[i].GetID(), gs.clock.CurrentTick() + 1}
		}
		if got := gs.newOffer(&ports[i]); got != want {
			t.Fatalf("%s: %+v", ports[i].GetName(), got)
		}
	}
}

// Taking an offer is stopping at its port, and only that changes the ending.
func TestTakingAnOfferChangesTheEnding(t *testing.T) {
	gs := agedVoyage(t, 45)
	gs.company.Profile.Decades = [decades]milestone{{knownFace, 0}, {teacher, badKnee}}
	plain := gs.lifeStory().ending()
	trader := &gs.npcs.GetList()[0]
	gs.skipper(trader).Feel(closeRegard)
	gs.tryOpenDock()
	chooseDecade(t, gs, "take")
	if gs.scene.Kind != ashoreScene || gs.ending != sailingCareer {
		t.Fatal("taking it did not ask again")
	}
	p := gs.currentScenePage()
	if l := p.layout(); l.top < sceneTop {
		t.Fatalf("the question doesn't fit, top %d", l.top)
	}
	chooseDecade(t, gs, "later")
	if ViewType != world.ViewTypeDock || gs.dockTown == nil {
		t.Fatal("turning back left the harbour")
	}
	home := gs.company.Profile.Offer
	gs.company.Profile.Offer.Port = gs.nearbyPorts()[1].GetID()
	if gs.lifeStory().Offer.Kind != noOffer {
		t.Fatal("an offer elsewhere counted here")
	}
	gs.company.Profile.Offer = home
	gs.startScene(scene{Kind: ashoreScene})
	chooseDecade(t, gs, "ashore")
	if got := strings.Join(gs.currentScenePage().lines, " "); gs.ending != retiredCareer || !strings.Contains(got, "You and "+trader.GetName()+" run the yard") || got == strings.Join(plain.lines, " ") {
		t.Fatal(got)
	}
}

func TestTheSeaEndsAtSixtyFive(t *testing.T) {
	gs := agedVoyage(t, 63)
	p := &gs.company.Profile
	p.Decades = settledLife()
	tick := func() { backAtSea(gs); gs.tellLastYear() }
	if tick(); p.LastYear != 0 {
		t.Fatal("warned at 63")
	}
	advanceTreaties(gs, 44*economy.MonthsPerYear)
	if tick(); p.LastYear == 0 || gs.mustStop() || gs.lastDay() != 45*yearTicks {
		t.Fatalf("at 64: told %d, last day %d", p.LastYear, gs.lastDay())
	}
	said := false
	for _, r := range gs.careerScreen().rows {
		said = said || strings.Contains(r.text, "last year at sea") && strings.Contains(r.text, "1 March 1735")
	}
	if !said {
		t.Fatal("the career page doesn't say so")
	}
	advanceTreaties(gs, 45*economy.MonthsPerYear)
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil || !loaded.mustStop() {
		t.Fatalf("at 65 after a reload: %v", err)
	}
	backAtSea(gs)
	gs.tryOpenDock()
	if page := gs.currentScenePage(); gs.scene.Kind != ashoreScene || len(page.choices) != 1 || page.choices[0].id != "ashore" {
		t.Fatalf("%q offers %d choices", page.title, len(page.choices))
	}
	gs.sceneAge = 10000
	press(gs, "Escape")
	if gs.scene.Kind != ashoreScene {
		t.Fatal("Escape got past the end")
	}
	chooseDecade(t, gs, "ashore")
	if gs.ending != retiredCareer || gs.scene.Kind != endingScene || len(gs.currentScenePage().lines) != 3 {
		t.Fatal("no full ending")
	}
}

// A career already past 65, or a mate who takes over late, gets a year too.
func TestNobodyIsStoppedWithoutAYearsWarning(t *testing.T) {
	gs := agedVoyage(t, 70)
	gs.company.Profile.Decades = settledLife()
	if gs.tryOpenDock(); gs.inScene() {
		t.Fatal("stopped without a warning")
	}
	backAtSea(gs)
	gs.tellLastYear()
	if gs.mustStop() || gs.lastDay() != gs.clock.CurrentTick()+yearTicks {
		t.Fatalf("told now, stops at %d", gs.lastDay())
	}
}

func TestSendOffAtSixty(t *testing.T) {
	gs := agedVoyage(t, 60)
	gs.company.Profile.Decades = settledLife()
	gs.company.Profile.Decades[3] = milestone{}
	quay := gs.player.GetPos()
	reach := func() {
		gs.company.Profile.Decades[3] = milestone{}
		backAtSea(gs)
		gs.askDecade()
		chooseDecade(t, gs, "mark-3")
	}
	reach()
	chooseDecade(t, gs, "stop")
	if gs.scene.Kind != ashoreScene {
		t.Fatal("beside a port, stopping should ask the question")
	}
	gs.leaveScene()
	for dx := 1; gs.adjacentDockTown() != nil || !gs.world.InOcean(gs.player.GetPos()); dx++ {
		at := quay
		at.X -= dx % 40
		at.Y += dx / 40
		gs.player.SetPos(at)
	}
	reach()
	if loaded, err := gs.snapshot().restore(gs.logger); err != nil || !loaded.scene.sendsOff() {
		t.Fatalf("the send-off did not reload: %v", err)
	}
	chooseDecade(t, gs, "stop")
	if gs.markedPort() == nil || ViewType != world.ViewTypeMainMap {
		t.Fatal("no port marked")
	}
	reach()
	chooseDecade(t, gs, "sail")
	if gs.inScene() || gs.dueDecade() != -1 {
		t.Fatal("sailing on didn't settle it")
	}
}

// However a captain past their last day comes to be in port, they stop there.
func TestEveryWayIntoPortEndsTheLastYear(t *testing.T) {
	ready := func(months int) *GameState {
		gs := agedVoyage(t, 64)
		gs.company.Profile.Decades = settledLife()
		gs.company.Profile.LastYear = gs.clock.CurrentTick() + 1
		advanceTreaties(gs, 44*economy.MonthsPerYear+months)
		gs.pirate, gs.pirates, gs.navy = nil, nil, nil
		return gs
	}
	stopped := func(name string, gs *GameState) {
		t.Helper()
		gs.stopAtPort()
		if gs.scene.Kind != ashoreScene || len(gs.currentScenePage().choices) != 1 {
			t.Fatalf("%s: in port at %d with scene %q", name, gs.captainAge(), gs.scene.Kind)
		}
		chooseDecade(t, gs, "ashore")
		if gs.ending != retiredCareer {
			t.Fatalf("%s: still sailing", name)
		}
	}

	gs := ready(10)
	gs.flagship.H = 50
	gs.openDock(gs.adjacentDockTown())
	if gs.stopAtPort(); gs.inScene() {
		t.Fatal("stopped two months early")
	}
	press(gs, "S", "D")
	for gs.months.remaining > 0 {
		gs.advanceMonths(240)
	}
	gs.sceneAge = 10000
	press(gs, "Enter")
	stopped("lay-up", gs)

	gs = ready(12)
	gs.loss = lossPlan{months: 1, pending: true, cause: "Shipwreck"}
	gs.finishRescue()
	stopped("rescue", gs)

	gs = ready(12)
	gs.cutter = newPatrol(gs.player.GetPos(), common.Flags[1])
	if gs.chaser() == nil {
		t.Fatal("nobody is chasing")
	}
	gs.openDock(gs.adjacentDockTown())
	stopped("chased", gs)
}

func TestLongMemoryAndKnownFace(t *testing.T) {
	gs := agedVoyage(t, 50)
	port := gs.adjacentDockTown()
	if gs.usualShortage(port) != "" {
		t.Fatal("no gift, no note")
	}
	gs.company.Profile.Decades = settledLife()
	if got := gs.usualShortage(port); got != "Usually short of "+lowerFirst(port.Industry().Demand.Label())+". " {
		t.Fatalf("%q", got)
	}
	other := newVoyage(gs.logger, 42)
	if len(other.pirates) == 0 {
		t.Fatal("no pirates to meet")
	}
	other.company.Profile.Decades[0].Gift = knownFace
	if r := other.relationWith(other.pirates[0].Ship); r.Regard != 0 {
		t.Fatalf("a pirate starts at %d", r.Regard)
	}
}

// The fullest question, with four errands and an offer from the longest name.
func TestAnOfferFitsBesideEveryErrand(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	gs.wreckage = lostCargo{Present: true, Pos: gs.player.GetPos()}
	gs.relations[factionIndex("English")].Score = 30
	gs.pirates[0].SightTick = 0
	for _, port := range []string{gs.adjacentDockTown().GetID(), gs.nearbyPorts()[1].GetID()} {
		for _, kind := range []offerKind{postOffer, yardOffer, rivalOffer} {
			from := "Esmeralda The Crazy Of Shallows"
			if kind == postOffer {
				from = gs.towns.GetByID(port).GetFlag()
			}
			gs.company.Profile.Offer = offer{Kind: kind, From: from, Port: port, Made: gs.clock.CurrentTick() + 1}
			p := gs.ashorePage()
			if len(p.choices) != 6 || len(p.lines) != 4 {
				t.Fatalf("%d choices under %q", len(p.choices), p.lines)
			}
			if l := p.layout(); l.top < sceneTop {
				t.Errorf("offer %v doesn't fit, top %d: %q", kind, l.top, p.lines)
			}
		}
	}
}
