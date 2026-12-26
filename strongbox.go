package main

import (
	"fmt"
	"math"

	"pirate-wars/cmd/world"
)

// Only the purse can pay for goods, wages or repairs. Use both balances
// when reporting what the captain earned over a career.
func (gs *GameState) totalGold() int { return gs.hold.Gold + gs.banked }

func (gs *GameState) goldRoom() int { return math.MaxInt - gs.totalGold() }

// Automatic rewards can arrive even when a loaded career is at the
// integer limit. Return the amount actually credited for the log.
func (gs *GameState) creditGold(amount int) int {
	paid := min(amount, gs.goldRoom())
	gs.hold.Gold += paid
	return paid
}

func (gs *GameState) strongboxAccess() (deposit, withdraw string) {
	if gs.dockTown == nil || gs.zoneAt(gs.dockTown.GetPos()) != homeWaters {
		return "Only in home waters.", "Only in home waters."
	}
	r := gs.standing(gs.dockTown.GetFlag())
	if r.Score <= -2 || r.Reopens != 0 {
		return "Port closed.", "Port closed."
	}
	if r.Score <= 0 {
		deposit = "Earn friendly standing to deposit."
	}
	return
}

func (gs *GameState) depositGold() int {
	return max(0, min(gs.hold.Gold-40, gs.spendableGold()))
}

func (gs *GameState) transferGold(deposit bool) {
	if ViewType != world.ViewTypeDock || gs.dockPage != dockPageHome || gs.banked > math.MaxInt-gs.hold.Gold {
		return
	}
	put, take := gs.strongboxAccess()
	amount, event := gs.banked, logEvent("Withdrew from strongbox")
	if deposit {
		if put != "" {
			return
		}
		amount, event = -gs.depositGold(), "Banked ashore"
	} else if take != "" {
		return
	}
	if amount == 0 {
		return
	}
	gs.hold.Gold += amount
	gs.banked -= amount
	gs.record(logEntry{Event: event, Gold: amount})
}

func (gs *GameState) strongboxRow() overlayRow {
	put, take := gs.strongboxAccess()
	detail := "Keep 40g aboard. Withdraw free in home waters."
	if put != "" {
		detail = put
		if take == "" {
			detail += " Withdrawals allowed."
		}
	} else if gs.depositGold() == 0 {
		put = "Keep 40g aboard or the larger wage reserve."
		detail = put
	} else if gs.hold.Gold-gs.depositGold() > 40 {
		detail = fmt.Sprintf("Keeping %dg aboard for wages.", gs.payDue())
	}
	if take == "" && gs.banked == 0 {
		take = "Strongbox empty."
	}
	return overlayRow{kind: rowCallout, icon: purseIcon, accentColor: colorBrass,
		text:    fmt.Sprintf("Strongbox · %dg ashore · %dg aboard", gs.banked, gs.hold.Gold),
		subtext: detail, buttons: []overlayAction{
			{label: fmt.Sprintf("Bank %dg (D)", gs.depositGold()), style: btnPrimary, disabled: put != "", disabledReason: put, do: func() { gs.transferGold(true) }},
			{label: "Withdraw all (W)", style: btnInfo, disabled: take != "", disabledReason: take, do: func() { gs.transferGold(false) }},
		}}
}
