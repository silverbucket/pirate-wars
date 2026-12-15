package main

import (
	"fmt"

	"pirate-wars/cmd/economy"
)

func (gs *GameState) fleetKey(key string) bool {
	switch key {
	case "1", "F", "X", "E", "P", "A":
		if gs.fleet.Port != "" && gs.fleet.Destination == "" && len(gs.order.ports) > 0 {
			mission := surveyMission
			if key == "1" {
				mission = tradeMission
			} else if key == "F" {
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
			detail := "Send five goods with a trusted companion. Each trip costs 1g plus 1g per hired hand."
			if reason != "" {
				detail = reason
			}
			rows = append(rows, overlayRow{kind: rowCallout, icon: shipIcon, text: "Buy a sloop", subtext: detail, buttons: []overlayAction{{label: fmt.Sprintf("Buy %dg (B)", sloopCost), style: btnSuccess, disabled: reason != "", disabledReason: reason, do: gs.buySloop}}})
		}
		hero := "No helmsman"
		icon := wheelIcon
		if h := c.helmsman(); h != nil {
			icon = portraitIcon + menuIcon(gs.face(h.Home+1))
			hero = fmt.Sprintf("Helmsman %s has %d trust", h.Name, h.trust(c.Command.ID))
		}
		plan := "This sailor will captain the sloop. You’ll need another helmsman on your ship."
		if block := c.commandBlock(); block != "" {
			plan = "Cannot dispatch yet. " + block
		}
		rows = append(rows, overlayRow{kind: rowCallout, height: 76, icon: icon, text: hero, subtext: plan})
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
				hint := "Collect your officer here after the sale. Prices may change."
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
				h := c.helmsman()
				msg = fmt.Sprintf("After %d missed paydays, %s claims the sloop. Recover it for %dg plus back pay and lose 2 trust.", sloopPatience(h.trust(c.Command.ID)), h.Name, buybackCost)
			}
			choice := func(m sloopMission, label, key string) overlayAction {
				if gs.order.mission == m {
					return overlayAction{label: label + " selected", disabled: true}
				}
				return overlayAction{label: label + " (" + key + ")", style: btnInfo, do: func() { gs.fleetKey(key) }}
			}
			rows = append(rows, overlayRow{text: msg}, overlayRow{buttons: []overlayAction{
				choice(tradeMission, "Trade", "1"), choice(followMission, "Follow", "F"), choice(escortMission, "Escort", "E"), choice(surveyMission, "Survey", "X"), choice(patrolMission, "Patrol", "P"),
			}}, overlayRow{buttons: []overlayAction{
				choice(raidMission, "Raid", "A"),
				{label: fmt.Sprintf("Dispatch %s for %dg (D)", [...]string{"trade ship", "survey", "convoy", "escort", "patrol", "raid"}[gs.order.mission], gs.order.cost()), style: btnPrimary, disabled: reason != "", disabledReason: reason, do: gs.dispatch},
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
	next := gs.order
	next.hands = (n + 1) % (sloopWatch + 1)
	if left := c.readyHands() - next.hands; left > 0 {
		detail += fmt.Sprintf(". Next option costs %dg with %d left ready.", next.cost(), left)
	} else {
		detail += " The next crew would leave your ship short."
	}
	crew := [...]string{"Hire both deckhands", "Send one deckhand and hire one", "Send two of your deckhands"}
	return overlayRow{kind: rowCallout, icon: wheelIcon, text: fmt.Sprintf("%s for %dg per trip", crew[n], gs.order.cost()), subtext: detail, buttons: []overlayAction{{label: "Change crew (Space)", style: btnInfo, do: func() { gs.fleetKey("Space") }}}}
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
		return overlayRow{kind: rowCallout, icon: bookIcon, text: fmt.Sprintf("Patrol · Watch within %d tiles · No cargo", sightingRange), subtext: fmt.Sprintf("Earn %dg per merchant ship, up to %dg. Your sloop captain earns 1 XP for spotting three different ships.", sightingPay, sightingPay*patrolLimit)}
	}
	if gs.order.mission == surveyMission {
		return overlayRow{kind: rowCallout, icon: bookIcon, text: "Survey the passage · No cargo", subtext: "The sloop captain earns 1 XP for mapping new waters."}
	}
	g, n := gs.order.good, gs.orderUnits()
	row := overlayRow{kind: rowCallout, icon: rumIcon + menuIcon(g), text: fmt.Sprintf("Load %d %s · %d aboard", n, g, gs.hold.Cargo.Amount(g)), buttons: []overlayAction{{label: "Cargo (↓)", do: func() { gs.fleetKey("Down") }}}}
	if gs.losesBuyer(g, n) {
		row.height = 98
		row.detail = "Sending this cargo ends the tavern offer."
	}
	if gs.order.mission == followMission {
		row.subtext = "Your goods stay on the sloop until you rejoin it in port."
		return row
	}
	dest := gs.order.ports[gs.order.index].Port
	m := *dest.Market()
	quote := sloopSale(&m, gs.economyCfg, g, n)
	local := *gs.dockTown.Market()
	here := sloopSale(&local, gs.economyCfg, g, n)
	net := quote - gs.order.cost()
	detail := fmt.Sprintf("Sell here for %dg. The sloop earns the same after costs at current prices.", here)
	if net > here {
		detail = fmt.Sprintf("Sell here for %dg or send the sloop for %dg after costs. That earns %dg more.", here, net, net-here)
	}
	if net < here {
		detail = fmt.Sprintf("Sell here for %dg or send the sloop for %dg after costs. Selling here earns %dg more.", here, net, here-net)
	}
	if n == 0 {
		detail = "Buy goods at the merchant or choose another cargo."
	}
	row.subtext = detail
	return row
}
