package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
)

// The official speaks for the port. The captain's replies use the very same
// offers, prices and callbacks as the written terms in the ledger.
type audienceSpeech struct {
	title, words, advice string
	icon                 menuIcon
}

// Match the demand rules for the lead lot, but look for evidence
// anywhere in the shipment the captain can choose from.
func (gs *GameState) commissionTarget(flag string) *npc.Npc {
	n := gs.hailTarget()
	if n == nil || n.GetFlag() != rivalFlag(flag) || n.Response() != npc.NoDemand || n.TraderAmount() < 2 {
		return nil
	}
	if flag == "English" && n.Manifest()[economy.GoodPowder] == 0 {
		return nil
	}
	return n
}

func (gs *GameState) audienceSpeech() audienceSpeech {
	if gs.receipt.open {
		return gs.bellSpeech()
	}
	if gs.peaceLetterVisit() {
		return gs.peaceLetterSpeech()
	}
	if gs.treatyVisit() {
		return gs.treatySpeech()
	}
	if gs.localTerms() {
		return gs.settlementSpeech()
	}
	if gs.audience&giftShown != 0 || gs.sailmakersVisit() {
		return gs.sailmakersSpeech()
	}
	if gs.watchVisit() {
		return gs.watchSpeech()
	}
	s := gs.campaignSpeech()
	p := gs.dockTown
	if gs.officeOrders() || gs.termsAt(p) {
		return s
	}
	a := gs.latestAccord(p.GetID())
	if gs.protectedQuay(p.GetID()) {
		switch a.Kind {
		case inspections:
			s.title, s.icon = "Two seals on the quay", anchorIcon
			s.words = "Your bond sent the brig home, Captain. Now their inspectors stand beside mine. We open every suspect crate together."
		case restitution:
			s.title, s.icon = "The keys are back", shipIcon
			s.words = "You paid the garrison’s passage, Captain. They handed me the keys before they boarded. We owe you this quay."
		case surrender:
			s.title, s.icon = "A new seal", scrollIcon
			s.words = "I took the keys when the fort ran short. Your old letters keep their seals, but you answer to the " + p.GetFlag() + " here."
			if p.GetFlag() == p.FoundingFlag() {
				s.title = "Our colours fly again"
				s.words = "Our brig brought us home, Captain. I have my keys back, and the " + p.GetFlag() + " flag flies over the fort again."
			}
		}
	} else {
		for i := len(gs.history) - 1; i >= 0; i-- {
			e := gs.history[i]
			if e.Tick <= a.Tick || gs.clock.CurrentTick()-e.Tick >= inspectionTerm {
				break
			}
			if e.PortID == p.GetID() && e.SuppliedFort {
				s.title, s.icon = "The fort held", anchorIcon
				s.words = "I remember your shipment, Captain. The fort held and I kept my keys. You have my thanks."
				break
			}
		}
	}
	return s
}

