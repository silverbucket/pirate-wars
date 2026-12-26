package main

import (
	"fmt"

	"pirate-wars/cmd/economy"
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
func (gs *GameState) contrabandRow() (overlayRow, bool) {
	if gs.contrabandOpen {
		good := gs.dockTown.Industry().Demand
		row := overlayRow{kind: rowCallout, icon: rumIcon + menuIcon(good), accentColor: colorWarn,
			text: fmt.Sprintf("Smuggle %d %s · This visit only", contrabandLot, good.Label())}
		if gs.cutter != nil {
			row.subtext = gs.cutter.name() + " in pursuit. The buyer won’t risk a deal."
		} else {
			legal := gs.lotValue(*gs.dockTown.Market(), good)
			row.subtext = fmt.Sprintf("Sell legally for %dg. Smuggling adds %d infamy and risks a fine up to %dg.", legal, 10, cutterFine)
			net, _ := gs.debt.split(legal + contrabandPremium)
			if cut := legal + contrabandPremium - net; cut > 0 {
				row.subtext = fmt.Sprintf("%dg goes to your rescue debt. Adds %d infamy and risks a fine up to %dg.", cut, 10, cutterFine)
			}
			row.buttons = []overlayAction{{label: fmt.Sprintf("Smuggle · %dg (R)", net), style: btnPrimary, do: gs.smuggle}}
		}
		return row, true
	}
	return overlayRow{}, false
}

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
