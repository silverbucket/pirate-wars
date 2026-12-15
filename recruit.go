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
	if index >= len(gs.faces) {
		return 0
	}
	return gs.faces[index]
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

func (o officer) favor() (string, economy.Good) {
	switch o.Background {
	case "Former smuggler":
		return "Patch a smuggler’s sail", economy.GoodCloth
	case "Reef pilot":
		return "Sew flags to mark the reef", economy.GoodCloth
	case "Packet runner":
		return "Restock the family inn", economy.GoodRum
	case "Sailmaker":
		return "Supply the new sail loft", economy.GoodCloth
	case "Pearl diver":
		return "Toast the lost crew", economy.GoodRum
	default:
		return "Welcome the new pilots", economy.GoodRum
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
		gs.partWays()
	case "R":
		gs.hireHero()
	case "B":
		gs.hireHand()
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
	card := overlayRow{kind: rowCallout, text: hero.Name + " · " + hero.Background, subtext: hero.Ambition}
	if gs.canHire(hero) {
		reason := gs.purchaseReason(gs.company.heroCost())
		card.buttons = []overlayAction{{label: "Meet (Space)", style: btnInfo, do: gs.meetRecruit}, {label: fmt.Sprintf("Hire · %dg (R)", gs.company.heroCost()), style: btnPrimary, do: gs.hireHero, disabled: reason != "", disabledReason: reason}}
	} else {
		card.badge = "ABOARD"
		if gs.company.Command.ID == hero.Home+1 {
			card.badge = "CAPTAIN"
			card.subtext = "Now commands this company."
		}
		if gs.company.fallen(hero.Home) {
			card.badge = "IN MEMORIAM"
			card.subtext = "Remembered in Company (K, Y)."
		}
		if hero.Home != 0 && hero.Home == gs.company.Away.Home {
			card.badge = "ON COMMAND"
		}
		if hero.Home != 0 && hero.Home == gs.company.Former.Hero.Home {
			card = gs.formerCard()
		} else if gs.heroIndex > 0 && gs.company.hero(gs.heroIndex).Home == hero.Home && gs.company.Former.Hero.Home == 0 {
			reason := gs.partReason(gs.company.hero(gs.heroIndex))
			card.badge = ""
			card.subtext = "Leaves permanently to seek command in one day."
			if reason != "" {
				card.subtext = reason
			}
			card.buttons = []overlayAction{{label: "Part ways (L)", style: btnWarn, do: gs.partWays, disabled: reason != "", disabledReason: reason}}
		}
	}
	handReason := gs.handHireReason()
	hands := gs.company.Hands
	payroll := fmt.Sprintf("Pay %dg every two days · Crew full", crewPay(hands))
	if hands < gs.company.berths() {
		payroll = fmt.Sprintf("Pay %dg → %dg every two days · Meals %d → %d", crewPay(hands), crewPay(hands+1), gs.mealsLeft(), gs.mealsFor(gs.company.aboardHands()+1))
	}
	rows := []overlayRow{
		{kind: rowSection, text: "LOCAL HERO   ·   ASSIGN DUTIES ABOARD YOUR SHIP (K)"},
		card,
		{kind: rowKPI, kpis: []kpiCell{
			{label: "NAVIGATOR", value: fmt.Sprintf("+%d%% close-hauled speed", hero.CloseBonus)},
			{label: "QUARTERMASTER", value: fmt.Sprintf("Second route · %dg share", hero.Share)},
		}},
		{kind: rowCallout, icon: hatIcon, text: fmt.Sprintf("Deckhands · %d / %d · %d ready", hands, gs.company.berths(), gs.company.readyHands()), subtext: payroll, buttons: []overlayAction{{label: fmt.Sprintf("Hire 1 · %dg (B)", handPrice), do: gs.hireHand, style: btnSuccess, disabled: handReason != "", disabledReason: handReason}}},
		{kind: rowSection, text: "CREW FAVORS   ·   +2 TRUST   ·   1 XP EACH"},
	}
	mate := gs.company.hero(gs.heroIndex)
	task, good := mate.favor()
	favor := overlayRow{kind: rowCallout, icon: portraitIcon + menuIcon(gs.face(mate.Home+1)), text: mate.Name, subtext: task + " · 1 " + good.String()}
	if mate.FavorDone {
		favor.badge = "DONE"
		favor.subtext = mate.ambitionText()
	} else {
		favor.buttons = []overlayAction{{label: "Give 1 (F)", style: btnInfo, do: gs.helpHero, disabled: gs.hold.Cargo.Amount(good) < 1, disabledReason: "Buy " + good.String() + " at the merchant."}}
	}
	rows = append(rows, favor)
	if len(gs.company.Companions) > 0 {
		rows = append(rows, gs.heroControls())
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: gs.dockTown.GetName(), subtitle: "Recruit", rows: rows}
}