func (gs *GameState) campaignSpeech() audienceSpeech {
	flag := gs.dockTown.GetFlag()
	war := gs.WarState(flag)
	f := gs.diplomacy.front(flag)
	if f == nil {
		return audienceSpeech{"A free harbour", "The crowns can fight over who owns the sea. Here we buy what comes off it. No king’s seal on my desk, Captain.", "You can sell captured cargo here. If you want permission to take cargo from enemy ships, ask for a letter of marque at a port whose nation is at war.", skullIcon}
	}
	if gs.witnessOffer(f) {
		return gs.witnessSpeech(f)
	}
	if f.canEndorse() {
		return gs.accountSpeech(f)
	}
	if gs.visitingSpanishCourt() && f.Roll == "" && (gs.bounty.Won || !f.Mediated && (gs.commission == "" || gs.commission == flag)) {
		return gs.courtSpeech()
	}
	if f.Truce {
		s := audienceSpeech{"The guns fall silent", gs.truceWords(f, flag), "During the truce, a letter of marque gives you no right to take cargo. If a port hears about your demand, you’ll gain 10 infamy.", scrollIcon}
		if f.backed(flag) || f.backed(war.Rival) {
			s.advice = gs.patrolAdvice(flag) + " If a port hears you demanded cargo during the truce, you gain 10 infamy."
		}
		if war.Declaration != 0 {
			s.title = "The fleets assemble"
			s.advice = "The war resumes on " + monthStart(war.Declaration).Full() + ". Until then, even a signed letter gives you no right to demand cargo from the " + war.Rival + "."
		}
		return s
	}

	if f.Exhibit.Port != "" && f.Roll == "" && !f.Mediated {
		return gs.accountSpeech(f)
	}
	if s, ok := gs.envoySpeech(f, flag); ok {
		return s
	}
	when := monthStart(war.Talks).Full()
	resume := "Time passes once you leave port."
	if gs.paused {
		resume = "Once you leave port, press Space to let time pass."
	}
	flags := flag + " and " + war.Rival
	if f.Mediated {
		return audienceSpeech{"You have given your word", "I’ll send your proposal to both governors. If the " + flags + " merchants pass unharmed, both navies will defend you from pirates during the truce.", "Until the governors meet on " + when + ", don’t attack either side’s traders or demand their cargo. " + resume + " Your log will record their decision.", scrollIcon}
	}
	if f.Proof || f.Relief {
		words := "The governors have seen your evidence, Captain. They’ll sign a truce on " + when + ". " + f.settlement(flag)
		if flag == "French" && f.Relief && !f.Proof && f.Exhibit.Port == "" {
			return audienceSpeech{"A new sail", "Our supply ship is sailing again thanks to your cloth, Captain. The governors will sign a truce on " + when + ". French relief ships will pass without a search.", "Your gift earned you French protection. During the truce, steer for an open French port if pirates give chase. " + resume, shipIcon}
		}
		if flag == "English" && f.Proof && !f.Relief && f.Exhibit.Port == "" {
			words = "That gunpowder settled the argument, Captain. England and France will sign a truce on " + when + ". Our navy will keep the right to search French ships."
		}
		return audienceSpeech{"A case for peace", words, gs.patrolAdvice(flag) + " " + resume, scrollIcon}
	}
	if flag == "English" {
		if gs.bellSpeaks() {
			return gs.bellSpeech()
		}
		if n := gs.englishBountyShip(); n != nil {
			return gs.interceptSpeech(n)
		}
		return gs.powderSpeech()
	}
	if gs.commission == flag {
		target := "a " + war.Rival + " merchant ship"
		words := "Find " + target + "."
		if n := gs.commissionTarget(flag); n != nil {
			words = n.GetName() + " is alongside you now, Captain."
		}
		words += " My letter lets you demand cargo once. Even if the captain refuses, you’ve used your one chance. Start a fight and you still risk infamy."
		advice := "Sail alongside and hail the captain with H. If they yield to your demand, take the cargo. Dock at a " + flag + " port to submit proof and gain 10 standing."
		return audienceSpeech{"Your orders at sea", words, advice, letterIcon}
	}
	if gs.bounty.Ship != "" && !gs.bounty.Won && gs.bounty.Port == gs.dockTown.GetID() {
		words := fmt.Sprintf("I’ll pay you %d gold for a share of %s’s cargo. Catch the ship while the goods are still aboard.", bountyPay, gs.postedCaptain(gs.bounty))
		if flag == "Spanish" {
			words += " With +60 Spanish standing, you can collect at any Spanish port."
		}
		return audienceSpeech{"A price on the cargo", words, "The bounty gives you no legal right to the cargo. A letter of marque lets you demand it once without risking infamy. Return here for payment if you succeed.", coinIcon}
	}

	switch flag {
	case "French":
		if gs.audience&skipOffer != 0 {
			return audienceSpeech{"Other business", "Some captains want the English to know what it’s like to have their ships stopped. Others would rather see the merchants on both sides get home safely.", "A letter of marque lets you demand cargo from one English ship. If you offer safe passage instead, leave both sides’ merchants alone until the talks.", letterIcon}
		}
		return audienceSpeech{"A torn sail", "An English patrol held our supply ship in a gale to search her for powder. The crew had to patch their sail with shirts. Will you help us replace it?", "Give three bales of cloth to the Port Office at " + gs.reliefQuay() + " in the six months before the governors meet on " + when + ". French patrols will protect you during the truce.", clothIcon}
	case "Spanish":
		return audienceSpeech{"A case for the Crown", "The Dutch say we have no right to seize their cargo. Bring me a case our judges can hear, Captain. I’ll see that our navy looks after you during the truce.", "A Spanish letter of marque lets you demand cargo from one Dutch ship. If the captain surrenders it, take the cargo and dock at a Spanish port before " + when + ".", scrollIcon}
	default:
		return audienceSpeech{"Passage for our merchants", "Spain wants our cargo hauled before a judge. I have a more immediate concern. Pirates are taking our ships before they ever reach court.", "If you rescue a Dutch merchant from pirates before " + when + ", the governors will grant Dutch convoys safe passage. Dutch patrols will protect you during the truce.", shipIcon}
	}
}

