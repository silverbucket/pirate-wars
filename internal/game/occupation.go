package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
)

// CF-2 is authored for the same chart and cast as cf-1-coral-gate.sav.
// The trader keeps sailing. A signed message can reach the quay without
// moving the ship there, or giving a replacement skipper the same history.
const (
	coralGate     = "t069019"
	powderShip    = "ship-2"
	powderCaptain = "Rebel Gaylord Of Salty Bend"
)

type pilotChoice string

const (
	inform        pilotChoice = "inform"
	armConvoy     pilotChoice = "convoy"
	hidePilots    pilotChoice = "passage"
	pilotCharter  pilotChoice = "charter"
	declinePilots pilotChoice = "decline"
)

// These belong to the current dock visit only. In particular a saved
// conversation must never replay a pending trade on load.
type pilotCall struct {
	letter bool
	sale   int
	depart func()
}

type pilotRecord struct {
	Choice        pilotChoice
	Tick, Captain int
	UsedAt        string // Where the letter arrived or the favour was used.
}

func (gs *GameState) decidedGate() *town.Town {
	if gs.siege.Port != coralGate || gs.siegePending() || gs.world.Sea().Chart != common.SmallSea.Chart || gs.chartSeed != 2 {
		return nil
	}
	return gs.towns.GetByID(coralGate)
}

func (gs *GameState) powderSkipper() *npc.Npc {
	n := gs.npcs.GetByID(powderShip)
	if n == nil || n.GetName() != powderCaptain || n.GetFlag() != "French" {
		return nil
	}
	return n
}

func (gs *GameState) validPilots() bool {
	r := gs.pilots
	if r == (pilotRecord{}) {
		return true
	}
	p := gs.decidedGate()
	if p == nil || r.Tick < gs.siege.Deadline || r.Tick > gs.clock.CurrentTick() || !gs.company.knownCaptain(r.Captain) {
		return false
	}
	if r.UsedAt != "" && (r.UsedAt == coralGate || gs.towns.GetByID(r.UsedAt) == nil) {
		return false
	}
	switch r.Choice {
	case inform:
		return p.GetFlag() == "English"
	case armConvoy:
		return p.GetFlag() == "French"
	case hidePilots, pilotCharter:
		return true
	case declinePilots:
		return r.UsedAt == "" || r.Tick < gs.clock.CurrentTick()
	}
	return false
}

func (gs *GameState) pilotFriend() bool {
	r := gs.relationWith(gs.powderSkipper())
	return r.Rescued > 0 && r.Rescued <= gs.siege.Deadline && r.Score >= 20
}

// A purchase here goes straight from the market to the boat. The captain
// can also hand over personal cargo, but never a stolen crate.
func (gs *GameState) pilotSupply(choice pilotChoice) (economy.Good, bool) {
	switch choice {
	case armConvoy:
		return economy.GoodPowder, true
	case hidePilots:
		return economy.GoodCloth, !gs.pilotFriend()
	case pilotCharter:
		return economy.GoodCloth, true
	}
	return 0, false
}

func (gs *GameState) pilotTerms(choice pilotChoice) string {
	gate := gs.decidedGate()
	if (choice == pilotCharter || choice == hidePilots) && gs.personalEnemy(gs.powderSkipper()) {
		return "Gaylord no longer trusts you."
	}
	switch choice {
	case inform:
		if gate.GetFlag() != "English" {
			return "Only the English want a name."
		}
	case armConvoy:
		if gate.GetFlag() != "French" {
			return "Only the French need an escort."
		}
	case pilotCharter:
		if gs.commission != "" {
			return "Return your letter of marque first."
		}
		e, f, local := gs.standing("English").Score, gs.standing("French").Score, gs.portScore(gate)
		if min(e, f, local) < 20 {
			return fmt.Sprintf("Each needs +20. England has %+d, France %+d and the port %+d.", e, f, local)
		}
	}
	if g, need := gs.pilotSupply(choice); need && gs.cleanCargo(g) == 0 {
		if gate.Market().Stock(g) == 0 {
			return fmt.Sprintf("The market has no %s. Bring your own.", g)
		}
		return gs.purchaseReason(gate.Market().BuyPrice(g))
	}
	return ""
}

func (gs *GameState) cleanCargo(g economy.Good) int {
	return gs.hold.Cargo.Amount(g) - gs.hold.Cargo.Stolen(g)
}

