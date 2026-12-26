package main

import (
	"fmt"

	"pirate-wars/cmd/npc"
)

func (gs *GameState) canGrantPassage() bool {
	ship := gs.hailedTrader()
	return ship != nil && (ship.Response() == npc.Yielded || ship.Response() == npc.NoDemand && ship.RemembersRelease(gs.company.Command.ID) && gs.stores.Food < maxFood)
}

func (gs *GameState) grantPassage() {
	if !gs.canGrantPassage() {
		return
	}
	ship := gs.hailedTrader()
	release := ship.Response() == npc.Yielded
	if !ship.GrantPassage(gs.company.Command.ID) {
		return
	}
	msg := "Released " + ship.GetName() + " with cargo"
	if release {
		gs.expireReceipts()
		gs.rememberRelease(ship)
	} else {
		gs.stores.Food++
		msg = ship.GetName() + " · Safe passage · Food +1"
	}
	if gs.bountyTarget(ship.GetID()) {
		gs.bounty = bounty{}
		msg += " · Bounty abandoned"
	}
	gs.record(logEntry{Event: logEvent(msg)})
}

func (gs *GameState) passageRow(ship *npc.Npc) overlayRow {
	label := "Release (G)"
	title := "Let the cargo through"
	detail := "The report still travels · Hail later for a ration."
	if ship.Response() == npc.NoDemand {
		label = "Agree (G)"
		title = "“You let us go last time.”"
		detail = "One ration for safe passage."
		if gs.canDemand() {
			detail += " Demand cancels it."
		}
		if gs.stores.Food == maxFood {
			detail = "Food locker full · Come back for a ration."
		}
	}
	if gs.bountyTarget(ship.GetID()) {
		title += fmt.Sprintf(" · Lose %dg bounty", bountyPay)
	}
	return overlayRow{kind: rowCallout, icon: breadIcon, text: title, subtext: detail, buttons: []overlayAction{{label: label, style: btnInfo, do: gs.grantPassage, disabled: !gs.canGrantPassage(), disabledReason: "Food locker full"}}}
}
