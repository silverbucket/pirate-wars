package game

import (
	"math"
	"strings"
	"testing"

	rules "pirate-wars/internal/battle"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"
)

func TestExperienceTables(t *testing.T) {
	for _, tc := range []struct {
		experience float64
		name       string
		factor     float64
	}{{0, "Green", .92}, {24.99, "Green", .955}, {25, "Able", .955}, {54, "Able", .996}, {55, "Seasoned", .997}, {79.9, "Seasoned", 1.032}, {80, "Veteran", 1.032}, {100, "Veteran", 1.06}} {
		if got := grade(tc.experience); got != tc.name {
			t.Errorf("%v is %s, want %s", tc.experience, got, tc.name)
		}
		if got := drillFactor(tc.experience); math.Abs(got-tc.factor) > .001 {
			t.Errorf("%v works at %v, want %v", tc.experience, got, tc.factor)
		}
	}
}

// The page must give the same places and reload time as the fight itself.
func TestMusterMatchesBattle(t *testing.T) {
	for _, hands := range []int{1, 8, 12, 14, 20} {
		gs := seaBattle(t)
		c := &gs.company
		c.Hands, c.Wounded, c.Sick = hands, 0, 0
		setup := gs.battleSetup(gs.npcs.GetByID(gs.pursuit.ID))
		fight, err := rules.New(setup)
		if err != nil {
			t.Fatal(err)
		}
		you := fight.View(rules.A).You
		sails, guns, reserve := gs.stations(c.readyHands())
		if you.At[rules.Sails] != sails || you.At[rules.Guns] != guns || you.At[rules.Deck] != reserve {
			t.Errorf("%d hands: the page shows %d/%d/%d, the fight %v", hands, sails, guns, reserve, you.At)
		}
		if want := you.LoadSeconds(rules.Round); want != gs.reloadSeconds(c.readyHands()) && math.Abs(want-gs.reloadSeconds(c.readyHands())) > 1e-9 {
			t.Errorf("%d hands: the page says %v seconds, the fight %v", hands, gs.reloadSeconds(c.readyHands()), want)
		}
	}
}

func TestMusterAdvice(t *testing.T) {
	for _, tc := range []struct {
		hands, wounded int
		title          string
	}{
		{12, 0, "Hire 2 more to reload in 13 seconds instead of 19."},
		{7, 0, "Hire 7 more to sail at full speed and reload in 13 seconds instead of 38."},
		{1, 0, "Hire 13 more to sail at full speed and reload in 13 seconds."},
		{12, 3, "Hire 2 more and heal 3 to reload in 13 seconds instead of 38."},
		{15, 3, "Your wounded will fill the empty places."},
		{14, 0, "Sails and guns are fully crewed."},
		{18, 0, "Sails and guns are fully crewed, with 4 spare."},
	} {
		gs := crewVoyage(t, 1)
		gs.company.Hands, gs.company.Wounded = tc.hands, tc.wounded
		if title, _ := gs.musterAdvice(); title != tc.title {
			t.Errorf("%d hands, %d hurt: %q, want %q", tc.hands, tc.wounded, title, tc.title)
		}
	}
	at := rules.Sloop.Stations(rules.MendHull, 14+repairParty)
	if at[rules.Repairs] != repairParty || at[rules.Sails] != 8 || at[rules.Guns] != 6 {
		t.Error("repairs with the spare hands should leave the sails and guns alone", at)
	}
}

func TestSailingShortHanded(t *testing.T) {
	c := shipCompany{Hands: 6}
	if c.sailFactor(c.readyHands()) != .75 || c.watchPenalty(6) != 25 || c.watchPenalty(8) != 0 || c.sailFactor(0) == 0 {
		t.Error("wrong sail penalty")
	}
}

