package game

import (
	"fmt"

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

type pilotRecord struct {
	Choice        pilotChoice
	Tick, Captain int
	UsedAt        string // Where the bill was cashed or the pilot's favour was used.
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
		return r.UsedAt == ""
	}
	return false
}

func (gs *GameState) pilotFriend() bool {
	r := gs.relationWith(gs.powderSkipper())
	return r.Rescued > 0 && r.Rescued <= gs.siege.Deadline && r.Score >= 20
}

func (gs *GameState) pilotTerms(choice pilotChoice) string {
	if (choice == pilotCharter || choice == hidePilots) && gs.personalEnemy(gs.powderSkipper()) {
		return "The powder captain no longer trusts you."
	}
	switch choice {
	case inform:
		if gs.decidedGate().GetFlag() != "English" {
			return "Only the English want a name."
		}
	case armConvoy:
		if gs.decidedGate().GetFlag() != "French" {
			return "Only the French need an escort."
		}
		if gs.cleanCargo(economy.GoodPowder) == 0 {
			return "Buy one crate of powder at the market first."
		}
	case hidePilots:
		if !gs.pilotFriend() && gs.cleanCargo(economy.GoodCloth) == 0 {
			return "Buy a bolt of cloth to earn one safe tavern sale."
		}
	case pilotCharter:
		if gs.commission != "" {
			return "Return your letter of marque first."
		}
		if gs.standing("English").Score < 20 || gs.standing("French").Score < 20 || gs.portScore(gs.decidedGate()) < 20 {
			return "Both flags and this office need +20 standing."
		}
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
	give := func(g economy.Good) {
		gs.ownFirst(g, func() { gs.hold.Cargo.Remove(g, 1) })
		gs.checkContrabandLot()
	}
	var event logEvent
	switch choice {
	case inform:
		gs.remember(n.GetID(), r, -40)
		event = "You gave the English the powder captain’s name."
	case armConvoy:
		give(economy.GoodPowder)
		event = "You gave the French convoy one crate of powder."
	case hidePilots:
		event = "The pilots remembered your rescue and offered a landing."
		if !gs.pilotFriend() {
			give(economy.GoodCloth)
			event = "You gave the pilots one bolt of cloth for their sail."
		}
		gs.remember(n.GetID(), r, 20)
	case pilotCharter:
		gs.remember(n.GetID(), r, 20)
		event = "You secured a pilot charter for both flags."
	case declinePilots:
		event = "You left the pilots to make their own bargain."
	default:
		return
	}
	gs.pilots = pilotRecord{Choice: choice, Tick: gs.clock.CurrentTick(), Captain: gs.company.Command.ID}
	gs.record(logEntry{Event: event, PortID: coralGate})
	// The collector leaves. The market now shows the terms of the deal.
	gs.dockFocus = dockPageMerchant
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

func (gs *GameState) cashPilotBill() {
	r := &gs.pilots
	if r.UsedAt != "" || r.fee() == 0 || gs.dockTown.GetID() == coralGate || gs.goldRoom() < r.fee() {
		return
	}
	r.UsedAt = gs.dockTown.GetID()
	gs.record(logEntry{Event: "The harbourmaster cashed your Coral Gate bill.", Gold: gs.creditGold(r.fee())})
	gs.setNotice(gs.pilotReceipt())
}

func (gs *GameState) pilotGreeting(n *npc.Npc, last int) string {
	r := gs.pilots
	if r.Choice == "" || r.Captain != gs.company.Command.ID || last > r.Tick+1 || n != gs.powderSkipper() {
		return ""
	}
	switch r.Choice {
	case inform:
		return "You gave my name to the English."
	case hidePilots:
		return "You got my pilots out of Coral Gate."
	case pilotCharter:
		return "Your charter let my pilots work for both flags."
	}
	return ""
}

func (gs *GameState) pilotReceipt() string {
	r := gs.pilots
	switch {
	case r.Choice == declinePilots:
		return "Another captain took the pilots’ boat."
	case r.UsedAt != "":
		port := gs.towns.GetByID(r.UsedAt).GetName()
		if r.Choice == hidePilots {
			return "The pilots slipped your cargo ashore at " + port + "."
		}
		return fmt.Sprintf("You cashed your %dg bill at %s.", r.fee(), port)
	case r.Choice == hidePilots:
		return "Bring three crates of a port’s import to its tavern for one safe sale."
	}
	return fmt.Sprintf("Dock at any other port to collect %dg.", r.fee())
}
