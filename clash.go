package main

import (
	"fmt"

	"pirate-wars/cmd/npc"
)

func (o *officer) hullSaved() int {
	return 4 + 2*min(3, o.XP) + 2*min(2, o.Profile.bonus(resilience))
}

func (gs *GameState) clashCost(ship *npc.Npc) (string, int) {
	cost := 16 + 2*max(0, ship.TraderHands()-gs.company.readyHands())
	if hero := gs.company.specialist(masterGunner); hero != nil {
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
	return maxDamage-gs.damage > cost
}

func (gs *GameState) clash() {
	if !gs.canClash() {
		return
	}
	ship := gs.hailedTrader()
	name, cost := gs.clashCost(ship)
	ship.Concede()
	gs.damage += cost
	gs.notoriety += 2
	gs.preview = nil
	if hero := gs.company.specialist(masterGunner); hero != nil {
		hero.XP++
	}
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s forced surrender · −%d hull · +2 notoriety", name, cost))})
}

func (gs *GameState) clashRow(ship *npc.Npc) overlayRow {
	name, cost := gs.clashCost(ship)
	row := overlayRow{kind: rowCallout, text: fmt.Sprintf("%s · Force surrender", name), accentColor: colorWarn,
		subtext: fmt.Sprintf("Hull %d → %d · +2 notoriety · Prize %d %s", maxDamage-gs.damage, maxDamage-gs.damage-cost, gs.prizeSize(ship), ship.TraderGood().Label())}
	switch {
	case gs.prizeSize(ship) == 0:
		row.subtext = "No room for a prize. Free space in your hold."
	case maxDamage-gs.damage <= cost:
		row.subtext = fmt.Sprintf("Unsafe · Need more than %d hull. Dismiss to withdraw.", cost)
	default:
		row.buttons = []overlayAction{{label: "Clash (J)", style: btnPrimary, do: gs.clash}}
	}
	return row
}
