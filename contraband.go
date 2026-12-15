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

// A courier can slip one lot past the quay. Only cargo brought in with
// the letter qualifies. Leaving port or selling the lot ends the offer.
func (gs *GameState) contrabandRow() (overlayRow, bool) {
	if gs.contrabandOpen {
		good := gs.dockTown.Industry().Demand
		row := overlayRow{kind: rowCallout, icon: rumIcon + menuIcon(good), accentColor: colorWarn,
			text: fmt.Sprintf("Smuggle %d %s · This visit only", contrabandLot, good.Label())}
		if gs.cutter != nil {
			row.subtext = gs.cutter.name() + " in pursuit. The buyer won’t risk a deal."
		} else {
			legal := gs.lotValue(*gs.dockTown.Market(), good)
			row.subtext = fmt.Sprintf("Sell legally for %dg. Smuggling adds %d notoriety and risks a fine up to %dg.", legal, notorietyStep, cutterFine)
			row.buttons = []overlayAction{{label: fmt.Sprintf("Smuggle · %dg (R)", legal+contrabandPremium), style: btnPrimary, do: gs.smuggle}}
		}
		return row, true
	}
	if gs.job.destination == "" || gs.job.due != 0 {
		return overlayRow{}, false
	}
	dest := gs.towns.GetByID(gs.job.destination)
	good := dest.Industry().Demand
	return overlayRow{kind: rowCallout, icon: rumIcon + menuIcon(good),
		text:    fmt.Sprintf("Smuggle %d %s to %s", contrabandLot, good.Label(), dest.GetName()),
		subtext: fmt.Sprintf("Arrive with all three goods and the letter. The tavern offers about %dg. Customs may fine you.", gs.lotValue(*dest.Market(), good)+contrabandPremium)}, true
}

func (gs *GameState) smuggle() {
	if !gs.contrabandOpen || gs.dockTown == nil || gs.dockPage != dockPageTavern || gs.cutter != nil {
		return
	}
	good := gs.dockTown.Industry().Demand
	if gs.hold.Cargo.Amount(good) < contrabandLot {
		return
	}
	defer gs.recognizeAmbition(gs.careerProgress())
	gs.contrabandOpen = false
	before := gs.hold.Gold
	economy.SellToTown(gs.dockTown.Market(), &gs.hold.Cargo, &gs.hold.Gold, gs.economyCfg, good, contrabandLot)
	gs.hold.Gold += contrabandPremium
	gs.record(logEntry{Event: smuggledCargo, Good: good, Quantity: contrabandLot, Gold: gs.hold.Gold - before})
	gs.raiseNotoriety(notorietyStep)
}
