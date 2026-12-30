package game

import (
	"fmt"

	"pirate-wars/internal/tavern"
)

// A Spanish court can honour a sister port's warrant. Check the local
// register after filing proof, since that award may earn the privilege.
func (gs *GameState) visitingSpanishCourt() bool {
	if gs.bounty.Port == "" || gs.dockTown == nil || gs.dockTown.GetFlag() != "Spanish" || gs.bounty.Port == gs.dockTown.GetID() {
		return false
	}
	home := gs.towns.GetByID(gs.bounty.Port)
	return home != nil && home.GetFlag() == "Spanish"
}

func (gs *GameState) bountyDirections() string {
	home := gs.towns.GetByID(gs.bounty.Port)
	if home.GetFlag() == "Spanish" {
		for _, r := range gs.papers.Receipts {
			if r.Issuer == "Spanish" && r.Taken && gs.standing("Spanish").Score+10 >= protectorStanding {
				return fmt.Sprintf("Dock at any Spanish port to file proof, earn 10 standing and collect %d gold.", bountyPay)
			}
		}
		return fmt.Sprintf("Collect %d gold at %s or any Spanish port where you have +%d standing.", bountyPay, home.GetName(), protectorStanding)
	}
	return fmt.Sprintf("Dock at %s for your %dg bounty.", home.GetName(), bountyPay)
}

func (gs *GameState) courtSpeech() audienceSpeech {
	home := gs.towns.GetByID(gs.bounty.Port).GetName()
	name := gs.postedCaptain(gs.bounty)
	score := gs.portScore(gs.dockTown)
	if gs.bounty.Won {
		words := fmt.Sprintf("I see you took %s’s cargo. I can only pay another port’s bounty to an ally. Your standing here is %+d, and I need to see +%d before I can pay you.", name, score, protectorStanding)
		advice := fmt.Sprintf("Dock at %s for your %d gold. They issued the warrant and will pay even after peace is signed.", home, bountyPay)
		if gs.portClosed(gs.towns.GetByID(gs.bounty.Port)) {
			advice = home + " is closed to you. Your bounty will wait until you can dock again."
		}
		return audienceSpeech{"Your gold is safe", words, advice, coinIcon}
	}
	words := fmt.Sprintf("%s put %d gold on %s’s cargo. ", home, bountyPay, name)
	switch {
	case score >= protectorStanding:
		words += "You’re an ally of Spain. I can pay you here if you take the prize."
	case gs.standing("Spanish").Score+10 >= protectorStanding && score >= 20:
		words += fmt.Sprintf("Use my letter to take it. When you dock here with proof, Spain will count you an ally at %+d and I can pay you.", gs.standing("Spanish").Score+10)
	default:
		words += fmt.Sprintf("Only allies can collect here. You need +%d standing. The office at %s will always pay.", protectorStanding, home)
	}
	advice := "Take the cargo before the ship unloads or the war ends. If you demand it without a letter of marque, you risk gaining infamy."
	if gs.commission == "Spanish" {
		advice = "Press H to hail " + name + " and demand cargo. If the captain agrees, take the cargo and dock at a Spanish port to raise your Spanish standing by 10."
	}
	return audienceSpeech{"A warrant from " + home, words, advice, coinIcon}
}

const (
	sailBounty = "Sail to collect"
	markBounty = "Mark the court"
)

func (b bounty) mark() tavern.Rumor {
	return tavern.Rumor{TownID: b.Port, Text: "Dock here to collect your bounty."}
}

func (gs *GameState) courtRoute() []overlayAction {
	home := gs.towns.GetByID(gs.bounty.Port)
	if gs.portClosed(home) {
		return nil
	}
	if gs.canPlotPort() && gs.company.helmsman() != nil {
		sail := func() {
			gs.markedLead = gs.bounty.mark()
			gs.closeDock()
			gs.sailTo(home.GetID())
		}
		return []overlayAction{{label: sailBounty, do: func() {
			if !gs.askBeforeLeavingKit(sail) {
				sail()
			}
		}}}
	}
	if gs.markedLead.TownID != gs.bounty.Port {
		return []overlayAction{{label: markBounty, do: func() { gs.markedLead = gs.bounty.mark() }}}
	}
	return nil
}

func (gs *GameState) clearBountyMark() {
	if gs.markedLead == gs.bounty.mark() {
		gs.markedLead = tavern.Rumor{}
		if gs.job.accepted {
			gs.markedLead = gs.job.mark()
		}
	}
}