func (gs *GameState) answerPilots(choice pilotChoice) {
	if gs.scene.Kind != pilotScene || !gs.canMeetCollector() || gs.pilotTerms(choice) != "" {
		return
	}
	n := gs.powderSkipper()
	r := gs.relationWith(n)
	g, supply := gs.pilotSupply(choice)
	if supply {
		if gs.cleanCargo(g) > 0 {
			gs.ownFirst(g, func() { gs.hold.Cargo.Remove(g, 1) })
			gs.checkContrabandLot()
		} else {
			boat := economy.NewCargoHold(1)
			before := gs.hold.Gold
			if economy.BuyFromTown(gs.decidedGate().Market(), &boat, &gs.hold.Gold, gs.economyCfg, g, 1) != 1 {
				return
			}
			gs.record(logEntry{Event: boughtCargo, Good: g, Quantity: 1, Gold: gs.hold.Gold - before})
		}
	}
	var event logEvent
	switch choice {
	case inform:
		gs.remember(n.GetID(), r, -40)
		event = "You gave Pym Captain Gaylord’s name."
	case armConvoy:
		event = "You gave the French convoy one crate of powder."
	case hidePilots:
		event = "The pilots remembered your rescue and offered a landing."
		if supply {
			gs.remember(n.GetID(), r, 20)
			event = "You gave the pilots one bolt of cloth for their sail."
		}
	case pilotCharter:
		gs.remember(n.GetID(), r, 20)
		event = "You supplied a sail and secured a charter for both flags."
	case declinePilots:
		event = "You sailed without Kit. The wounded had to wait for another escort."
		if gs.decidedGate().GetFlag() == "English" {
			event = "You sailed without Kit. Pym’s men took the pilot in irons."
		}
	default:
		return
	}
	gs.pilots = pilotRecord{Choice: choice, Tick: gs.clock.CurrentTick(), Captain: gs.company.Command.ID}
	gs.record(logEntry{Event: event, PortID: coralGate})
	// The collector leaves. The market now shows the terms of the deal.
	gs.dockFocus = dockPageMerchant
}

// Opening the market from the quay follows the current letter, even
// after changing routes or docking again. No cargo is bought here.
func (gs *GameState) preparePilotCargo() {
	if gs.pilots.Choice != hidePilots || gs.pilots.UsedAt != "" || gs.dockTown != gs.decidedGate() {
		return
	}
	if dest := gs.towns.GetByID(gs.job.destination); dest != nil {
		good := dest.Industry().Demand
		gs.chooseGoods(slices.Index(economy.AllGoods, good))
		gs.merchantQty = max(1, contrabandLot-gs.hold.Cargo.Amount(good))
		n, _, _ := gs.previewBuyTrade(gs.dockTown.Market(), good)
		gs.merchantQty = max(1, n)
	}
}

func (r pilotRecord) fee() int {
	switch r.Choice {
	case inform, pilotCharter:
		return 12
	case armConvoy:
		return 16
	}
	return 0
}

// A bill travels with the company. The pilot's private introduction is
// good for one actual tavern deal, even if the captain first sails past.
func (gs *GameState) pilotLanding() bool {
	return gs.pilots.Choice == hidePilots && gs.pilots.UsedAt == "" && gs.dockTown != nil && gs.dockTown.GetID() != coralGate
}

func (gs *GameState) receivePilotLetter() bool {
	r := &gs.pilots
	if r.UsedAt != "" || (r.fee() == 0 && r.Choice != declinePilots) || gs.dockTown.GetID() == coralGate || gs.goldRoom() < r.fee() {
		return false
	}
	if r.Choice == declinePilots && r.Tick >= gs.clock.CurrentTick() {
		return false
	}
	r.UsedAt = gs.dockTown.GetID()
	_, message := gs.pilotLetter()
	if r.Choice == pilotCharter {
		message = "Kit writes, " + message
	}
	gs.record(logEntry{Event: logEvent(message), Gold: gs.creditGold(r.fee())})
	return true
}

func (gs *GameState) pilotGreeting(n *npc.Npc, last int) string {
	r := gs.pilots
	if r.Choice == "" || r.Captain != gs.company.Command.ID || last > r.Tick+1 || n != gs.powderSkipper() {
		return ""
	}
	switch r.Choice {
	case declinePilots:
		if gs.decidedGate().GetFlag() == "English" {
			return "You sailed away. Pym’s men came for Kit before the tide turned."
		}
		return "Kit stayed on the quay with the wounded all night."
	case inform:
		return "You gave Pym my name. The English took Kit off the boat in irons."
	case armConvoy:
		return "The escort fired your powder across a privateer’s bow. We got the convoy through."
	case hidePilots:
		return "Kit showed us the way home. You got my pilots out of Coral Gate."
	case pilotCharter:
		return "Your charter let my pilots work for both flags."
	}
	return ""
}

func (gs *GameState) pilotReceipt() string {
	r := gs.pilots
	switch {
	case r.Choice == declinePilots:
		return "You sailed without making a bargain."
	case r.UsedAt != "":
		port := gs.towns.GetByID(r.UsedAt).GetName()
		if r.Choice == hidePilots {
			return "Kit landed your cargo at " + port + ". The favour is spent."
		}
		return fmt.Sprintf("Your Coral Gate bill paid %dg.", r.fee())
	case r.Choice == hidePilots:
		return "Bring three crates of a port’s import to its tavern for one safe sale."
	}
	return fmt.Sprintf("Dock at any other port to collect %dg.", r.fee())
}
