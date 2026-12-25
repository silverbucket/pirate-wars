package main

import (
	"fmt"
	"math"

	"pirate-wars/cmd/world"
)

// The hands share one experience from 0 to 100. Officers have their own.
const (
	startExperience   = 25
	recruitExperience = 10
	sailingExperience = 40 // Sailing alone never makes a fighting crew.
	victoryLesson     = 4
	survivalLesson    = 3 // A defeat, or an escape after both sides fired.
)

// Ready hands man the sails first, then the guns, then the deck.
const (
	sloopGunHands  = 6
	sloopDeckHands = 6
)

type muster struct{ sails, guns, deck int }

func (c *shipCompany) muster() muster {
	left := c.readyHands()
	take := func(want int) int {
		n := min(want, max(0, left))
		left -= n
		return n
	}
	return muster{sails: take(c.fullWatch()), guns: take(sloopGunHands), deck: take(sloopDeckHands)}
}

type crewGrade struct {
	from int
	name string
}

var crewGrades = [...]crewGrade{{0, "Green"}, {25, "Able"}, {55, "Seasoned"}, {80, "Veteran"}}

func grade(experience float64) string {
	name := ""
	for _, g := range crewGrades {
		if experience >= float64(g.from) {
			name = g.name
		}
	}
	return name
}

// drillFactor is how fast the hands load and board. NC-4 puts it to work.
func drillFactor(experience float64) float64 { return 0.92 + 0.0014*experience }

func (c *shipCompany) validExperience() bool {
	return c.Experience >= 0 && c.Experience <= 100 && !math.IsNaN(c.Experience)
}

// withRecruits is the average after new hands join. Losses never change it.
func (c *shipCompany) withRecruits(n int, experience float64) float64 {
	if c.Hands+n == 0 {
		return c.Experience
	}
	return (float64(c.Hands)*c.Experience + float64(n)*experience) / float64(c.Hands+n)
}

func (gs *GameState) learn(points float64) {
	c := &gs.company
	before := grade(c.Experience)
	c.Experience = min(100, c.Experience+points)
	after := grade(c.Experience)
	if after == before {
		return
	}
	report := "Your hands are " + after + " now · Muster (K, N)"
	gs.record(logEntry{Event: logEvent(report)})
	if gs.activeNotice() == "" {
		gs.setNotice(report)
	}
}

// monthAtSea runs once at the turn of each month.
func (gs *GameState) monthAtSea() {
	if e := gs.company.Experience; e < sailingExperience {
		gs.learn(min(1, sailingExperience-e))
	}
}

func (gs *GameState) learnFrom(lesson float64) {
	if gs.company.holder(firstMate) != nil {
		lesson++
	}
	gs.learn(lesson)
}

// surviveFight teaches a crew that traded shots and got away or went down.
// Breaking off from the same ship twice in a row teaches nothing new.
func (gs *GameState) surviveFight() {
	b, id := gs.pursuit.Battle, gs.pursuit.ID
	fired := b.Resolve < fullResolve
	if !fired || b.Age <= enemyPeriod || id == gs.company.LastFought {
		return
	}
	gs.company.LastFought = id
	gs.learnFrom(survivalLesson)
}

func (gs *GameState) openMuster() {
	if ViewType == world.ViewTypeCrew && gs.companyPage == crewPage {
		gs.companyPage = musterPage
	}
}

func (gs *GameState) musterScreen() overlayScreen {
	c := &gs.company
	m := c.muster()
	next := "They are as good as hands get."
	for _, g := range crewGrades {
		if c.Experience < float64(g.from) {
			next = fmt.Sprintf("%s at %d.", g.name, g.from)
			break
		}
	}
	station := func(icon menuIcon, name string, n, full int, detail string) overlayRow {
		return overlayRow{kind: rowCallout, height: 58, icon: icon, text: fmt.Sprintf("%s · %d of %d", name, n, full), subtext: detail}
	}
	sails := "Enough for full speed."
	if penalty := c.watchPenalty(c.readyHands()); penalty > 0 {
		sails = fmt.Sprintf("Too few. You sail %d%% slower.", penalty)
	}
	guns := "Every gun has a hand."
	if m.guns == 0 {
		guns = "Nobody to spare for the guns."
	} else if m.guns < sloopGunHands {
		guns = "Too few to work every gun."
	}
	deck := "They take over when somebody is hurt."
	if m.deck == 0 {
		deck = "Nobody to spare. The next one hurt leaves a gun or a sail."
	}
	lesson := "A fight won adds 4. One lost or broken off adds 3. A First mate adds 1 more."
	hire := fmt.Sprintf("New hands arrive at %d. Hiring one now takes the crew from %.1f to %.1f.", recruitExperience, c.Experience, c.withRecruits(1, recruitExperience))
	if c.Hands >= c.berths() {
		hire = fmt.Sprintf("New hands arrive at %d, so replacing people costs you what they knew.", recruitExperience)
	}
	return overlayScreen{icon: anchorIcon, title: "The hands", subtitle: grade(c.Experience) + " crew", rows: []overlayRow{
		{kind: rowKPI, kpis: []kpiCell{
			{label: "THEY ARE", value: grade(c.Experience)},
			{label: "EXPERIENCE", value: fmt.Sprintf("%.0f of 100", math.Floor(c.Experience))},
			{label: "FIT", value: fmt.Sprintf("%d of %d", c.readyHands(), c.aboardHands())},
			{label: "BERTHS", value: fmt.Sprint(c.berths())},
		}},
		{text: next + fmt.Sprintf(" They load and board at %.0f%% of standard pace, once battles use it.", 100*drillFactor(c.Experience))},
		{kind: rowSection, text: "Where they stand"},
		station(sailIcon, "Sails", m.sails, c.fullWatch(), sails),
		station(skullIcon, "Guns", m.guns, sloopGunHands, guns+" Not used in battle yet."),
		station(anchorIcon, "Deck", m.deck, sloopDeckHands, deck),
		{kind: rowSection, text: "How they get better"},
		{height: 21, text: fmt.Sprintf("A month at sea adds 1, up to %d. %s", sailingExperience, lesson)},
		{height: 21, text: hire},
		{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: gs.backFromCrew}}},
	}}
}

// recruitLesson shows the price of green hands before anybody pays it.
func (gs *GameState) recruitLesson() string {
	c := &gs.company
	if c.Hands >= c.berths() {
		return fmt.Sprintf("Your hands are %s, with %.0f experience.", grade(c.Experience), math.Floor(c.Experience))
	}
	return fmt.Sprintf("Your hands are %s. One new hand takes their experience from %.1f to %.1f.", grade(c.Experience), c.Experience, c.withRecruits(1, recruitExperience))
}
