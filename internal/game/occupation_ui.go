package game

import (
	"fmt"

	"pirate-wars/internal/world"
)

const pilotScene sceneKind = "pilotBoat"

// Keep the siege result on the quay. A visit never forces a conversation.
func (gs *GameState) pilotRow() overlayRow {
	row := gs.siegeRow()
	if gs.pilots.Choice != "" {
		switch gs.pilots.Choice {
		case inform:
			row.text = "The English have the powder captain’s name."
		case armConvoy:
			row.text = "The French escort has your powder."
		case pilotCharter:
			row.text = "Both flags can hire the pilots under your charter."
		case hidePilots:
			row.text = "The pilots got their boat to sea."
		}
		row.subtext = gs.pilotReceipt()
		if gs.pilots.Choice == hidePilots && gs.pilots.UsedAt == "" && gs.job.destination != "" {
			dest := gs.towns.GetByID(gs.job.destination)
			row.subtext = fmt.Sprintf("Take %d %s to the tavern at %s for a safe sale.", contrabandLot, dest.Industry().Demand, dest.GetName())
		}
	} else if gs.canMeetCollector() {
		if gs.dockTown.GetFlag() == "English" {
			row.text = "The English took the fort."
		} else if !gs.siege.helped() {
			row.text = "The French held the fort."
		}
		row.subtext = collectors[factionIndex(gs.dockTown.GetFlag())].name + " asks about the powder ship."
		if gs.siege.helped() {
			row.subtext = gs.siegeCredit() + "  ·  The collector wants a word."
		}
		row.shop, row.cardAction = dockPagePilots, gs.meetCollector
		row.buttons = []overlayAction{{label: "Listen (W)", style: btnInfo, do: gs.meetCollector}}
	}
	return row
}

func (gs *GameState) canMeetCollector() bool {
	p := gs.decidedGate()
	return p != nil && gs.pilots.Choice == "" && gs.powderSkipper() != nil && !gs.portClosed(p)
}

func (gs *GameState) meetCollector() {
	if ViewType == world.ViewTypeDock && gs.dockPage == dockPageMenu && gs.canMeetCollector() && gs.dockTown == gs.decidedGate() {
		gs.startScene(scene{Kind: pilotScene})
	}
}

func (gs *GameState) validPilotScene() bool {
	return gs.canMeetCollector() && !gs.fighting() && len(gs.scene.Answers) == 0 && gs.adjacentDockTown() == gs.decidedGate()
}

func (gs *GameState) pilotPage() scenePage {
	gate := gs.decidedGate()
	who := collectors[factionIndex(gate.GetFlag())]
	offer := func(choice pilotChoice, label, note string) sceneChoice {
		blocked := gs.pilotTerms(choice)
		if blocked != "" {
			note = ""
		}
		return sceneChoice{
			id: string(choice), label: label, note: note, disabled: blocked,
			do: func() { gs.answerPilots(choice) },
		}
	}
	words := "“The fort is ours, but the powder ship slipped past us. I’ll pay for the name of the captain who knows that passage.”"
	job := offer(inform, "Name the captain", "The captain loses 40 regard for you. Your next port pays 12g.")
	plea := "“Get my pilots out. We’ll land a cargo for you.”"
	if gate.GetFlag() == "French" {
		words = "“Six crates kept the fort in French hands. Spare one more crate for the escort and I’ll pay you 16g at the next port.”"
		job = offer(armConvoy, "Arm the escort", "Give one crate of powder. Your next port pays 16g.")
		plea = "“Rig our boat. We’ll land a cargo for you.”"
	}
	help := offer(hidePilots, "Give a bolt of sailcloth", "You gain 20 regard and one safe tavern sale.")
	if gs.pilotFriend() {
		plea = "“You got us to safety. We owe you a landing.”"
		help.label = "Call in the rescue favour"
	}
	return scenePage{
		art: fortAtNight, kicker: gs.sceneMoment(gate.GetName()), title: "The pilot’s boat",
		speaker: who.speaker(words),
		lines:   []string{powderCaptain + " writes, " + plea},
		choices: []sceneChoice{
			job, help,
			offer(pilotCharter, "Broker a pilot charter for both flags", "You gain 20 regard and earn 12g at your next port."),
			offer(declinePilots, "Leave it to another captain", "You give up this offer for good."),
			{id: "later", label: "Go back to the quay", note: "You can trade and decide later."},
		},
	}
}

// Use the existing tavern buyer, premium, cooldown and market transaction.
func (gs *GameState) pilotBuyer(g tavernGuest) tavernGuest {
	g.name, g.intro = "Pilot", "A pilot from Coral Gate waves you over"
	g.says = "You helped us at Coral Gate. I’ll bring one load in under cover of darkness."
	g.means = append(g.means, "This sale uses your one safe landing. Customs will not stop you.")
	return g
}

func (gs *GameState) pilotTavernDetail() string {
	good := gs.dockTown.Industry().Demand
	if gs.contrabandOpen {
		return fmt.Sprintf("A Coral Gate pilot can land %d %s safely.", contrabandLot, good)
	}
	if gs.hold.Cargo.Amount(good) >= contrabandLot {
		return "The pilots can still meet you in another port."
	}
	return fmt.Sprintf("Arrive with %d %s for a safe landing.", contrabandLot, good)
}