// Keep local statements and settlement choices in front of a pursuit.
// Anyone can hail a ship already alongside. Only allies get the route
// and the option to wait at anchor for a distant ship.
func (gs *GameState) canDiscussIntercept() bool {
	n := gs.englishBountyShip()
	if n == nil || (!gs.sharesOrders(gs.dockTown) && gs.hailTarget() != n) {
		return false
	}
	f := &gs.diplomacy.Channel
	return !gs.localTerms() && !f.canEndorse() && !gs.witnessOffer(f)
}

// A commission authorises one demand. The bounty pays for cargo from a
// particular ship. Only ammunition taken under the letter makes Pym's case.
func (gs *GameState) powderSpeech() audienceSpeech {
	n := gs.commissionTarget("English")
	if gs.commission == "English" {
		words := "There’s my seal, Captain. You can order one French merchant to hand over cargo. Choose carefully. If the captain refuses, you won’t get a second try."
		advice := "Find a French ship carrying gunpowder. Hail the captain and demand cargo. If the captain agrees, take ammunition and dock at an English port. Pym will use the ammunition to justify the searches."
		if n != nil {
			advice = n.GetName() + " is alongside. At sea, press H to hail the ship and demand cargo. If the captain agrees, take ammunition and dock here. That will give Pym proof for the negotiations."
		}
		return audienceSpeech{"Pym’s letter", words, advice, letterIcon}
	}
	words := "France wants us to stop searching its merchant ships. The French say they’re carrying cloth to " + gs.reliefQuay() + ". I suspect they’re carrying gunpowder too. Will you find out for me?"
	if n != nil {
		words = "The French want us to stop searching their ships. See that one alongside yours? " + n.GetName() + " has gunpowder aboard. Will you bring me a crate to show our governor?"
	}
	advice := "A letter of marque is England’s written permission to order one French captain to hand over cargo."
	if gs.commission != "" && gs.portScore(gs.dockTown) >= 20 {
		advice = "You already hold a " + gs.commission + " letter of marque. Give it back if you want to sign Pym’s instead."
	} else if gs.portScore(gs.dockTown) >= 20 && gs.bounty.Ship == "" && gs.bountyOffer() != nil {
		advice += " You can sign the letter and take the bounty as well."
	}
	return audienceSpeech{"A crate of powder", words, advice, powderIcon}
}

func (gs *GameState) interceptSpeech(n *npc.Npc) audienceSpeech {
	name := gs.postedCaptain(gs.bounty)
	words := name + " is bound for " + gs.dockTown.GetName() + ". Stop that ship outside the harbour. If you find gunpowder, bring me a crate. I’ll show the French why we search their ships."
	alongside := gs.hailTarget() == n
	powder := alongside && n.Manifest()[economy.GoodPowder] > 0
	if alongside {
		words = name + " is alongside you now. If you want the bounty, you’ll have to get a share of that French cargo while it’s still aboard."
		if powder {
			words = name + " is alongside you now. I’ll pay for a share of that cargo. If you bring me gunpowder, I can show our governor why we need to keep searching French ships."
		}
	}
	terms := "Pym’s letter of marque gives you permission to seize cargo. Without it, demanding a share risks infamy."
	if gs.licensed(n.GetFlag()) {
		terms = "Your letter lets you demand cargo once. If the captain agrees, take a share and dock here to collect your reward."
		if powder {
			words = name + "’s ship is alongside yours. Bring me a crate of gunpowder from that hold. When the French ask why we search their ships, I’ll have an answer for them."
			terms = "Hail the captain and demand cargo. If the captain agrees, take ammunition and dock here before the governors meet."
		}
	}
	switch n.Response() {
	case npc.Yielded:
		terms = "The captain has agreed to hand over cargo. Take your share and dock here to collect the bounty."
	case npc.Refused, npc.ShipRefused:
		terms = "The captain has already refused. Fighting risks infamy even with a letter."
	}
	return audienceSpeech{fmt.Sprintf("A bounty of %d gold", bountyPay), words, terms, coinIcon}
}

