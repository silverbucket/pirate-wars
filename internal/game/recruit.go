package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/people"
)

const (
	maxHands  = 20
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
	if gs.company.Command.ID == hero.Home+1 || gs.company.fallen(hero.Home) || hero.Home == 0 {
		return false
	}
	return gs.company.person(hero.Home+1) == nil && !gs.company.drowned(&hero)
}

// hireReason puts the price first, since gold is easier to find than a berth.
func (gs *GameState) hireReason(cost int) string {
	if reason := gs.purchaseReason(cost); reason != "" {
		return reason
	}
	return gs.company.berthReason()
}

// recruitWork shows what sets this officer apart before you pay them.
func recruitWork(h *officer) overlayRow {
	return overlayRow{kind: rowKPI, kpis: []kpiCell{
		{label: "AS NAVIGATOR", value: fmt.Sprintf("+%d%% close to the wind", h.CloseBonus)},
		{label: "AS QUARTERMASTER", value: fmt.Sprintf("Takes %dg for finding a third letter", h.Share)},
	}}
}

func (gs *GameState) signHero(sponsor bool) {
	hero := gs.localRecruit()
	if !gs.canHire(hero) {
		return
	}
	cost := heroPrice
	event := "Hired " + hero.Name
	if sponsor {
		cost += sponsorshipCost
		hero.Sponsored = true
		hero.XP++
		event += " · Sponsored training +1 XP"
	}
	if reason := gs.hireReason(cost); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.hold.Gold -= cost
	gs.company.enlist(&hero)
	gs.company.Officers = append(gs.company.Officers, hero)
	gs.heroIndex = len(gs.company.Officers) - 1
	gs.meetFace(hero.Home + 1)
	gs.record(logEntry{Event: logEvent(event), Gold: -cost})
	gs.setNotice(fmt.Sprintf("%s joined you for %dg. Choose a post when you’re ready.", hero.Name, cost))
}

func (gs *GameState) handHireReason() string { return gs.hireHandsReason(1) }

func (gs *GameState) hireHandsReason(n int) string {
	if gs.company.aboardHands()+n > gs.company.berths() || n < 1 {
		return "Crew full"
	}
	cost := n * handPrice
	if reason := gs.purchaseReason(cost); reason != "" {
		return reason
	}
	next := crewPay(gs.company.Hands+n) + gs.stores.Arrears
	if gs.stores.Reserve && gs.hold.Gold-cost < next {
		return fmt.Sprintf("Keep %dg for wages after hiring. Release the reserve in Pay & orders.", next)
	}
	return ""
}

func (gs *GameState) hireHand() { gs.hireHands(1) }

func (gs *GameState) hireHands(n int) {
	if reason := gs.hireHandsReason(n); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.hold.Gold -= n * handPrice
	c := &gs.company
	before := grade(c.Experience)
	c.Experience = c.withRecruits(n, recruitExperience)
	c.Hands += n
	if after := grade(c.Experience); after != before {
		gs.setNotice("Your hands are " + after + " now.")
	}
	gs.record(logEntry{Event: logEvent("Hired " + countHands(n)), Gold: -n * handPrice})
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

// grantFavor hands over goods already in the hold.
func (gs *GameState) grantFavor(hero *officer) {
	_, good := hero.favor()
	if !hero.FavorDone && gs.hold.Cargo.Remove(good, 1) == 1 {
		gs.finishFavor(hero, good)
	}
}

func (gs *GameState) finishFavor(hero *officer, good economy.Good) {
	gs.checkContrabandLot()
	hero.FavorDone = true
	gs.kindness(hero, people.Favour, favourRegard)
	hero.XP++
	msg := "Helped " + hero.Name + " · 1 " + good.String()
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg + " · You both gain 1 XP")
}

func (gs *GameState) favorRow(h *officer) overlayRow {
	line, good := h.favor()
	give := overlayAction{label: "Give 1 " + good.String(), style: btnSuccess, do: func() { gs.grantFavor(h) }}
	detail := fmt.Sprintf("You have %d %s. You both gain 1 XP and %s’s regard rises by %d.", gs.hold.Cargo.Amount(good), good, firstName(h.Name), favourRegard)
	switch {
	case gs.hold.Cargo.Amount(good) > 0:
		if gs.losesBuyer(good, 1) {
			detail = "Giving this away ends the tavern offer, even if you buy it back."
		}
	case gs.dockTown == nil:
		detail = "No " + good.String() + " aboard. Buy some in port."
		give.disabled, give.disabledReason = true, detail
	default:
		market := gs.dockTown.Market()
		_, _, why := gs.previewBuyTrade(market, good)
		price := market.BuyPrice(good)
		give.label = fmt.Sprintf("Buy and give · %dg", price)
		detail = fmt.Sprintf("Buy 1 %s here. You both gain 1 XP and %s’s regard rises by %d.", good, firstName(h.Name), favourRegard)
		if why != "" {
			detail = why
			give.disabled, give.disabledReason = true, why
		}
		give.do = func() {
			qty := gs.merchantQty
			gs.merchantQty = 1
			gs.buyGoodAtDock(good)
			gs.merchantQty = qty
			gs.grantFavor(h)
		}
	}
	return overlayRow{kind: rowCallout, height: 58, icon: rumIcon + menuIcon(good), text: "“" + line + "”", subtext: detail, buttons: []overlayAction{give}}
}

