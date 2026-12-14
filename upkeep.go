package main

import "fmt"

const (
	foodPrice = 2
	maxFood   = 8
	wages     = 6
	lowMorale = 40
)

type upkeep struct {
	Food, Morale, Arrears int
	Reserve               bool
	Provision, Limit      int
}

func (gs *GameState) payday() (day, gold int) {
	elapsed := gs.clock.CurrentTick() / gs.clock.TicksPerDay()
	return elapsed - elapsed%2 + 3, wages + gs.stores.Arrears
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
	gs.stores.Arrears = 0
}

// Charge once at the day boundary. A warning ends the current travel batch.
func (gs *GameState) upkeepTick() {
	tick, day := gs.clock.CurrentTick(), gs.clock.TicksPerDay()
	if tick%day != 0 {
		return
	}
	u := &gs.stores
	hungry := u.Food == 0
	if hungry {
		gs.moraleEvent("Missed meal", -gs.company.hardship(), 0)
		if u.Morale == 0 {
			return
		}
	} else {
		u.Food--
		if gs.company.specialist(cook) != nil && u.Morale < 100 {
			gs.moraleEvent("Cook’s hot meal", 1, 0)
		}
	}
	if tick/day%2 == 0 {
		u.Arrears += wages
		if gs.hold.Gold >= u.Arrears {
			paid := u.Arrears
			gs.settlePay()
			gs.reportPay(paid)
		} else {
			gs.moraleEvent("Wages overdue", -gs.company.hardship(), 0)
		}
	}
	msg := ""
	switch {
	case hungry:
		msg = "Missed meal · Restock at port"
	case u.Food == 0:
		msg = "Last ration eaten · Restock before tomorrow"
	case u.Food == 1:
		msg = "One ration left · Find a port"
	}
	if u.Arrears > 0 {
		if msg != "" {
			msg += " · "
		}
		msg += fmt.Sprintf("Owe crew %dg", u.Arrears)
	}
	if msg != "" {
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
	}
}

func (gs *GameState) storesScreen() overlayScreen {
	u := gs.stores
	endurance := "No rations left"
	if u.Food > 0 {
		endurance = fmt.Sprintf("%d / %d rations · Fed through day %d", u.Food, maxFood, 1+gs.clock.CurrentTick()/gs.clock.TicksPerDay()+u.Food)
	}
	foodReason := gs.purchaseReason(foodPrice)
	if u.Food >= maxFood {
		foodReason = "Stores full"
	}
	pay := overlayRow{kind: rowCallout, icon: purseIcon, text: gs.payForecast(), subtext: "6 gold every two days. All wages paid.", accentColor: colorHeadingNeedle}
	if u.Arrears > 0 {
		pay.subtext = fmt.Sprintf("6 gold every two days, plus %d gold overdue.", u.Arrears)
		pay.buttons = []overlayAction{{label: "Pay overdue (O)", style: btnInfo, do: gs.payArrears, disabled: gs.hold.Gold < u.Arrears, disabledReason: "Need the full amount"}}
	}
	return overlayScreen{title: "Ship's stores", subtitle: "Feed the Crew", rows: []overlayRow{
		{kind: rowSection, text: "PROVISIONS"},
		{kind: rowCallout, icon: breadIcon, text: endurance, subtext: fmt.Sprintf("One ration feeds all %d hands at midnight.", gs.company.Hands), accentColor: colorBrass, buttons: []overlayAction{{label: "Buy 1 · 2g (B)", style: btnPrimary, do: gs.buyFood, disabled: foodReason != "", disabledReason: foodReason}}},
		{kind: rowSection, text: "CREW PAY"},
		pay, gs.reserveRow(), gs.provisionRow(),
		{kind: rowSection, text: fmt.Sprintf("MORALE   %d / 100", u.Morale)},
		{kind: rowMorale, height: 12},
		{text: fmt.Sprintf("Each missed meal or payday costs %d morale. Paying restores %d.", gs.company.hardship(), gs.company.paydayMorale())},
		{text: "Below 40 morale, speed drops 25%. At zero, the crew leaves."},
		{kind: rowSpacer},
		{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}},
	}}
}
