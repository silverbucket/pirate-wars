package game

import (
	"pirate-wars/internal/economy"
)

const (
	contrabandLot     = 3
	contrabandPremium = 6
)

// A transfer can close the offer even if the player buys the goods back.
func (gs *GameState) losesBuyer(good economy.Good, units int) bool {
	return gs.contrabandOpen && units > 0 && good == gs.dockTown.Industry().Demand && gs.hold.Cargo.Amount(good)-units < contrabandLot
}

func (gs *GameState) checkContrabandLot() {
	if gs.contrabandOpen && gs.hold.Cargo.Amount(gs.dockTown.Industry().Demand) < contrabandLot {
		gs.contrabandOpen = false
	}
}

func (gs *GameState) lotValue(market economy.TownMarket, good economy.Good) int {
	cargo := economy.NewCargoHold(contrabandLot)
	cargo.Add(good, contrabandLot)
	gold := 0
	economy.SellToTown(&market, &cargo, &gold, gs.economyCfg, good, contrabandLot)
	return gold
}

// A letter no longer arranges this sale. Keep the settlement separate
// for a future tavern agreement.
func (gs *GameState) smuggle() {
	if !gs.contrabandOpen || gs.dockTown == nil || gs.dockPage != dockPageTavern || gs.cutter != nil {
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
	defer gs.recognizeAmbition(gs.careerProgress())
	gs.contrabandOpen = false
	gross := contrabandPremium
	economy.SellToTown(gs.dockTown.Market(), &gs.hold.Cargo, &gross, gs.economyCfg, good, contrabandLot)
	paid := gs.creditSale(gross)
	gs.record(logEntry{Event: smuggledCargo, Good: good, Quantity: contrabandLot, Gold: paid})
	flag := gs.dockTown.GetFlag()
	gs.addInfamy(flag, 10)
	gs.knownCharge(gs.dockTown.GetID(), flag, 10)
	gs.decideStanding(flag, -8, gs.dockTown.GetID())
	gs.launchCustoms()
	if gs.cutter != nil {
		if gs.offices.Dispatched == nil {
			gs.offices.Dispatched = make(map[string]bool)
		}
		gs.offices.Dispatched[gs.dockTown.GetID()] = true
	}
}
