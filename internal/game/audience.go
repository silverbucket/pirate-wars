package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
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
	if gs.localTerms() {
		return gs.settlementSpeech()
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
		s := audienceSpeech{"The guns fall silent", "The governors have signed a truce. " + f.settlement(flag), "During the truce, a letter of marque gives you no right to take cargo. If a port hears about your demand, you’ll gain 10 infamy.", scrollIcon}
		if a := f.Exhibit; a.Port != "" && !f.Mediated {
			port := gs.towns.GetByID(a.Port).GetName()
			if a.Master != "" {
				s.words = fmt.Sprintf("The governors read %s’s account of the crossing at %s. They’ve signed a truce. The blockade is over, and the next supply ship won’t have to run the guns.", firstName(a.Master), port)
			} else if f.Proof && f.Relief {
				s.words = fmt.Sprintf("The governors heard both sides of the dispute at %s. They’ve signed a truce, and each admiral has orders to look out for your ship.", port)
			} else if a.Seized {
				s.words = fmt.Sprintf("The admiral read your signed receipt aloud, Captain. The governors agreed to a truce and let the %s keep searching ships like yours off %s.", a.side(), port)
			} else {
				s.words = fmt.Sprintf("The governors heard how you got %s through to %s. They’ve agreed to a truce. The %s can now send supply ships through the blockade.", a.Good, port, a.side())
			}
		}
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
		return audienceSpeech{"A case for peace", words, gs.patrolAdvice(flag) + " " + resume, scrollIcon}
	}
	if gs.commission == flag {
		target := "a " + war.Rival + " merchant ship"
		if flag == "English" {
			target = "a French ship carrying ammunition"
		}
		words := "Find " + target + "."
		if n := gs.commissionTarget(flag); n != nil {
			words = n.GetName() + " is alongside you now, Captain."
		}
		words += " My letter lets you demand cargo once. Even if the captain refuses, you’ve used your one chance. Start a fight and you still risk infamy."
		advice := "Sail alongside and hail the captain with H. If they yield to your demand, take the cargo. Dock at a " + flag + " port to submit proof and gain 10 standing."
		if flag == "English" {
			advice = "At sea, press H to hail the ship, then demand cargo. If the captain agrees, take ammunition as proof. Bring it to an English port before " + when + " to earn protection from pirates."
		}
		return audienceSpeech{"Your orders at sea", words, advice, letterIcon}
	}
	if gs.bounty.Ship != "" && !gs.bounty.Won && gs.bounty.Port == gs.dockTown.GetID() {
		words := fmt.Sprintf("I’ll pay you %d gold for %s’s cargo. You’ll have to take it before the ship unloads or the governors sign a truce.", bountyPay, gs.postedCaptain(gs.bounty))
		if flag == "Spanish" {
			words += " With +60 Spanish standing, you can collect at any Spanish port."
		}
		return audienceSpeech{"A price on the cargo", words, "The bounty gives you no legal right to the cargo. A letter of marque lets you demand it once without risking infamy. Return here for payment if you succeed.", coinIcon}
	}

	switch flag {
	case "English":
		words := "The French swear they’re only taking cloth to " + gs.reliefQuay() + ". I need proof they carry gunpowder too, or the governors will put a stop to our searches."
		if n := gs.commissionTarget(flag); n != nil {
			words += " " + n.GetName() + " is alongside with powder in the hold."
		}
		return audienceSpeech{"Powder in the hold", words, "With a letter of marque, you can demand French ammunition. Bring it to an English port before " + when + " and English patrols will defend you from pirates during the truce.", powderIcon}
	case "French":
		return audienceSpeech{"A sail for " + gs.reliefQuay(), "England stops our ships to search for powder. Meanwhile my sailmakers at " + gs.reliefQuay() + " are cutting up their shirts to patch the relief fleet.", "In the six months before the talks, give the Port Office at " + gs.reliefQuay() + " three crates of cloth you own. French patrols will defend you from pirates during the truce.", clothIcon}
	case "Spanish":
		return audienceSpeech{"A case for the Crown", "The Dutch say we have no right to seize their cargo. Bring me a case our judges can hear, Captain. I’ll see that our navy looks after you during the truce.", "A Spanish letter of marque lets you demand cargo from one Dutch ship. If the captain surrenders it, take the cargo and dock at a Spanish port before " + when + ".", scrollIcon}
	default:
		return audienceSpeech{"Passage for our merchants", "Spain wants our cargo hauled before a judge. I have a more immediate concern. Pirates are taking our ships before they ever reach court.", "If you rescue a Dutch merchant from pirates before " + when + ", the governors will grant Dutch convoys safe passage. Dutch patrols will protect you during the truce.", shipIcon}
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
	flag := gs.dockTown.GetFlag()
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
				b.displayLabel = "I’ll promise safe passage to both sides’ traders."
				if b.enabled {
					b.hint = "If you let the merchants pass without attacking or demanding cargo until the talks, both navies will protect you during the truce."
					if gs.diplomacy.front(flag).Envoy {
						b.hint = "Both navies will protect you from today through the truce if you let the merchants pass without attacking or demanding cargo."
					}
				} else {
					b.hint = gs.mediationRefusal(flag)
				}
			case reliefReply:
				b.displayLabel = "Give the sailmakers three crates of cloth."
				b.hint = "The cloth goes to the relief fleet. You earn French protection during the truce."
				if !b.enabled {
					b.hint = "Buy three crates of cloth at the market. Stolen cloth won’t do."
				}
			case signReply:
				b.displayLabel = "I’ll take a letter of marque against the " + rivalFlag(flag) + "."
				if !b.enabled && gs.portScore(gs.dockTown) < 20 {
					b.hint = fmt.Sprintf("Your standing here is %+d. Deliver mail to this port to reach +20, and the collector can authorise you to demand enemy cargo.", gs.portScore(gs.dockTown))
				} else if b.enabled && !gs.registrationCloses(rivalFlag(flag)) {
					b.hint = "The letter lets you demand cargo once without gaining infamy. Signing lowers your " + rivalFlag(flag) + " standing by 10."
				}
			case returnReply:
				b.displayLabel = "Return my " + gs.commission + " letter."
				b.hint = "You give up permission to demand cargo. Returning the letter won’t restore the standing you lost when you signed."
				if !gs.WarState(gs.commission).AtWar {
					b.hint = "The letter is suspended. Keep it to use again when the war resumes."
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
				b.hint = "You must take the cargo before the ship unloads or the war ends. Without a letter of marque, demanding cargo risks infamy."
				if gs.bounty.Ship != "" {
					b.displayLabel = "Abandon the bounty on " + gs.postedCaptain(gs.bounty) + "."
					b.hint = "You’ll give up the reward at " + gs.towns.GetByID(gs.bounty.Port).GetName() + "."
				} else if gs.commission == flag {
					b.hint = "Take the cargo before the ship unloads or the war ends. Return to this port to collect your reward."
					if flag == "Spanish" {
						b.hint = "Take the cargo before the ship unloads or the war ends. With +60 Spanish standing, you can collect at any Spanish port."
					}
				}
			default:
				continue
			}
			replies = append(replies, b)
		}
	}
	if gs.localTerms() {
		replies = gs.settlementReplies()
	} else if f := gs.diplomacy.front(flag); gs.witnessOffer(f) {
		replies = gs.witnessReplies(f)
	} else if len(replies) == 0 && !gs.visitingSpanishCourt() {
		replies = gs.patrolReplies()
	}
	step := 103
	if len(replies) == 4 {
		step = 84
	}
	top := 332 + max(0, 3-len(replies))*36
	if len(replies) > 0 && patrolFlag(replies[0]) != "" {
		top = 438
	}
	if len(replies) == 4 {
		top = 301
	}
	for i := range replies {
		y := top + step*i
		replies[i].rect = image.Rect(505, y, 1212, y+step-10).Add(o)
	}
	leave := "Back to town (Esc)"
	if f := gs.diplomacy.front(flag); f != nil && !gs.localTerms() && !f.Truce && !gs.pledged(flag) && !f.Proof && !f.Relief && gs.commission == "" && gs.bounty.Ship == "" {
		leave = "Leave without signing (Esc)"
	}
	return append(replies,
		button{label: "Port ledger (L)", enabled: true, style: btnGhost, rect: image.Rect(505, 665, 846, 714).Add(o), action: func() { gs.audienceKey("L") }},
		button{label: leave, enabled: true, style: btnInfo, rect: image.Rect(858, 665, 1212, 714).Add(o), action: func() { gs.openDockPage(dockPageMenu) }})
}
