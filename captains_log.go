package main

import (
	"fmt"
	"image/color"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"
)

type logEvent string

const (
	claimedPrize logEvent = "Prize"
	boughtCargo  logEvent = "Bought"
	soldCargo    logEvent = "Sold"
	tookLetter   logEvent = "Accepted letter"
	paidLetter   logEvent = "Delivered letter"
	fittedSails  logEvent = "Fitted fine sails"
	logPageSize           = 8
)

// Keep the facts, including the amount actually paid, independent of later prices.
type logEntry struct {
	Morale      int
	Duty        assignment
	Tick        int
	PortID      string
	Event       logEvent
	Destination string
	Good        economy.Good
	Quantity    int
	Gold        int
	Balance     int
}

func (gs *GameState) record(entry logEntry) {
	entry.Tick = gs.clock.CurrentTick()
	if gs.dockTown != nil {
		entry.PortID = gs.dockTown.GetID()
	}
	entry.Balance = gs.hold.Gold
	// The dock clock is stopped. Show consecutive clicks on one commodity
	// as a single shipment, even when the quote changed between units.
	if n := len(gs.history); n > 0 && entry.Quantity > 0 && entry.Event != claimedPrize {
		last := &gs.history[n-1]
		if last.Tick == entry.Tick && last.PortID == entry.PortID && last.Event == entry.Event && last.Good == entry.Good {
			last.Quantity += entry.Quantity
			last.Gold += entry.Gold
			last.Balance = entry.Balance
			return
		}
	}
	gs.history = append(gs.history, entry)
}

