package main

import (
	"fmt"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/world"
)

type logEvent string

const (
	boughtCargo logEvent = "Bought"
	soldCargo   logEvent = "Sold"
	tookLetter  logEvent = "Accepted letter"
	paidLetter  logEvent = "Delivered letter"
	fittedSails logEvent = "Fitted fine sails"
	logPageSize          = 8
)

// Keep the facts, including the amount actually paid, independent of later prices.
type logEntry struct {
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
	entry.PortID = gs.dockTown.GetID()
	entry.Balance = gs.hold.Gold
	// The dock clock is stopped. Show consecutive clicks on one commodity
	// as a single shipment, even when the quote changed between units.
	if n := len(gs.history); n > 0 && entry.Quantity > 0 {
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
	rows := []overlayRow{{heading: true, text: fmt.Sprintf("Starting purse  %d     Change  %+d     Gold aboard  %d", gs.economyCfg.StartingGold, gs.hold.Gold-gs.economyCfg.StartingGold, gs.hold.Gold)}}
	if len(gs.history) == 0 {
		rows = append(rows, overlayRow{text: "Your first trade, letter or refit will appear here.", dim: true})
	}
	end := len(gs.history) - gs.logPage*logPageSize
	for i := end - 1; i >= max(0, end-logPageSize); i-- {
		e := gs.history[i]
		action := string(e.Event)
		switch e.Event {
		case boughtCargo, soldCargo:
			action += fmt.Sprintf(" %d x %s", e.Quantity, e.Good.Label())
		case tookLetter:
			action += " for " + gs.towns.GetByID(e.Destination).GetName()
		}
		day := gs.clock.TicksPerDay()
		minutes := (e.Tick % day) * 1440 / day
		stamp := fmt.Sprintf("Day %d   %02d:%02d   /   %s", 1+e.Tick/day, minutes/60, minutes%60, gs.towns.GetByID(e.PortID).GetName())
		rows = append(rows, overlayRow{text: ""}, overlayRow{text: stamp, dim: true}, overlayRow{text: fmt.Sprintf("%-40s %+5d gold     Balance %d", action, e.Gold, e.Balance)})
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: barLabelFor(logKeyMap(), "Close log"), do: gs.closeLog}}})
	pages := max(1, (len(gs.history)+logPageSize-1)/logPageSize)
	return overlayScreen{title: fmt.Sprintf("Captain's log    /    %d of %d", gs.logPage+1, pages), rows: rows}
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
