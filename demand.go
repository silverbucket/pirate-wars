package main

import (
	"fmt"

	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/hail"
	"pirate-wars/cmd/npc"
)

// Always use the selected contact. The first ship alongside may be a different trader.
func (gs *GameState) hailedTrader() *npc.Npc {
	if gs.scene.Kind == victoryScene {
		return gs.npcs.GetByID(gs.scene.Battle.Rival) // They come to you.
	}
	return gs.contactByID(gs.hailData.NpcID)
}

func (gs *GameState) contactByID(id string) *npc.Npc {
	for _, ship := range gs.nearbyShips() {
		if ship.GetID() == id {
			return ship
		}
	}
	return nil
}

func (gs *GameState) prizeSize(ship *npc.Npc) int {
	return min(ship.TraderAmount()/2, gs.hold.Cargo.FreeSpace())
}

func (gs *GameState) canDemand() bool {
	ship := gs.hailedTrader()
	return ship != nil && ship.Response() == npc.NoDemand && gs.prizeSize(ship) > 0
}

func (gs *GameState) canClaim() bool {
	ship := gs.hailedTrader()
	return ship != nil && ship.Response() == npc.Yielded && gs.prizeSize(ship) > 0
}

func (gs *GameState) demandCargo() {
	if !gs.canDemand() {
		return
	}
	ship := gs.hailedTrader()
	ship.AnswerDemand(gs.demandStrength(ship))
	flag := ship.GetFlag()
	consequence := "+1 notoriety"
	authority := ""
	if gs.licensed(flag) {
		authority = gs.commission
		consequence = gs.commission + " commission used"
		gs.spendCommission()
	} else {
		gs.raiseNotoriety(1)
		if gs.commission != "" && gs.commission == flag {
			consequence += ", commission lost"
			gs.spendCommission()
		}
	}
	gs.changeStanding(flag, -1)
	event := logEvent("Demand refused · " + consequence)
	if ship.Response() == npc.Yielded {
		event = logEvent("Trader yields · " + consequence)
	}
	event += logEvent(fmt.Sprintf(" · %s %d", ship.GetFlag(), gs.standing(ship.GetFlag()).Score))
	gs.happened(Deed{Kind: demandMade, At: gs.player.GetPos(), Actor: gs.player.GetID(), Victim: ship.GetID(), Flag: flag, Authority: authority})
	gs.record(logEntry{Event: event, Witness: ship.GetName()})
}

func (gs *GameState) shareBonus() int {
	return min(8, 100-gs.stores.Morale)
}

func (gs *GameState) canSharePrize() bool {
	return gs.canClaim() && gs.prizeSize(gs.hailedTrader()) >= 2 && gs.shareBonus() > 0
}

func (gs *GameState) sharePrize() {
	if gs.canSharePrize() {
		gs.takePrize(true)
	}
}

func (gs *GameState) claimCargo() { gs.takePrize(false) }

func (gs *GameState) takePrize(share bool) {
	ship := gs.hailedTrader()
	if ship == nil {
		return
	}
	taken := ship.TransferPrize(&gs.hold.Cargo)
	if taken == 0 {
		return
	}
	gs.hailData = hail.PayloadFromNPC(ship)
	gs.record(logEntry{Event: claimedPrize, Quantity: taken, Good: ship.TraderGood()})
	if share {
		gs.hold.Cargo.Remove(ship.TraderGood(), 1)
		gs.moraleEvent(logEvent("Crew share · 1 "+ship.TraderGood().Label()), gs.shareBonus(), 0)
	}
	if gs.bountyTarget(ship.GetID()) {
		gs.bounty.Won = true
		gs.setNotice(fmt.Sprintf("Bounty earned · Dock at %s for %dg", gs.towns.GetByID(gs.bounty.Port).GetName(), bountyPay))
	}
}

