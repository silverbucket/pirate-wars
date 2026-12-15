package main

import (
	"fmt"

	"pirate-wars/cmd/economy"
)

func (gs *GameState) fleetKey(key string) bool {
	switch key {
	case "F", "X", "E", "P", "A":
		if gs.fleet.Port != "" && gs.fleet.Destination == "" && len(gs.order.ports) > 0 {
			mission := surveyMission
			if key == "F" {
				mission = followMission
			} else if key == "E" {
				mission = escortMission
			} else if key == "A" {
				mission = raidMission
			} else if key == "P" {
				mission = patrolMission
			}
			if gs.order.mission == mission {
				mission = tradeMission
			}
			gs.order.mission = mission
		}
	case "Space":
		if gs.fleet.Destination == "" && len(gs.order.ports) > 0 {
			gs.order.hands = (gs.order.hands + 1) % (sloopWatch + 1)
		}
	case "B":
		if gs.sloopClaimed() {
			gs.buyBackSloop()
		} else {
			gs.buySloop()
		}
	case "D":
		gs.dispatch()
	case "C":
		gs.recallSloop()
	case "R":
		gs.collectSloop()
	case "Left", "Right":
		if n := len(gs.order.ports); n > 1 {
			step := 1
			if key == "Left" {
				step = -1
			}
			gs.order.index = (gs.order.index + step + n) % n
		}
	case "Up", "Down":
		if gs.order.mission != tradeMission && gs.order.mission != followMission {
			return true
		}
		step := 1
		if key == "Up" {
			step = -1
		}
		n := len(economy.AllGoods)
		gs.order.good = economy.AllGoods[(int(gs.order.good)+n+step)%n]
	default:
		return false
	}
	return true
}

func (gs *GameState) fleetScreen() overlayScreen {
	f := gs.fleet
	c := &gs.company
	rows := []overlayRow{{kind: rowSection, text: "Independent command   ·   Trading sloop"}}
	switch {
	case f.Destination != "":
		rows = append(rows, gs.sloopReport(true)...)
	case f.Port != "" && f.Port != gs.dockTown.GetID():
		rows = append(rows, overlayRow{kind: rowCallout, icon: anchorIcon, text: "Berthed at " + gs.towns.GetByID(f.Port).GetName(), subtext: "Visit that shipwright to dispatch your sloop."})
	default:
		if f.Port == "" {
			reason := gs.purchaseReason(sloopCost)
			detail := "Five cargo spaces · 1g provisions + 1g per hired hand."
			if reason != "" {
				detail = reason
			}
			rows = append(rows, overlayRow{kind: rowCallout, icon: shipIcon, text: "Buy a sloop", subtext: detail, buttons: []overlayAction{{label: fmt.Sprintf("Buy %dg (B)", sloopCost), style: btnSuccess, disabled: reason != "", disabledReason: reason, do: gs.buySloop}}})
		}
		hero := "No helmsman"
		icon := wheelIcon
		if h := c.helmsman(); h != nil {
			icon = portraitIcon + menuIcon(gs.face(h.Home+1))
			hero = fmt.Sprintf("%s · Trust %+d · +%d%% watch speed", h.Name, h.trust(c.Command.ID), c.helmBonus(h))
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: icon, text: hero, subtext: "Send a companion with +3 trust. The flagship loses its helmsman."})
		if len(gs.order.ports) > 0 {
			rows = append(rows, gs.sloopWatchRow())
			if gs.order.mission == escortMission {
				rows = append(rows, overlayRow{kind: rowCallout, icon: compassIcon, text: fmt.Sprintf("Escort · Stay within %d tiles", escortRange), subtext: "Follow the flagship with storm gear in place of cargo."},
					overlayRow{kind: rowCallout, icon: shipIcon, text: "Early squall warning · Half sail stays safe", subtext: "At full sail lose 1 hull per hour instead of 3 in squalls."})
			} else if gs.order.mission == followMission {
				rows = append(rows, overlayRow{kind: rowCallout, icon: compassIcon, text: "Follow the flagship", subtext: "Sail in your wake. Rejoin alongside at any port."}, gs.sloopTaskRow())
			} else {
				route := gs.order.ports[gs.order.index]
				dest := route.Port
				hint := "Price may change · Collect your officer there."
				if gs.order.mission == raidMission {
					hint = "Sell up to 5 here · No raids during truces."
				}
				if gs.order.mission == surveyMission || gs.order.mission == patrolMission {
					hint = "Collect your officer at the destination."
				}
				rows = append(rows, overlayRow{kind: rowCallout, icon: compassIcon, text: fmt.Sprintf("%s · %d tiles", dest.GetName(), route.Steps), subtext: hint, buttons: []overlayAction{{label: "Port (→)", disabled: len(gs.order.ports) < 2, do: func() { gs.fleetKey("Right") }}}},
					gs.sloopTaskRow())
			}
		}
		if f.Port != "" {
			reason := gs.dispatchReason()
			msg := reason
			if msg == "" {
				msg = fmt.Sprintf("Lose command after %d missed paydays.", sloopPatience(gs.company.helmsman().trust(gs.company.Command.ID)))
			}
			choice := func(m sloopMission, label, key string) overlayAction {
				if gs.order.mission == m {
					label = "Trade"
				}
				return overlayAction{label: label + " (" + key + ")", style: btnInfo, do: func() { gs.fleetKey(key) }}
			}
			rows = append(rows, overlayRow{text: msg}, overlayRow{buttons: []overlayAction{
				choice(followMission, "Follow", "F"), choice(escortMission, "Escort", "E"), choice(surveyMission, "Survey", "X"), choice(patrolMission, "Patrol", "P"),
			}}, overlayRow{buttons: []overlayAction{
				choice(raidMission, "Raid", "A"),
				{label: fmt.Sprintf("Dispatch %dg (D)", gs.order.cost()), style: btnPrimary, disabled: reason != "", disabledReason: reason, do: gs.dispatch},
			}})
		}
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: "Fleet", subtitle: gs.dockTown.GetName(), rows: rows}
}

