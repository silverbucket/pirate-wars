package game

import (
	"fmt"
	"math"

	"pirate-wars/internal/world"
)

// The hands share one experience from 0 to 100. Officers have their own.
const (
	startExperience   = 25
	recruitExperience = 10
	sailingExperience = 40 // Sailing alone never makes a fighting crew.
	victoryLesson     = 4
	survivalLesson    = 3 // A defeat, or an escape after both sides fired.
)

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

// drillFactor is how fast the hands load and how hard they board.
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
func (gs *GameState) surviveFight(id string) {
	if id == gs.company.LastFought {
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

// recruitLesson shows the price of green hands before anybody pays it.
func (gs *GameState) recruitLesson() string {
	c := &gs.company
	if c.aboardHands() >= c.berths() {
		return fmt.Sprintf("Your hands are %s, with %.0f experience.", grade(c.Experience), math.Floor(c.Experience))
	}
	return fmt.Sprintf("Your hands are %s. One new hand takes their experience from %.1f to %.1f.", grade(c.Experience), c.Experience, c.withRecruits(1, recruitExperience))
}
