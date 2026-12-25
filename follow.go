package main

import (
	"fmt"
	"image"
	"slices"

	"pirate-wars/cmd/common"
)

func (m sloopMission) convoy() bool { return m == followMission || m == escortMission }

func (f tradeSloop) following() bool {
	return f.Mission.convoy() && f.ReturnPort == ""
}

// The last tile in the wake is the flagship itself. Never sail onto it.
// Doubling back lets a slower sloop skip the loop.
func (gs *GameState) followWake() bool {
	f := &gs.fleet
	p := gs.player.GetPos()
	switch {
	case p == f.Position:
		f.Route = nil // Still sharing the departure quay.
	case common.IsPositionAdjacent(f.Position, p):
		f.Route = []common.Coordinates{p}
	case len(f.Route) > 0 && f.Route[len(f.Route)-1] == p:
		return true
	default:
		if i := slices.Index(f.Route, p); i >= 0 {
			f.Route = f.Route[:i+1]
		} else {
			f.Route = append(f.Route, p)
		}
		return true
	}
	f.Blocked, f.Progress = 0, 0
	return false
}

// Aim for clear water beside the flagship when traffic occupies its wake.
func (gs *GameState) followDetour() []common.Coordinates {
	p := gs.player.GetPos()
	targets := make(map[common.Coordinates]bool)
	for _, d := range common.Directions {
		next := common.AddDirection(p, d)
		if common.Inbounds(next) && gs.world.IsPassableByBoat(next) {
			targets[next] = true
		}
	}
	route := gs.findPassage(gs.fleet.Position, p, 1, targets, false, image.Rect(0, 0, common.WorldRows, common.WorldCols), waterSteps)
	if len(route) == 0 {
		return nil
	}
	return append(route, p)
}

func (gs *GameState) followReport(atYard bool) []overlayRow {
	f := gs.fleet
	cargo := "Empty hold"
	if f.Units > 0 {
		cargo = fmt.Sprintf("%d %s aboard", f.Units, f.Good)
	}
	status := fmt.Sprintf("%d tiles behind · Furl to let the sloop catch up.", len(f.Route))
	if atYard {
		status = fmt.Sprintf("%d tiles back · Wait furled at sea to skip the fee.", len(f.Route))
	}
	if f.Blocked > 0 {
		status = "Waiting for traffic · Following your wake."
	}
	if len(f.Route) <= 1 {
		status = "Alongside · Rejoin at any open shipwright."
	}
	rows := []overlayRow{
		{kind: rowCallout, icon: hatIcon, text: gs.company.Away.Name + " · Following the flagship", subtext: status},
		{kind: rowCallout, icon: shipIcon, text: cargo, subtext: fmt.Sprintf("%d company hands · %d hired · %dg expenses", gs.company.SloopHands, sloopWatch-gs.company.SloopHands, gs.company.sloopCostPerLeg())},
	}
	if f.Mission == escortMission {
		rows[0].text = gs.company.Away.Name + " · Escorting the flagship"
		rows[1].text = "Storm watch · No cargo"
		detail := "Out of range · Slow down to regain cover."
		if gs.escortInRange() {
			detail = "Early warning · At full sail each gust costs 1 hull instead of 3."
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: compassIcon, text: fmt.Sprintf("Escort range · %d tiles", escortRange), subtext: detail})
	}
	if atYard && len(f.Route) <= 1 {
		reason := gs.rejoinReason()
		rows = append(rows, overlayRow{kind: rowCallout, icon: anchorIcon, text: "Rejoin at " + gs.dockTown.GetName(), subtext: reason, buttons: []overlayAction{{label: "Rejoin (R)", style: btnSuccess, disabled: reason != "", disabledReason: reason, do: gs.collectSloop}}})
	} else if atYard {
		cost := gs.company.sloopCostPerLeg()
		reason := gs.purchaseReason(cost)
		detail := "Leave formation and sail here even if you leave."
		if reason != "" {
			detail = reason
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: anchorIcon, text: "Meet at " + gs.dockTown.GetName(), subtext: detail, buttons: []overlayAction{{label: fmt.Sprintf("Recall %dg (C)", cost), disabled: reason != "", disabledReason: reason, do: gs.recallSloop}}})
	}
	return rows
}