func (gs *GameState) fleetOverview() overlayScreen {
	f := gs.fleet
	screen := overlayScreen{title: "Fleet", subtitle: "Trading sloop"}
	switch {
	case f.Destination != "":
		screen.rows = gs.sloopReport(false)
		if f.ReturnPort == "" && !(f.following() && len(f.Route) <= 1) {
			screen.rows = append(screen.rows, overlayRow{text: fmt.Sprintf("Recall at a shipwright (S, L) for %dg.", gs.company.sloopCostPerLeg())})
		}
	case f.Port != "":
		port := gs.towns.GetByID(f.Port)
		screen.rows = []overlayRow{
			{kind: rowCallout, icon: anchorIcon, text: "Berthed at " + port.GetName(), subtext: bearingTo(gs.player.GetPos(), port)},
			{text: "Visit the shipwright there (S, L) to dispatch your sloop."},
		}
	default:
		screen.rows = []overlayRow{
			{kind: rowCallout, icon: shipIcon, text: fmt.Sprintf("Buy a sloop for %dg at a shipwright (S, L)", sloopCost), subtext: fmt.Sprintf("Carry up to %d goods · 1g per leg plus 1g per hired hand.", sloopCapacity)},
			{kind: rowCallout, icon: hatIcon, text: "Give the helm to a companion with +3 trust", subtext: "Relieve them of other posts and stow their spyglass first."},
		}
	}
	if h := gs.home; h.Port != "" {
		port := gs.towns.GetByID(h.Port)
		screen.rows = append(screen.rows, overlayRow{text: fmt.Sprintf("Home · %s · %d/%d stored (S, O)", port.GetName(), h.total(), sloopCapacity)})
	}
	return screen
}