func TestHiringDilutesAndLossesDoNot(t *testing.T) {
	gs := crewVoyage(t, 1)
	c := &gs.company
	c.Hands, c.Experience, gs.hold.Gold = 12, 60, 500
	gs.handleKeyPress("Enter")
	gs.handleKeyPress("H")
	total := 12 * 60.0
	for c.Hands < maxHands {
		before := c.Experience
		gs.handleKeyPress("B")
		total += recruitExperience
		if want := total / float64(c.Hands); math.Abs(c.Experience-want) > 1e-9 || c.Experience >= before {
			t.Fatalf("%d hands have %v experience, want %v", c.Hands, c.Experience, want)
		}
	}
	diluted := c.Experience
	// Nobody can pay hands off yet. Losing the recruits must not undo it.
	c.Hands = 12
	c.Wounded = 3
	gs.recoverHands()
	if c.Experience != diluted {
		t.Fatal("losses changed the average")
	}
	c.Hands = 13
	c.Experience = 100.0 / 3
	c.LastFought = "a rival"
	loaded, err := gs.snapshot().restore(gs.logger)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.company.Experience != 100.0/3 || loaded.company.LastFought != "a rival" {
		t.Fatal("reload rounded their experience")
	}
	for _, bad := range []float64{-1, 101, math.NaN()} {
		c.Experience = bad
		if c.valid() {
			t.Fatal("accepted experience", bad)
		}
	}
}

func TestSailingTeachesUpToForty(t *testing.T) {
	gs := crewVoyage(t, 1)
	c := &gs.company
	if c.Experience != startExperience {
		t.Fatal("wrong start")
	}
	for range economy.TicksPerMonth - gs.clock.CurrentTick()%economy.TicksPerMonth - 1 {
		gs.processTick()
	}
	if c.Experience != startExperience {
		t.Fatal("learned early")
	}
	gs.processTick()
	if c.Experience != startExperience+1 {
		t.Fatal("a month at sea taught nothing")
	}
	c.Experience = 39.5
	gs.monthAtSea()
	gs.monthAtSea()
	if c.Experience != sailingExperience {
		t.Fatal("sailing alone should stop at forty", c.Experience)
	}
	c.Experience = 70
	gs.monthAtSea()
	if c.Experience != 70 {
		t.Fatal("sailing dragged a fighting crew down")
	}
}

func TestFightsTeach(t *testing.T) {
	win := seaBattle(t)
	mate := 0.0
	if win.company.holder(firstMate) != nil {
		mate = 1
	}
	start := win.company.Experience
	endBattle(win, func(_, them *rules.After) { them.Outcome = rules.Struck })
	if win.quarryResponse() != npc.Yielded || win.company.Experience != start+victoryLesson+mate {
		t.Fatal("victory taught", win.company.Experience-start)
	}

	gs := seaBattle(t)
	start = gs.company.Experience
	endBattle(gs, nil)
	if gs.company.Experience != start {
		t.Fatal("ran without a shot and still learned")
	}
	gs = seaBattle(t)
	gs.company.Officers[0].Post = firstMate
	start = gs.company.Experience
	id := gs.pursuit.ID
	endBattle(gs, func(you, _ *rules.After) { you.H -= 5 })
	if gs.company.Experience != start+survivalLesson+1 {
		t.Fatal("escape taught", gs.company.Experience-start)
	}
	gs.surviveFight(id)
	if gs.company.Experience != start+survivalLesson+1 {
		t.Fatal("learned twice from breaking off the same fight")
	}
	gs.company.Experience = 99
	gs.learnFrom(victoryLesson)
	if gs.company.Experience != 100 {
		t.Fatal("no ceiling")
	}
}

func (gs *GameState) quarryResponse() npc.DemandResponse {
	return gs.npcs.GetByID(gs.scene.Battle.Rival).Response()
}

func TestMusterPage(t *testing.T) {
	gs := crewVoyage(t, 3)
	for _, hands := range []int{1, 7, 8, 12, 20} {
		gs.company.Wounded = hands / 3
		for _, experience := range []float64{0, 25, 54.9, 100} {
			gs.company.Hands, gs.company.Experience = hands, experience
			gs.handleKeyPress("K")
			gs.handleKeyPress("N")
			if gs.companyPage != musterPage || !strings.HasPrefix(gs.crewScreen().subtitle, grade(experience)) {
				t.Fatal("N did not open the muster")
			}
			checkChoiceLayout(t, gs, gs.crewScreen())
			const column = (overlayWidth - 2*overlayPadding - 2*22) / 3
			for _, s := range gs.musterStations() {
				if w := gfx.TextWidthFace(s.effect, gfx.FaceBody()); w > column {
					t.Errorf("%q is %d wide in a %d pixel column", s.effect, w, column)
				}
			}
			gs.handleKeyPress("Escape")
			checkChoiceLayout(t, gs, gs.crewScreen())
			if gs.companyPage != crewPage {
				t.Fatal("the muster should close to the crew")
			}
			gs.handleKeyPress("K")
			if ViewType != world.ViewTypeMainMap {
				t.Fatal("stuck")
			}
		}
	}
}