func (gs *GameState) recruitKey(key string) bool {
	switch key {
	case "B":
		gs.hireHand()
	case "A":
		n := gs.nextHireCount()
		if n > 1 {
			gs.hireHands(n)
		}
	default:
		return false
	}
	return true
}

func (gs *GameState) recruitScreen() overlayScreen {
	hero := gs.localRecruit()
	card := overlayRow{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(hero.Home+1)), text: hero.Name + " · " + hero.Background, subtext: "“" + hero.introduction() + "”"}
	c := &gs.company
	command := gs.officerShip(hero.Home)
	heading := "Local sailor"
	compare := false
	switch {
	case c.Command.ID == hero.Home+1:
		card.badge, card.subtext = "CAPTAIN", "You command this company."
	case c.fallen(hero.Home):
		card.badge, card.subtext = "IN MEMORIAM", "Remembered in Crew (K, M)."
	case c.drowned(&hero):
		card.badge, card.subtext = "IN MEMORIAM", "Went down with their ship."
	case command != nil:
		card.badge, card.subtext = "ON COMMAND", "Commands "+command.Name+"."
	case hero.Home != 0 && hero.Home == c.Away.Home:
		card.badge, card.subtext = "ON COMMAND", "Away commanding your trading sloop."
	case hero.Home != 0 && hero.Home == c.Former.Hero.Home:
		heading = "News of a former officer"
		card = gs.formerCard()
	case slices.ContainsFunc(c.Ashore, func(a ashoreOfficer) bool { return a.Officer.Home == hero.Home }):
		card.badge, card.subtext = "ASHORE", "Waiting for you at a port. They come back for free."
	case gs.canHire(hero):
		compare = true
		heading = "Hire an officer"
		sign := func(price int, train bool) overlayAction {
			label := fmt.Sprintf("Hire for %dg", price)
			if train {
				label = fmt.Sprintf("Hire and train for %dg", price)
			}
			reason := gs.hireReason(price)
			return overlayAction{label: label, style: btnSuccess, do: func() { gs.signHero(train) }, disabled: reason != "", disabledReason: reason}
		}
		card.buttons = []overlayAction{sign(heroPrice, false), sign(heroPrice+sponsorshipCost, true)}
		if c.regard(&hero) < 0 {
			card.subtext = "“I’ve sailed with you before, and I haven’t forgotten how it ended.”"
		}
		card.detail = "I start at 0 XP. With a lesson I can plot routes as Navigator right away."
		if why := card.buttons[1].disabledReason; why != "" {
			card.detail = "For the lesson too: " + why
			if card.buttons[0].disabled {
				card.detail = card.buttons[0].disabledReason
			}
		}
	default:
		compare = true
		heading = "Already in your crew"
		for i, h := range c.Officers {
			if h.Home != hero.Home {
				continue
			}
			card.subtext = "“I’m aboard, Captain. Where do you want me?”"
			if h.Post != "" {
				card.subtext = "I serve as your " + string(h.Post) + "."
			}
			card.detail = fmt.Sprintf("%d XP aboard %s", h.XP, gs.flagshipLabel())
			card.buttons = []overlayAction{{label: "Choose a post", style: btnPrimary, do: func() {
				gs.openCrew()
				gs.openPerson(i)
				gs.changePost()
			}}}
		}
	}
	rows := []overlayRow{{kind: rowSection, text: heading}, card}
	if compare {
		rows = append(rows, recruitWork(&hero))
		if gs.canHire(hero) {
			rows = append(rows, overlayRow{text: "Officers on duty gain 1 XP when you deliver a letter. A lesson gives 1 XP now.", height: 21}, overlayRow{text: "“" + recruitStories[hero.goal()].request + "”", height: 23})
		}
	}
	rows = append(rows, gs.deckhandRows()...)
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: "Hiring Pier", subtitle: gs.dockTown.GetName(), rows: rows}
}
