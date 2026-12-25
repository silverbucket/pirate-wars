package main

import "fmt"

// Four months of campaign and two of truce. Stagger the fronts so a captain
// can seek another patron. The voyage clock also restores the treaties.
func (gs *GameState) treaty(flag string) (truce bool, nextMonth int) {
	month := gs.month()
	offset := 0
	switch flag {
	case "Dutch", "Spanish":
		offset = 1
	case "Pirate":
		offset = 2
	}
	phase := (month + offset) % 6
	if phase < 4 {
		return false, month + 4 - phase
	}
	return true, month + 6 - phase
}

func (gs *GameState) warStatus(flag string) string {
	truce, next := gs.treaty(flag)
	if truce {
		return fmt.Sprintf("Truce until %s", monthStart(next).MonthName())
	}
	return fmt.Sprintf("Campaign until %s", monthStart(next).MonthName())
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
		if truce && next-gs.month() == 2 {
			msg = fmt.Sprintf("%s truce · Letter suspended until %s", flag, monthStart(next).MonthName())
		} else if !truce && next-gs.month() == 4 {
			msg = flag + " campaign resumes · Letter active again"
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