const interceptReply = "Pursue bounty"

func (gs *GameState) interceptReply() button {
	captain := gs.postedCaptain(gs.bounty)
	b := button{label: interceptReply, icon: shipIcon, enabled: true, style: btnPrimary,
		displayLabel: "I’ll wait for " + captain + " outside the harbour.",
		hint:         "Your crew will furl the sails here. Time will pause when your lookout spots the French ship.",
		action:       gs.waitForBounty}
	if n := gs.hailTarget(); n != nil && n.GetID() == gs.bounty.Ship {
		b.displayLabel = "I’ll cast off and hail " + captain + "."
		b.hint = "Your letter covers one demand, even if the captain refuses. Hailing the ship alone costs you nothing."
		if !gs.licensed("French") {
			b.hint = "You can speak to the French captain without threatening the crew or demanding cargo."
		}
		b.action = gs.hailBounty
	} else if n := gs.bountyInSight(); n != nil {
		b.displayLabel = "I’ll sail out to meet " + captain + "."
		b.hint = "The French ship is " + bearingWords(gs.player.GetPos(), n.GetPos()) + " of you. Sail alongside and hail the captain before the ship unloads."
		b.action = gs.closeDock
	} else if gs.paused {
		b.hint = "Your crew will furl the sails here. Press Space at sea to let time pass until your lookout spots the French ship."
	}
	return b
}

func (gs *GameState) waitForBounty() {
	if gs.askBeforeLeavingKit(gs.waitForBounty) {
		return
	}
	gs.closeDock()
	setPlayerSail(gs, sailing.SailFurled)
}

func (gs *GameState) hailBounty() {
	if gs.askBeforeLeavingKit(gs.hailBounty) {
		return
	}
	gs.closeDock()
	if n := gs.hailTarget(); n != nil && gs.bountyTarget(n.GetID()) {
		gs.hailShip(n)
	}
}

func (gs *GameState) mediationRefusal(flag string) string {
	f := gs.diplomacy.front(flag)
	switch {
	case f.Broken:
		return "You broke your promise to the merchants. Neither governor will accept another offer from you during this war."
	case gs.diplomacy.front(gs.commission) == f:
		return "You can’t promise merchants safe passage while you hold a letter authorising you to take their cargo. Return the letter first."
	case !gs.freeToNegotiate(f):
		return "You’re still hunting a merchant in this war. Give up the bounty before you offer both sides safe passage."
	case gs.portScore(gs.dockTown) < 20 && gs.standing(flag).Score >= 20 && gs.standing(rivalFlag(flag)).Score >= 20:
		return fmt.Sprintf("Both governors trust you, but your standing here is only %+d. Deliver mail here to reach +20 or try another port.", gs.portScore(gs.dockTown))
	default:
		return gs.envoyStanding(flag) + " Both governors require at least +20 to let you negotiate peace."
	}
}

func (gs *GameState) reliefQuay() string {
	if p := gs.reliefPort(); p != nil {
		return p.GetName()
	}
	return "the French quay"
}

const (
	audienceLedger = 1
	mediateReply   = "Mediate"
	reliefReply    = "Give cloth"
	signReply      = "Accept"
	returnReply    = "Return"
	bountyReply    = "Take bounty"
	abandonReply   = "Abandon"
)

func (gs *GameState) audienceKey(name string) bool {
	if name == "L" || name == "Escape" && gs.audience&audienceLedger != 0 {
		gs.audience ^= audienceLedger
		return true
	}
	return false
}

func audienceOrigin() image.Point {
	return image.Pt((canvas.Width-1280)/2, (canvas.Height-800)/2)
}

