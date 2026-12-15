package main

import "fmt"

const (
	foodPrice = 2
	maxFood   = 8
	lowMorale = 40
)

type upkeep struct {
	Heard                 bool
	Food, Morale, Arrears int
	Portions              int
	Kits                  int
	Repairs               repairOrder
	Reserve               bool
	Provision, Limit      int
}

// Pay one gold per pair, rounding up. Wounded hands stay on the payroll.
func crewPay(hands int) int { return handPairs(hands) }

func handPairs(hands int) int { return (hands + 1) / 2 }

func (gs *GameState) payDue() int {
	return crewPay(gs.company.Hands) + gs.stores.Arrears
}

func (gs *GameState) payday() (day, gold int) {
	elapsed := gs.clock.CurrentTick() / gs.clock.TicksPerDay()
	return elapsed - elapsed%2 + 3, gs.payDue()
}

func (gs *GameState) payForecast() string {
	day, due := gs.payday()
	s := fmt.Sprintf("Day %d · Pay %dg", day, due)
	if due > gs.hold.Gold {
		s += fmt.Sprintf(" · Short %dg", due-gs.hold.Gold)
	}
	return s
}

func (gs *GameState) moraleEvent(event logEvent, delta, cost int) {
	u := &gs.stores
	before := u.Morale
	u.Morale = min(100, max(0, before+delta))
	gs.hold.Gold -= cost
	gs.record(logEntry{Event: event, Morale: u.Morale - before, Gold: -cost})
}

func (gs *GameState) settlePay() {
	gs.moraleEvent("Crew paid", gs.company.paydayMorale(), gs.stores.Arrears)
	gs.clearArrears()
}

// Charge once at the day boundary. A warning ends the current travel batch.
func (gs *GameState) upkeepTick() {
	tick, day := gs.clock.CurrentTick(), gs.clock.TicksPerDay()
	if tick%day != 0 {
		return
	}
	u := &gs.stores
	hungry := !gs.serveMeal()
	ill := 0
	if hungry {
		event := logEvent("Missed meal")
		if gs.company.MissedMeal {
			ill = gs.company.illnessRisk()
			gs.company.Sick += ill
			if ill > 0 {
				event = logEvent(fmt.Sprintf("Missed meal · %d fell ill", ill))
			}
		}
		gs.moraleEvent(event, -gs.company.hardship(), 0)
	}
	gs.company.MissedMeal = hungry
	sloopMsg := ""
	promiseResult := ""
	if tick/day%2 == 0 {
		onTime := u.Arrears == 0
		u.Arrears += crewPay(gs.company.Hands)
		if u.Morale > 0 && gs.hold.Gold >= u.Arrears {
			if onTime {
				gs.company.rememberPay(1)
			}
			if gs.resolvePromises(respected) {
				promiseResult = "Promise kept"
			}
			paid := u.Arrears
			gs.settlePay()
			gs.reportPay(paid)
		} else {
			if gs.resolvePromises(resented) {
				promiseResult = "Promise broken"
			}
			gs.company.rememberPay(-2)
			gs.moraleEvent("Wages overdue", -gs.company.hardship(), 0)
			sloopMsg = gs.missSloopPay()
		}
	}
	if !hungry && u.Morale > 0 {
		gs.recoverLeaders()
		gs.recoverHands()
	}
	gs.repairAtSea()
	left := gs.mealsLeft()
	msg := ""
	switch {
	case ill > 0:
		msg = fmt.Sprintf("Missed meal · %d fell ill · Restock", ill)
	case hungry:
		msg = "Missed meal · No recovery"
		if gs.company.illnessRisk() > 0 {
			msg = "Missed meal · Illness if hungry again"
		}
	case left == 0:
		msg = "Last meal eaten · Restock before tomorrow"
	case left == 1:
		msg = "One meal left · Find a port"
	}
	if u.Arrears > 0 {
		if msg != "" {
			msg += " · "
		}
		msg += fmt.Sprintf("Owe crew %dg", u.Arrears)
	}
	if msg != "" {
		if promiseResult != "" {
			msg = promiseResult + " · " + msg
		}
		if sloopMsg != "" {
			msg = fmt.Sprintf("%s · Owe %dg", sloopMsg, u.Arrears)
		}
		gs.travelRate = 1
		gs.tickProgress = 0
		if u.Morale <= 20 {
			msg += " · Crew leaves at zero"
		}
		gs.setNotice(fmt.Sprintf("%s · Morale %d", msg, u.Morale))
	}
}

func (gs *GameState) buyFood() {
	if gs.stores.Food >= maxFood {
		return
	}
	if reason := gs.purchaseReason(foodPrice); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.stores.Food++
	gs.hold.Gold -= foodPrice
	gs.record(logEntry{Event: "One crew ration", Gold: -foodPrice})
}

func (gs *GameState) payArrears() {
	if gs.stores.Arrears > 0 && gs.hold.Gold >= gs.stores.Arrears {
		gs.settlePay()
		gs.setNotice("Arrears paid · Late pay leaves trust unchanged")
	}
}

func (gs *GameState) storesScreen() overlayScreen {
	u := gs.stores
	var endurance string
	if gs.mealsLeft() == 0 {
		endurance = fmt.Sprintf("Rations %d / %d · Need %d more tonight", u.Food, maxFood, gs.rationsFor(1)-u.Food)
	} else {
		endurance = fmt.Sprintf("Rations %d / %d · Fed through day %d", u.Food, maxFood, 1+gs.clock.CurrentTick()/gs.clock.TicksPerDay()+gs.mealsLeft())
	}
	foodReason := gs.purchaseReason(foodPrice)
	if u.Food >= maxFood {
		foodReason = "Stores full"
	}
	pay := overlayRow{kind: rowCallout, icon: purseIcon, text: gs.payForecast(), subtext: fmt.Sprintf("%d hands · %dg every two days. Trust +1 on time, −2 if missed.", gs.company.Hands, crewPay(gs.company.Hands)), accentColor: colorHeadingNeedle}
	if u.Arrears > 0 {
		pay.subtext = fmt.Sprintf("%dg every two days, plus %dg overdue.", crewPay(gs.company.Hands), u.Arrears)
		pay.buttons = []overlayAction{{label: "Pay overdue (O)", style: btnInfo, do: gs.payArrears, disabled: gs.hold.Gold < u.Arrears, disabledReason: "Need the full amount"}}
	}
	return overlayScreen{title: "Ship's stores", subtitle: "Feed the Crew", rows: []overlayRow{
		{kind: rowSection, text: "PROVISIONS"},
		{kind: rowCallout, icon: breadIcon, text: endurance, subtext: fmt.Sprintf("%d hands · %d per night · %d portions per ration · %d saved", gs.company.aboardHands(), handPairs(gs.company.aboardHands()), gs.portionsPerRation(), u.Portions), accentColor: colorBrass, buttons: []overlayAction{{label: "Buy 1 · 2g (B)", style: btnPrimary, do: gs.buyFood, disabled: foodReason != "", disabledReason: foodReason}}},
		{kind: rowSection, text: "CREW PAY"},
		pay, gs.reserveRow(), gs.provisionRow(),
		{kind: rowSection, text: fmt.Sprintf("MORALE   %d / 100", u.Morale)},
		{kind: rowMorale, height: 12},
		{text: fmt.Sprintf("Each missed meal or payday costs %d morale. Paying restores %d.", gs.company.hardship(), gs.company.paydayMorale())},
		{text: "Below 40 morale, speed drops 25%. At 20 the crew demands a share."},
		{kind: rowSpacer},
		{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}},
	}}
}
