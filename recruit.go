package main

import (
	"fmt"

	"pirate-wars/cmd/economy"
)

const (
	maxHands  = 18
	handPrice = 4
	heroPrice = 12
)

func (gs *GameState) face(index int) int {
	if index == 0 && gs.company.Portrait > 0 {
		return savedFaces[gs.company.Portrait-1]
	}
	if index < 0 || index >= len(gs.faces) {
		return portraitCount
	}
	if index == 0 {
		return savedFaces[gs.faces[0]]
	}
	return portraitCount + gs.faces[index]
}

func (gs *GameState) localRecruit() officer {
	if gs.towns != nil && gs.dockTown != nil {
		for i, t := range gs.towns.GetTowns() {
			if t.GetID() == gs.dockTown.GetID() {
				return gs.recruits[i]
			}
		}
	}
	return officer{}
}

func (gs *GameState) canHire(hero officer) bool {
	if gs.company.Command.ID == hero.Home+1 || gs.company.fallen(hero.Home) || hero.Home == 0 || hero.Home == gs.company.Away.Home || hero.Home == gs.company.Former.Hero.Home {
		return false
	}
	for i := 0; i <= len(gs.company.Companions); i++ {
		if gs.company.hero(i).Home == hero.Home {
			return false
		}
	}
	return true
}

func (gs *GameState) hireHero() { gs.signHero(false) }

func (gs *GameState) signHero(sponsor bool) {
	hero := gs.localRecruit()
	if !gs.canHire(hero) {
		return
	}
	cost := gs.company.heroCost()
	event := "Hired " + hero.Name
	if sponsor {
		cost += sponsorshipCost
		hero.Sponsored = true
		hero.XP++
		event += " · Sponsored training +1 XP"
	}
	if reason := gs.purchaseReason(cost); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.hold.Gold -= cost
	if gs.dockPage == dockPageInterview {
		gs.dockPage = dockPageRecruit
	}
	gs.company.Companions = append(gs.company.Companions, hero)
	gs.heroIndex = len(gs.company.Companions)
	gs.record(logEntry{Event: logEvent(event), Gold: -cost})
}

func (gs *GameState) handHireReason() string {
	if gs.company.Hands >= gs.company.berths() {
		return "Crew full"
	}
	if reason := gs.purchaseReason(handPrice); reason != "" {
		return reason
	}
	next := crewPay(gs.company.Hands+1) + gs.stores.Arrears
	if gs.stores.Reserve && gs.hold.Gold-handPrice < next {
		return fmt.Sprintf("Wages reserved · Keep %dg after hiring or release in Supplies.", next)
	}
	return ""
}

func (gs *GameState) hireHand() {
	if reason := gs.handHireReason(); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.hold.Gold -= handPrice
	gs.company.Hands++
	gs.record(logEntry{Event: "Hired a hand", Gold: -handPrice})
}

// Keep each request, its cost and its reply together. A completed
// favor stays on the hero even after a change of duty.
type crewFavor struct {
	ask, thanks string
	good        economy.Good
}

var favors = map[string]crewFavor{
	"Former smuggler": {"My old boat’s sail is torn. Can you spare some cloth?", "Thanks, Captain. She’ll catch the wind again.", economy.GoodCloth},
	"Reef pilot":      {"Can I have some cloth? I’ll sew flags to mark the reef.", "Those flags could save a ship. Thank you.", economy.GoodCloth},
	"Packet runner":   {"Our family inn’s run dry. Can I send them some rum?", "Mum will save you a seat by the fire.", economy.GoodRum},
	"Sailmaker":       {"Could I have some cloth for the first sail in my new loft?", "My first sail! Come see it when it’s finished.", economy.GoodCloth},
	"Pearl diver":     {"I lost my crew in a wreck. May I have some rum for a toast?", "To the friends I lost. Thank you, Captain.", economy.GoodRum},
	"Harbour guide":   {"My apprentices made pilot. Spare some rum to celebrate?", "They’ll raise a glass to you tonight.", economy.GoodRum},
	"Deckhand":        {"Can I share some rum with the hands who trained me?", "They taught me every knot I know. Thanks, Captain.", economy.GoodRum},
}

