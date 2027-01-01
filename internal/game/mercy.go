package game

import (
	"fmt"

	"pirate-wars/internal/npc"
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
		gs.dropBounty()
		msg += " · Bounty abandoned"
	}
	gs.record(logEntry{Event: logEvent(msg)})
}

func (gs *GameState) passageRow(ship *npc.Npc) overlayRow {
	label := "Release"
	title := "Let the cargo through"
	detail := "They’ll still report you. Hail them after delivery for a free ration."
	if ship.Response() == npc.NoDemand {
		label = "Agree"
		title = "“You let us go last time.”"
		detail = "They’ll give you a ration for safe passage."
		if gs.canDemand() {
			detail += " A demand cancels that."
		}
		if gs.stores.Food == maxFood {
			detail = "Your food locker is full. Come back later for their ration."
		}
	}
	if gs.bountyTarget(ship.GetID()) {
		title += fmt.Sprintf(" (lose the %dg bounty)", bountyPay)
		detail += gs.bellMinds()
	}
	return overlayRow{kind: rowCallout, icon: breadIcon, text: title, subtext: detail, buttons: []overlayAction{{label: label, style: btnInfo, do: gs.grantPassage, disabled: !gs.canGrantPassage(), disabledReason: "Food locker full"}}}
}
