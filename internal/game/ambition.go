package game

import (
	"fmt"

	"pirate-wars/internal/people"
)

// A favor opens the hero's own objective. Credit belongs to the hero
// who performed the work, even if another hero later takes the post.
type ambitionGoal int

const (
	earnShare ambitionGoal = iota
	chartLight
	supplyInn
	supplyLoft
	findWreck
	teachWatch
)

const teachingDistance = 20

var ambitionResults = [...]string{
	earnShare:  "Earned a share toward a ship",
	chartLight: "Charted the shoals",
	supplyInn:  "Stocked the family inn",
	supplyLoft: "Supplied the sail loft",
	findWreck:  "Recovered the lost wreck",
	teachWatch: "Trained the watch",
}

func (o officer) goal() ambitionGoal {
	switch o.Background {
	case "Former smuggler":
		return earnShare
	case "Reef pilot":
		return chartLight
	case "Packet runner":
		return supplyInn
	case "Sailmaker":
		return supplyLoft
	case "Pearl diver":
		return findWreck
	default:
		return teachWatch
	}
}

func (o officer) ambitionText() string {
	if !o.FavorDone {
		return o.Ambition + " First, do them the favor they asked for."
	}
	if o.AmbitionDone {
		return ambitionResults[o.goal()] + " · +1 XP · Regard +10"
	}
	switch o.goal() {
	case earnShare:
		return "Sign the letter they find as Quartermaster, then deliver it."
	case chartLight:
		return "Survey a new lighthouse together."
	case supplyInn:
		return "Sell 3 or more rum at once for the inn."
	case supplyLoft:
		return "Sell 3 or more cloth at once for the loft."
	case findWreck:
		return "Salvage a wreck together."
	default:
		return fmt.Sprintf("Teach the watch as First mate. %d of %d tiles sailed.", o.Taught, teachingDistance)
	}
}

func (gs *GameState) fulfill(o *officer, goal ambitionGoal) bool {
	if !o.FavorDone || o.AmbitionDone || o.goal() != goal {
		return false
	}
	o.AmbitionDone = true
	gs.kindness(o, people.Ambition, ambitionRegard)
	gs.teach(o)
	gs.record(logEntry{Event: logEvent(o.Name + " · " + ambitionResults[goal] + " · +1 XP · Regard +10")})
	gs.happened(Deed{Kind: storyFinished, Claims: []claim{storyClaim(o)}})
	return true
}

// achieve credits every officer aboard who shares this goal.
// Together they make one story. Another goal met that day is another.
func (gs *GameState) achieve(goal ambitionGoal) {
	if gs.event == "" {
		defer gs.oneEvent(fmt.Sprintf("promise %d", goal))()
	}
	for i := range gs.company.Officers {
		gs.fulfill(gs.company.hero(i), goal)
	}
}

func (gs *GameState) mentorWatch() {
	h := gs.company.holder(firstMate)
	if h == nil || h.goal() != teachWatch || !h.FavorDone || h.AmbitionDone {
		return
	}
	h.Taught++
	if h.Taught == teachingDistance && gs.fulfill(h, teachWatch) {
		gs.setNotice(h.Name + " trained the watch · +1 XP · Regard +10")
	}
}

func (o officer) validAmbition() bool {
	if o.Homecoming != noHomecoming && (!o.AmbitionDone || o.Homecoming > publicLegacy || o.Homecoming == personalLegacy && o.XP < 3) {
		return false
	}
	if o.AmbitionDone && (!o.FavorDone || o.XP < 2) {
		return false
	}
	if o.goal() != teachWatch || !o.FavorDone {
		return o.Taught == 0
	}
	return o.Taught >= 0 && o.Taught <= teachingDistance && o.AmbitionDone == (o.Taught == teachingDistance)
}