func (gs *GameState) sloopReport(atYard bool) []overlayRow {
	if gs.sloopClaimed() {
		return gs.claimedReport(atYard)
	}
	rows := gs.missionReport(atYard)
	if gs.fleet.MissedPay > 0 {
		return append([]overlayRow{{text: gs.sloopDeadline()}}, rows...)
	}
	return rows
}
func (gs *GameState) missionReport(atYard bool) []overlayRow {
	f := gs.fleet
	if f.following() {
		return gs.followReport(atYard)
	}
	port := gs.towns.GetByID(f.target())
	status := gs.towns.GetByID(f.Port).GetName() + " → " + port.GetName()
	cost := gs.company.sloopCostPerLeg()
	expenses := cost
	if f.ReturnPort != "" {
		status = "Recalled to " + port.GetName()
		expenses += cost
	}
	rows := []overlayRow{{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(gs.company.Away.Home+1)), text: "Captain " + gs.company.Away.Name, subtext: status}, {text: fmt.Sprintf("%d company hands · %d hired · %dg per leg", gs.company.SloopHands, sloopWatch-gs.company.SloopHands, cost)}}
	if f.Mission == raidMission {
		rows = append(rows, gs.raidReport(expenses)...)
	} else if f.Mission == patrolMission {
		rows = append(rows, gs.patrolRow(expenses))
		if n := f.Sightings.count(); n > 0 {
			last := gs.npcs.GetByID(f.Sightings[n-1])
			rows = append(rows, overlayRow{text: "Last seen · " + last.GetName()})
		}
	} else if f.Mission == escortMission {
		rows = append(rows, overlayRow{kind: rowCallout, icon: shipIcon, text: fmt.Sprintf("Escort recalled · %dg expenses", expenses), subtext: "Storm watch ended."})
	} else if f.Mission == followMission {
		rows = append(rows, overlayRow{kind: rowCallout, icon: shipIcon, text: fmt.Sprintf("Convoy · %d goods · %dg expenses", f.Units, expenses), subtext: "Follow ended · Unload when the officer rejoins."})
	} else if f.Mission == surveyMission {
		detail := "Mapping the passage · " + gs.survey.coverage()
		switch {
		case f.Delivered && f.Mapped > 0:
			detail = "Survey complete · +1 XP"
		case f.Delivered:
			detail = "Already charted · No XP"
		case f.ReturnPort != "":
			detail = "Survey cut short · Discoveries kept · No XP"
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: bookIcon, text: fmt.Sprintf("Survey · %d new squares · %dg expenses", f.Mapped, expenses), subtext: detail})
	} else if f.Delivered {
		rows = append(rows, overlayRow{kind: rowCallout, icon: purseIcon, text: fmt.Sprintf("Sold %d %s for %dg", f.Units, f.Good, f.Proceeds), subtext: fmt.Sprintf("Paid to purse · %dg expenses · %+dg before cargo cost", expenses, f.Proceeds-expenses)})
	} else {
		detail := "Sale at arrival prices"
		if f.ReturnPort != "" {
			detail = "Sale cancelled · Unload when the officer rejoins"
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: shipIcon, text: fmt.Sprintf("%d %s · %dg expenses", f.Units, f.Good, expenses), subtext: detail})
	}
	if f.waiting() && !atYard {
		rows = append(rows, overlayRow{kind: rowCallout, icon: anchorIcon, text: "Waiting at " + port.GetName(), subtext: bearingTo(gs.player.GetPos(), port) + " · Rejoin at the shipwright (S, L, R)."})
	} else if f.waiting() {
		reason := gs.rejoinReason()
		rows = append(rows, overlayRow{kind: rowCallout, icon: anchorIcon, text: "Waiting at " + port.GetName(), subtext: reason, buttons: []overlayAction{{label: "Rejoin (R)", style: btnSuccess, disabled: reason != "", disabledReason: reason, do: gs.collectSloop}}})
	} else {
		progress := fmt.Sprintf("%d tiles left · Gold ring on the chart", len(f.Route))
		if f.Blocked > 0 {
			progress = fmt.Sprintf("Waiting for traffic · %d tiles left", len(f.Route))
		}
		if len(f.Route) == 0 {
			progress = "Waiting for the port to reopen"
		}
		rows = append(rows, overlayRow{text: progress})
	}
	if atYard && f.ReturnPort == "" && (!f.Delivered || gs.dockTown != port) {
		reason := gs.purchaseReason(cost)
		detail := "Cancel the sale and bring the cargo back here."
		if f.Delivered {
			detail = "Return empty. Keep the sale proceeds."
		}
		if f.Mission == raidMission && f.Units == 0 {
			detail = "Stop raiding and return empty."
		} else if f.Mission == patrolMission {
			detail = "Abandon the patrol and forgo payment."
			if f.Delivered {
				detail = "Return with the patrol payment."
			}
		} else if f.Mission == surveyMission {
			detail = "Keep the survey and return."
			if !f.Delivered {
				detail = "Stop mapping. Keep discoveries but forgo XP."
			}
		}
		if reason != "" {
			detail = reason
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: compassIcon, text: "Recall to " + gs.dockTown.GetName(), subtext: detail, buttons: []overlayAction{{label: fmt.Sprintf("Recall %dg (C)", cost), disabled: reason != "", disabledReason: reason, do: gs.recallSloop}}})
	}
	return rows
}

