package game

import (
	"fmt"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

// A stop is a place in the painting. The post is the only one where a visit
// could sign a contract, so clicking its sign first brings up the offer.
type townStop struct {
	loads                coastingRun
	orders               []overlayAction
	page                 dockPage
	name, key            string
	icon                 menuIcon
	visit                func()
	title, story, detail string
	kit                  bool
}

// Pick the most pressing news just once, when we first step ashore.
func (gs *GameState) arrivalFocus() dockPage {
	if gs.shortQuay() {
		return dockPageMenu
	}
	if gs.siege.Port != "" && gs.siege.Port == gs.dockTown.GetID() {
		if gs.canMeetCollector() {
			return dockPagePilots
		}
		return dockPageMerchant
	}
	if gs.termsAt(gs.dockTown) || gs.restorationTalks(gs.dockTown) {
		return dockPageFlags
	}
	if gs.pilotCall.letter {
		return dockPageMerchant
	}
	if gs.pilotLanding() && gs.contrabandOpen {
		return dockPageTavern
	}
	flag := gs.dockTown.GetFlag()
	f := gs.diplomacy.front(flag)
	if f != nil && f.Roll == gs.dockTown.GetID() {
		return dockPageFlags
	}
	if gs.reliefAtMarket() {
		return dockPageMerchant
	}
	if f.canEndorse() || f.canTestify() {
		return dockPageFlags
	}
	if w, ok := gs.hunterNews(); ok && gs.canMarkHunter(w) {
		return dockPageFlags
	}
	if gs.job.accepted || gs.courierPaid > 0 {
		return dockPageMenu
	}
	if a := gs.latestAccord(gs.dockTown.GetID()); a.Kind == surrender && gs.clock.CurrentTick() == a.Tick {
		return dockPageFlags
	}
	if f == nil {
		return dockPageMenu
	}
	if gs.pledged(flag) || f.Envoy || f.Broken || f.Proof || f.Relief || gs.commission == flag || gs.bounty.Port == gs.dockTown.GetID() || gs.visitingSpanishCourt() {
		return dockPageFlags
	}
	if gs.watchVisit() || gs.sailmakersVisit() || gs.portScore(gs.dockTown) >= 20 && gs.bountyOffer() != nil {
		return dockPageFlags
	}
	return dockPageMenu
}

type waterfront struct {
	stops       []townStop
	selected    int
	receipts    string
	toolsLeft   int
	hoverFrames int
}

func (gs *GameState) atTownPage(page dockPage) bool {
	return ViewType == world.ViewTypeDock && gs.dockTown != nil && gs.dockPage == page
}

func (gs *GameState) portOffice() townStop {
	flag := gs.dockTown.GetFlag()
	war := gs.WarState(flag)
	s := townStop{page: dockPageFlags, name: "Port Office", key: "F", icon: scrollIcon, visit: func() { gs.openDockPage(dockPageFlags) }}
	if gs.quayTerms(&s) {
		return s
	}
	f := gs.diplomacy.front(flag)
	switch {
	case gs.hunterVisit():
		w, _ := gs.hunterNews()
		s.title = "Someone is hunting us"
		s.story = fmt.Sprintf("Crispin Gull has word of the %s %s. She was %s %s, and she’s after us.", hullNoun(w.Hull), w.Name, gs.placeName(w.At), gs.seenAgo(w))
		s.detail = "The Port Office can mark where she was seen on our chart."
		if !gs.canMarkHunter(w) {
			s.detail = "We have that sighting on our chart already, or a newer one."
		}
	case f == nil:
		s.title = "No crown rules this quay"
		s.story = "The pirate league keeps its own books. Ask at the Port Office which flags will still let us put in for repairs."
	case f.canTestify():
		a := f.Witness
		s.title = "A merchant speaks up"
		s.story = fmt.Sprintf("%s says we saved the shipment to %s. We can ask the collector to send that statement to the governors before %s.", a.Master, gs.towns.GetByID(a.Port).GetName(), monthStart(f.Next).Full())
		s.detail = "The " + a.side() + " navy will defend us during the truce if we send it."
	case f.canEndorse():
		a := f.Receipt
		s.title = "A receipt for the ammunition"
		s.story = fmt.Sprintf("The %s took %s of our ammunition off %s. Their admiral wants us to swear he had the right to search our ship.", a.side(), crates(a.Crates), gs.towns.GetByID(a.Port).GetName())
		s.detail = "We can sign the receipt at the Port Office before " + monthStart(f.Next).Full() + " or leave it unsigned."
	case gs.visitingSpanishCourt() && gs.bounty.Won && f.Roll == "":
		s.title = "The bounty is still ours"
		s.story = fmt.Sprintf("Only allies can collect here. We have %+d standing and need +%d. The office at %s still owes us %d gold.", gs.portScore(gs.dockTown), protectorStanding, gs.towns.GetByID(gs.bounty.Port).GetName(), bountyPay)
		s.detail = "Ask at the Port Office about the crossing."
		if gs.portClosed(gs.towns.GetByID(gs.bounty.Port)) {
			s.detail = "The port is closed to us. Our money will wait."
		}
	case gs.watchVisit():
		s.title = "A warship for our departure"
		s.story = "The harbour watch has a ship ready. We’ve earned the right to ask her captain to see us safely out of the harbour."
		s.detail = "The collector will show us where she can patrol."
		if gs.navy != nil {
			s.title = "The watch has our orders"
			s.story = "The Dutch patrol will sail " + bearingWords(gs.dockTown.GetPos(), *gs.navy.Sweep) + " from " + gs.dockTown.GetName() + " and back."
			s.detail = "Leave the dock to sail with her."
			if !gs.dockTown.Alongside(gs.navy.GetPos()) {
				s.title = "The watch has sailed"
				s.story = "Our patrol is already " + bearingWords(gs.dockTown.GetPos(), *gs.navy.Sweep) + " of the quay. The collector can tell us how far she’s gone."
				s.detail = "We’ll have to catch up if we want her protection."
			}
		}
	case gs.peaceLetterVisit():
		s.title = "Our letter of marque"
		s.story = "The " + flag + " and " + war.Rival + " have called a truce. Our letter no longer lets us take cargo from " + war.Rival + " ships."
		s.detail = "We can keep it for the next war or hand it back."
		if war.Declaration != 0 {
			s.detail = "If we keep our letter, we can use it again on " + monthStart(war.Declaration).Full() + "."
		}
	case f.Truce:
		s.title = "The guns are quiet"
		s.story = "The " + flag + " and " + war.Rival + " have called a truce. The Port Office can tell us whose patrols will come to our aid."
		if gs.truceCover(flag) {
			s.story = "We helped settle the war. The " + flag + " navy will protect us during the truce. Leave the merchants in peace."
		}
		if war.Declaration != 0 {
			s.detail = "War resumes on " + monthStart(war.Declaration).Full() + "."
		}
	case f.Roll == gs.dockTown.GetID():
		s.title = "Families are waiting on the quay"
		s.story = collectors[factionIndex(flag)].name + " is waiting at the Port Office. Hand over the prisoner list so the families know who survived."
		s.detail = "Give them the names before " + monthStart(f.Next).Full() + "."
	case f.Roll != "":
		port := gs.towns.GetByID(f.Roll)
		s.title = "The prisoner list"
		s.story = "Take the names to the Port Office at " + port.GetName() + " before " + monthStart(f.Next).Full() + ". The families think the crew drowned."
		s.detail = "If we attack a merchant or demand cargo along the way, the governors will cancel our mission."
	case gs.envoyCover(flag):
		s.title = "Under both flags"
		s.story = "The " + flag + " and " + war.Rival + " patrols will defend us from pirates. Make for their harbours if a pirate gives chase."
		s.detail = "We’ll lose that protection if we attack a merchant or demand cargo before " + monthStart(war.Talks).Full() + "."
	case f.Mediated:
		s.title = "We gave our word"
		s.story = "Leave the " + flag + " and " + war.Rival + " traders alone until " + monthStart(war.Talks).Full() + ". Both navies will protect us if we keep our promise."
		s.detail = "Once we leave port, time will pass again. The captain’s log will record the governors’ decision."
		if gs.paused {
			s.detail = "After we set sail, press Space to let time pass. The captain’s log will record the outcome."
		}
	case gs.visitingSpanishCourt() && gs.commission == "" && gs.portScore(gs.dockTown) >= 20:
		s.title = "A bounty on " + gs.postedCaptain(gs.bounty)
		s.story = fmt.Sprintf("%s offered us %d gold for taking the cargo. At +%d standing, Spain lets us collect here and save the voyage back.", gs.towns.GetByID(gs.bounty.Port).GetName(), bountyPay, protectorStanding)
		s.detail = "Visit the Port Office before making a demand."
		if n := gs.commissionTarget(flag); n != nil && gs.bountyTarget(n.GetID()) {
			s.detail = n.GetName() + " is alongside. Ask the collector for a letter first."
		}
	case f.Proof || f.Relief:
		s.title = "Our part is done"
		s.story = "The governors will sign a truce on " + monthStart(war.Talks).Full() + ". The collector can tell us whose patrols will come to our aid if pirates give chase."
		if gs.paused {
			s.detail = "After we set sail, press Space to let time pass. The captain’s log will record the outcome."
		}
	case gs.commission == flag || gs.bounty.Port == gs.dockTown.GetID():
		s.title = "The hunt is on"
		target := "one of the " + war.Rival + " traders"
		if flag == "English" {
			target = "a French trader carrying powder"
		}
		if gs.bounty.Port == gs.dockTown.GetID() || gs.visitingSpanishCourt() {
			target = gs.postedCaptain(gs.bounty)
		}
		s.story = "Set sail, draw alongside " + target + " and hail them (H). Demand cargo, then take it if they yield."
		s.detail = "Without a letter from the Port Office, a demand can cost us our good name."
		if gs.commission == flag {
			s.detail = "Our letter lets us demand cargo once. If we take it, docking here will register the seizure."
			if n := gs.commissionTarget(flag); gs.paused && n != nil && (gs.bounty.Ship == "" || gs.bountyTarget(n.GetID())) {
				s.story = n.GetName() + " is alongside us. Once we leave port, keep the game paused and press H to hail the ship. We can demand cargo and take it if the captain agrees."
				s.detail = "Close the hail (Esc) and dock here again (Enter) to file proof before the talks."
			}
			if flag == "English" {
				s.detail = "Pym wants to keep searching French ships. Bring him ammunition before the governors meet on " + monthStart(war.Talks).DayMonth() + "."
			}
		}
	case gs.sailmakersVisit():
		s.title = "A sail sewn from shirts"
		s.story = "An English patrol held a French supply ship in a gale. Her crew patched the torn sail with their own shirts and limped into " + gs.reliefQuay() + "."
		s.detail = "The Port Office is asking for three bales of cloth before " + monthStart(f.Next).DayMonth() + "."
	case f.Broken:
		s.title = "The governors withdrew their trust"
		s.story = "We broke our promise to the merchants. Neither side will accept us as a peace broker again in this war."
		s.detail = "The Port Office still takes privateers."
	case f.Envoy:
		s.title = "The families have their answer"
		s.story = "Both governors will hear an early peace proposal. Visit the Port Office when we have +20 standing with each side."
		s.detail = gs.envoyStanding(flag)
	default:
		who := collectors[factionIndex(flag)].name
		s.title = "A summons from " + who
		s.story = "The " + flag + " and " + war.Rival + " are at war. " + who + " is looking for captains. Hear the terms at the Port Office before you decide."
		if n := gs.bountyOffer(); n != nil && gs.bounty.Ship == "" {
			s.title = n.GetName() + " is bound for " + gs.dockTown.GetName()
			s.story = who + " has put a price on " + n.GetName() + "’s cargo. The " + flag + " and " + war.Rival + " are at war. Visit the Port Office to hear the offer."
			if flag == "English" {
				s.story = fmt.Sprintf("England and France are at war. %s is offering %d gold for a share of the French cargo. He’s at the Port Office.", who, bountyPay)
				if n == gs.commissionTarget(flag) {
					s.story = fmt.Sprintf("The French ship alongside us is carrying gunpowder. %s is offering %d gold for a share of the cargo.", who, bountyPay)
				}
			}
		}
		s.detail = "The next peace talks begin on " + monthStart(war.Talks).Full() + ". You can also stay out of the war."
		if gs.canCarryRoll() {
			s.title = "News for the prisoners’ families"
			s.story = who + " has the names of sailors who survived a wreck. Ask at the Port Office about carrying the list across enemy waters."
			s.detail = "Deliver the names to earn both sides’ trust, or hear what the privateers are offering."
		}
		if war.Talks*economy.TicksPerMonth-gs.clock.CurrentTick() <= economy.TicksPerDay {
			s.detail = "Peace talks begin tomorrow. Hear the terms or stay out of the war."
			if flag == "English" {
				s.detail = "England and France meet tomorrow to discuss a truce. Visit Pym at the Port Office to hear his offer."
			}
		}
	}
	return s
}

func (gs *GameState) postStop() townStop {
	s := townStop{page: dockPageMenu, name: "Post House", key: "L", icon: letterIcon}
	if gs.job.destination == "" {
		s.title, s.story = "No letters today", gs.postNotice()
		if gs.postPoints() >= pointsPerGold {
			s.story = "The postmaster has no letters for us. Try another harbour."
		}
		return s
	}
	port := gs.towns.GetByID(gs.job.destination).GetName()
	pay := gs.letterPayout(gs.job)
	budget, terms := gs.letterBudget()
	s.title = "A letter for " + port
	s.story = fmt.Sprintf("The postmaster offers you %d gold to dock at %s with this letter. %s", pay, port, terms)
	s.detail = budget
	if fee := gs.guardPay(gs.job); fee > 0 {
		s.story = fmt.Sprintf("The postmaster offers %dg for %s, including %dg for guarding the mail. %s", pay, port, fee, terms)
		if q := gs.quoteWatch(false); !gs.job.accepted && q.from != nil {
			s.story = fmt.Sprintf("The letter pays %dg. Ask the shipwright (V) for %s from %s before signing and we’ll earn %dg.", pay, countHands(q.transfer), q.from.Name, pay+guardFee(gs.job))
		}
	}
	if !gs.letterPassage.Valid && !gs.job.accepted && len(gs.otherLetters()) > 0 && !gs.shortQuay() {
		s.detail = "We can’t plot a clear route today. Press O to read the other letter."
	}
	s.visit = gs.takeLetter
	if gs.job.accepted {
		s.title = "Aboard for " + port
		s.story = fmt.Sprintf("The letter is safe in your chest. Dock at %s to collect %d gold.", port, pay)
		if fee := gs.guardPay(gs.job); fee > 0 {
			s.story = fmt.Sprintf("Bring the letter to %s for %dg. Keep watches full and guns above 40%% to keep the included %dg guard fee.", port, pay, fee)
		}
		if why, gold := gs.guardRisk(); gold > 0 {
			s.detail = fmt.Sprintf("%s Sail now and we lose %dg in guard pay.", why, gold)
		}
		if gs.job.due != 0 {
			s.detail = gs.contractLabel()
		}
		if gs.markedLead.TownID == gs.job.destination {
			s.story += " The destination is marked on our chart."
			s.visit = nil
		}
		if gs.shortQuay() {
			s.detail = gs.sailingPlan()
		}
	}
	return s
}

func (gs *GameState) townStops() waterfront {
	var w waterfront
	if gs.courierPaid > 0 {
		receipt := fmt.Sprintf("The postmaster paid us %d gold for the letter.", gs.courierPaid)
		if gs.guardPaid > 0 {
			receipt = fmt.Sprintf("The postmaster paid us %dg, including %dg for guarding the mail.", gs.courierPaid, gs.guardPaid)
		}
		if gs.contractResult != "" {
			receipt = gs.contractResult + "."
		}
		if gs.guardLoss != "" {
			receipt += " " + gs.guardLoss
		}
		w.receipts = receipt + " You and your posted officers earned 1 XP. " + gs.shareResult
	}
	if gs.pilotCall.letter && gs.pilots.fee() > 0 {
		w.receipts += " " + gs.pilotReceipt()
	}
	if news, ok := gs.newsRow(); ok {
		w.receipts += " " + news.text + "."
	}
	w.receipts = strings.TrimSpace(w.receipts)
	if !gs.shortQuay() || gs.job.destination != "" || gs.postPoints() < pointsPerGold {
		w.stops = append(w.stops, gs.postStop())
	}
	for _, row := range gs.dockMenuScreen().rows {
		if row.cardAction == nil || row.shop == dockPageMenu || row.shop == dockPageShips {
			continue
		}
		s := townStop{page: row.shop, icon: row.icon, title: row.text, detail: row.subtext, visit: row.cardAction}
		_, s.key, _ = splitButtonLabel(row.buttons[0].label)
		switch row.shop {
		case dockPagePilots:
			s.name, s.title, s.story, s.detail = "Collector", row.text, row.subtext, "Kit, the harbour pilot, needs an answer before we sail."
		case dockPageMerchant:
			s.name, s.title, s.story, s.detail = "Market", "Along the warehouse steps", "The merchant buys our cargo and sells provisions. We can check prices at other ports before we load.", ""
			if gs.siege.Port != "" && gs.siege.Port == gs.dockTown.GetID() {
				r := gs.pilotRow()
				s.title, s.story, s.detail = "The fort at "+gs.dockTown.GetName(), r.text, r.subtext
				if gs.pilots.Choice != "" {
					s.title, s.story = gs.pilotOutcome()
					s.kit = gs.pilots.Tick == gs.clock.CurrentTick() && gs.pilots.Choice != declinePilots
				}
			} else if gs.reliefAtMarket() {
				l := gs.navy.Line
				flag := gs.dockTown.GetFlag()
				s.title = "The harbour needs our " + l.Good.String()
				s.story = fmt.Sprintf("If we sell %s of %s here before %s, the %s can show the governors why supply ships need a way through the blockade.", crates(reliefLot-l.Sold), l.Good, monthStart(l.Month+1).DayMonth(), flag)
				s.detail = "In return, " + flag + " patrols will defend us from pirates during the truce."
			} else if gs.pilotCall.letter {
				s.title, s.story = gs.pilotLetter()
				s.kit = gs.pilots.Choice == pilotCharter
				s.detail = "The note reached us by the morning packet."
				if fee := gs.pilots.fee(); fee > 0 {
					s.detail = fmt.Sprintf("The shipping agent paid us %dg and handed us this note.", fee)
				}
			} else {
				gs.coastalTrade(&s)
			}
		case dockPageRecruit:
			s.name, s.title, s.story, s.icon = "Hiring Pier", "Hands for the voyage", "The sailors on the pier are looking for a berth. We can sign an officer or take on hands for the watch.", hatIcon
			if gs.job.accepted {
				s.story = "We have a letter for " + gs.towns.GetByID(gs.job.destination).GetName() + ". We can hire help before we sail. The Post House has the route and costs."
			}
			if !gs.shortQuay() && gs.waitingHere() == "" && gs.company.watchPenalty(gs.company.readyHands()) == 0 {
				s.detail = fmt.Sprintf("A deckhand costs %d gold. An officer asks for %d.", handPrice, heroPrice)
			}
		case dockPageTavern:
			s.name, s.title, s.story = "Tavern", "Word from the other islands", "Ask the barkeep what the last crew had to say. A good lead can put a wreck or a new market on our chart."
			if gs.pilotLanding() && gs.contrabandOpen {
				s.kit = true
				s.title, s.story = "Kit kept the promise", "The pilot from Coral Gate has tied up below the tavern. Our cargo can go ashore without a customs search."
			} else if paid := gs.pilotCall.sale; paid > 0 {
				s.kit = true
				s.title, s.story = "Kit casts off", pilotFarewell
				s.detail = fmt.Sprintf("You received %dg. Kit paid %dg over the market price before any debt. The favour is spent.", paid, contrabandPremium)
			}
			s.detail = strings.TrimSuffix(s.detail, ".") + "."
		case dockPageShipwright:
			s.name, s.title, s.story = "Shipyard", "Down on the slipway", "The shipwright can repair our ship or sign a crew to guard the mail."
			if gs.flagship.Hull == ship.Sloop {
				s.story = "The shipwright has a brig for sale. We can leave our sloop here or crew both ships to guard the mail."
			}
		case dockPageStores:
			// Keep the crew’s pay one step up from the Post House.
			if !gs.shortQuay() {
				w.stops = append(w.stops, gs.portOffice())
			}
			s.name, s.title, s.story = "Pay & orders", "The crew’s pay", "We can set aside wages and tell the quartermaster how much food to buy at the market before we sail."
		case dockPageWord:
			s.name, s.story, s.detail = "Shipmate", row.subtext, "Listen before you sail."
			if gs.canTalkWreck() && !gs.quay.Spoken {
				s.story = "There’s a wreck out east. I know her, Captain. Before you set our course, there’s something you should hear."
			}
			if h, _ := gs.shipmate(); h != nil {
				s.name = firstName(h.Name)
			}
		case dockPageBrig:
			s.name, s.story = gs.brigName(), "See that brig at anchor? Her owner is selling. Let’s ask what it costs to put a crew aboard."
		case dockPageSail:
			s.name, s.story, s.detail = "Set sail", row.subtext, ""
		}
		w.stops = append(w.stops, s)
	}
	for i, s := range w.stops {
		if s.page == gs.dockFocus {
			w.selected = i
			break
		}
	}
	return w
}

func (gs *GameState) townKey(key string) bool {
	if gs.quayKey(key) {
		return true
	}
	w := gs.waterfront
	if len(w.stops) > 0 {
		for _, o := range w.stops[w.selected].orders {
			if _, k, _ := splitButtonLabel(o.label); k == key {
				o.do()
				return true
			}
		}
	}
	if gs.compareLoads {
		gs.compareLoads = false
		if key == "Escape" {
			return true
		}
	}
	switch key {
	case "V":
		gs.openDockPage(dockPageBrig)
	case "W":
		gs.meetCollector()
	case "L", "O":
		if key == "O" {
			gs.switchLetter()
		}
		gs.dockFocus = dockPageMenu
	case "Left", "Up", "Shift+Tab", "Right", "Down", "Tab", "Enter":
		if len(w.stops) == 0 {
			return false
		}
		if key == "Enter" {
			s := w.stops[w.selected]
			if s.visit != nil {
				s.visit()
				// Keyboard players can go straight on to hiring after signing.
				if s.page == dockPageMenu && gs.job.accepted && !gs.shortQuay() {
					gs.dockFocus = dockPageRecruit
				}
			}
			return true
		}
		delta := 1
		if key == "Left" || key == "Up" || key == "Shift+Tab" {
			delta = -1
		}
		gs.dockFocus = w.stops[(w.selected+delta+len(w.stops))%len(w.stops)].page
	default:
		return false
	}
	return true
}
