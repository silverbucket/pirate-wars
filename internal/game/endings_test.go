package game

import (
	"regexp"
	"strings"
	"testing"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"

	"go.uber.org/zap"
)

var unfilled = regexp.MustCompile(`%!|%[sdv]|\{|\}|  |\.\.|^ | $|\b0 |, ,|the \.`)

// Every combination of facts makes a whole ending that fits the page. Each
// paragraph has facts of its own, so each is tried against all of them, and the
// tallest of each share a page.
func TestEveryEndingIsComplete(t *testing.T) {
	const long = "Bartholomew Featherstone"
	tallest := [3]string{}
	rows := [3]int{}
	titles := map[string]bool{}
	check := func(paragraph int, s lifeStory) {
		t.Helper()
		if s.Port == "" {
			s.Port = "Windward Anchorage"
		}
		e := s.ending()
		for _, line := range append([]string{e.title}, e.lines...) {
			if line == "" || unfilled.MatchString(line) {
				t.Fatalf("%+v\n%q", s, line)
			}
		}
		titles[e.title] = true
		line := e.lines[paragraph]
		if n := len((scenePage{face: 1, lines: []string{line}}).layout().lines[0]); n > rows[paragraph] {
			rows[paragraph], tallest[paragraph] = n, line
		}
	}
	lives := [][]track{nil, {trade}, {piracy}, {privateering}, {exploration}, {hunting}, {hunting, exploration}}
	deeds := []string{""}
	for kind := range featRules {
		f := feat{Kind: kind}
		if strings.Contains(featRules[kind].told, "%s") {
			f.Name = long
		}
		deeds = append(deeds, f.told())
	}
	for i := range 4 * 2 * len(lives) * 2 * 3 * 3 * 3 * 2 * len(deeds) {
		pick := func(n int) int { k := i % n; i /= n; return k }
		s := lifeStory{Tier: pick(4), Wanted: pick(2) == 1, Callings: lives[pick(len(lives))]}
		s.Ship = []string{"", "Constant Anne"}[pick(2)]
		s.Letters, s.Ports, s.Years = []int{0, 1, 128}[pick(3)], []int{0, 1, 28}[pick(3)], []int{0, 1, 31}[pick(3)]
		s.Heir, s.Deed = pick(2) == 1, deeds[pick(len(deeds))]
		if s.Deed == "" || s.Letters+s.Ports == 0 { // A deed is told instead of them.
			check(0, s)
		}
	}
	for _, wealth := range []int{-5, 0, 100, 500, 1500} {
		for mood := noMate; mood <= partnerAtSea; mood++ {
			check(1, lifeStory{Wealth: wealth, MateMood: mood, Mate: long, Partner: long})
		}
	}
	lasts := []lastVoyage{{}, {Kind: lastWreck}, {Kind: lastPirate, Name: long}, {Kind: lastPatent, Name: "Spanish"}}
	for g := range storyErrands {
		lasts = append(lasts, lastVoyage{Kind: lastStory, Name: long, Goal: ambitionGoal(g)})
	}
	strangers := []lifeStory{{}, {Friend: long}, {Friend: long, FriendBy: savedShip}, {Friend: long, FriendBy: sparedCargo}, {Enemy: long}, {Enemy: long, Robbed: true},
		{Friend: long, FriendBy: sparedCargo, Enemy: long, Robbed: true},
		{Offer: offer{Kind: postOffer, From: "English"}}, {Offer: offer{Kind: yardOffer, From: long}}, {Offer: offer{Kind: rivalOffer, From: long}}}
	for _, s := range strangers {
		for _, v := range lasts {
			for end := range 3 {
				s.Last, s.LastGone = v, v.Kind != "" && end == 1
				if v.Kind != "" && end == 2 {
					s.Last.Done = 2
				}
				check(2, s)
				s.Dead, s.DeadYear = long, 1701
				check(2, s)
			}
		}
	}
	for title := range titles {
		l := (scenePage{title: title, lines: tallest[:], face: 1, choices: make([]sceneChoice, 1)}).layout()
		if l.top < sceneTop || len(l.title) > 1 {
			t.Errorf("%s doesn't fit, top %d: %q", title, l.top, tallest)
		}
	}
}

