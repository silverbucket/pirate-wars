package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

type logEvent string

const (
	claimedPrize  logEvent = "Prize"
	boughtCargo   logEvent = "Bought"
	soldCargo     logEvent = "Sold"
	smuggledCargo logEvent = "Smuggled"
	tookLetter    logEvent = "Accepted letter"
	paidLetter    logEvent = "Delivered letter"
	fittedSails   logEvent = "Fitted fine sails"
	logPageSize            = 8
	maxLogEntries          = 1500
)

// Keep the facts, including the amount actually paid, independent of later prices.
type logEntry struct {
	SuppliedFort bool `json:",omitempty"`

	Witness     string `json:",omitempty"`
	Officer     string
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
	gross       int  // A sale before the harbour took its share of a rescue debt. Never saved.
	afar        bool // Bought straight onto another ship. Never saved.
}

func (gs *GameState) record(entry logEntry) {
	// Loading, purchases, prizes and returning sloop cargo all record
	// the new hold here, before the next sale or transfer.
	gs.trackLetterCargo()
	gs.saves.changes++
	entry.Tick = gs.clock.CurrentTick()
	if gs.dockTown != nil {
		entry.PortID = gs.dockTown.GetID()
	}
	entry.Balance = gs.hold.Gold
	gs.progress.trade(entry)
	gs.followTrade(entry)
	entry.gross, entry.afar = 0, false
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
	if len(gs.history) > maxLogEntries {
		gs.history = gs.history[len(gs.history)-maxLogEntries:]
	}
}

func (gs *GameState) logScreen() overlayScreen {
	delta := gs.totalGold() - gs.purse
	rows := []overlayRow{{kind: rowSection, text: fmt.Sprintf("Departure purse   %d gold     ·     Banked   %dg     ·     Voyage total   %+d gold", gs.purse, gs.banked, delta)}}
	if gs.debt.Owed > 0 {
		rows = append(rows, overlayRow{text: fmt.Sprintf("Rescue debt · %dg left · A quarter of sales and prizes goes to the harbour.", gs.debt.Owed)})
	}
	if len(gs.history) == 0 {
		rows = append(rows, overlayRow{
			kind:        rowCallout,
			text:        "No ledger entries yet",
			subtext:     "Your first trade, courier letter, or shipwright refit will be recorded here.",
			italic:      true,
			accentColor: colorPanelEdge,
		})
	}

	end := len(gs.history) - gs.logPage*logPageSize

	for i := end - 1; i >= max(0, end-logPageSize); i-- {
		e := gs.history[i]
		icon := coinIcon
		action := string(e.Event)
		if e.Morale != 0 {
			action += fmt.Sprintf(" · morale %+d", e.Morale)
		}
		switch e.Event {
		case fittedSails:
			icon = shipIcon
		case boughtCargo, soldCargo, smuggledCargo, claimedPrize, storedCargo, loadedCargo:
			icon = cargoIcon(e.Good)
			action += fmt.Sprintf(" %d × %s", e.Quantity, e.Good.Label())
		case tookLetter:
			icon = letterIcon
			dest := gs.towns.GetByID(e.Destination).GetName()
			if e.Duty != "" {
				action = fmt.Sprintf("Letter · %s · %s", e.Duty, dest)
			} else {
				action += " for " + dest
			}
		case paidLetter:
			icon = letterIcon
			if e.Officer != "" {
				action = fmt.Sprintf("Letter delivered · %s +1 XP", e.Officer)
			}
		}
		portName := "At sea"
		if e.PortID != "" {
			portName = gs.towns.GetByID(e.PortID).GetName()
		}
		entry := overlayRow{kind: rowCallout, icon: icon, height: 56, text: action, subtext: fmt.Sprintf("%s    ·    %s    ·    Purse %dg", careerDate(e.Tick).Full(), portName, e.Balance)}
		if e.Witness != "" {
			entry.subtext += " · Witness: " + e.Witness
		}
		if e.Gold != 0 {
			entry.badge = fmt.Sprintf("%+dg", e.Gold)
			entry.badgeColor, entry.badgeEdge, entry.badgeBg = colorGood, colorGoodEdge, colorGoodBg
			if e.Gold < 0 {
				entry.badgeColor, entry.badgeEdge, entry.badgeBg = colorDanger, colorDangerEdge, colorDangerBg
			}
		}
		rows = append(rows, entry)
	}
	pages := max(1, (len(gs.history)+logPageSize-1)/logPageSize)
	actions := []overlayAction{
		{label: "Older (←)", disabled: gs.logPage+1 >= pages, disabledReason: "This is the oldest page.", do: func() { gs.logPage++ }},
		{label: "Newer (→)", disabled: gs.logPage == 0, disabledReason: "This is the newest page.", do: func() { gs.logPage-- }},
		{label: barLabelFor(logKeyMap(), "Close log"), style: btnGhost, do: gs.closeLog},
	}

	rows = append(rows,
		overlayRow{kind: rowSpacer},
		overlayRow{buttons: actions},
	)
	return overlayScreen{
		icon:     bookIcon,
		title:    "Captain's Log",
		subtitle: "Voyage history",
		badge:    fmt.Sprintf("Page %d of %d", gs.logPage+1, pages),
		rows:     rows,
	}
}

func (gs *GameState) closeLog() { ViewType = gs.logReturnView }

func logItem() keyItem {
	return keyItem{key: []string{"G"}, label: "Log", cat: KeyCatAux, exec: (*GameState).openLog}
}

func (gs *GameState) openLog() {
	gs.logReturnView = ViewType
	gs.logPage = 0
	ViewType = world.ViewTypeLog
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
