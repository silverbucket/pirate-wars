package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

const (
	lastAge     = 65 // Nobody commands past this birthday.
	yearInTicks = economy.MonthsPerYear * economy.TicksPerMonth
)

// lastDay is the tick from which the next open port ends the career, or 0
// before you've been told. Everybody has a whole year's warning, including a
// mate who takes over late and a career saved before there was a limit.
func (gs *GameState) lastDay() int {
	p := &gs.company.Profile
	if p.LastYear == 0 {
		return 0
	}
	told := p.LastYear - 1
	if ageAt(p, told) < lastAge {
		return (lastAge - p.Age) * yearInTicks
	}
	return told + yearInTicks
}

func (gs *GameState) mustStop() bool {
	day := gs.lastDay()
	return day != 0 && gs.clock.CurrentTick() >= day
}

func (gs *GameState) lastYearLine() string {
	if gs.mustStop() {
		return "Your years at sea are done. You come ashore for good at the next open port."
	}
	return "This is your last year at sea. From " + careerDate(gs.lastDay()).Full() + ", the next open port is where you stop."
}

// tellLastYear gives the warning once the water is quiet.
func (gs *GameState) tellLastYear() {
	p := &gs.company.Profile
	if p.LastYear != 0 || gs.captainAge() < lastAge-1 || !gs.quietWater() || gs.dueDecade() >= 0 {
		return
	}
	p.LastYear = gs.clock.CurrentTick() + 1
	gs.record(logEntry{Event: logEvent(gs.lastYearLine())})
	gs.interrupt(Stop{Reason: stopNews, Level: stopPause, Text: fmt.Sprintf("You’re %d. %s", gs.captainAge(), gs.lastYearLine())})
}

// stopAtPort ends the career of a captain whose years are up, however they came
// to be in port: docking, a season ashore or a rescue.
func (gs *GameState) stopAtPort() {
	if ViewType == world.ViewTypeDock && gs.dockTown != nil && !gs.inScene() && gs.mustStop() && gs.retirementReason() == "" {
		gs.startScene(scene{Kind: ashoreScene})
	}
}

// stopPort is where your friends would have you stop: here, or the nearest
// port that lets you in.
func (gs *GameState) stopPort() (port *town.Town, here bool) {
	if gs.retirementReason() == "" {
		return gs.adjacentDockTown(), true
	}
	for _, p := range gs.nearbyPorts() {
		if !gs.portClosed(p) {
			return p, false
		}
	}
	return nil, false
}

// sendOffPage is the second half of the sixtieth birthday.
func (gs *GameState) sendOffPage(p scenePage) scenePage {
	p.title = "You could stop"
	p.speaker.words = "“We’ve talked below, Captain, and we all say the same. You could stop, you know. You’ve done enough.”"
	p.lines = []string{fmt.Sprintf("Nobody will make you. You can sail until you’re %d.", lastAge)}
	if name := gs.closeFriend(); name != "" {
		p.lines[0] = name + " would be glad to have you ashore too. " + p.lines[0]
	}
	if port, here := gs.stopPort(); here {
		p.choices = append(p.choices, sceneChoice{id: "stop", label: "Come ashore at " + port.GetName(), note: "You’ll be asked once more", stay: true, do: func() { gs.startScene(scene{Kind: ashoreScene}) }})
	} else if port != nil {
		p.choices = append(p.choices, sceneChoice{id: "stop", label: "Make for " + port.GetName(), note: "Marks it on your chart.\nCome ashore there from Voyage, then Career.", do: func() {
			if gs.markedPort() != port {
				gs.pinPort(port)
			}
			gs.setNotice(port.GetName() + " is marked on your chart. Dock beside it, then press V, C and Y to come ashore.")
		}})
	}
	p.choices = append(p.choices, sceneChoice{id: "sail", label: "Sail on", note: "They won’t ask again"})
	return p
}

// quietWater means nothing at sea needs you this moment.
func (gs *GameState) quietWater() bool {
	return ViewType == world.ViewTypeMainMap && !gs.paused && !gs.inScene() && !gs.fighting() && !gs.resting() && gs.months.remaining == 0 &&
		gs.chaser() == nil && !gs.pirateClosing() && !gs.assaultUnderway() && (gs.navy == nil || !gs.navy.Line.Hooked && gs.navy.Line.Inspection == 0)
}
