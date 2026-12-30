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
		return audienceSpeech{"A free harbour", "The crowns can fight over who owns the sea. Here we buy what comes off it. No king’s seal on my desk, Captain.", "You can trade prizes here. For a letter of marque or a bounty, visit a nation at war.", skullIcon}
	}
	if f.canEndorse() {
		return gs.accountSpeech(f)
	}
	if gs.visitingSpanishCourt() && f.Roll == "" && (gs.bounty.Won || !f.Mediated && (gs.commission == "" || gs.commission == flag)) {
		return gs.courtSpeech()
	}
	if f.Truce {
		s := audienceSpeech{"The guns fall silent", "The governors have signed. Let the merchants sail. " + f.settlement(flag), "Trade in peace. A demand for cargo can now cost you 10 infamy, even if you hold a letter.", scrollIcon}
		if gs.truceCover(flag) && !f.backed(war.Rival) {
			s.words += " You have our patrols at your back until the war resumes."
		} else if !gs.truceCover(flag) && f.backed(war.Rival) {
			s.words += " Only the " + war.Rival + " patrols owe you protection."
		}
		if war.Declaration != 0 {
			s.title = "The fleets assemble"
			s.advice = "War resumes on " + monthStart(war.Declaration).Full() + ". Letters against the " + war.Rival + " are suspended until then."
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
	resume := "Let time pass at sea."
	if gs.paused {
		resume = "Resume time at sea with Space."
	}
	flags := flag + " and " + war.Rival
	if f.Mediated {
		return audienceSpeech{"You have given your word", "I’ll send your proposal to both governors. Let the " + flags + " merchants pass in peace and both navies will protect you during the truce.", resume + " Make no demands or attacks on either side’s traders until " + when + ". Read the log with G after the talks.", scrollIcon}
	}
	if f.Proof || f.Relief {
		promise := " The " + war.Rival + " navy will protect you during the truce."
		if f.backed(flag) && f.backed(war.Rival) {
			promise = ""
		} else if f.backed(flag) {
			promise = " Our navy will protect you during the truce."
		}
		return audienceSpeech{"A case for peace", "Your work will bring the governors to terms on " + when + ". " + f.settlement(flag) + promise, resume + " The log (G) will carry the news. Any unused letters in this war will be suspended when peace begins.", scrollIcon}
	}
	if gs.commission == flag {
		target := "one of the " + war.Rival + " traders"
		if flag == "English" {
			target = "a French trader carrying ammunition"
		}
		if n := gs.commissionTarget(flag); n != nil {
			target = n.GetName() + ", alongside you"
		}
		if flag == "English" {
			words := "Hail " + target + ". One demand spends my letter, even if refused. A fight risks infamy. Bring me powder before talks and our navy will guard you during the truce."
			return audienceSpeech{"Your orders at sea", words, "At sea, hail (H) and demand cargo. Take ammunition as proof. Any lawful prize earns +10 standing at an English port, even after talks.", letterIcon}
		}
		words := fmt.Sprintf("My seal is on letter #%d. Hail %s. One demand spends the letter, even if the captain refuses. Start a battle and you still risk infamy.", gs.papers.Serial, target)
		return audienceSpeech{"Your orders at sea", words, "Leave town (Esc twice). Sail alongside, hail (H) and demand cargo. If they yield, take cargo. Dock under the " + flag + " flag to file proof for +10 standing.", letterIcon}
	}
	if gs.bounty.Ship != "" && !gs.bounty.Won && gs.bounty.Port == gs.dockTown.GetID() {
		if flag == "Spanish" {
			return audienceSpeech{"A price on the cargo", "I’ll pay you for " + gs.postedCaptain(gs.bounty) + "’s cargo. Take it before the ship unloads or peace begins. At +60 standing you can collect at any Spanish port.", "Take a letter to cover one demand. At sea, hail the captain (H), demand cargo and take it if offered. Dock here to collect.", coinIcon}
		}
		return audienceSpeech{"A price on the cargo", "I’ll pay you for " + gs.postedCaptain(gs.bounty) + "’s cargo. Take it before the ship unloads or the war ends. This bounty alone won’t save your reputation.", "A letter covers one demand. At sea, hail the captain (H), demand cargo and take it if offered. Dock here again to collect your gold.", coinIcon}
	}

	switch flag {
	case "English":
		words := "France wants relief ships to reach " + gs.reliefQuay() + " without a search. Cloth, they say. I’d wager my wig there’s gunpowder aboard."
		if n := gs.commissionTarget(flag); n != nil {
			words += " Look alongside. " + n.GetName() + " is carrying it under French colours."
		}
		return audienceSpeech{"Powder in the hold", words, "Sign a letter, seize French powder and dock at an English port before talks. England wins the right to search ships. Its navy will defend you from pirates during the truce.", powderIcon}
	case "French":
		return audienceSpeech{"A sail for " + gs.reliefQuay(), "England stops our ships to search for powder. Meanwhile my sailmakers at " + gs.reliefQuay() + " are cutting up their shirts to patch the relief fleet.", "Give three crates of legal cloth at " + gs.reliefQuay() + " in the six months before talks. France will win safe passage and its navy will protect you during the truce.", clothIcon}
	case "Spanish":
		return audienceSpeech{"A case for the Crown", "The Dutch want their merchants to sail free of our courts. Bring me a lawful seizure and I’ll make the governors hear our claim.", "Sign a letter, seize Dutch cargo and dock at a Spanish port before talks. Spain will win prize hearings and its navy will protect you during the truce.", scrollIcon}
	default:
		return audienceSpeech{"Passage for our merchants", "Spain wants our cargo hauled before a judge. I have a more immediate concern. Pirates are taking our ships before they ever reach court.", "At sea, save a Dutch trader from pirates before talks. Our convoys will win free passage and our navy will protect you during the truce.", shipIcon}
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
				b.hint = "Their patrols will protect you during the truce. You won’t get the cargo back."
			case carryRoll:
				b.displayLabel = "I’ll carry the prisoner list to " + gs.towns.GetByID(gs.envoyPort).GetName() + "."
				b.hint = "I’ll mark the harbour on my chart. Delivery earns up to 10 standing with each side."
			case deliverRoll:
				b.displayLabel = "These are the names of the survivors."
				b.hint = "Give the families the news. Both sides will remember who brought it."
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
				b.displayLabel = "I’ll broker peace by promising safe passage."
				if b.enabled {
					b.hint = "Leave both sides’ traders alone until talks. Both navies will protect you at peace."
					if gs.diplomacy.front(flag).Envoy {
						b.hint = "Spare both sides’ traders until talks. Both navies will protect you now and through the truce."
					}
				} else if !gs.diplomacy.front(flag).Broken {
					b.hint = "You need +20 standing with both sides. Return their letters and drop any open bounty."
				}
			case reliefReply:
				b.displayLabel = "Give the sailmakers three crates of cloth."
				b.hint = "The cloth goes to the relief fleet. You earn French protection during the truce."
				if !b.enabled {
					b.hint = "Buy three crates of cloth at the market. Stolen cloth won’t do."
				}
			case signReply:
				b.displayLabel = "I’ll take a letter to demand cargo from the " + rivalFlag(flag) + "."
				if !b.enabled && gs.portScore(gs.dockTown) < 20 {
					b.displayLabel = "Letter of marque unavailable"
					b.hint = fmt.Sprintf("You need +20 standing here. You have %+d. Deliver letters to this port to earn standing.", gs.portScore(gs.dockTown))
				} else if b.enabled && !gs.registrationCloses(rivalFlag(flag)) {
					b.hint = "One demand is legal, even if refused. Signing costs you 10 " + rivalFlag(flag) + " standing."
				}
			case returnReply:
				b.displayLabel = "Return my " + gs.commission + " letter."
				b.hint = "You give up the right to make a demand. You won’t regain lost standing."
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
				b.hint = "Seize the cargo before it lands. Sign the letter too or risk infamy."
				if gs.bounty.Ship != "" {
					b.displayLabel = "Abandon the bounty on " + gs.postedCaptain(gs.bounty) + "."
					b.hint = "You’ll give up the reward at " + gs.towns.GetByID(gs.bounty.Port).GetName() + "."
				} else if gs.commission == flag {
					b.hint = "Take the cargo before it unloads or peace begins. Dock here again to collect."
					if flag == "Spanish" {
						b.hint = "Take the cargo before it lands or peace begins. Allies at +60 can collect at any Spanish port."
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
	}
	step := 103
	if len(replies) == 4 {
		step = 84
	}
	top := 332 + max(0, 3-len(replies))*36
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
