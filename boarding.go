package main

import (
	"fmt"

	"pirate-wars/cmd/npc"
)

func (c *shipCompany) readyHands() int { return c.aboardHands() - c.Wounded - c.Sick }

func (o *officer) handsSaved() int {
	return 1 + min(2, min(o.XP, 2)+o.Profile.bonus(command))
}

const boardingInjury = 30

func (gs *GameState) boardingCost(ship *npc.Npc) (string, *character, int) {
	wounds := 4 + max(0, ship.TraderHands()-gs.company.readyHands())/2
	if hero := gs.company.specialist(masterAtArms); hero != nil {
		return hero.Name, &hero.Profile, wounds - hero.handsSaved()
	}
	return "Captain", &gs.company.Profile, wounds
}

func (gs *GameState) canBoard() bool {
	ship := gs.hailedTrader()
	if ship == nil || ship.Response() != npc.Refused || gs.prizeSize(ship) == 0 {
		return false
	}
	_, leader, wounds := gs.boardingCost(ship)
	return leader.Health > boardingInjury && gs.company.readyHands() > wounds && !gs.company.specialist(masterAtArms).afraidOf(gs.company.Command.ID)
}

func (gs *GameState) board() {
	if !gs.canBoard() {
		return
	}
	ship := gs.hailedTrader()
	name, leader, wounds := gs.boardingCost(ship)
	ship.Concede()
	leader.Health -= boardingInjury
	if leader.Health <= boardingInjury {
		leader.Mortal = leader.Scars > 0
		leader.TreatBy = gs.clock.CurrentTick() + gs.clock.TicksPerDay()
		gs.travelRate, gs.tickProgress = 1, 0
	}
	gs.company.Wounded += wounds
	gs.raiseNotoriety(2)
	if hero := gs.company.specialist(masterAtArms); hero != nil {
		hero.XP++
	}
	if leader.TreatBy != 0 {
		msg := fmt.Sprintf("%s · Treat by %s · Company (K), Wounds (X)", name, gs.returnTime(leader.TreatBy))
		if leader.Mortal {
			msg = fmt.Sprintf("%s will die without care by %s · K, X", name, gs.returnTime(leader.TreatBy))
		}
		gs.setNotice(msg)
		gs.record(logEntry{Event: logEvent(msg)})
	}
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("%s boarded · Health %d · %d wounded · +2 notoriety", name, leader.Health, wounds))})
}

func (gs *GameState) boardRow(ship *npc.Npc) overlayRow {
	name, leader, wounds := gs.boardingCost(ship)
	ready := gs.company.readyHands()
	hero := gs.company.specialist(masterAtArms)
	row := overlayRow{kind: rowCallout, text: fmt.Sprintf("%s · Board for surrender", name), accentColor: colorWarn,
		subtext: fmt.Sprintf("%d wounded · %d ready · Meals to recover %d · +2 notoriety", wounds, ready-wounds, gs.company.nightsToRecover(wounds))}
	switch {
	case gs.prizeSize(ship) == 0:
		row.subtext = "No room for a prize."
	case leader.TreatBy != 0:
		row.subtext = "Treat in Company (K, X) before " + gs.returnTime(leader.TreatBy)
	case hero.afraidOf(gs.company.Command.ID):
		row.text = name + " · Afraid to board"
		row.subtext = fmt.Sprintf("Let me steer a course for %d more tiles · Assign helm (K, A, E)", hero.Fear.Remaining)
	case leader.Health <= boardingInjury:
		row.subtext = fmt.Sprintf("Health %d · Need over %d. Rest after a meal or change leader.", leader.Health, boardingInjury)
	case ready <= wounds:
		row.subtext = fmt.Sprintf("Unsafe · %d ready, %d injuries expected. Keep one on duty.", ready, wounds)
	default:
		row.text = fmt.Sprintf("%s · Board · Health %d → %d", name, leader.Health, leader.Health-boardingInjury)
		if leader.Health-boardingInjury <= boardingInjury {
			row.subtext = fmt.Sprintf("%d wounded · +2 notoriety · Treat within 24h or scar", wounds)
			if leader != &gs.company.Profile {
				row.subtext = fmt.Sprintf("%d wounded · +2 notoriety · Treat in 24h or scar and fear", wounds)
			}
			if leader.Scars > 0 {
				row.subtext = fmt.Sprintf("%d wounded · +2 notoriety · Leader dies without care in 24h", wounds)
			}
		}
		if penalty := gs.company.watchPenalty(ready - wounds); penalty > 0 {
			row.badge, row.badgeColor = fmt.Sprintf("−%d%% speed", penalty), colorWarn
		}
		row.buttons = []overlayAction{{label: "Board (B)", style: btnPrimary, do: gs.board}}
	}
	return row
}
