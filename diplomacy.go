package main

import "fmt"

// Four days of war and two of truce. Stagger the fronts so a captain
// can seek another patron. The voyage clock also restores the treaties.
func (gs *GameState) treaty(flag string) (truce bool, nextDay int) {
	day := gs.clock.CurrentTick() / gs.clock.TicksPerDay()
	offset := 0
	switch flag {
	case "Dutch", "Spanish":
		offset = 1
	case "Pirate":
		offset = 2
	}
	phase := (day + offset) % 6
	if phase < 4 {
		return false, day + 1 + 4 - phase
	}
	return true, day + 1 + 6 - phase
}

func (gs *GameState) warStatus(flag string) string {
	truce, next := gs.treaty(flag)
	if truce {
		return fmt.Sprintf("Truce until D%d", next)
	}
	return fmt.Sprintf("War until D%d", next)
}

func (gs *GameState) cancelTruceBounty() string {
	b := gs.bounty
	if b.Ship == "" || b.Won {
		return ""
	}
	flag := gs.towns.GetByID(b.Port).GetFlag()
	if truce, _ := gs.treaty(flag); !truce {
		return ""
	}
	gs.bounty = bounty{}
	return flag
}

func (gs *GameState) treatyTick() {
	msg := ""
	if flag := gs.commission; flag != "" {
		truce, next := gs.treaty(flag)
		day := gs.clock.CurrentTick()/gs.clock.TicksPerDay() + 1
		if truce && next-day == 2 {
			msg = fmt.Sprintf("%s truce · Letter suspended until D%d", flag, next)
		} else if !truce && next-day == 4 {
			msg = flag + " at war · Letter active again"
		}
	}
	if flag := gs.cancelTruceBounty(); flag != "" {
		if msg == "" {
			msg = flag + " truce"
		}
		msg += " · Bounty cancelled"
	}
	if msg != "" {
		gs.travelRate, gs.tickProgress = 1, 0
		gs.record(logEntry{Event: logEvent(msg)})
		gs.setNotice(msg)
	}
}
