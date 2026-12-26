package main

import (
	"fmt"
	"math"

	"pirate-wars/cmd/economy"
)

const contractLot = 3

// Allow one month per 24 water tiles, rounded up. The offer is available
// only at the dispatch office, so detours cannot restart the clock.
func (gs *GameState) contractTerm() int {
	return ((gs.job.steps + 23) / 24) * economy.TicksPerMonth
}

func (gs *GameState) contractTerms() (economy.Good, int) {
	good := gs.towns.GetByID(gs.job.destination).Industry().Demand
	return good, contractLot * gs.economyCfg.Price(good)
}

func (gs *GameState) contractLabel() string {
	good, pay := gs.contractTerms()
	if gs.clock.CurrentTick() > gs.job.due {
		return "Contract expired. Keep the cargo. Letter still pays."
	}
	return fmt.Sprintf("%d %s · %dg · Due %s, %s left", contractLot, good.Label(), pay, dueDate(gs.job.due), gs.daysLeft(gs.job.due))
}

func (gs *GameState) contractRow() (overlayRow, bool) {
	if gs.job.destination == "" || (gs.job.due == 0 && gs.offers[0].destination == "") {
		return overlayRow{}, false
	}
	good, pay := gs.contractTerms()
	dest := gs.towns.GetByID(gs.job.destination)
	row := overlayRow{kind: rowCallout, height: 64, icon: letterIcon, text: "Contract · " + dest.GetName()}
	if gs.job.due != 0 {
		row.subtext = gs.contractLabel()
		return row, true
	}
	row.text = fmt.Sprintf("%s · %d %s for %dg", dest.GetName(), contractLot, good.Label(), pay)
	row.subtext = fmt.Sprintf("Sign to take the %dg letter too. Only cargo is due within %s. No tavern deal on arrival.", gs.job.reward, economy.CountMonths(gs.contractTerm()/economy.TicksPerMonth))
	if gs.job.accepted {
		row.subtext = fmt.Sprintf("Deliver within %s for extra pay. You keep the letter but lose the tavern deal.", economy.CountMonths(gs.contractTerm()/economy.TicksPerMonth))
	}
	short := contractLot - gs.hold.Cargo.Amount(good)
	label := "Sign (C)"
	if short > 0 {
		market := *gs.dockTown.Market()
		cargo := economy.NewCargoHold(short)
		budget := math.MaxInt
		if economy.BuyFromTown(&market, &cargo, &budget, gs.economyCfg, good, short) == short {
			label = fmt.Sprintf("Need %d · %dg", short, math.MaxInt-budget)
		} else {
			label = "Short in port"
		}
	}
	row.buttons = []overlayAction{{label: label, style: btnSuccess, disabled: short > 0, disabledReason: "Bring the full lot aboard first.", do: gs.signContract}}
	return row, true
}

func (gs *GameState) signContract() {
	if gs.dockTown == nil || gs.dockPage != dockPageMerchant || gs.job.due != 0 || gs.job.destination == "" || gs.offers[0].destination == "" {
		return
	}
	good, _ := gs.contractTerms()
	if gs.hold.Cargo.Amount(good) < contractLot {
		return
	}
	gs.takeLetter()
	gs.job.due = gs.clock.CurrentTick() + gs.contractTerm()
	gs.record(logEntry{Event: logEvent("Signed · " + gs.contractLabel())})
	gs.checkMerchantPassage()
}

func (gs *GameState) settleContract() {
	good, pay := gs.contractTerms()
	switch {
	case gs.clock.CurrentTick() > gs.job.due:
		gs.contractResult = "Cargo contract expired · Keep or sell the cargo"
	case gs.hold.Cargo.Amount(good) < contractLot:
		gs.contractResult = "Too little cargo · Keep or sell what’s aboard"
	default:
		gs.hold.Cargo.Remove(good, contractLot)
		market := gs.dockTown.Market()
		market.SetStock(good, market.Stock(good)+contractLot, gs.economyCfg)
		gs.hold.Gold += pay
		gs.contractResult = fmt.Sprintf("Delivered %d %s · +%dg", contractLot, good.Label(), pay)
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("Contract · Delivered %d %s", contractLot, good.Label())), Gold: pay})
		return
	}
	gs.record(logEntry{Event: logEvent(gs.contractResult)})
}
