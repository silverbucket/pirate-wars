package main

import (
	"fmt"

	"pirate-wars/cmd/world"
)

const mutinyThreshold = 20

// One meeting per crisis. Refusal or a personal guarantee buys no
// further meetings until the crew recovers normal sailing morale.
func (gs *GameState) checkMutiny() bool {
	if gs.stores.Morale >= lowMorale {
		gs.stores.Heard = false
	}
	if gs.damage >= maxDamage || gs.stores.Heard || gs.stores.Morale > mutinyThreshold {
		return false
	}
	gs.travelRate, gs.tickProgress = 1, 0
	gs.notice = notice{}
	ViewType = world.ViewTypeMutiny
	return true
}

func (gs *GameState) guaranteeReason() string {
	h := gs.company.Officer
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
		h := &gs.company.Officer
		h.Vouched = true
		h.Promise = payPromise{Captain: gs.company.Command.ID, State: promised}
		day, due := gs.payday()
		gs.moraleEvent(logEvent(fmt.Sprintf("%s vouched · Pay the crew on day %d", h.Name, day)), 20, 0)
		msg = fmt.Sprintf("%s vouched · Morale %d · Pay %dg on day %d", h.Name, u.Morale, due, day)
	case "R":
		gs.record(logEntry{Event: "Refused the crew’s demands"})
		msg = "Demands refused · At zero morale the crew deserts"
	default:
		return
	}
	u.Heard = u.Morale < lowMorale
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
	pay := fmt.Sprintf("%dg bonus + %dg overdue · Restore morale to 40.", crewPay(gs.company.Hands), u.Arrears)
	if cost > gs.hold.Gold {
		pay += fmt.Sprintf(" Short %dg.", cost-gs.hold.Gold)
	}
	reason := gs.guaranteeReason()
	day, due := gs.payday()
	offer := fmt.Sprintf("Once · +20 morale · Day %d payroll (%dg)", day, due)
	hint := "Promise full wages. As first officer, they give +2 pay morale for respect or −2 for resentment."
	if reason != "" {
		offer = reason
		hint = "Check the log for missed meals and wages. A settlement does not refill stores."
	}
	refuse := "Desertion at zero · No more talks until morale 40."
	if u.Morale == 0 {
		refuse = "The crew takes command. Your voyage ends."
	}
	return overlayScreen{title: "Mutiny", subtitle: "The crew demands a share", rows: []overlayRow{
		{kind: rowSection, text: fmt.Sprintf("%d HANDS   ·   MORALE %d   ·   %s aboard", gs.company.Hands, u.Morale, mealCount(gs.mealsLeft()))},
		{text: "The hands have stopped work. The ship’s clock is paused."},
		{kind: rowCallout, icon: purseIcon, text: "Pay the crew", subtext: pay, buttons: []overlayAction{{label: fmt.Sprintf("Pay %dg (P)", cost), style: btnSuccess, disabled: cost > gs.hold.Gold, disabledReason: "Not enough gold.", do: func() { gs.answerCrew("P") }}}},
		{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(gs.company.Officer.Home+1)), text: "Ask " + gs.company.Officer.Name + " to vouch", subtext: offer, buttons: []overlayAction{{label: "Vouch (V)", style: btnInfo, disabled: reason != "", disabledReason: reason, do: func() { gs.answerCrew("V") }}}},
		{kind: rowCallout, icon: skullIcon, text: "Refuse the demand", subtext: refuse, buttons: []overlayAction{{label: "Refuse (R)", style: btnWarn, do: func() { gs.answerCrew("R") }}}},
		{text: hint},
		{buttons: []overlayAction{{label: "Log (G)", style: btnGhost, do: func() { logItem().exec(gs) }}}},
	}}
}
