package main

import (
	"fmt"
	"math"

	"pirate-wars/cmd/dock"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/town"
	"pirate-wars/cmd/world"
)

type diversionOffer struct {
	blocked, alternate string
	back               int
	estimate           passageEstimate
}

// Static distances bound the search. Occupied berths and channels can
// change which of the nearby buyers is actually closest.
func (gs *GameState) diversionPort(exclude string) *town.Town {
	var best *town.Town
	distance := math.MaxInt
	start := gs.player.GetPos()
	for _, p := range dock.ReachablePorts(start, gs.world, gs.towns, exclude, len(gs.towns.GetTowns())) {
		if p.Steps >= distance {
			break
		}
		if p.Steps == 0 || gs.standing(p.Port.GetFlag()).Score <= -2 {
			continue
		}
		path := gs.shortPortRoute(p.Port.GetID(), gs.course.Order == "Avoid")
		if len(path) == 0 || len(path) >= distance {
			continue
		}
		if !gs.canPlotPort() && len(bends(start, gs.portRoute(p.Port.GetID(), gs.course.Order == "Avoid"))) > maxWaypoints {
			continue
		}
		best, distance = p.Port, len(path)
	}
	return best
}

func (gs *GameState) offerDiversion(id string) {
	back := ViewType
	if back == world.ViewTypeDiversion {
		back = gs.diversion.back
	}
	d := diversionOffer{blocked: id, back: back}
	if p := gs.diversionPort(id); p != nil {
		d.alternate = p.GetID()
		d.estimate = gs.estimatePassage(gs.portRoute(d.alternate, gs.course.Order == "Avoid"))
	}
	gs.diversion = d
	ViewType = world.ViewTypeDiversion
}

func (gs *GameState) cancelDiversion() {
	ViewType = gs.diversion.back
	gs.diversion = diversionOffer{}
}

func (gs *GameState) divert() {
	d := gs.diversion
	p := gs.towns.GetByID(d.alternate)
	if p == nil {
		return
	}
	if gs.standing(p.GetFlag()).Score <= -2 || len(gs.portRoute(d.alternate, gs.course.Order == "Avoid")) == 0 {
		gs.offerDiversion(d.blocked)
		return
	}
	gs.cancelDiversion()
	if ViewType == world.ViewTypeDock {
		gs.closeDock()
	}
	gs.takeHelm()
	gs.pinPort(p)
	ViewType = world.ViewTypeMainMap
	if gs.company.helmsman() == nil {
		gs.setNotice("Marked " + p.GetName() + " · Steer by hand")
		return
	}
	gs.paused = false
	gs.sailTo(d.alternate)
}

func (gs *GameState) waitForBuyer() {
	p := gs.towns.GetByID(gs.diversion.blocked)
	if p == nil || p != gs.adjacentDockTown() || gs.standing(p.GetFlag()).Reopens <= gs.clock.CurrentTick() || gs.diversion.back == world.ViewTypeDock {
		return
	}
	gs.startPortWait(p, 0)
}

func (gs *GameState) retryTraffic() {
	p := gs.towns.GetByID(gs.diversion.blocked)
	if p == nil || p != gs.markedPort() || gs.standing(p.GetFlag()).Score <= -2 || gs.company.helmsman() == nil {
		return
	}
	gs.startPortWait(p, gs.clock.CurrentTick()+passageWait)
}

func (gs *GameState) retryPassage() {
	left := gs.retryDue - gs.clock.CurrentTick()
	if left%passageRetry != 0 {
		return
	}
	id := gs.waitPort
	if p := gs.markedPort(); p == nil || p.GetID() != id || gs.company.helmsman() == nil {
		gs.takeHelm()
		return
	}
	if gs.standing(gs.markedPort().GetFlag()).Score <= -2 {
		gs.takeHelm()
		gs.interrupt(Stop{Reason: stopArrival, Level: stopScreen, diversion: id})
		return
	}
	if len(gs.plannedRoute(id)) > 0 {
		gs.takeHelm()
		gs.slowDown()
		gs.sailToPort(id, gs.course.Short)
	} else if left <= 0 {
		gs.takeHelm()
		gs.interrupt(Stop{Reason: stopArrival, Level: stopScreen, diversion: id})
	}
}