func (o officer) favor() (string, economy.Good) {
	f, ok := favors[o.Background]
	if !ok {
		f = favors["Deckhand"]
	}
	switch {
	case o.Home != 0 && o.Background == "Pearl diver" && o.Home%3 == 0:
		f.ask, f.thanks = "My diving partner found her first pearl. Rum for a toast?", "She’s keeping that pearl. Thank you for the toast."
	case o.Home != 0 && o.Background == "Pearl diver" && o.Home%3 == 2:
		f.ask, f.thanks = "The oyster crew pulled me out of a rip. Rum for them?", "They drank to calm seas and a long life."
	case o.Home != 0 && o.Background == "Pearl diver":
		f = crewFavor{"A fisherman fixed my nets. Can I thank him with some rum?", "He says we’re even now. Thank you, Captain.", economy.GoodRum}
	case o.Home%3 == 1 && f.good == economy.GoodCloth:
		f.ask, f.thanks = "Spare some cloth? My hammock split last night.", "I can sleep off the deck again. Thank you."
	case o.Home%3 == 2 && f.good == economy.GoodCloth:
		f.ask, f.thanks = "Could I sew a sea bag from some of our cloth?", "No more chasing my kit across the deck. Thanks!"
	case o.Home%3 == 1:
		f.ask, f.thanks = "My sister just got her own ship. May I send her some rum?", "She’ll crack it open on her first night at sea."
	case o.Home%3 == 2:
		f.ask, f.thanks = "Could I take some rum to the fiddler at the inn?", "He promised to play your favorite tune tonight."
	}
	if o.FavorDone {
		return f.thanks, f.good
	}
	return f.ask, f.good
}

func (o officer) introduction() string {
	switch o.Background {
	case "Former smuggler":
		return "I know every quiet cove. I’m saving for a ship of my own."
	case "Reef pilot":
		return "I’ve been charting the shoals. I can guide you through."
	case "Packet runner":
		return "I carried mail for years. My wages go to our family inn."
	case "Sailmaker":
		return "I’ve stitched a hundred sails. One day I’ll have my own loft."
	case "Pearl diver":
		return "I know these waters. I’m looking for a wreck out there."
	case "Harbour guide":
		return "I teach pilots how to bring a ship safely into port."
	default:
		return "I’m looking for a berth, Captain."
	}
}

func (gs *GameState) helpHero() {
	hero := gs.company.hero(gs.heroIndex)
	_, good := hero.favor()
	if hero.FavorDone || gs.hold.Cargo.Remove(good, 1) != 1 {
		return
	}
	gs.checkContrabandLot()
	hero.FavorDone = true
	hero.XP++
	gs.record(logEntry{Event: logEvent("Helped " + hero.Name + " · 1 " + good.String())})
}

func (gs *GameState) recruitKey(key string) bool {
	switch key {
	case "Space":
		gs.meetRecruit()
	case "L":
		gs.askPartWays()
	case "R":
		gs.hireHero()
	case "B":
		gs.hireHand()
	case "C":
		gs.openDockPage(dockPageRequests)
	default:
		return false
	}
	return true
}

func (gs *GameState) requestKey(key string) bool {
	switch key {
	case "F":
		gs.helpHero()
	case "Left":
		gs.cycleHero(-1)
	case "Right":
		gs.cycleHero(1)
	default:
		return false
	}
	return true
}

