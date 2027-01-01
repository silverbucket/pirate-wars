package game

import (
	"fmt"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/hail"
	"pirate-wars/internal/npc"
)

// Always use the selected contact. The first ship alongside may be a different trader.
func (gs *GameState) hailedTrader() *npc.Npc {
	if gs.scene.Kind == victoryScene || gs.scene.Kind == tollScene {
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
	return gs.fleetLimit(ship, false)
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
	gs.threatenRunner(ship)
	flag := ship.GetFlag()
	gs.cancelPetition(flag)
	consequence := "+10 infamy if reported"
	authority := ""
	if gs.licensed(flag) {
		authority = gs.commission
		consequence = gs.commission + " commission used"
		gs.spendCommission()
	} else if gs.commission != "" && gs.commission == flag {
		consequence += ", commission lost"
		gs.spendCommission()
	}

	event := logEvent("Demand refused · " + consequence)
	if ship.Response() == npc.Yielded {
		event = logEvent("Trader yields · " + consequence)
	}
	event += logEvent(fmt.Sprintf(" · %s −12 on receipt", flag))
	gs.happened(Deed{Kind: demandMade, At: gs.player.GetPos(), Actor: gs.player.GetID(), Victim: ship.GetID(), Flag: flag, Authority: authority})
	if authority != "" && ship.Response() == npc.Yielded {
		gs.registerPrize(ship, authority, false)
	}
	gs.record(logEntry{Event: event, Witness: ship.GetName()})
}

func (gs *GameState) shareBonus() int {
	return min(8, 100-gs.stores.Morale)
}

func (gs *GameState) canSharePrize() bool {
	return gs.canClaim() && gs.hailedTrader().ClaimLimit(&gs.hold.Cargo, false) >= 2 && gs.shareBonus() > 0
}

func (gs *GameState) sharePrize() {
	if gs.canSharePrize() {
		gs.takePrize(true)
	}
}

func (gs *GameState) claimCargo() {
	if n := gs.hailedTrader(); n != nil && gs.splitLoot(n) && gs.canClaim() {
		gs.closeHail()
		gs.startScene(scene{Kind: tollScene, Battle: gs.reportBattle(n)})
		return
	}
	gs.takePrize(false)
}

func (gs *GameState) takePrize(share bool) {
	ship := gs.hailedTrader()
	if ship == nil {
		return
	}
	lawful := gs.lawfulPrize(ship)
	taken := ship.TransferPrize(&gs.hold.Cargo)
	if taken == 0 {
		return
	}
	if g := ship.TraderGood(); !lawful {
		gs.hold.Cargo.SetStolen(g, gs.hold.Cargo.Stolen(g)+taken)
	}
	gs.finishClaim(ship, ship.TraderGood() == economy.GoodPowder)
	gs.record(logEntry{Event: claimedPrize, Quantity: taken, Good: ship.TraderGood()})
	if share {
		// The crew's crate comes out of what you just took.
		give := func() { gs.hold.Cargo.Remove(ship.TraderGood(), 1) }
		if lawful {
			gs.ownFirst(ship.TraderGood(), give)
		} else {
			give()
		}
		gs.moraleEvent(logEvent("Crew share · 1 "+ship.TraderGood().Label()), gs.shareBonus(), 0)
	}
}

func (gs *GameState) finishClaim(ship *npc.Npc, tookPowder bool) {
	leftPowder := !gs.inScene() && !tookPowder && gs.needsPowder(gs.receiptFor(ship))
	gs.tookPrize(ship)
	gs.confirmPrize(ship, tookPowder)
	gs.rememberSeizure(ship)
	if !gs.inScene() {
		gs.hailData = hail.PayloadFromNPC(ship)
	}
	if gs.bountyTarget(ship.GetID()) {
		gs.bounty.Won = true
		gs.setNotice(gs.bountyDirections())
	}
	if leftPowder {
		gs.setNotice("Your letter is spent. " + ship.GetName() + " kept the powder. " + gs.activeNotice())
	}
}

func (gs *GameState) demandRow(ship *npc.Npc) overlayRow {
	row := overlayRow{kind: rowCallout, accentColor: colorBrass}
	qty := gs.prizeSize(ship)
	switch {
	case ship.Response() == npc.SafePassage:
		row.text = "Safe passage"
		row.subtext = "You’ve agreed to let them go this trip."
		if ship.RemembersRelease(gs.company.Command.ID) {
			row.subtext = "“We’ll remember you. Hail us after delivery.”"
		}
		row.accentColor = colorGood
	case ship.Response() == npc.Robbed:
		row.text = "Robbed by pirates"
		row.subtext = "“They took their share. We’ll bring the rest to port.”"
	case ship.Response() == npc.Claimed:
		row.text = "Prize aboard"
		row.subtext = "The trader keeps the rest. You can’t demand more this trip."
		row.accentColor = colorGood
	case ship.Response() == npc.ShipRefused:
		row.text = "Even if we leave, they can report our threat."
		row.subtext = gs.battleReason(ship)
		if row.subtext == "" {
			row.height = 104
			row.subtext = "Board her or force her to strike. Sink her and we lose the ship."
			if report := gs.gunReport(); report != "" {
				row.subtext = report + " Sink her and we lose the ship."
			}
			row.detail = fmt.Sprintf("%s. Fighting takes %s and could cost you your ship.", merchantWord(ship), economy.CountDays(economy.Days(battleTicks)))
			row.buttons = []overlayAction{{label: "Battle", style: btnDanger, do: gs.startBattle}}
		}
		row.accentColor = colorWarn
	case ship.Response() == npc.Refused:
		row.text = ship.GetName() + " refuses"
		if qty > 0 {
			if gs.splitLoot(ship) {
				row.text += " to surrender the cargo."
			} else {
				row.text += fmt.Sprintf(" to hand over %d %s", qty, strings.ToLower(ship.TraderGood().Label()))
			}
		}
		row.subtext = "You can withdraw without further cost."
		if reason := gs.battleReason(ship); reason != "" {
			row.subtext = reason
		} else {
			row.height = 98
			if report := gs.gunReport(); report != "" {
				row.text = ship.GetName() + " refuses. " + report
			}
			row.subtext = fmt.Sprintf("%s. %d hands to your %d. You risk your ship and %s.", merchantWord(ship), ship.TraderHands(), gs.company.readyHands(), economy.CountDays(economy.Days(battleTicks)))
			row.detail = fmt.Sprintf("If word gets out: +20 infamy, −18 %s standing.", ship.GetFlag())
			if due, _ := gs.payday(); due-gs.clock.CurrentTick() <= battleTicks {
				row.detail += " Payday passes."
			}
			if gs.trip.Due != 0 {
				row.detail += " Recalls your shore party."
			}
			if gs.pledged(ship.GetFlag()) {
				row.subtext += " Fighting breaks your pledge."
			}
			row.buttons = []overlayAction{{label: "Battle", style: btnDanger, do: gs.startBattle}}
		}
		row.accentColor = colorWarn
	case ship.TraderAmount() < 2:
		row.text = "Too little cargo to demand"
		row.subtext = "You take half, so a trader needs at least two crates."
	case qty == 0:
		row.text = "Your hold is full"
		row.subtext = "Make space before asking for a share."
	case ship.Response() == npc.Yielded:
		row.text = fmt.Sprintf("%s gives in. Take %d %s", ship.GetName(), qty, strings.ToLower(ship.TraderGood().Label()))
		if ship.TraderGood() == economy.GoodPowder {
			row.text = ship.GetName() + " offers you " + crates(qty) + " of ammunition."
		}
		row.subtext = fmt.Sprintf("You can only do this once. They keep %d to deliver.", ship.TraderAmount()-qty)
		if row.detail = "Your letter makes this lawful, so customs won’t mind."; !gs.lawfulPrize(ship) {
			row.detail = stolenWarning
		}
		row.height = 98
		row.accentColor = colorGood
		if gs.splitLoot(ship) {
			row.text = fmt.Sprintf("%s yields. Choose up to %d crates.", ship.GetName(), qty)
			row.subtext = "You can take one share. The rest goes on to port."
			if gs.needsPowder(gs.receiptFor(ship)) {
				row.subtext = "Choose at least one crate of ammunition to prove Pym’s case."
			}
		}
		row.buttons = []overlayAction{{label: "Take cargo", style: btnSuccess, do: gs.claimCargo}}
	default:
		answer := "They’ll give up some cargo"
		refuses := ship.TraderHands() >= gs.demandStrength(ship)
		if refuses {
			answer = "They’ll refuse to give up cargo"
		}
		row.text = answer + "."
		flag := ship.GetFlag()
		effect := "−12 " + flag + " standing"
		if gs.standing(flag).Score <= -38 {
			p := gs.markedPort()
			if (p == nil || p.GetFlag() != flag) && gs.job.accepted {
				p = gs.towns.GetByID(gs.job.destination)
			}
			if p != nil && p.GetFlag() == flag {
				row.text += " We could lose access to " + p.GetName() + "."
				row.accentColor = colorWarn
			}
		}
		cost := "+10 infamy"
		if gs.licensed(flag) {
			cost = "no infamy"
		} else if gs.commission != "" && gs.papers.Enemy == flag {
			cost = "+10 infamy (truce)"
		}
		request := fmt.Sprintf("Demand %d %s", qty, strings.ToLower(ship.TraderGood().Label()))
		if ship.TraderGood() == economy.GoodPowder {
			request = "Demand " + crates(qty) + " of ammunition"
		}
		if gs.splitLoot(ship) {
			request = fmt.Sprintf("Demand up to %d crates", qty)
		}
		row.height = 98
		row.subtext = request + ". You can collect it once they agree."
		if refuses {
			row.subtext = request + ". You’ll have to fight or withdraw."
		}
		if gs.licensed(flag) {
			row.subtext = request + ". This uses your letter of marque."
			if refuses {
				row.subtext += " You must fight or withdraw."
			} else if gs.proofStamp(gs.commission, ship.Manifest()[economy.GoodPowder] > 0) != 0 {
				if gs.diplomacy.front(gs.commission).Proof {
					row.subtext += " You’ve already filed proof."
				} else if gs.commission == "English" {
					row.subtext += " Pym needs ammunition to justify the searches."
				} else {
					row.subtext += " This prize helps at the talks."
				}
			} else if gs.commission == "English" {
				row.subtext += " There’s no ammunition here for Pym."
			}
		} else if gs.commission != "" && gs.commission == flag {
			row.subtext += " You lose your letter."
		}
		row.detail = fmt.Sprintf("If word gets out, %s and %s.", cost, effect)
		if gs.licensed(flag) && !refuses {
			row.detail = "File proof for +10 " + gs.commission + " standing. If reported, " + effect + " but no infamy."
			if gs.commission == "English" {
				row.detail = "Dock in an English port for 10 standing. If France hears, you lose 12 French standing but gain no infamy."
			}
		}
		if gs.pledged(flag) {
			pledge := "A demand breaks your peace pledge."
			if gs.diplomacy.front(flag).Roll != "" {
				pledge = "You lose the prisoner list and your role in talks."
			} else if gs.envoyCover(flag) {
				pledge = "Breaking your pledge costs both navies’ protection."
			}
			row.detail = pledge + " " + row.detail
		}
		row.buttons = []overlayAction{{label: "Demand cargo", style: btnPrimary, do: gs.demandCargo}}
	}
	return row
}

// Quote only a market the captain can reach without advancing the clock.
// After a claim the cargo is fungible, so quote the whole stack aboard.
func (gs *GameState) prizeQuote(ship *npc.Npc) (kpiCell, bool) {
	port := gs.adjacentDockTown()
	if ship.Mixed() || port == nil || ship.Response() == npc.ShipRefused || ship.Response() == npc.Robbed || ship.Response() == npc.SafePassage {
		return kpiCell{}, false
	}
	good := ship.TraderGood()
	qty := gs.prizeSize(ship)
	label := "CARGO SHARE HERE"
	if ship.Response() == npc.Claimed {
		qty = gs.hold.Cargo.Amount(good)
		label = "YOUR GOODS HERE"
	}
	if qty == 0 {
		return kpiCell{}, false
	}
	market := *port.Market()
	cargo := economy.NewCargoHold(qty)
	cargo.Set(good, qty)
	gold := 0
	economy.SellToTown(&market, &cargo, &gold, gs.economyCfg, good, qty)
	return kpiCell{label: label, value: fmt.Sprintf("%d %s · %dg", qty, good.Label(), gold), color: colorGood}, true
}

// A threat to take the hull is an act of force, even if nobody fires.
func (gs *GameState) reportForce(foe *npc.Npc) {
	if foe.GetFlag() == gs.commission {
		gs.spendCommission()
		gs.record(logEntry{Event: "Letter void · Attacked the issuer"})
	}
	gs.cancelPetition(foe.GetFlag())
	gs.happened(Deed{Kind: forceUsed, Actor: gs.player.GetID(), Victim: foe.GetID(), At: gs.player.GetPos(), Flag: foe.GetFlag()})
}

func (gs *GameState) canDemandShip() bool {
	n := gs.hailedTrader()
	return n != nil && n.Response() == npc.NoDemand && gs.takeReason() == ""
}

func (gs *GameState) yieldsShip(n *npc.Npc) bool {
	return gs.demandStrength(n) >= 3*n.TraderHands() && visibleStrength(gs.flagship) >= 2*visibleStrength(n.Condition())
}

func (gs *GameState) shipDemandRow(n *npc.Npc) overlayRow {
	spec := n.Condition().Specs()
	text := fmt.Sprintf("Take the %s with her cargo aboard.", strings.ToLower(spec.Name))
	reply := "Board her or force a surrender. The threat alone counts as force."
	if gs.yieldsShip(n) {
		reply = "They’ll leave us the ship and take to the boats."
	}
	reason := gs.takeReason()
	detail := "If reported, you lose 18 " + n.GetFlag() + " standing and gain 20 infamy."
	if gs.commission == n.GetFlag() {
		detail += " You lose your letter."
	}
	if gs.pledged(n.GetFlag()) {
		detail += " This breaks your pledge."
	}
	return overlayRow{kind: rowCallout, height: 106, text: text, subtext: reply, detail: detail, icon: shipIcon, buttons: []overlayAction{{label: "Demand ship", style: btnDanger, disabled: reason != "", disabledReason: reason, do: gs.demandShip}}}
}

func (gs *GameState) demandShip() {
	if !gs.canDemandShip() {
		return
	}
	n := gs.hailedTrader()
	yields := gs.yieldsShip(n)
	gs.reportForce(n)
	gs.record(logEntry{Event: logEvent("Demanded " + n.GetName() + "’s ship"), Witness: n.GetName()})
	gs.threatenRunner(n)
	n.AnswerShip(yields)
	if !yields {
		return
	}
	name := n.GetName()
	gs.closeHail()
	gs.takeHelm()
	p := gs.takeTrader(n)
	gs.openShips(p)
	gs.ships.receipt = fmt.Sprintf("%s took the crew away in the boats. Your hands raised your flag aboard %s.", name, p.Name)
}
