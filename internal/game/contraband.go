package game

import (
	"fmt"

	"pirate-wars/internal/economy"
)

const (
	contrabandLot     = 3
	contrabandPremium = 15
)

// A transfer can close the offer even if the player buys the goods back.
func (gs *GameState) losesBuyer(good economy.Good, units int) bool {
	return gs.contrabandOpen && units > 0 && good == gs.dockTown.Industry().Demand && gs.hold.Cargo.Amount(good)-units < contrabandLot
}

func (gs *GameState) checkContrabandLot() {
	// All dockside transfers check the cargo here, including transfers to
	// another hull. Replacing missing goods must not revive a broken plan.
	if !gs.stillAboard() {
		gs.dropCargoPlan()
	}
	if gs.contrabandOpen && gs.hold.Cargo.Amount(gs.dockTown.Industry().Demand) < contrabandLot {
		gs.contrabandOpen = false
	}
}

func (gs *GameState) lotValue(market economy.TownMarket, good economy.Good) int {
	cargo := economy.NewCargoHold(contrabandLot)
	cargo.Set(good, contrabandLot)
	gold := 0
	economy.SellToTown(&market, &cargo, &gold, gs.economyCfg, good, contrabandLot)
	return gold
}

// smuggle sells the lot to the stranger if you get it past customs. A deal
// nobody sees costs you no infamy.
func (gs *GameState) smuggle() {
	if !gs.contrabandOpen || gs.dockTown == nil || gs.dockPage != dockPageTavern {
		return
	}
	good := gs.dockTown.Industry().Demand
	if gs.hold.Cargo.Amount(good) < contrabandLot {
		return
	}
	if net, _ := gs.debt.split(gs.lotValue(*gs.dockTown.Market(), good) + contrabandPremium); net > gs.goldRoom() {
		gs.setNotice("No room for the payment.")
		return
	}
	gs.contrabandOpen = false
	if gs.offices.Smuggled == nil {
		gs.offices.Smuggled = make(map[string]int)
	}
	gs.offices.Smuggled[gs.dockTown.GetID()] = gs.clock.CurrentTick()
	pilot := gs.pilotLanding()
	if pilot {
		gs.pilots.UsedAt = gs.dockTown.GetID()
		gs.record(logEntry{Event: logEvent("Kit says, " + pilotFarewell)})
	} else {
		if !gs.pastCustoms && !gs.slipPast("slip") {
			gs.caughtByCustoms(false)
			return
		}
		gs.pastCustoms = true
	}
	defer gs.recognizeAmbition(gs.careerProgress())
	gross := contrabandPremium
	economy.SellToTown(gs.dockTown.Market(), &gs.hold.Cargo, &gross, gs.economyCfg, good, contrabandLot)
	gs.checkContrabandLot()
	gs.landImports(gs.dockTown.GetID(), contrabandLot)
	gs.lineSale(good, contrabandLot)
	paid := gs.creditSale(gross)
	gs.record(logEntry{Event: smuggledCargo, Good: good, Quantity: contrabandLot, Gold: paid})
	if pilot {
		gs.pilotCall.sale = paid
		gs.setNotice(fmt.Sprintf("Kit landed your cargo for %dg. The favour is spent.", paid))
		return
	}
	gs.setNotice(fmt.Sprintf("You slipped past customs and got %dg", paid))
}