func (gs *GameState) recruitScreen() overlayScreen {
	hero := gs.localRecruit()
	card := overlayRow{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(hero.Home+1)), text: hero.Name + " · " + hero.Background, subtext: "“" + hero.introduction() + "”"}
	c := &gs.company
	heading := "Local sailor"
	var dismiss overlayRow
	compare := false
	switch {
	case c.Command.ID == hero.Home+1:
		card.badge, card.subtext = "CAPTAIN", "You command this company."
	case c.fallen(hero.Home):
		card.badge, card.subtext = "IN MEMORIAM", "At sea, open Company (K), then Memorial (Y)."
	case hero.Home != 0 && hero.Home == c.Away.Home:
		card.badge, card.subtext = "ON COMMAND", "Away commanding your trading sloop."
	case hero.Home != 0 && hero.Home == c.Former.Hero.Home:
		heading = "News of a former companion"
		card = gs.formerCard()
	case gs.canHire(hero):
		compare = true
		heading = "Hire a specialist"
		reason := gs.purchaseReason(c.heroCost())
		card.detail = reason
		card.buttons = []overlayAction{{label: fmt.Sprintf("Hire · %dg (R)", c.heroCost()), do: gs.hireHero, disabled: reason != "", disabledReason: reason}, {label: "Meet (Space)", do: gs.meetRecruit}}
	default:
		compare = true
		heading = "Already in your crew"
		card.badge, card.subtext = "ABOARD", "“I’m with you, Captain. Just say the word.”"
		if i := gs.localCompanionIndex(); i > 0 && c.Former.Hero.Home == 0 {
			reason := gs.partReason(c.hero(i))
			card.detail = reason
			dismiss.buttons = []overlayAction{{label: "Part ways (L)", style: btnWarn, do: gs.askPartWays, disabled: reason != "", disabledReason: reason}}
		}
	}
	handReason := gs.handHireReason()
	hands := gs.company.Hands
	ready := c.readyHands()
	payroll := fmt.Sprintf("All berths are full. Wages cost %dg every two days.", crewPay(hands))
	if hands < c.berths() {
		payroll = fmt.Sprintf("Wages stay at %dg every two days.", crewPay(hands))
		if crewPay(hands+1) != crewPay(hands) {
			payroll = fmt.Sprintf("Wages rise from %dg to %dg every two days.", crewPay(hands), crewPay(hands+1))
		}
		meals := gs.mealsFor(c.aboardHands() + 1)
		if meals == gs.mealsLeft() {
			payroll += fmt.Sprintf(" Your food still covers %d meals.", meals)
		} else {
			payroll += fmt.Sprintf(" Your food covers %d meals instead of %d.", meals, gs.mealsLeft())
		}
	}
	benefit := fmt.Sprintf("You already have the %d hands needed for full speed. Extra hands can cover injuries.", c.fullWatch())
	if hands >= c.berths() {
		benefit = fmt.Sprintf("You need %d ready hands to sail at full speed.", c.fullWatch())
	} else if penalty := c.watchPenalty(ready); penalty > 0 {
		benefit = fmt.Sprintf("Hiring one hand cuts your speed penalty from %d%% to %d%%.", penalty, c.watchPenalty(ready+1))
	}
	rows := []overlayRow{{kind: rowSection, text: heading}, card}
	if compare {
		rows = append(rows, overlayRow{text: "At sea, open Company (K) to make this sailor your first officer. Choose one role."},
			overlayRow{kind: rowKPI, kpis: []kpiCell{
				{label: "NAVIGATOR", value: fmt.Sprintf("Sail %d%% faster close to the wind", hero.CloseBonus)},
				{label: "QUARTERMASTER", value: fmt.Sprintf("Keeps %dg for finding a new letter", hero.Share)},
			}})
	}
	if len(dismiss.buttons) > 0 {
		rows = append(rows, dismiss)
	}
	rows = append(rows, overlayRow{kind: rowSection, text: "Hire deckhands"}, overlayRow{text: benefit},
		overlayRow{kind: rowCallout, icon: anchorIcon, text: fmt.Sprintf("%d of %d berths filled, %d ready", hands, c.berths(), ready), subtext: payroll, detail: handReason, height: 104},
		overlayRow{buttons: []overlayAction{{label: fmt.Sprintf("Hire deckhand · %dg (B)", handPrice), do: gs.hireHand, disabled: handReason != "", disabledReason: handReason}}},
		overlayRow{buttons: []overlayAction{{label: "Crew requests (C)", do: func() { gs.openDockPage(dockPageRequests) }}, {label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: gs.dockTown.GetName(), subtitle: "Recruit", rows: rows}
}

func (gs *GameState) requestScreen() overlayScreen {
	mate := gs.company.hero(gs.heroIndex)
	rows := []overlayRow{{kind: rowSection, text: "Each companion has one personal request. You decide whether to help."}}
	line, good := mate.favor()
	favor := overlayRow{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(mate.Home+1)), text: mate.Name, subtext: "“" + line + "”"}
	amount := gs.hold.Cargo.Amount(good)
	if mate.FavorDone {
		favor.detail = "You gave 1 " + good.String() + ". You both earned 1 XP and their trust rose by 2."
		favor.badge = "DONE"
	} else {
		favor.detail = fmt.Sprintf("You have %d %s aboard.", amount, good)
		if amount == 0 {
			market := gs.dockTown.Market()
			favor.detail = fmt.Sprintf("Buy 1 %s for %dg at the Merchant (M).", good, market.BuyPrice(good))
			if market.Stock(good) == 0 {
				favor.detail = "No " + good.String() + " for sale here. Try another port."
			}
		}
		favor.buttons = []overlayAction{{label: "Give 1 " + good.String() + " (F)", style: btnPrimary, do: gs.helpHero, disabled: amount == 0, disabledReason: favor.detail}}
	}
	rows = append(rows, favor)
	if !mate.FavorDone {
		if gs.losesBuyer(good, 1) {
			rows = append(rows, overlayRow{text: "Giving this away ends the tavern offer, even if you buy it back."})
		}
		rows = append(rows, overlayRow{text: "Give the item to earn 1 XP for yourself and 1 XP for this sailor. Their trust in you rises by 2."})
		if mate.XP == 0 && mate == &gs.company.Officer && gs.company.Duty == navigator {
			rows = append(rows, overlayRow{text: "With 1 XP, your navigator can plot a course to a marked port."})
		}
	}
	if len(gs.company.Companions) > 0 {
		rows = append(rows, gs.heroControls())
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Back to quay (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: gs.dockTown.GetName(), subtitle: "Crew requests", rows: rows}
}
