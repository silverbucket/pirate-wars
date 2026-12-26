package main

import (
	"fmt"

	"pirate-wars/cmd/npc"
)

func (o *officer) hullSaved() int {
	return 6 + 2*min(3, o.XP)
}

func (gs *GameState) clashCost(ship *npc.Npc) (string, int) {
	cost := 16 + 2*max(0, ship.TraderHands()-gs.company.readyHands())
	if hero := gs.company.holder(gunner); hero != nil {
		return hero.Name, cost - hero.hullSaved()
	}
	return "Captain", cost
}

func (gs *GameState) canClash() bool {
	ship := gs.hailedTrader()
	if ship == nil || ship.Response() != npc.Refused || gs.prizeSize(ship) == 0 {
		return false
	}
	_, cost := gs.clashCost(ship)
	return gs.flagship.H > cost
}

func (gs *GameState) clash() {
	if !gs.canClash() {
		return
	}
	ship := gs.hailedTrader()
	name, cost := gs.clashCost(ship)
	ship.Concede()
	gs.flagship.H -= cost
	gs.raiseNotoriety(2)
	gs.learnFrom(victoryLesson)
	gs.preview = nil
	if hero := gs.company.holder(gunner); hero != nil {
		hero.XP++
	}
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s forced surrender · −%d hull · +2 notoriety", name, cost))})
}

func (gs *GameState) clashRow(ship *npc.Npc) overlayRow {
	name, cost := gs.clashCost(ship)
	after := gs.flagship
	after.H -= cost
	row := overlayRow{kind: rowCallout, text: fmt.Sprintf("%s · Force surrender", name), accentColor: colorWarn,
		subtext: fmt.Sprintf("Hull %d → %d · Drag %d%% · +2 notoriety", gs.flagship.H, after.H, after.Drag())}
	switch {
	case gs.prizeSize(ship) == 0:
		row.subtext = "No room for a prize. Free space in your hold."
	case gs.flagship.H <= cost:
		row.subtext = fmt.Sprintf("Unsafe · Need more than %d hull. Dismiss to withdraw.", cost)
	default:
		row.buttons = []overlayAction{{label: "Clash (J)", style: btnPrimary, do: gs.clash}}
	}
	return row
}
