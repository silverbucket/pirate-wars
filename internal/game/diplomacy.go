package game

import "fmt"

// Only the two opposing states on a front can issue letters against
// each other. Defensive partners never become additional targets.
func rivalFlag(flag string) string {
	switch flag {
	case "English":
		return "French"
	case "French":
		return "English"
	case "Dutch":
		return "Spanish"
	case "Spanish":
		return "Dutch"
	}
	return ""
}

func partnerFlag(flag string, month int) string {
	english, french := "Dutch", "Spanish"
	if month/6%2 == 1 {
		english, french = french, english
	}
	switch flag {
	case "English":
		return english
	case "French":
		return french
	case english:
		return "English"
	case french:
		return "French"
	}
	return ""
}

func (gs *GameState) warNews(flag string) string {
	m := gs.month()
	partner := partnerFlag(flag, m)
	if partner == "" {
		return "Neutral league"
	}
	truce, next := gs.treaty(flag)
	state := "are at war"
	if truce {
		state = "have a truce"
	}
	return fmt.Sprintf("The %s %s with the %s until %s, and are allied with the %s until %s",
		flag, state, rivalFlag(flag), monthStart(next).MonthName(), partner, monthStart(m-m%6+6).MonthName())
}

// Four months of campaign and two of truce. Stagger the fronts so a captain
// can seek another patron. The voyage clock also restores the treaties.
func (gs *GameState) treaty(flag string) (truce bool, nextMonth int) {
	month := gs.month()
	offset := 0
	switch flag {
	case "Dutch", "Spanish":
		offset = 1
	case "English", "French":
	default:
		return true, 0
	}
	phase := (month + offset) % 6
	if phase < 4 {
		return false, month + 4 - phase
	}
	return true, month + 6 - phase
}

func (gs *GameState) warStatus(flag string) string {
	truce, next := gs.treaty(flag)
	if next == 0 {
		return "Neutral league"
	}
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
	endChase := false
	if flag := gs.commission; flag != "" {
		truce, next := gs.treaty(flag)
		if truce && next-gs.month() == 2 {
			if n := gs.quarry(); n != nil && n.GetFlag() == rivalFlag(flag) {
				endChase = true
			}
			msg = fmt.Sprintf("%s truce · Letter suspended until %s", flag, monthStart(next).MonthName())
		} else if !truce && next-gs.month() == 4 {
			msg = flag + " campaign resumes · Letter active again"
		}
	}
	target := gs.bounty.Ship
	if flag := gs.cancelTruceBounty(); flag != "" {
		if msg == "" {
			msg = flag + " truce"
		}
		msg += " · Bounty cancelled"
		endChase = endChase || target == gs.pursuit.ID
	}
	// A battle or an agreed surrender has already locked in its terms.
	if endChase && gs.pursuit.Mode == intercept && !gs.pursuit.Fighting && gs.pursuit.Waiting == 0 {
		gs.endPursuit("Truce · Interception ended")
	}
	if msg != "" {
		gs.record(logEntry{Event: logEvent(msg)})
		gs.interrupt(Stop{Reason: stopNews, Text: msg})
	}
}
