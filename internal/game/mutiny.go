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
	if gs.company.regard(h) < loyalAt {
		return fmt.Sprintf("%s will vouch for you when their regard reaches +%d. It is %+d now.", h.Name, loyalAt, gs.company.regard(h))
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
		msg = "Your crew goes back to work. Morale is back to 40."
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
		msg = "You refused. At zero morale your crew will fight you for the ship."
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
		if h == gs.company.ringleader() && reason != "" {
			reason = h.Name + " is leading the mutiny."
		} else {
			face, name = gs.shipmateFace(h), h.Name
		}
	}
	date, due := gs.payday()
	pay += fmt.Sprintf(" Regular wages of %dg are still due on %s.", crewPay(gs.company.Hands), dueDate(date))
	offer := fmt.Sprintf("Morale rises to %d. You promise %dg by %s. They can only vouch once.", u.Morale+20, due, dueDate(date))
	hint := "A promise ends talks until morale reaches 40. Keep it for 2 more morale on payday. Break it and lose 2."
	if reason != "" {
		offer = reason
		hint = "Check the log for hungry months and missed wages. A settlement does not refill stores."
	}
	refuse := "At zero morale they fight you for the ship. No more talks until morale reaches 40."
	if u.Morale == 0 {
		refuse = "They fight you for the ship now. If they win, you also lose three months."
	}
	crew, below := gs.mutinySides()
	speaker := &sceneSpeaker{name: "A sailor on watch", role: "Speaking for the crew", words: "“We won’t work another watch without our share, Captain.”"}
	if h := gs.company.ringleader(); h != nil {
		speaker.name, speaker.portrait = h.Name, gs.shipmateFace(h)
		speaker.role = sentence(h.yourPost()) + "  ·  Leading the mutiny"
	}
	s := overlayScreen{title: "Mutiny", subtitle: "Your crew demands a share", rows: []overlayRow{
		{kind: rowSection, text: fmt.Sprintf("%d HANDS   ·   MORALE %d   ·   STORES %s", gs.company.Hands, u.Morale, strings.ToUpper(economy.CountMonths(gs.mealsLeft())))},
		{kind: rowSpeaker, height: 162, speaker: speaker},
		{kind: rowSection, text: "Your orders    " + u.Trouble.report(u.Arrears)},
		{kind: rowCallout, icon: purseIcon, text: title, subtext: pay, buttons: []overlayAction{{label: fmt.Sprintf("Pay %dg", cost), style: btnSuccess, disabled: cost > gs.hold.Gold, disabledReason: "Not enough gold.", do: func() { gs.answerCrew("P") }}}},
		{kind: rowCallout, height: 78, icon: face, text: "Ask " + name + " to vouch for you", subtext: offer, buttons: []overlayAction{{label: "Ask for help", style: btnInfo, disabled: reason != "", disabledReason: reason, do: func() { gs.answerCrew("V") }}}},
		{kind: rowCallout, icon: skullIcon, text: "Refuse the demand", subtext: refuse, buttons: []overlayAction{{label: "Refuse", style: btnWarn, do: func() { gs.answerCrew("R") }}}},
	}}
	sides := "If they rise, " + sidesLine(crew, below, cmp.Or(crew.Leader, "the ringleader"))
	for _, line := range append(wrapTextPixels(sides, 860, gfx.FaceBody()), hint) {
		s.rows = append(s.rows, overlayRow{text: line})
	}
	s.rows = append(s.rows, overlayRow{buttons: []overlayAction{{label: "Log (G)", style: btnGhost, do: func() { logItem().exec(gs) }}}})
	return s
}