func (gs *GameState) audienceButtons() []button {
	o := audienceOrigin()
	if gs.audience&audienceLedger != 0 {
		return []button{{label: "Return to the conversation (Esc)", enabled: true, style: btnInfo, rect: image.Rect(435, 665, 845, 714).Add(o), action: func() { gs.audienceKey("Escape") }}}
	}
	if gs.receipt.open {
		return gs.receiptButtons()
	}
	if gs.peaceLetterVisit() {
		return gs.peaceLetterButtons()
	}
	if gs.treatyVisit() {
		return gs.treatyButtons()
	}
	if gs.audience&giftShown != 0 || gs.sailmakersVisit() {
		return gs.sailmakersButtons()
	}
	if gs.watchVisit() {
		return gs.watchButtons()
	}
	flag := gs.dockTown.GetFlag()
	intercept := gs.canDiscussIntercept()
	var replies []button
	for _, row := range gs.flagsScreen().rows {
		for _, order := range row.buttons {
			b := button{label: order.label, icon: row.icon, action: order.do, enabled: !order.disabled, disabledReason: order.disabledReason, hint: row.subtext}
			switch order.label {
			case endorseSearch:
				side := gs.diplomacy.front(flag).Receipt.side()
				b.displayLabel = "I’ll sign. The " + side + " had a right to search us."
				b.hint = "The " + side + " keep the ammunition either way. If you sign, their patrols can come to your aid near their ports during the truce."
				if f := gs.diplomacy.front(flag); f.backed(rivalFlag(side)) {
					b.hint = "The " + rivalFlag(side) + " have promised to protect you. Sign the receipt and both navies will defend you during the truce."
				}
			case carryRoll:
				b.displayLabel = "I’ll carry the prisoner list to " + gs.towns.GetByID(gs.envoyPort).GetName() + "."
				b.hint = "Your crew will mark the harbour on your chart. Delivering the list raises your standing with each side by up to 10 points."
			case deliverRoll:
				b.displayLabel = "These are the names of the survivors."
				b.hint = "The collector will tell the families who survived. Both governors will then consider your peace proposal."
			case markRoll:
				b.displayLabel = "Mark the receiving port on my chart."
				b.hint = "You can steer there yourself. This replaces your current chart mark."
			case sailRoll:
				b.icon = shipIcon
				b.displayLabel = "Set sail for " + gs.towns.GetByID(gs.diplomacy.front(flag).Roll).GetName() + "."
				b.hint = "Your crew will plot the crossing. Visit the Port Office when you arrive."
				if gs.paused {
					b.hint = "Press Space at sea to start the crossing. Visit the Port Office when you arrive."
				}
			case returnRoll:
				b.icon = scrollIcon
				b.displayLabel = "Find another captain to carry the list."
				b.hint = "You’ll give up the voyage and be free to take sides again."
			case mediateReply:
				if intercept && !b.enabled {
					continue // Giving up the bounty is already a reply below.
				}
				b.displayLabel = "I’ll offer safe passage to help end the fighting."
				if b.enabled {
					b.hint = "Leave both sides’ merchants in peace until the governors meet. Both navies will protect you from pirates during the truce."
					if gs.diplomacy.front(flag).Envoy {
						b.hint = "Both navies will protect you from today through the truce if you let the merchants pass without attacking or demanding cargo."
					}
				} else {
					b.hint = gs.mediationRefusal(flag)
				}
			case reliefReply:
				b.displayLabel = "Give the sailmakers three bales of cloth."
				b.hint = "The cloth goes to the relief fleet. You earn French protection during the truce."
				if !b.enabled {
					b.hint = "Buy " + cargoUnits(economy.GoodCloth, gs.missingCloth()) + " of cloth at the market. Stolen cloth won’t do."
				}
			case signReply:
				b.displayLabel = "I’ll take a letter of marque against the " + rivalFlag(flag) + "."
				if flag == "English" {
					b.displayLabel = "I’ll sign the letter of marque."
				}
				if !b.enabled && gs.portScore(gs.dockTown) < 20 {
					b.hint = fmt.Sprintf("Your standing here is %+d. Deliver mail to this port to reach +20, and the collector can authorise you to demand enemy cargo.", gs.portScore(gs.dockTown))
				} else if b.enabled && !gs.registrationCloses(rivalFlag(flag)) {
					b.hint = "You can demand cargo once without gaining infamy. Signing lowers your " + rivalFlag(flag) + " standing by 10."
					if flag == "English" && !gs.diplomacy.Channel.Proof {
						b.hint = "Signing costs 10 French standing. You can demand cargo once without infamy. Bring back ammunition to earn English patrol protection."
					}
				}
			case returnReply:
				if intercept {
					replies = append(replies, gs.interceptReply())
				}
				b.displayLabel = "I’m giving back my " + gs.commission + " letter of marque."
				b.hint = "You give up permission to demand cargo. Returning the letter won’t restore the standing you lost when you signed."
				if intercept && gs.commission == "English" {
					b.hint = "You keep the bounty, but demanding cargo will risk infamy again. Your French standing stays the same."
				}
				if !gs.WarState(gs.commission).AtWar {
					b.hint = "You give up this letter for good. Replacing it later would cost you another 10 points of " + gs.papers.Enemy + " standing."
				}
			case sailBounty:
				b.icon = shipIcon
				b.displayLabel = "Set sail for " + gs.towns.GetByID(gs.bounty.Port).GetName() + "."
				b.hint = "Your crew will mark the port and plot a course. Dock there to collect your gold."
				if gs.paused {
					b.hint = "Press Space at sea to start the crossing. Dock there to collect your gold."
				}
			case markBounty:
				b.displayLabel = "Mark " + gs.towns.GetByID(gs.bounty.Port).GetName() + " on my chart."
				b.hint = "This replaces your current chart mark. Dock there to collect your gold."
			case bountyReply, abandonReply:
				b.displayLabel = "I’ll take the " + row.text + "."
				b.hint = "Intercept the ship while the cargo is still aboard. Demanding a share without a letter of marque risks infamy."
				if gs.bounty.Ship != "" {
					b.displayLabel = "Find someone else to stop " + gs.postedCaptain(gs.bounty) + "."
					b.hint = "You’ll give up the reward at " + gs.towns.GetByID(gs.bounty.Port).GetName() + "." + gs.bellMinds()
					if intercept && gs.commission == "English" {
						b.hint += " You can still use your letter on another French ship."
					}
				} else if gs.sharesOrders(gs.dockTown) {
					b.hint = "Pym will show you the route. Take a share of the cargo at sea to earn the gold."
					if !gs.licensed("French") {
						b.hint += " The bounty gives you no right to seize it."
					}
				} else if gs.commission == flag {
					b.hint = "Take a share of the cargo at sea, then return to this port to collect your reward."
					if flag == "Spanish" {
						b.hint = "Take a share of the cargo at sea. With +60 Spanish standing, you can collect at any Spanish port."
					}
				}
				if n := gs.bountyOffer(); gs.bounty.Ship == "" && n != nil && !gs.bellPresides() {
					if stake := gs.stake(n); stake != "" {
						b.hint = stake + " " + b.hint
					}
				}
			default:
				continue
			}
			replies = append(replies, b)
			if intercept && order.label == signReply {
				replies = append(replies, gs.interceptReply())
			}
		}
	}
	if gs.localTerms() {
		replies = gs.settlementReplies()
	} else if f := gs.diplomacy.front(flag); gs.witnessOffer(f) {
		replies = gs.witnessReplies(f)
	}
	step := 103
	if len(replies) == 4 {
		step = 84
	}
	top := 332 + max(0, 3-len(replies))*36
	if intercept && len(replies) == 3 {
		top, step = 363, 94
	} else if len(replies) == 4 {
		top = 301
	} else if len(replies) == 1 && replies[0].label == returnReply {
		// Keep surrender below both the single signing order and the
		// one beneath the prisoner list. A repeat click must keep the seal.
		top, step = 570, 84
	}
	for i := range replies {
		y := top + step*i
		replies[i].rect = image.Rect(505, y, 1212, y+step-10).Add(o)
	}
	if gs.audience&skipOffer != 0 {
		// Keep the ledger and exit in place, even on a second click.
		return append(replies, gs.officeFooter(o)[1:]...)
	}
	leave := "Back to town (Esc)"
	if f := gs.diplomacy.front(flag); f != nil && !gs.localTerms() && !f.Truce && !gs.pledged(flag) && !f.Proof && !f.Relief && gs.commission == "" && gs.bounty.Ship == "" {
		leave = "Leave without signing (Esc)"
	}
	return append(replies, gs.audienceFooter(leave)...)
}

func (gs *GameState) audienceFooter(leave string) []button {
	o := audienceOrigin()
	return []button{
		{label: "Port ledger (L)", enabled: true, style: btnGhost, rect: image.Rect(505, 665, 846, 714).Add(o), action: func() { gs.audienceKey("L") }},
		{label: leave, enabled: true, style: btnInfo, rect: image.Rect(858, 665, 1212, 714).Add(o), action: func() { gs.openDockPage(dockPageMenu) }}}
}
