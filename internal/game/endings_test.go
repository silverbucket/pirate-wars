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

// Every combination of facts makes a whole ending that fits the page.
func TestEveryEndingIsComplete(t *testing.T) {
	lasts := []lastVoyage{{}, {Kind: lastWreck, Named: 1}}
	for g := range storyErrands {
		lasts = append(lasts, lastVoyage{Kind: lastStory, Name: "Bartholomew Featherstone", Goal: ambitionGoal(g), Named: 1})
	}
	lasts = append(lasts, lastVoyage{Kind: lastPirate, Name: "Ezekiel Marsh", Named: 1}, lastVoyage{Kind: lastPatent, Name: "Spanish", Named: 1})
	lives := [][]lifeTrack{nil, {tradeLife}, {pirateLife}, {privateerLife}, {explorerLife}, {hunterLife}, {hunterLife, explorerLife}}
	strangers := []lifeStory{{}, {Friend: "Bartholomew Featherstone"}, {Friend: "Ann Lee", FriendBy: savedShip}, {Friend: "Bartholomew Featherstone", FriendBy: sparedCargo}, {Enemy: "Ann Lee"}, {Enemy: "Bartholomew Featherstone", Robbed: true}}
	seen := map[string]bool{}
	n := 0
	for tier := range 4 {
		for _, wanted := range []bool{false, true} {
			for _, tracks := range lives {
				for _, wealth := range []int{-5, 0, 100, 500, 1500} {
					for mood := noMate; mood <= partnerAtSea; mood++ {
						for _, who := range strangers {
							for i := range 3 * len(lasts) {
								s := who
								s.Port, s.Years, s.Letters, s.Ports = "Windward Anchorage", n%31, n%3, n%4
								s.Tier, s.Wanted, s.Callings, s.Wealth = tier, wanted, tracks, wealth
								s.MateMood, s.Mate, s.Partner = mood, "Bartholomew Featherstone", "Bartholomew Featherstone"
								if n%2 == 0 {
									s.Ship = "Constant Anne"
								}
								if n%5 == 0 {
									s.Dead, s.DeadYear = "Ann Lee", 1701
								}
								s.Last = lasts[i/3]
								if s.Last.Kind != "" {
									s.LastGone = i%3 == 1
									if i%3 == 2 {
										s.Last.Done = 2
									}
								}
								n++
								e := s.ending()
								for _, line := range append([]string{e.title}, e.lines...) {
									if line == "" || unfilled.MatchString(line) {
										t.Fatalf("%+v\n%q", s, line)
									}
									seen[line] = true
								}
								if n%7 != 0 {
									continue // Measuring text is slow.
								}
								p := scenePage{title: e.title, lines: e.lines, face: 1, choices: make([]sceneChoice, 1)}
								if l := p.layout(); l.top < sceneTop || len(l.title) > 1 {
									t.Fatalf("doesn't fit, top %d: %q", l.top, e.lines)
								}
							}
						}
					}
				}
			}
		}
	}
	t.Logf("%d endings, %d different lines", n, len(seen))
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
			r := gs.relationWith(trader)
			r.Score = 0
			gs.remember(trader.GetID(), r, 0)
			gs.creditRescue(trader)
		}, trader.GetName() + ", whose ship you saved"},
		{"loyal officer", func() { gs.company.Officers[0].PayTrust = 3 }, "comes to supper"},
		{"bitter officer", func() { gs.company.Officers[0].PayTrust = -4 }, "left without a word"},
		{"years", func() { gs.clock = economy.ClockAt(2 * economy.MonthsPerYear * economy.TicksPerMonth) }, "at sea for 2 years"},
		{"wanted", func() { gs.notoriety = wantedInfamy }, "hat pulled low"},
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
