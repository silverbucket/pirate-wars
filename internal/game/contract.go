package game

import (
	"fmt"

	"pirate-wars/internal/economy"
)

const contractLot = 3

func (gs *GameState) contractTerms() (economy.Good, int) {
	// Signed contracts predate the 36-tile districts. The old save
	// recorded only a destination, so recover its original demand.
	p := gs.towns.GetByID(gs.job.destination).GetPos()
	good := [...]economy.Good{economy.GoodRum, economy.GoodPowder, economy.GoodCloth}[(p.X/80+p.Y/80)%3]
	return good, contractLot * gs.economyCfg.Price(good)
}

func (gs *GameState) contractLabel() string {
	good, pay := gs.contractTerms()
	if gs.clock.CurrentTick() > gs.job.due {
		return "Contract expired. Keep the cargo. Letter still pays."
	}
	return fmt.Sprintf("%d %s · %dg · Due %s, %s left", contractLot, good.Label(), pay, dueDate(gs.job.due), gs.daysLeft(gs.job.due))
}

// Previously signed contracts can still be delivered. New offers wait for ES-7.
func (gs *GameState) contractRow() (overlayRow, bool) {
	if gs.job.due == 0 {
		return overlayRow{}, false
	}
	return overlayRow{kind: rowCallout, height: 64, icon: letterIcon, text: "Contract · " + gs.towns.GetByID(gs.job.destination).GetName(), subtext: gs.contractLabel()}, true
}

func (gs *GameState) settleContract() {
	good, pay := gs.contractTerms()
	switch {
	case gs.clock.CurrentTick() > gs.job.due:
		gs.contractResult = "Cargo contract expired · Keep or sell the cargo"
	case gs.hold.Cargo.Amount(good) < contractLot:
		gs.contractResult = "Too little cargo · Keep or sell what’s aboard"
	case gs.atCustoms() && gs.hold.Cargo.Amount(good)-gs.hold.Cargo.Stolen(good) < contractLot:
		gs.contractResult = "Customs look for stolen cargo here · Contract not delivered"
	default:
		deliver := func() { gs.hold.Cargo.Remove(good, contractLot) }
		if gs.atCustoms() {
			gs.ownFirst(good, deliver)
		} else {
			deliver()
		}
		market := gs.dockTown.Market()
		market.SetStock(good, market.Stock(good)+contractLot, gs.economyCfg)
		pay = gs.creditSale(pay)
		gs.contractResult = fmt.Sprintf("Delivered %d %s · +%dg", contractLot, good.Label(), pay)
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("Contract · Delivered %d %s", contractLot, good.Label())), Gold: pay})
		return
	}
	gs.record(logEntry{Event: logEvent(gs.contractResult)})
}
