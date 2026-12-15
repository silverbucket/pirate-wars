package main

import "fmt"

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
		return o.Ambition + " First, help them in Recruit → Crew requests."
	}
	if o.AmbitionDone {
		return ambitionResults[o.goal()] + " · +1 XP and trust"
	}
	switch o.goal() {
	case earnShare:
		return "Sign a new letter with this sailor as quartermaster, then deliver it."
	case chartLight:
		return "Survey a new lighthouse as first officer."
	case supplyInn:
		return "Sell 3+ rum at once as first officer for the inn."
	case supplyLoft:
		return "Sell 3+ cloth at once as first officer for the loft."
	case findWreck:
		return "Salvage a wreck as first officer."
	default:
		return fmt.Sprintf("Mentor as first mate · %d/%d tiles sailed", o.Taught, teachingDistance)
	}
}

func (gs *GameState) fulfill(o *officer, goal ambitionGoal) bool {
	if !o.FavorDone || o.AmbitionDone || o.goal() != goal {
		return false
	}
	o.AmbitionDone = true
	o.XP++
	gs.record(logEntry{Event: logEvent(o.Name + " · " + ambitionResults[goal] + " · +1 XP and trust")})
	return true
}

func (gs *GameState) mentorWatch() {
	h := gs.company.specialist(firstMate)
	if h == nil || h.goal() != teachWatch || !h.FavorDone || h.AmbitionDone {
		return
	}
	h.Taught++
	if h.Taught == teachingDistance && gs.fulfill(h, teachWatch) {
		gs.setNotice(h.Name + " trained the watch · +1 XP and trust")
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
