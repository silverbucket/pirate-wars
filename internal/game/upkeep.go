package game

import (
	"fmt"

	"pirate-wars/internal/economy"
)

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
	Trouble               crewTrouble
	Warned                crewWarned
}

// Pay one gold per pair, rounding up. Wounded hands stay on the payroll.
func crewPay(hands int) int { return handPairs(hands) }

func handPairs(hands int) int { return (hands + 1) / 2 }

func (gs *GameState) payDue() int {
	return crewPay(gs.company.Hands) + gs.stores.Arrears
}

// Wages fall due on the first of every second month.
func (gs *GameState) payday() (due, gold int) {
	month := gs.month()
	return (month - month%2 + 2) * economy.TicksPerMonth, gs.payDue()
}

// fedThrough names the last month the stores aboard will cover.
func (gs *GameState) fedThrough() string {
	last := monthStart(gs.month() + gs.mealsLeft())
	if gs.mealsLeft() >= economy.MonthsPerYear {
		return last.MonthYear()
	}
	return last.MonthName()
}

// nextStores is when the crew next draws a month’s food.
func (gs *GameState) nextStores() string { return monthStart(gs.month() + 1).DayMonth() }

func (gs *GameState) payForecast() string {
	date, due := gs.payday()
	s := fmt.Sprintf("%dg wages due %s", due, dueDate(date))
	if due > gs.hold.Gold {
		s += fmt.Sprintf(", %dg short", due-gs.hold.Gold)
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

// Charge once at the month boundary. A warning ends the current travel batch.
func (gs *GameState) upkeepTick() {
	tick, month := gs.clock.CurrentTick(), economy.TicksPerMonth
	if tick%month != 0 {
		return
	}
	gs.monthAtSea()
	u := &gs.stores
	trouble := crewTrouble{Tick: tick, Before: u.Morale}
	hungry := !gs.serveMeal()
	ill := 0
	if hungry {
		event := logEvent("Stores ran out")
		if gs.company.MissedMeal {
			ill = gs.company.illnessRisk()
			gs.company.Sick += ill
			if ill > 0 {
				event = logEvent(fmt.Sprintf("Hungry month · %d fell ill", ill))
			}
		}
		gs.moraleEvent(event, -gs.company.hardship(), 0)
	}
	gs.company.MissedMeal = hungry
	sloopMsg := ""
	promiseResult := ""
	if tick/month%2 == 0 {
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
			trouble.Unpaid = true
			sloopMsg = gs.missSloopPay()
		}
	}
	if trouble.Hungry, trouble.Ill = hungry, ill; hungry || trouble.Unpaid {
		u.Trouble = trouble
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
		msg = fmt.Sprintf("Hungry month · %d fell ill · Restock", ill)
	case hungry:
		msg = "Stores ran out · No recovery"
		if gs.company.illnessRisk() > 0 {
			msg = "Stores ran out · Illness if they stay empty"
		}
	case left == 0:
		msg = "Last stores opened · Restock this month"
	case left == 1:
		msg = "Stores for one more month · Find a port"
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
		if u.Morale <= 20 {
			msg += " · Mutiny at zero"
		}
		// The crew's page tells a bad month in full, so the log needn't repeat it.
		told := hungry || trouble.Unpaid
		gs.interrupt(Stop{Reason: stopCrew, Text: fmt.Sprintf("%s · Morale %d", msg, u.Morale), logged: told})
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
		gs.setNotice("Overdue wages paid. Paying late earns no trust.")
	}
}

func (gs *GameState) storesScreen() overlayScreen {
	u := gs.stores
	var endurance string
	if gs.mealsLeft() == 0 {
		endurance = fmt.Sprintf("%d of %d rations. You need %d more by %s", u.Food, maxFood, gs.rationsFor(1)-u.Food, gs.nextStores())
	} else {
		endurance = fmt.Sprintf("%d of %d rations, enough through %s", u.Food, maxFood, gs.fedThrough())
	}
	portions := fmt.Sprintf("%d hands eat %d portions a month. A ration holds %d.", gs.company.aboardHands(), handPairs(gs.company.aboardHands()), gs.portionsPerRation())
	if u.Portions > 0 {
		portions += fmt.Sprintf(" You have %d left from the last one.", u.Portions)
	}
	foodReason := gs.purchaseReason(foodPrice)
	if u.Food >= maxFood {
		foodReason = "Stores full"
	}
	pay := overlayRow{kind: rowCallout, icon: purseIcon, text: gs.payForecast(), subtext: fmt.Sprintf("%d hands cost %dg every two months. Pay on time for +1 trust. Miss it and lose 2.", gs.company.Hands, crewPay(gs.company.Hands)), accentColor: colorHeadingNeedle}
	if u.Arrears > 0 {
		pay.subtext = fmt.Sprintf("%dg every two months, plus %dg overdue.", crewPay(gs.company.Hands), u.Arrears)
		pay.buttons = []overlayAction{{label: "Pay overdue (O)", style: btnInfo, do: gs.payArrears, disabled: gs.hold.Gold < u.Arrears, disabledReason: "Need the full amount"}}
	}
	return overlayScreen{title: "Ship’s stores", subtitle: gs.dockTown.GetName(), rows: []overlayRow{
		{kind: rowCallout, icon: breadIcon, text: endurance, subtext: portions, accentColor: colorBrass, buttons: []overlayAction{{label: "Buy 1 ration · 2g (B)", style: btnPrimary, do: gs.buyFood, disabled: foodReason != "", disabledReason: foodReason}}},
		{kind: rowSection, text: "Crew pay"},
		pay, gs.reserveRow(), gs.provisionRow(),
		{kind: rowSection, text: fmt.Sprintf("Morale   %d / 100", u.Morale)},
		{kind: rowMorale, height: 12},
		{text: fmt.Sprintf("Each hungry month or missed payday costs %d morale. Paying restores %d.", gs.company.hardship(), gs.company.paydayMorale())},
		{text: "Below 40 morale, speed drops 25%. At 20 the crew demands a share."},
		{kind: rowSpacer},
		{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}},
	}}
}