// Each claim needs the record behind it.
func TestEndingOnlyClaimsWhatHappened(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	tell := func() string {
		e := gs.lifeStory().ending()
		return e.title + "\n" + strings.Join(e.lines, "\n")
	}
	port := gs.adjacentDockTown().GetName()
	plain := tell()
	for _, want := range []string{"The One Who Went to Sea", port, gs.company.Officers[0].Name, "less than a year", "room above"} {
		if !strings.Contains(plain, want) {
			t.Errorf("no %q in\n%s", want, plain)
		}
	}
	for _, claim := range []string{"deliver", "sold cargo", "owing", "last voyage", "died", "salute", "forgiven", "Captain of"} {
		if strings.Contains(plain, claim) {
			t.Errorf("a new captain's ending claims %q:\n%s", claim, plain)
		}
	}
	trader := &gs.npcs.GetList()[0]
	steps := []struct {
		name string
		do   func()
		want string
	}{
		{"letters", func() { gs.company.Deliveries = 3 }, "delivered 3 letters"},
		{"sales", func() { gs.progress.SalePorts = []string{"a", "b"} }, "sold cargo in 2 ports"},
		{"wealth", func() { gs.banked = 600 }, "blue door"},
		{"debt", func() { gs.debt.Owed = 2000 }, "owing money"},
		{"seizure", func() { gs.rememberSeizure(trader) }, trader.GetName() + " still tells people what you stole"},
		{"rescue", func() {
			gs.skipper(trader).Regard = 0
			gs.creditRescue(trader)
		}, trader.GetName() + ", whose ship you saved"},
		{"an enemy beside a friend", func() { gs.rememberSeizure(&gs.npcs.GetList()[1]) }, gs.npcs.GetList()[1].GetName() + " still tells people what you stole"},
		{"loyal officer", func() { gs.company.who(gs.company.hero(0)).Regard = loyalAt }, "comes to supper"},
		{"bitter officer", func() { gs.company.who(gs.company.hero(0)).Regard = -40 }, "The day you came ashore, " + gs.company.Officers[0].Name + " walked away"},
		{"a deed", func() { earn(gs, quietPrize, "Ann Lee") }, "as a pirate. People still tell how you took a prize from Ann Lee without firing a shot"},
		{"a name", func() {
			for i, k := range []featKind{pirateRun, richVoyage, relievedPort, fullHold} {
				earn(gs, k, strings.Repeat("I", i+1))
			}
		}, "called you Captain"},
		{"years", func() { gs.clock = economy.ClockAt(2 * economy.MonthsPerYear * economy.TicksPerMonth) }, "at sea for 2 years"},
		{"wanted", func() { gs.notoriety = wantedInfamy }, "locked up the silver"},
		{"no officers", func() { gs.loseOfficer(0) }, "carried your own sea chest"},
	}
	for _, s := range steps {
		if s.name != "debt" && strings.Contains(tell(), s.want) {
			t.Errorf("%s is claimed before it happens", s.name)
		}
		s.do()
		if got := tell(); !strings.Contains(got, s.want) {
			t.Errorf("%s: no %q in\n%s", s.name, s.want, got)
		}
	}
	if got := tell(); !strings.Contains(got, "died of a wound in 1692") {
		t.Errorf("the dead officer isn't remembered:\n%s", got)
	}
}

// Keys alone can name a last voyage, think again, and stop.
func TestComeAshoreByKeyboard(t *testing.T) {
	keepView(t)
	ViewType = world.ViewTypeMainMap
	gs := newVoyage(zap.NewNop().Sugar(), 42)
	ask := func() {
		t.Helper()
		press(gs, "V", "C", "Y")
		if gs.scene.Kind != ashoreScene {
			t.Fatal("the question didn't open")
		}
		gs.sceneAge = gs.currentScenePage().revealed()
	}
	ask()
	press(gs, "Enter", "Enter") // Somebody in a hurry stays at sea.
	if gs.ending != sailingCareer || ViewType != world.ViewTypeMainMap || gs.inScene() {
		t.Fatal("two taps of Enter ended a career")
	}
	ask()
	press(gs, "Escape")
	if gs.inScene() || ViewType != world.ViewTypeMainMap {
		t.Fatal("Escape didn't go back aboard")
	}
	ask()
	press(gs, "Down", "Enter")
	if v := gs.ownLastVoyage(); v.Kind != lastStory || ViewType != world.ViewTypeMainMap {
		t.Fatalf("named %+v", v)
	}
	ask()
	for _, c := range gs.currentScenePage().choices {
		if c.id == string(lastStory) {
			t.Fatal("offered the voyage already named")
		}
	}
	press(gs, "Up", "Up", "Enter")
	if gs.ending != retiredCareer || gs.scene.Kind != endingScene {
		t.Fatal("didn't come ashore")
	}
	gs.sceneAge = gs.currentScenePage().revealed()
	press(gs, "Down", "Enter", "R")
	if gs.scene.Kind != endingScene {
		t.Fatal("couldn't read the ending again")
	}
	gs.sceneAge = gs.currentScenePage().revealed()
	press(gs, "Down", "Enter")
	if ViewType != world.ViewTypeCareer || gs.inScene() {
		t.Fatal("the accounts didn't open")
	}
}
