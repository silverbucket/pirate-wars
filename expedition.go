package main

import (
	"fmt"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"
)

type expedition struct {
	Route int
	Due   int
}

var trails = [...]struct {
	name, reward string
	hours, meals int
	icon         menuIcon
}{
	{"Spring trail", "+12 morale and a repair kit", 4, 1, hammerIcon},
	{"Ridge trail", "16 gold and a wider survey", 12, 2, compassIcon},
	{"Hideout", "2 rations here. Refills 4 days after emptying.", 8, 1, breadIcon},
}

func (gs *GameState) landing() *treasure {
	for _, w := range gs.wrecks {
		if l := w.light; l != nil && l.cache != nil && l.cache.opened && !l.cache.explored && common.IsPositionAdjacent(gs.player.GetPos(), l.cache.pos) {
			return l.cache
		}
	}
	return nil
}

func (gs *GameState) trailDue(i int) int {
	return gs.clock.CurrentTick() + (gs.clock.TicksPerDay()*trails[i].hours+23)/24
}

func (gs *GameState) returnTime(due int) string {
	day := gs.clock.TicksPerDay()
	return fmt.Sprintf("D%d %s", 1+due/day, economy.ClockAt(day, due).TimeOfDay())
}

func mealCount(n int) string {
	if n == 1 {
		return "1 meal"
	}
	return fmt.Sprintf("%d meals", n)
}

func (gs *GameState) trailCost(i int) int {
	day := gs.clock.TicksPerDay()
	return trails[i].meals + gs.trailDue(i)/day - gs.clock.CurrentTick()/day
}

func (gs *GameState) trailBlock(i int) string {
	switch {
	case i == hideoutTrail && gs.hideout.established():
		return "You already have a hideout."
	case gs.cutter != nil:
		return "Lose the patrol first."
	case gs.player.GetSail() != sailing.SailFurled || !gs.manual():
		return "Furl sails (3) and take the helm."
	case gs.mealsLeft() < gs.trailCost(i):
		return "Too few meals for the return."
	}
	return ""
}

func (gs *GameState) openExpedition() {
	if gs.trip.Due != 0 {
		gs.setNotice("Stay furled · F speeds up the wait")
		return
	}
	gs.expeditionOpen = true
	ViewType = world.ViewTypeVoyage
}

func (gs *GameState) closeExpedition() {
	gs.expeditionOpen = false
	ViewType = world.ViewTypeMainMap
}

func (gs *GameState) expeditionKey(key string) {
	switch key {
	case "1", "2", "3":
		gs.startExpedition(int(key[0] - '1'))
	case "Escape":
		gs.closeExpedition()
	case "ctrl+q":
		keyQuit(gs)
	}
}

func (gs *GameState) expeditionScreen() overlayScreen {
	rows := []overlayRow{
		{kind: rowSection, text: "TRACKS BEYOND THE STRONGBOX"},
		{text: "Choose one trail. Stay furled until the party returns. Setting sail recalls them."},
		{text: fmt.Sprintf("%s aboard · Includes midnight meals · Morale %d · Kits %d/%d", mealCount(gs.mealsLeft()), gs.stores.Morale, gs.stores.Kits, maxKits)},
	}
	for i, t := range trails {
		reason := gs.trailBlock(i)
		meals := mealCount(gs.trailCost(i))
		reward := t.reward
		if i == 0 && gs.stores.Kits == maxKits {
			reward = "+12 morale · Kit locker full"
		}
		detail := fmt.Sprintf("%s · Return %s · %s", meals, gs.returnTime(gs.trailDue(i)), reward)
		title := fmt.Sprintf("%s · %dh", t.name, t.hours)
		if i == hideoutTrail {
			title = fmt.Sprintf("Hideout · Return %s", gs.returnTime(gs.trailDue(i)))
			detail = meals + " · " + reward
		}
		if reason != "" {
			detail = meals + " · " + reason
		}
		rows = append(rows, overlayRow{kind: rowCallout, height: 82, icon: t.icon, text: title, subtext: detail, buttons: []overlayAction{{label: fmt.Sprintf("Go (%d)", i+1), style: btnPrimary, disabled: reason != "", disabledReason: reason, do: func() { gs.startExpedition(i) }}}})
	}
	rows = append(rows, overlayRow{text: "Wages and deadlines still apply. Recalling the party costs the packed meals."}, overlayRow{buttons: []overlayAction{{label: "Stay aboard (Esc)", style: btnGhost, do: gs.closeExpedition}}})
	return overlayScreen{title: "Treasure Beach", subtitle: "Shore Expedition", rows: rows}
}

func (gs *GameState) startExpedition(i int) {
	if !gs.expeditionOpen || gs.landing() == nil || gs.trip.Due != 0 || gs.trailBlock(i) != "" {
		return
	}
	gs.closeExpedition()
	for range trails[i].meals {
		gs.serveMeal()
	}
	gs.trip = expedition{Route: i, Due: gs.trailDue(i)}
	gs.record(logEntry{Event: logEvent(trails[i].name + " · Party ashore")})
	gs.travelRate, gs.tickProgress = 1, 0
	gs.setNotice("Party ashore · Stay furled · F to speed up")
}

func (gs *GameState) expeditionTick() {
	if gs.trip.Due == 0 {
		return
	}
	c := gs.landing()
	if c == nil || gs.player.GetSail() != sailing.SailFurled || !gs.manual() {
		gs.trip = expedition{}
		gs.record(logEntry{Event: "Shore party recalled"})
		gs.setNotice("Party recalled · Packed meals spent")
		gs.travelRate, gs.tickProgress = 1, 0
		return
	}
	if gs.clock.CurrentTick() < gs.trip.Due {
		return
	}
	i := gs.trip.Route
	gs.trip = expedition{}
	c.explored = true
	gs.travelRate, gs.tickProgress = 1, 0
	if i == hideoutTrail {
		gs.hideout = hideout{Site: c.pos, Food: hideoutStock}
		gs.record(logEntry{Event: "Established a beach hideout"})
		gs.setNotice("Hideout ready · Enter for food · Green ring on chart")
	} else if i == 0 {
		gs.moraleEvent("Spring trail", 12, 0)
		gs.stores.Kits = min(maxKits, gs.stores.Kits+1)
		gs.setNotice(fmt.Sprintf("Spring trail · Morale %d · Kits %d/%d", gs.stores.Morale, gs.stores.Kits, maxKits))
	} else {
		gs.surveyRadius(c.pos, 18)
		gs.hold.Gold += 16
		gs.record(logEntry{Event: "Ridge trail", Gold: 16})
		gs.setNotice("Ridge trail · +16g · Chart expanded")
	}
}