func (gs *GameState) sloopWatchRow() overlayRow {
	n := gs.order.hands
	c := &gs.company
	ready := c.readyHands() - n
	detail := "Keep at least one ready hand aboard."
	if ready > 0 {
		speed := "Full speed"
		if penalty := c.watchPenalty(ready); penalty > 0 {
			speed = fmt.Sprintf("−%d%% speed", penalty)
		}
		meals := gs.mealsFor(c.aboardHands() - n)
		detail = fmt.Sprintf("Flagship · %d ready · %s · %s", ready, speed, mealCount(meals))
	}
	return overlayRow{kind: rowCallout, icon: wheelIcon, text: fmt.Sprintf("%d of ours · %d hired · %dg per leg", n, sloopWatch-n, gs.order.cost()), subtext: detail, buttons: []overlayAction{{label: "Hands (Space)", style: btnInfo, do: func() { gs.fleetKey("Space") }}}}
}

func (gs *GameState) sloopTaskRow() overlayRow {
	if gs.order.mission == raidMission {
		target := rivalFlag(gs.commission)
		if target == "" {
			target = "rival"
		}
		return overlayRow{kind: rowCallout, icon: shipIcon, text: fmt.Sprintf("Raid · One %s demand within %d tiles", target, raidRange), subtext: fmt.Sprintf("Below %d hands yield · Spend letter either way · %s −1", raidStrength(gs.order.hands), target)}
	}
	if gs.order.mission == patrolMission {
		return overlayRow{kind: rowCallout, icon: bookIcon, text: fmt.Sprintf("Patrol · Watch within %d tiles · No cargo", sightingRange), subtext: fmt.Sprintf("%dg per distinct merchant on arrival · Max %dg · 3 earn +1 XP", sightingPay, sightingPay*patrolLimit)}
	}
	if gs.order.mission == surveyMission {
		return overlayRow{kind: rowCallout, icon: bookIcon, text: "Survey the passage · No cargo", subtext: "Map as you sail. Finish with new squares for +1 XP."}
	}
	g, n := gs.order.good, gs.orderUnits()
	row := overlayRow{kind: rowCallout, icon: rumIcon + menuIcon(g), text: fmt.Sprintf("Load %d %s · %d aboard", n, g, gs.hold.Cargo.Amount(g)), buttons: []overlayAction{{label: "Cargo (↓)", do: func() { gs.fleetKey("Down") }}}}
	if gs.order.mission == followMission {
		row.subtext = "Return goods at pickup. No automatic sale."
		return row
	}
	dest := gs.order.ports[gs.order.index].Port
	m := *dest.Market()
	quote := sloopSale(&m, gs.economyCfg, g, n)
	local := *gs.dockTown.Market()
	here := sloopSale(&local, gs.economyCfg, g, n)
	detail := fmt.Sprintf("Here %dg · There %dg less %dg · Difference %+dg", here, quote, gs.order.cost(), quote-gs.order.cost()-here)
	if n == 0 {
		detail = "No cargo of this kind aboard."
	}
	row.subtext = detail
	return row
}
