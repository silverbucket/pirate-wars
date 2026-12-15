package main

import (
	"fmt"

	"pirate-wars/cmd/npc"
)

func (c *shipCompany) readyHands() int { return c.Hands - c.Wounded - c.Sick }

func (o *officer) handsSaved() int {
	return 1 + min(2, min(o.XP, 2)+o.Profile.bonus(command))
}

func (gs *GameState) boardingCost(ship *npc.Npc) (string, int) {
	wounds := 4 + max(0, ship.TraderHands()-gs.company.readyHands())/2
	if hero := gs.company.specialist(masterAtArms); hero != nil {
		return hero.Name, wounds - hero.handsSaved()
	}
	return "Captain", wounds
}

func (gs *GameState) canBoard() bool {
	ship := gs.hailedTrader()
	if ship == nil || ship.Response() != npc.Refused || gs.prizeSize(ship) == 0 {
		return false
	}
	_, wounds := gs.boardingCost(ship)
	return gs.company.readyHands() > wounds
}

func (gs *GameState) board() {
	if !gs.canBoard() {
		return
	}
	ship := gs.hailedTrader()
	name, wounds := gs.boardingCost(ship)
	ship.Concede()
	gs.company.Wounded += wounds
	gs.raiseNotoriety(2)
	if hero := gs.company.specialist(masterAtArms); hero != nil {
		hero.XP++
	}
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s won surrender · %d wounded · +2 notoriety", name, wounds))})
}

func (gs *GameState) boardRow(ship *npc.Npc) overlayRow {
	name, wounds := gs.boardingCost(ship)
	ready := gs.company.readyHands()
	row := overlayRow{kind: rowCallout, text: fmt.Sprintf("%s · Board for surrender", name), accentColor: colorWarn,
		subtext: fmt.Sprintf("%d wounded · %d ready · Meals to recover %d · +2 notoriety", wounds, ready-wounds, gs.company.nightsToRecover(wounds))}
	switch {
	case gs.prizeSize(ship) == 0:
		row.subtext = "No room for a prize."
	case ready <= wounds:
		row.subtext = fmt.Sprintf("Unsafe · %d ready, %d injuries expected. Keep one on duty.", ready, wounds)
	default:
		if penalty := gs.company.watchPenalty(ready - wounds); penalty > 0 {
			row.badge, row.badgeColor = fmt.Sprintf("−%d%% speed", penalty), colorWarn
		}
		row.buttons = []overlayAction{{label: "Board (B)", style: btnPrimary, do: gs.board}}
	}
	return row
}
