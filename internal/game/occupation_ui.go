package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/world"
)

const pilotScene sceneKind = "pilotBoat"
const pilotFarewell = "“That makes us square, Captain. Tell Gaylord I made it home.”"

// Keep the siege result on the quay. A visit never forces a conversation.
func (gs *GameState) pilotRow() overlayRow {
	row := gs.siegeRow()
	if gs.pilots.Choice != "" {
		row.text, _ = gs.pilotOutcome()
		row.subtext = gs.pilotReceipt()
		if gs.pilots.Choice == hidePilots && gs.pilots.UsedAt == "" && gs.job.destination != "" {
			row.subtext = gs.pilotPassage()
		}
	} else if gs.canMeetCollector() {
		if gs.dockTown.GetFlag() == "English" {
			row.text = fmt.Sprintf("The fort fell with only %d of %d crates.", gs.siege.Assessed, fortPowder)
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

func (gs *GameState) pilotOutcome() (string, string) {
	now := gs.clock.CurrentTick() == gs.pilots.Tick
	switch gs.pilots.Choice {
	case inform:
		if now {
			return "They take Kit in irons", "Pym blots the ink on Gaylord’s name. Two redcoats lead Kit past you."
		}
		return "Kit’s berth is empty", "The English took Kit away on the strength of the name you gave Pym."
	case armConvoy:
		if now {
			return "The escort sails", "Kit pilots the wounded through the channel. The boat for home leaves without him."
		}
		return "The wounded sailed under guard", "Kit took the escort through the channel and missed the boat home."
	case pilotCharter:
		if gs.dockTown.GetFlag() == "French" {
			return "One boat, two flags", "Kit took the first boat home under your charter. The wounded waited for the morning tide."
		}
		return "One boat, two flags", "Kit secured a berth under either flag with your charter."
	case hidePilots:
		if gs.dockTown.GetFlag() == "French" {
			if now {
				return "Kit takes the last tide home", "Kit waves from the tiller. The wounded face a night without relief at the fort."
			}
			return "Kit reached home", "The wounded waited until morning for another pilot."
		}
		if now {
			return "Kit clears the harbour", "Kit waves from the tiller. The sail fills and the boat slips past the fort."
		}
		return "Kit got away", "The pilots remember who helped their boat clear the harbour."
	}
	if gs.dockTown.GetFlag() == "English" {
		return "Kit’s berth is empty", "Pym’s men took Kit away after you sailed."
	}
	return "The convoy lost the tide", "The wounded had to wait for another escort."
}

// A letter carried by the paying agent can reach a foreign port without
// moving Gaylord's ship or asking the local governor to finance the enemy.
func (gs *GameState) pilotLetter() (string, string) {
	switch gs.pilots.Choice {
	case inform:
		return "A letter from Gaylord", "Gaylord writes, “Kit’s boy asks where he is. Tell him what Pym paid you.”"
	case armConvoy:
		return "News from the convoy", "The gunner writes, “Kit got the wounded home. His boy’s ship had sailed.”"
	case declinePilots:
		if gs.decidedGate().GetFlag() == "English" {
			return "Kit never came home", "Gaylord writes, “They took Kit as you sailed. His boy still waits on the steps.”"
		}
		return "The wounded missed the tide", "Gaylord writes, “Kit sat with the wounded till dawn. His boy’s ship was gone.”"
	case pilotCharter:
		if gs.decidedGate().GetFlag() == "French" {
			return "A letter from Kit", "“I saw my boy off. Both flags helped the wounded sail at dawn.”"
		}
	}
	return "A letter from Kit", "“I got home to my boy. I’ve piloted a ship for each flag since.”"
}

// Use the same unused tavern portrait at the fort and at every safe landing.
func (gs *GameState) kitFace() int {
	if gs.portraits == nil {
		gs.castPortraits()
	}
	for _, cell := range tavernFaces[strangerSeat] {
		used := false
		for _, other := range gs.portraits {
			if other == cell {
				used = true
				break
			}
		}
		if !used {
			return cell
		}
	}
	return tavernFaces[strangerSeat][0]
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

// A combined order must wait before buying, untying or setting a course.
// It can resume once during this visit. A reload retains only the decision.
func (gs *GameState) askBeforeLeavingKit(depart func()) bool {
	if gs.dockTown == nil || !gs.canMeetCollector() || gs.dockTown != gs.decidedGate() {
		return false
	}
	gs.pilotCall.depart = depart
	gs.startScene(scene{Kind: pilotScene, Answers: []string{string(declinePilots)}})
	return true
}

func (gs *GameState) reconsiderPilots() {
	if gs.pilotCall.depart != nil {
		gs.pilotCall.depart = nil
		gs.diversion = diversionOffer{}
		gs.openDockPage(dockPageMenu)
		gs.dockFocus = dockPagePilots
	}
	gs.startScene(scene{Kind: pilotScene})
}

func (gs *GameState) leaveKit() {
	gs.answerPilots(declinePilots)
	gs.turnPage()
	depart := gs.pilotCall.depart
	gs.pilotCall.depart = nil
	if depart != nil {
		depart()
	} else if gs.dockTown != nil {
		gs.closeDock()
	}
	if gs.decidedGate().GetFlag() == "English" {
		gs.setNotice("Behind us, Pym’s men lead Kit away in irons.")
	} else {
		gs.setNotice("Kit stays with the wounded as the tide turns.")
	}
}

func (gs *GameState) validPilotScene() bool {
	if !gs.canMeetCollector() || gs.fighting() || gs.adjacentDockTown() != gs.decidedGate() {
		return false
	}
	a := gs.scene.Answers
	return len(a) == 0 || len(a) == 1 && (pilotChoice(a[0]) == inform || pilotChoice(a[0]) == declinePilots) && gs.pilotTerms(pilotChoice(a[0])) == ""
}

func (gs *GameState) pilotOpening() string {
	s := gs.siege
	if short := fortPowder - s.Assessed; short > 0 {
		words := "“The French fell " + crates(short) + " short."
		if aboard := gs.hold.Cargo.Amount(economy.GoodPowder); aboard >= short {
			words += " And you have " + crates(aboard) + " of powder aboard. How fortunate for England."
		}
		return words + " Name the powder captain and my men will take the pilot who knows the channel.”"
	}
	credit := "The garrison had powder enough."
	if s.Landed {
		credit = "You brought the powder ship through. I saw the crew cheering you from the walls."
	} else if s.helped() {
		credit = "Your " + crates(s.Supplied) + " of powder kept our guns firing."
	}
	return "“" + credit + " A privateer waits outside. The escort needs powder and Kit, our only pilot. Without him the wounded wait till dawn, and the surgeon is out of laudanum.”"
}

func (gs *GameState) pilotPassage() string {
	dest := gs.towns.GetByID(gs.job.destination)
	if dest == nil {
		return "Take three crates of another port’s import to its tavern for 15g above market."
	}
	g := dest.Industry().Demand
	m, cargo := *gs.decidedGate().Market(), gs.hold.Cargo
	// Quote the next load after the boat takes its sail. A bolt bought
	// for Kit changes the price of every subsequent purchase.
	gold := gs.spendableGold()
	if gs.pilots.Choice == "" && !gs.pilotFriend() {
		if gs.cleanCargo(economy.GoodCloth) > 0 {
			cargo.Remove(economy.GoodCloth, 1)
		} else {
			boat := economy.NewCargoHold(1)
			economy.BuyFromTown(&m, &boat, &gold, gs.economyCfg, economy.GoodCloth, 1)
		}
	}
	need := contrabandLot - cargo.Amount(g)
	load := "You have enough aboard."
	pay := ""
	if need > 0 {
		before, fee := gold, gs.letterPayAtLoad(gs.job, cargo.Total())
		load = fmt.Sprintf("You still need %d more.", need)
		if economy.BuyFromTown(&m, &cargo, &gold, gs.economyCfg, g, need) == need {
			load = fmt.Sprintf("You can buy %d here for %dg.", need, before-gold)
			if after := gs.letterPayAtLoad(gs.job, cargo.Total()); after < fee {
				pay = fmt.Sprintf(" Letter pay falls from %dg to %dg.", fee, after)
			}
		}
	}
	return fmt.Sprintf("Kit pays %dg extra for %d %s at %s. %s%s", contrabandPremium, contrabandLot, g, dest.GetName(), load, pay)
}

func (gs *GameState) pilotPage() scenePage {
	gate := gs.decidedGate()
	who := collectors[factionIndex(gate.GetFlag())]
	page := scenePage{face: portraitIcon, art: fortAtNight, kicker: gs.sceneMoment(gate.GetName()), title: "The pilot’s boat", speaker: who.speaker(gs.pilotOpening())}
	if len(gs.scene.Answers) > 0 {
		choice := pilotChoice(gs.scene.Answers[0])
		page.title = "Leave the wounded waiting?"
		page.speaker.words = "“Leave now and my escort misses the tide. The wounded will spend another night on the quay.”"
		if gate.GetFlag() == "English" {
			page.title = "Sail without Kit?"
			page.speaker.words = "“Another captain is ready to talk. When you sail, my men take the pilot.”"
		}
		page.lines = []string{"Kit looks up as your crew casts off the stern line."}
		if gs.pilotCall.depart != nil && gs.dockPage == dockPageMerchant && gs.diversion.blocked == "" {
			good := economy.AllGoods[gs.merchantSel]
			n, cost, _ := gs.previewBuyTrade(gate.Market(), good)
			page.terms = fmt.Sprintf("You will buy %d %s for %dg and sail to %s.", n, good, cost, gs.merchantPassage.name)
		}
		if gs.pilotCall.depart != nil && gs.dockPage == dockPageBrig {
			page.terms = fmt.Sprintf("You will carry the letter to %s for %dg.", gs.towns.GetByID(gs.job.destination).GetName(), gs.letterPayout(gs.job))
		}
		label, note := "Sail without Kit", "Kit misses his son. The wounded wait. Both offers end."
		if gate.GetFlag() == "English" {
			note = "Pym takes Kit. You lose these offers for good."
		}
		if choice == inform {
			page.title = "Pym dips his pen"
			page.speaker.words = "“One name, Captain. Once the ink is dry, my men take the pilot in irons.”"
			page.lines = []string{"Kit is still on the steps, waiting for the sail."}
			label, note = "Sign Gaylord’s name", gs.betrayalTerms()
		}
		confirm := sceneChoice{id: "confirm", label: label, note: note, do: func() { gs.answerPilots(choice) }}
		if choice == declinePilots {
			confirm.stay, confirm.do = true, gs.leaveKit
		}
		page.choices = []sceneChoice{
			{id: "reconsider", label: "Stay (Esc)", note: "Hear the offers again.", stay: true, do: gs.reconsiderPilots},
			confirm,
		}
		return page
	}
	offer := func(choice pilotChoice, label, note string) sceneChoice {
		blocked := gs.pilotTerms(choice)
		if blocked != "" {
			note = ""
		}
		if g, need := gs.pilotSupply(choice); need && gs.cleanCargo(g) == 0 && gate.Market().Stock(g) > 0 {
			label += fmt.Sprintf(" for %dg", gate.Market().BuyPrice(g))
		}
		c := sceneChoice{id: string(choice), label: label, note: note, disabled: blocked, do: func() { gs.answerPilots(choice) }}
		if choice == inform {
			c.stay = true
			c.do = func() { gs.startScene(scene{Kind: pilotScene, Answers: []string{string(choice)}}) }
		}
		return c
	}
	friend := gs.pilotFriend()
	french := gate.GetFlag() == "French"
	job := offer(inform, "Give Pym Gaylord’s name…", gs.betrayalTerms())
	plea := "“Get me home to my boy. I’ll slip one load past customs at a port of your choice.”"
	home := "Kit gets home to his boy."
	if french {
		plea = "“My boy sails for a year tonight. Let me see him off and I’ll slip one load ashore wherever you like.”"
		home = "Kit sees his son. The wounded wait."
		powder := "You give one crate of powder."
		if gs.cleanCargo(economy.GoodPowder) == 0 {
			powder = "The price covers one crate of powder."
		}
		cost := "Kit misses his son."
		if friend {
			cost += " You give up the safe landing."
		}
		job = offer(armConvoy, "Send Kit with the wounded", cost+"\n"+powder+" Collect 16g at the next port.")
	}
	label, charter := "Buy Kit a sail", "Broker a pilot charter"
	if gs.cleanCargo(economy.GoodCloth) > 0 {
		label, charter = "Give Kit a bolt of cloth", "Broker a pilot charter with one bolt"
	}
	regard := min(100, gs.relationWith(gs.powderSkipper()).Regard+20)
	gain := fmt.Sprintf("Gaylord’s regard rises to %+d.", regard)
	landing := home + "\nYou get one safe sale. " + gain
	if friend {
		plea = "“You saved us. We owe you a landing at any other port. Get me home to my boy.”"
		if french {
			plea = "“We owe you a landing at any other port. My boy sails for a year tonight. Let me see him off.”"
		}
		label = "Call in the rescue favour"
		landing = home + "\nYou get one safe sale without supplying a sail."
	} else if gs.personalEnemy(gs.powderSkipper()) {
		plea = "“My captain won’t deal with you.”"
	}
	page.lines = []string{"Kit serves under " + powderCaptain + ". " + plea}
	if !gs.personalEnemy(gs.powderSkipper()) {
		page.terms = "Safe sale · " + gs.pilotPassage()
	}
	page.choices = []sceneChoice{
		job, offer(hidePilots, label, landing),
		offer(pilotCharter, charter, home+" "+gain+"\nYou give up the safe landing and collect 12g at the next port."),
		{id: "later", label: "Go back to the quay (Esc)", note: "Trade here first. The offer ends when you sail."},
	}
	return page
}

func (gs *GameState) betrayalTerms() string {
	score := max(-100, gs.relationWith(gs.powderSkipper()).Regard-40)
	if len(gs.scene.Answers) == 0 {
		return fmt.Sprintf("Pym takes Kit. Collect 12g next port. Gaylord’s regard falls to %+d.", score)
	}
	stake := "Gaylord’s regard falls to"
	if score <= -20 {
		stake = "Gaylord won’t surrender cargo to you. His regard falls to"
	}
	return fmt.Sprintf("Collect 12g next port. %s %+d.", stake, score)
}

// Use the existing tavern buyer, premium, cooldown and market transaction.
func (gs *GameState) pilotBuyer(g tavernGuest) tavernGuest {
	g.name, g.intro = "Kit", "Kit, the pilot from Coral Gate, waves you over"
	g.says = "Still recognise the boat, Captain? We made it home. Tonight I’ll bring your cargo in."
	if gs.dockTown.GetFlag() == "English" {
		g.says = "Keep your voice down. I fly English colours here. Your cargo goes ashore after dark."
	}
	if gs.decidedGate().GetFlag() == "French" {
		g.says = "I saw my boy off. With no laudanum left, the gunner held his mate’s hand till dawn."
	}
	g.means = append(g.means, "Customs won’t stop you. Pass now and Kit still owes you one safe landing.")
	return g
}

func (gs *GameState) pilotTavernDetail() string {
	good := gs.dockTown.Industry().Demand
	if gs.contrabandOpen {
		return fmt.Sprintf("Kit can land %d %s safely for %dg extra.", contrabandLot, good, contrabandPremium)
	}
	if last, ok := gs.offices.Smuggled[gs.dockTown.GetID()]; ok && gs.clock.CurrentTick()-last < smugglerRests {
		return "Kit is lying low here until " + dueDate(last+smugglerRests) + ". Try another port."
	}
	if gs.hold.Cargo.Amount(good) >= contrabandLot {
		return "The pilots can still meet you in another port."
	}
	return fmt.Sprintf("Arrive with %d %s for a safe landing.", contrabandLot, good)
}
