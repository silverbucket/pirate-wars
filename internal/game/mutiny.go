package game

import (
	"cmp"
	"fmt"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"
)

const mutinyThreshold = 20

// One meeting per crisis. Refusal or a personal guarantee buys no
// further meetings until the crew recovers normal sailing morale.
func (gs *GameState) checkMutiny() bool {
	if gs.stores.Morale >= lowMorale {
		gs.stores.Heard = false
	}
	if gs.flagship.H <= 0 || gs.stores.Heard || gs.stores.Morale > mutinyThreshold {
		return false
	}
	gs.interrupt(Stop{Level: stopScreen, Reason: stopCrew, Text: "Crew hearing"})
	ViewType = world.ViewTypeMutiny
	return true
}

func (gs *GameState) guaranteeReason() string {
	h := gs.company.spokesman()
	if h == nil {
		return "No officer aboard to speak for you."
	}
	if h.Vouched {
		return "This officer has already vouched for you."
	}
	if h.trustMorale(gs.company.Command.ID) <= 0 {
		return fmt.Sprintf("Needs 3 trust · %s has %d.", h.Name, h.trust(gs.company.Command.ID))
	}
	return ""
}

func (gs *GameState) answerCrew(key string) {
	if ViewType != world.ViewTypeMutiny {
		return
	}
	u := &gs.stores
	var msg string
	switch key {
	case "P":
		cost := gs.payDue()
		if gs.hold.Gold < cost {
			return
		}
		gs.clearArrears()
		gs.moraleEvent("Crew bonus and arrears", lowMorale-u.Morale, cost)
		msg = "Crew paid · Morale restored to 40"
	case "V":
		if gs.guaranteeReason() != "" {
			return
		}
		h := gs.company.spokesman()
		h.Vouched = true
		h.Promise = payPromise{Captain: gs.company.Command.ID, State: promised}
		date, due := gs.payday()
		gs.moraleEvent(logEvent(fmt.Sprintf("%s vouched · Pay the crew by %s", h.Name, dueDate(date))), 20, 0)
		msg = fmt.Sprintf("%s vouched · Morale %d · Pay %dg by %s", h.Name, u.Morale, due, dueDate(date))
	case "R":
		gs.record(logEntry{Event: "Refused the crew’s demands"})
		msg = "Demands refused · At zero morale the crew fights you for the ship"
	default:
		return
	}
	u.Heard = u.Morale < lowMorale
	gs.heardWarning()
	ViewType = world.ViewTypeMainMap
	gs.setNotice(msg)
	gs.checkLoss()
}

func mutinyKeyMap() KeyMap {
	return KeyMap{
		{key: []string{"P"}, label: "Pay", cat: KeyCatAction, exec: func(gs *GameState) { gs.answerCrew("P") }},
		{key: []string{"V"}, label: "Vouch", cat: KeyCatAction, exec: func(gs *GameState) { gs.answerCrew("V") }},
		{key: []string{"R"}, label: "Refuse", cat: KeyCatAction, exec: func(gs *GameState) { gs.answerCrew("R") }},
		logItem(), quitItem(),
	}
}

func (gs *GameState) mutinyScreen() overlayScreen {
	u := gs.stores
	cost := gs.payDue()
	pay := "Restore morale to 40."
	title := "Pay a crew bonus"
	if u.Arrears > 0 {
		title = fmt.Sprintf("Pay a %dg bonus and %dg in back wages", crewPay(gs.company.Hands), u.Arrears)
	}
	if cost > gs.hold.Gold {
		pay += fmt.Sprintf(" Short %dg.", cost-gs.hold.Gold)
	}
	reason := gs.guaranteeReason()
	face, name := hatIcon, "an officer"
	if h := gs.company.spokesman(); h != nil {
		face, name = portraitIcon+menuIcon(gs.face(h.Home+1)), h.Name
	}
	date, due := gs.payday()
	pay += fmt.Sprintf(" Regular wages of %dg are still due on %s.", crewPay(gs.company.Hands), dueDate(date))
	offer := fmt.Sprintf("Once per officer. Morale rises to %d. You promise %dg by %s.", u.Morale+20, due, dueDate(date))
	hint := "If this officer vouches, talks end until morale reaches 40. Keep your word for +2 payday morale or lose 2 if you break it."
	if reason != "" {
		offer = reason
		hint = "Check the log for hungry months and missed wages. A settlement does not refill stores."
	}
	refuse := "At zero morale they fight you for the ship. No more talks until morale reaches 40."
	if u.Morale == 0 {
		refuse = "They fight you for the ship now. If they win, you also lose three months."
	}
	crew, below := gs.mutinySides()
	s := overlayScreen{title: "Mutiny", subtitle: "The crew demands a share", rows: []overlayRow{
		{kind: rowSection, text: fmt.Sprintf("%d HANDS   ·   MORALE %d   ·   STORES %s", gs.company.Hands, u.Morale, strings.ToUpper(economy.CountMonths(gs.mealsLeft())))},
		{text: strings.TrimSpace(u.Trouble.report(u.Arrears) + " The crew has stopped work.")},
		{kind: rowCallout, icon: purseIcon, text: title, subtext: pay, buttons: []overlayAction{{label: fmt.Sprintf("Pay %dg (P)", cost), style: btnSuccess, disabled: cost > gs.hold.Gold, disabledReason: "Not enough gold.", do: func() { gs.answerCrew("P") }}}},
		{kind: rowCallout, icon: face, text: "Ask " + name + " to vouch", subtext: offer, buttons: []overlayAction{{label: "Vouch (V)", style: btnInfo, disabled: reason != "", disabledReason: reason, do: func() { gs.answerCrew("V") }}}},
		{kind: rowCallout, icon: skullIcon, text: "Refuse the demand", subtext: refuse, buttons: []overlayAction{{label: "Refuse (R)", style: btnWarn, do: func() { gs.answerCrew("R") }}}},
	}}
	sides := "If they rise: " + sidesLine(crew, below, cmp.Or(crew.Leader, "the ringleader"))
	for _, line := range append(wrapTextPixels(sides, 860, gfx.FaceBody()), hint) {
		s.rows = append(s.rows, overlayRow{text: line})
	}
	s.rows = append(s.rows, overlayRow{buttons: []overlayAction{{label: "Log (G)", style: btnGhost, do: func() { logItem().exec(gs) }}}})
	return s
}
