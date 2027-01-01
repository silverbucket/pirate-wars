package game

import (
	"fmt"
	"strconv"
)

// A captain's past gives them something to do first. It is the first deed
// people can talk about. The tallies were kept long before renown was.
type firstGoal struct {
	task, hint, told string
	target           int
}

func goalFor(background string) firstGoal {
	switch background {
	case "Merchant":
		return firstGoal{"Sell goods at 3 different ports.", "Use the merchant exchange at three ports. Each port counts once.", "traded in three ports", 3}
	case "Smuggler":
		return firstGoal{"Sell 2 contraband lots.", "Bring the goods named in the tavern with a letter. Find the buyer on arrival.", "landed two loads of contraband", 2}
	case "Explorer":
		return firstGoal{"Survey 2 lighthouse coasts.", "Salvage wrecks for bearings, then sail alongside each lighthouse.", "charted two lighthouse coasts", 2}
	case "Shipwreck survivor":
		return firstGoal{"Recover 2 wreck strongboxes.", "Ask at different taverns. Furl beside a wreck and press Enter.", "raised two strongboxes from the deep", 2}
	default:
		return firstGoal{"Deliver 3 sealed letters.", "Accept a letter in port and dock at its destination.", "carried three sealed letters safely", 3}
	}
}

func (gs *GameState) careerProgress() int {
	switch gs.company.Profile.Background {
	case "Merchant":
		return len(gs.progress.SalePorts)
	case "Smuggler":
		return gs.progress.Smuggled / contrabandLot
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

// Whoever takes over already has a name aboard. Only the founder proves
// themselves this way, so an heir never gets credit for a past captain's work.
func (gs *GameState) firstAimOpen() bool {
	return gs.company.Command.ID == 0 && gs.worth(claim{Kind: firstAim}) > 0
}

func (gs *GameState) checkAim() {
	goal := goalFor(gs.company.Profile.Background)
	if gs.careerProgress() >= goal.target && gs.firstAimOpen() {
		gs.happened(Deed{Kind: metAim, Claims: []claim{{firstAim, "", goal.told}}})
	}
	if gs.earnedHardship() {
		gs.unlockHardship()
	}
}

func (gs *GameState) earnedHardship() bool {
	return titleTier(gs.renown()) >= captain || gs.careerProgress() >= goalFor(gs.company.Profile.Background).target
}

func (gs *GameState) allWatersTold() bool {
	n := 0
	for z := homeWaters; z <= pirateWaters; z++ {
		if gs.worth(claim{Kind: chartedWaters, Who: strconv.Itoa(int(z))}) == 0 {
			n++
		}
	}
	return n == int(pirateWaters)
}

// nextAim offers one thing to try. It names a deed, never a price, so the
// list of what pays stays out of sight.
func (gs *GameState) nextAim() string {
	if goal := goalFor(gs.company.Profile.Background); gs.firstAimOpen() {
		return fmt.Sprintf("%s You have done %d of %d. %s", goal.task, min(gs.careerProgress(), goal.target), goal.target, goal.hint)
	}
	best, found := featKind(""), false
	rank := func(k featKind) [3]int {
		r, own := featRules[k], 1
		if r.track == gs.calling() && r.track != friendship {
			own = 0
		}
		if r.track == friendship {
			own = 2
		}
		return [3]int{own, r.base, int(r.track)}
	}
	for k, r := range featRules {
		if k == chartedWaters && gs.allWatersTold() || r.aim == "" || gs.worth(claim{Kind: k}) == 0 {
			continue
		}
		if a, b := rank(k), rank(best); !found || a[0] < b[0] || a[0] == b[0] && (a[1] < b[1] || a[1] == b[1] && (a[2] < b[2] || a[2] == b[2] && k < best)) {
			best, found = k, true
		}
	}
	if !found {
		return "There is little left for you to prove."
	}
	return "To be better known: " + featRules[best].aim
}
