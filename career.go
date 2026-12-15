package main

import "fmt"

// All five ambitions use permanent evidence already kept by the voyage.
// Loading a captain who sailed before ambitions existed credits past work.
type careerGoal struct {
	title, task, hint string
	target            int
}

func goalFor(background string) careerGoal {
	switch background {
	case "Merchant":
		return careerGoal{"Merchant prince", "Sell goods at 3 different ports.", "Use the merchant exchange at three ports. Each port counts once.", 3}
	case "Smuggler":
		return careerGoal{"Ghost of the quay", "Sell 2 contraband lots.", "Bring the goods named in the tavern with a letter. Find the buyer on arrival.", 2}
	case "Explorer":
		return careerGoal{"Master chartmaker", "Survey 2 lighthouse coasts.", "Salvage wrecks for bearings, then sail alongside each lighthouse.", 2}
	case "Shipwreck survivor":
		return careerGoal{"Salvage master", "Recover 2 wreck strongboxes.", "Ask at different taverns. Furl beside a wreck and press Enter.", 2}
	default:
		return careerGoal{"Fleet courier", "Deliver 3 sealed letters.", "Accept a letter in port and dock at its destination.", 3}
	}
}

func (gs *GameState) careerProgress() int {
	switch gs.company.Profile.Background {
	case "Merchant":
		ports := map[string]bool{}
		for _, e := range gs.history {
			if e.Event == soldCargo && e.PortID != "" && e.Quantity > 0 {
				ports[e.PortID] = true
			}
		}
		return len(ports)
	case "Smuggler":
		units := 0
		for _, e := range gs.history {
			if e.Event == smuggledCargo {
				units += e.Quantity
			}
		}
		return units / contrabandLot
	case "Explorer", "Shipwreck survivor":
		count := 0
		for _, w := range gs.wrecks {
			if gs.company.Profile.Background == "Explorer" {
				if w.light != nil && w.light.visited {
					count++
				}
			} else if w.recovered {
				count++
			}
		}
		return count
	default:
		return gs.company.Deliveries
	}
}

func (gs *GameState) ambitionStatus() string {
	goal := goalFor(gs.company.Profile.Background)
	n := gs.careerProgress()
	if n >= goal.target {
		return "Earned · " + goal.title + " · " + goal.task
	}
	return fmt.Sprintf("Ambition %d/%d · %s", n, goal.target, goal.task)
}

func (gs *GameState) ambitionRow() overlayRow {
	goal := goalFor(gs.company.Profile.Background)
	row := overlayRow{kind: rowCallout, icon: hatIcon, text: gs.ambitionStatus(), subtext: goal.hint}
	row.buttons = []overlayAction{{label: "Career (C)", style: btnInfo, do: func() { careerItem().exec(gs) }}}
	if gs.careerProgress() >= goal.target {
		row.accentColor = colorGood
		row.subtext = "Hardship start unlocked. Keep sailing or retire in port."
	}
	return row
}

// Compare both sides of the action. Selling twice in one port or revisiting
// a surveyed coast cannot award the same title twice.
func (gs *GameState) recognizeAmbition(before int) {
	goal := goalFor(gs.company.Profile.Background)
	if before >= goal.target || gs.careerProgress() < goal.target {
		return
	}
	gs.unlockHardship()
	msg := "Title earned · " + goal.title
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg + " · V for career")
}