func (gs *GameState) startPortWait(p *town.Town, retryDue int) {
	gs.cancelDiversion()
	if ViewType == world.ViewTypeDock {
		gs.closeDock()
	}
	gs.takeHelm()
	gs.retryDue = retryDue
	gs.player.SetSail(sailing.SailFurled)
	gs.waitPort = p.GetID()
	ViewType = world.ViewTypeMainMap
	gs.paused = false
	gs.notice = notice{}
	gs.slowDown()
	gs.changeRate(8)
}

func (gs *GameState) waitBill(due int) string {
	start, end := gs.clock.CurrentTick()/economy.TicksPerMonth, due/economy.TicksPerMonth
	return fmt.Sprintf("%s · %d meals · %dg due · Aboard %d meals, %dg", gs.daysLeft(due), end-start, gs.stores.Arrears+(end/2-start/2)*crewPay(gs.company.Hands), gs.mealsLeft(), gs.hold.Gold)
}

func diversionKeys() KeyMap {
	return KeyMap{
		{key: []string{"D"}, label: "Divert", exec: (*GameState).divert},
		{key: []string{"R"}, label: "Retry", exec: (*GameState).retryTraffic},
		{key: []string{"W"}, label: "Wait", exec: (*GameState).waitForBuyer},
		{key: []string{"Escape"}, label: "Back", exec: (*GameState).cancelDiversion},
		quitItem(),
	}
}

func (gs *GameState) diversionScreen() overlayScreen {
	d := gs.diversion
	p := gs.towns.GetByID(d.blocked)
	s := overlayScreen{title: "Passage blocked", subtitle: "Cargo and signed orders stay aboard. Back keeps your mark."}
	if p == nil {
		return s
	}
	r := gs.standing(p.GetFlag())
	reason := "No clear course to " + p.GetName()
	if r.Score <= -2 && r.Reopens == 0 {
		reason = p.GetName() + " · Closed indefinitely"
	} else if r.Score <= -2 {
		reason = p.GetName() + " · " + gs.refusal(p.GetFlag())
	}
	s.rows = []overlayRow{{kind: rowCallout, text: reason, accentColor: colorWarn, subtext: fmt.Sprintf("Aboard · %d meals · %dg", gs.mealsLeft(), gs.hold.Gold)}}
	if alt := gs.towns.GetByID(d.alternate); alt != nil {
		e := d.estimate
		label := "Divert (D)"
		if gs.company.helmsman() == nil {
			label = "Mark (D)"
		}
		s.rows = append(s.rows, overlayRow{kind: rowCallout, text: alt.GetName() + " · " + alt.GetFlag() + " · Open", subtext: fmt.Sprintf("%s · %d meals · %dg due", e.span(), e.Meals, e.Wages), accentColor: colorGood, buttons: []overlayAction{{label: label, do: gs.divert, style: btnPrimary}}})
	} else {
		s.rows = append(s.rows, overlayRow{text: "No open passage. Let traffic move, then try again."})
	}
	if r.Score > -2 && p == gs.markedPort() && gs.company.helmsman() != nil {
		s.rows = append(s.rows, overlayRow{kind: rowCallout, text: "Check six times and sail when clear", subtext: "Up to " + gs.waitBill(gs.clock.CurrentTick()+passageWait), accentColor: colorBrass, buttons: []overlayAction{{label: "Retry (R)", do: gs.retryTraffic}}})
	}
	if p == gs.adjacentDockTown() && r.Reopens > gs.clock.CurrentTick() && d.back != world.ViewTypeDock {
		s.rows = append(s.rows, overlayRow{kind: rowCallout, text: "Wait under furled sails until " + dueDate(r.Reopens), subtext: gs.waitBill(r.Reopens), accentColor: colorBrass, buttons: []overlayAction{{label: "Wait (W)", do: gs.waitForBuyer}}})
	}
	s.rows = append(s.rows, overlayRow{buttons: []overlayAction{{label: "Back (Esc)", do: gs.cancelDiversion}}})
	return s
}

// The captain can change orders between ticks, including just before saving.
func (gs *GameState) validPortWait(id string, retryDue int) bool {
	if id == "" {
		return retryDue == 0
	}
	p := gs.towns.GetByID(id)
	if p == nil || gs.player.GetSail() != sailing.SailFurled || gs.course.Active || gs.pursuit.Mode != 0 || gs.fighting() {
		return false
	}
	now := gs.clock.CurrentTick()
	if retryDue == 0 {
		return p == gs.adjacentDockTown() && gs.standing(p.GetFlag()).Reopens > now
	}
	return p == gs.markedPort() && retryDue > now && retryDue-now <= passageWait && gs.company.helmsman() != nil
}