func (gs *GameState) logScreen() overlayScreen {
	delta := gs.hold.Gold - gs.economyCfg.StartingGold
	deltaColor := color.Color(colorGood)
	if delta < 0 {
		deltaColor = colorDanger
	} else if delta == 0 {
		deltaColor = colorTextMuted
	}

	rows := []overlayRow{
		{
			kind: rowKPI,
			kpis: []kpiCell{
				{label: "STARTING PURSE", value: fmt.Sprintf("%dg", gs.economyCfg.StartingGold), color: colorText},
				{label: "NET VOYAGE CHANGE", value: fmt.Sprintf("%+dg", delta), color: deltaColor},
				{label: "GOLD ABOARD", value: fmt.Sprintf("%dg", gs.hold.Gold), color: colorHeading},
			},
		},
	}
	if len(gs.history) == 0 {
		rows = append(rows, overlayRow{
			kind:        rowCallout,
			text:        "No ledger entries yet",
			subtext:     "Your first trade, courier letter, or shipwright refit will be recorded here.",
			italic:      true,
			accentColor: colorPanelEdge,
		})
	} else {
		rows = append(rows, overlayRow{
			kind: rowTableHeader,
			cols: []tableCol{
				{x: 12, text: "TIME"},
				{x: 92, text: "PORT"},
				{x: 214, text: "ENTRY"},
				{x: 518, text: "CHANGE", right: true},
				{x: 622, text: "BALANCE", right: true},
			},
		})
	}

	end := len(gs.history) - gs.logPage*logPageSize
	rowIdx := 0
	for i := end - 1; i >= max(0, end-logPageSize); i-- {
		e := gs.history[i]
		action := string(e.Event)
		if e.Morale != 0 {
			action += fmt.Sprintf(" · morale %+d", e.Morale)
		}
		switch e.Event {
		case boughtCargo, soldCargo, claimedPrize:
			action += fmt.Sprintf(" %d × %s", e.Quantity, e.Good.Label())
		case tookLetter:
			dest := gs.towns.GetByID(e.Destination).GetName()
			if e.Duty != "" {
				action = fmt.Sprintf("Letter · %s · %s", e.Duty, dest)
			} else {
				action += " for " + dest
			}
		case paidLetter:
			if e.Duty != "" {
				action = fmt.Sprintf("Paid · %s · %s +1 XP", e.Duty, gs.company.Officer.Name)
			}
		}
		day := gs.clock.TicksPerDay()
		minutes := (e.Tick % day) * 1440 / day
		portName := "At sea"
		if e.PortID != "" {
			portName = gs.towns.GetByID(e.PortID).GetName()
		}
		timeStamp := fmt.Sprintf("D%d %02d:%02d", 1+e.Tick/day, minutes/60, minutes%60)

		goldStr := "—"
		goldClr := color.Color(colorTextDim)
		goldX := 518
		var pillBg, pillEd color.Color
		if e.Gold > 0 {
			goldStr = fmt.Sprintf("+%dg", e.Gold)
			goldClr = colorGood
			pillBg = colorGoodBg
			pillEd = colorGoodEdge
			goldX = 525 // 7px pill right-padding puts numeric right edge flush at 518
		} else if e.Gold < 0 {
			goldStr = fmt.Sprintf("%dg", e.Gold)
			goldClr = colorDanger
			pillBg = colorDangerBg
			pillEd = colorDangerEdge
			goldX = 525
		}

		rows = append(rows, overlayRow{
			kind:    rowTableRow,
			height:  34,
			striped: rowIdx%2 == 1,
			text:    fmt.Sprintf("%s %s  %s  %+d gold  Balance %d", timeStamp, portName, action, e.Gold, e.Balance),
			cols: []tableCol{
				{x: 12, text: timeStamp, color: colorTextDim, mono: true},
				{x: 92, maxW: 114, text: portName, color: colorTextMuted},
				{x: 214, maxW: 244, text: action, color: colorText},
				{x: goldX, text: goldStr, color: goldClr, right: true, mono: true, bold: e.Gold != 0, pillBg: pillBg, pillEd: pillEd},
				{x: 622, text: fmt.Sprintf("%dg", e.Balance), color: colorHeading, right: true, mono: true, bold: true},
			},
		})
		rowIdx++
	}

	pages := max(1, (len(gs.history)+logPageSize-1)/logPageSize)
	actions := []overlayAction{}
	if (gs.logPage+1)*logPageSize < len(gs.history) {
		actions = append(actions, overlayAction{label: "Older (←)", style: btnDefault, do: func() { gs.logPage++ }})
	}
	if gs.logPage > 0 {
		actions = append(actions, overlayAction{label: "Newer (→)", style: btnDefault, do: func() { gs.logPage-- }})
	}
	actions = append(actions, overlayAction{label: barLabelFor(logKeyMap(), "Close log"), style: btnPrimary, do: gs.closeLog})

	rows = append(rows,
		overlayRow{kind: rowSpacer},
		overlayRow{buttons: actions},
	)
	return overlayScreen{
		title:    "Captain's Log",
		subtitle: "Voyage Ledger",
		badge:    fmt.Sprintf("Page %d of %d", gs.logPage+1, pages),
		rows:     rows,
	}
}

func (gs *GameState) closeLog() { ViewType = gs.logReturnView }

func logItem() keyItem {
	return keyItem{key: []string{"G"}, label: "Log", cat: KeyCatAux, exec: func(gs *GameState) {
		gs.logReturnView = ViewType
		gs.logPage = 0
		ViewType = world.ViewTypeLog
	}}
}

func logKeyMap() KeyMap {
	return KeyMap{
		{key: []string{"G", "Escape"}, label: "Close log", cat: KeyCatAction, exec: (*GameState).closeLog},
		{key: []string{"Left"}, label: "Older", cat: KeyCatAction,
			barEnabled: func(gs *GameState) bool { return (gs.logPage+1)*logPageSize < len(gs.history) },
			exec:       func(gs *GameState) { gs.logPage++ }},
		{key: []string{"Right"}, label: "Newer", cat: KeyCatAction,
			barEnabled: func(gs *GameState) bool { return gs.logPage > 0 },
			exec:       func(gs *GameState) { gs.logPage-- }},
		quitItem(),
	}
}