func (gs *GameState) demandRow(ship *npc.Npc) overlayRow {
	row := overlayRow{kind: rowCallout, accentColor: colorBrass}
	qty := gs.prizeSize(ship)
	switch {
	case ship.Response() == npc.SafePassage:
		row.text = "Safe passage"
		row.subtext = "No demands on this leg."
		if ship.RemembersRelease(gs.company.Command.ID) {
			row.subtext = "“We’ll remember you. Hail us after delivery.”"
		}
		row.accentColor = colorGood
	case ship.Response() == npc.Robbed:
		row.text = "Robbed by Silas Crane"
		row.subtext = "“He took half. We’ll bring the rest to port.”"
	case ship.Response() == npc.Claimed:
		row.text = "Prize aboard"
		row.subtext = "The trader keeps the rest. No further demands on this leg."
		row.accentColor = colorGood
	case ship.Response() == npc.Refused:
		row.text = "The captain refuses"
		if qty > 0 {
			row.text += fmt.Sprintf(" · Prize %d %s", qty, ship.TraderGood().Label())
		}
		row.subtext = "Dismiss to withdraw without further cost."
		if reason := gs.battleReason(ship); reason != "" {
			row.subtext = reason
		} else {
			row.subtext = fmt.Sprintf("%s · +2 notoriety · Takes %s · Risk losing your ship", merchantWord(ship), economy.CountDays(economy.Days(battleTicks)))
			if due, _ := gs.payday(); due-gs.clock.CurrentTick() <= battleTicks {
				row.subtext += " · Payday passes"
			}
			if gs.trip.Due != 0 {
				row.subtext += " · Recalls your shore party"
			}
			row.buttons = []overlayAction{{label: "Battle (F)", style: btnDanger, do: gs.startBattle}}
		}
		row.accentColor = colorWarn
	case ship.TraderAmount() < 2:
		row.text = "No divisible cargo"
		row.subtext = "This trader has too little cargo to split."
	case qty == 0:
		row.text = "Your hold is full"
		row.subtext = "Make space before asking for a share."
	case ship.Response() == npc.Yielded:
		row.text = fmt.Sprintf("The captain yields · Take %d %s", qty, ship.TraderGood().Label())
		row.subtext = fmt.Sprintf("One claim only. They keep %d units for delivery.", ship.TraderAmount()-qty)
		row.accentColor = colorGood
		row.buttons = []overlayAction{{label: "Take cargo (C)", style: btnSuccess, do: gs.claimCargo}}
	default:
		answer := "Will yield"
		if ship.TraderHands() >= gs.demandStrength(ship) {
			answer = "Will refuse"
		}
		row.text = fmt.Sprintf("%s · %d hands to your %d ready", answer, ship.TraderHands(), gs.company.readyHands())
		flag := ship.GetFlag()
		effect := fmt.Sprintf("%s −1", flag)
		if r := gs.standing(flag); r.Patrolled {
			effect = fmt.Sprintf("%s ports shut %s", flag, economy.CountMonths(embargoMonths))
		} else if r.Score <= -1 {
			effect = fmt.Sprintf("%s patrol · Shut %s", flag, economy.CountMonths(embargoMonths))
		}
		if gs.standing(flag).Score <= -1 {
			p := gs.markedPort()
			if (p == nil || p.GetFlag() != flag) && gs.job.accepted {
				p = gs.towns.GetByID(gs.job.destination)
			}
			if p != nil && p.GetFlag() == flag {
				row.text += " · Shuts " + p.GetName()
				row.accentColor = colorWarn
			}
		}
		cost := "+1 notoriety"
		if gs.licensed(flag) {
			cost = "Licensed · +0 notoriety"
		} else if gs.commission != "" && rivalFlag(gs.commission) == flag {
			cost = "Truce · +1 notoriety"
		} else if gs.commission != "" && flag == gs.commission {
			cost = "+1 notoriety · Lose license"
		}
		row.subtext = fmt.Sprintf("%d %s · %s · %s", qty, ship.TraderGood().Label(), cost, effect)
		row.buttons = []overlayAction{{label: "Demand (D)", style: btnPrimary, do: gs.demandCargo}}
	}
	return row
}

// Quote only a market the captain can reach without advancing the clock.
// After a claim the cargo is fungible, so quote the whole stack aboard.
func (gs *GameState) prizeQuote(ship *npc.Npc) (kpiCell, bool) {
	port := gs.adjacentDockTown()
	if port == nil || ship.Response() == npc.Robbed || ship.Response() == npc.SafePassage {
		return kpiCell{}, false
	}
	good := ship.TraderGood()
	qty := gs.prizeSize(ship)
	label := "PRIZE VALUE HERE"
	if ship.Response() == npc.Claimed {
		qty = gs.hold.Cargo.Amount(good)
		label = "YOUR GOODS HERE"
	}
	if qty == 0 {
		return kpiCell{}, false
	}
	market := *port.Market()
	cargo := economy.NewCargoHold(qty)
	cargo.Add(good, qty)
	gold := 0
	economy.SellToTown(&market, &cargo, &gold, gs.economyCfg, good, qty)
	return kpiCell{label: label, value: fmt.Sprintf("%d %s · %dg", qty, good.Label(), gold), color: colorGood}, true
}
