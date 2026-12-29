package game

import (
	"fmt"
	"slices"

	"pirate-wars/internal/economy"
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
	return gs.company.person(hero.Home+1) == nil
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
		{label: "AS QUARTERMASTER", value: fmt.Sprintf("Keeps %dg a letter", h.Share)},
	}}
}

func (gs *GameState) hireHero() { gs.signHero(false) }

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
	if gs.dockPage == dockPageInterview {
		gs.dockPage = dockPageRecruit
	}
	gs.company.Officers = append(gs.company.Officers, hero)
	gs.heroIndex = len(gs.company.Officers) - 1
	gs.meetFace(hero.Home + 1)
	gs.record(logEntry{Event: logEvent(event), Gold: -cost})
}

func (gs *GameState) handHireReason() string {
	if gs.company.aboardHands() >= gs.company.berths() {
		return "Crew full"
	}
	if reason := gs.purchaseReason(handPrice); reason != "" {
		return reason
	}
	next := crewPay(gs.company.Hands+1) + gs.stores.Arrears
	if gs.stores.Reserve && gs.hold.Gold-handPrice < next {
		return fmt.Sprintf("Wages reserved · Keep %dg after hiring or release in Pay & orders.", next)
	}
	return ""
}

func (gs *GameState) hireHand() {
	if reason := gs.handHireReason(); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.hold.Gold -= handPrice
	c := &gs.company
	before := grade(c.Experience)
	c.Experience = c.withRecruits(1, recruitExperience)
	c.Hands++
	if after := grade(c.Experience); after != before {
		gs.setNotice("Your hands are only " + after + " now")
	}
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

// helpHero hands over the favor from the officer's own page, at sea or in port.
func (gs *GameState) helpHero() {
	hero := gs.sheetOfficer()
	if hero == nil || gs.companyPage != personPage || hero.FavorDone {
		return
	}
	_, good := hero.favor()
	if gs.hold.Cargo.Remove(good, 1) != 1 {
		gs.setNotice(gs.favorHint(good))
		return
	}
	gs.finishFavor(hero, good)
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
	hero.XP++
	msg := "Helped " + hero.Name + " · 1 " + good.String()
	gs.record(logEntry{Event: logEvent(msg)})
	gs.setNotice(msg + " · You both gain 1 XP")
}

func (gs *GameState) favorHint(good economy.Good) string {
	if gs.dockTown == nil {
		return "No " + good.String() + " aboard. Buy some in port."
	}
	market := gs.dockTown.Market()
	if market.Stock(good) == 0 {
		return "No " + good.String() + " for sale here. Try another port."
	}
	return fmt.Sprintf("Buy 1 %s for %dg at the Merchant (K, M).", good, market.BuyPrice(good))
}

func (gs *GameState) favorRow(h *officer) overlayRow {
	line, good := h.favor()
	amount := gs.hold.Cargo.Amount(good)
	detail := fmt.Sprintf("You have %d %s. You both gain 1 XP, and they trust you more.", amount, good)
	if amount == 0 {
		detail = gs.favorHint(good)
	} else if gs.losesBuyer(good, 1) {
		detail = "Giving this away ends the tavern offer, even if you buy it back."
	}
	return overlayRow{kind: rowCallout, height: 58, icon: rumIcon + menuIcon(good), text: "“" + line + "”", subtext: detail,
		buttons: []overlayAction{{label: "Give 1 " + good.String() + " (F)", style: btnSuccess, do: gs.helpHero, disabled: amount == 0, disabledReason: detail}}}
}

func (gs *GameState) recruitKey(key string) bool {
	switch key {
	case "Space":
		gs.meetRecruit()
	case "R":
		gs.hireHero()
	case "B":
		gs.hireHand()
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
	compare := false
	switch {
	case c.Command.ID == hero.Home+1:
		card.badge, card.subtext = "CAPTAIN", "You command this company."
	case c.fallen(hero.Home):
		card.badge, card.subtext = "IN MEMORIAM", "Remembered in Crew (K, M)."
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
		reason := gs.hireReason(heroPrice)
		card.detail = reason
		if reason == "" {
			card.detail = gs.pastOf(gs.face(hero.Home + 1))
		}
		card.buttons = []overlayAction{{label: fmt.Sprintf("Hire · %dg (R)", heroPrice), do: gs.hireHero, disabled: reason != "", disabledReason: reason}, {label: "Meet (Space)", do: gs.meetRecruit}}
	default:
		compare = true
		heading = "Already in your crew"
		card.badge, card.subtext = "ABOARD", "“I’m with you, Captain. Just say the word.”"
	}
	handReason := gs.handHireReason()
	hands := gs.company.Hands
	ready := c.readyHands()
	payroll := fmt.Sprintf("All berths are full. Wages cost %dg every two months.", crewPay(hands))
	if hands < c.berths() {
		payroll = fmt.Sprintf("Wages stay at %dg every two months.", crewPay(hands))
		if crewPay(hands+1) != crewPay(hands) {
			payroll = fmt.Sprintf("Wages rise from %dg to %dg every two months.", crewPay(hands), crewPay(hands+1))
		}
		meals := gs.mealsFor(c.aboardHands() + 1)
		if meals == gs.mealsLeft() {
			payroll += fmt.Sprintf(" Your stores still last %s.", economy.CountMonths(meals))
		} else {
			payroll += fmt.Sprintf(" Your stores last %s instead of %d.", economy.CountMonths(meals), gs.mealsLeft())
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
		rows = append(rows, recruitWork(&hero))
	}
	rows = append(rows, overlayRow{kind: rowSection, text: "Hire deckhands"}, overlayRow{text: benefit, height: 21}, overlayRow{text: gs.recruitLesson(), height: 21},
		overlayRow{kind: rowCallout, icon: anchorIcon, text: fmt.Sprintf("%d of %d berths filled, %d ready", hands, c.berths(), ready), subtext: payroll, detail: handReason, height: 104},
		overlayRow{buttons: []overlayAction{{label: fmt.Sprintf("Hire deckhand · %dg (B)", handPrice), do: gs.hireHand, disabled: handReason != "", disabledReason: handReason}}},
		overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: gs.dockTown.GetName(), subtitle: "Recruit", rows: rows}
}
