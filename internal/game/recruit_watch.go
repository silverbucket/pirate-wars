package game

import (
	"fmt"
	"math"
)

// Offer the next useful complement in one purchase. Keep places for
// recovering hands and count only people aboard against the berth limit.
func (gs *GameState) nextHireCount() int {
	c := &gs.company
	free := c.berths() - c.aboardHands()
	sails, guns := gs.battleWatch()
	for _, goal := range []int{c.fullWatch(), sails + guns, sails + guns + repairParty} {
		if n := goal - c.readyHands(); n > 0 && n <= free {
			return n
		}
	}
	return free
}

func (gs *GameState) battleSplit(ready int) string {
	sails, guns, spare := gs.stations(ready)
	return fmt.Sprintf("%d on sails, %d on guns, %d spare", sails, guns, spare)
}

func (gs *GameState) hirePreview(n int) string {
	c := gs.company
	ready := c.readyHands()
	before := gs.reloadSeconds(ready)
	sails, _, _ := gs.stations(ready)
	next, _, _ := gs.stations(ready + n)
	full, _ := gs.battleWatch()
	c.Experience = c.withRecruits(n, recruitExperience)
	after := gs.reloadWith(ready+n, &c)
	effect := fmt.Sprintf("Guns reload in %.0fs.", after)
	switch {
	case c.watchPenalty(ready) > 0:
		effect = fmt.Sprintf("Passage speed rises from %d%% to %d%%.", 100-c.watchPenalty(ready), 100-c.watchPenalty(ready+n))
	case math.IsInf(before, 1):
		effect = fmt.Sprintf("You can reload in %.0fs.", after)
	case math.Round(before) != math.Round(after):
		effect = fmt.Sprintf("Reload time goes from %.0fs to %.0fs.", before, after)
	case next > sails:
		effect = fmt.Sprintf("Battle speed rises from %.0f%% to %.0f%%.", 100*float64(sails)/float64(full), 100*float64(next)/float64(full))
	}
	return fmt.Sprintf("%s Food lasts %s. Wages will be %dg.", effect, foodDays(gs.mealsFor(gs.galleyHands()+n)), crewPay(c.Hands+n))
}

func (gs *GameState) deckhandRows() []overlayRow {
	c := &gs.company
	line := fmt.Sprintf("You start a fight with %s. %s", gs.battleSplit(c.readyHands()), gs.firstReload(gs.flagship.Hull))
	rows := []overlayRow{{kind: rowSection, text: gs.crewHeading()}, {text: line, height: 21},
		{text: fmt.Sprintf("Food lasts %s. You pay %s %dg every two months.", foodDays(gs.mealsLeft()), countHands(c.Hands), crewPay(c.Hands)), height: 21}}
	n := gs.nextHireCount()
	if n <= 0 {
		return append(rows, overlayRow{text: "All berths are full."})
	}
	row := func(key string, count int, style buttonStyle) overlayRow {
		title := fmt.Sprintf("%d aboard after hiring   ·   %s", c.aboardHands()+count, gs.battleSplit(c.readyHands()+count))
		reason := gs.hireHandsReason(count)
		return overlayRow{kind: rowCallout, icon: anchorIcon, text: title, subtext: gs.hirePreview(count), height: 64,
			buttons: []overlayAction{{label: fmt.Sprintf("Hire %d · %dg (%s)", count, count*handPrice, key), style: style, do: func() { gs.hireHands(count) }, disabled: reason != "", disabledReason: reason}}}
	}
	rows = append(rows, row("B", 1, btnDefault))
	if n > 1 {
		rows = append(rows, row("A", n, btnPrimary))
	}
	return append(rows, overlayRow{text: gs.recruitLesson(), height: 21})
}
