package main

import (
	"fmt"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
)

func (gs *GameState) handsScreen() overlayScreen {
	c, u := &gs.company, gs.stores
	morale := kpiCell{label: "MORALE", value: fmt.Sprintf("%d / 100", u.Morale), color: colorGood}
	risk := fmt.Sprintf("Below %d morale, speed drops 25%%. At 20, the crew demands a share.", lowMorale)
	if u.Morale < lowMorale {
		morale.color = colorDanger
		risk = fmt.Sprintf("Low morale costs 25%% speed. Reach %d to recover. At 20, expect demands.", lowMorale)
		if u.Heard {
			risk = "Crew demands answered · Restore morale to 40. At zero the crew deserts."
		}
	}

	meals := gs.mealsLeft()
	day := 1 + gs.clock.CurrentTick()/gs.clock.TicksPerDay()
	food := overlayRow{kind: rowCallout, icon: breadIcon,
		text:    fmt.Sprintf("Rations · %d / %d", u.Food, maxFood),
		subtext: fmt.Sprintf("Fed through day %d · Meals left %d · Saved portions %d", day+meals, meals, u.Portions),
	}
	if meals == 0 {
		food.badge, food.badgeColor = "SHORT", colorDanger
		food.subtext = fmt.Sprintf("Buy %d more in Supplies before midnight or lose %d morale.", gs.rationsFor(1)-u.Food, c.hardship())
		if c.MissedMeal && c.illnessRisk() > 0 {
			food.subtext = fmt.Sprintf("Buy %d in Supplies · Hands at risk of illness · %d", gs.rationsFor(1)-u.Food, c.illnessRisk())
		}
	} else if hero := c.specialist(cook); hero != nil {
		food.badge = fmt.Sprintf("%s · +%d morale", hero.Name, hero.cooking().morale)
	}

	payDay, due := gs.payday()
	pay := overlayRow{kind: rowCallout, icon: purseIcon, text: fmt.Sprintf("Day %d · Pay %dg", payDay, due),
		subtext: fmt.Sprintf("%dg every two days · 1g per pair of hands, rounded up.", crewPay(c.Hands))}
	if c.SloopHands > 0 {
		pay.subtext = fmt.Sprintf("%d aboard · %d on sloop · All keep pay and berths.", c.aboardHands(), c.SloopHands)
	}
	if u.Arrears > 0 {
		pay.subtext = fmt.Sprintf("Includes %dg overdue. Settle the debt in Supplies.", u.Arrears)
	}
	if due > gs.hold.Gold {
		pay.badge, pay.badgeColor = fmt.Sprintf("Short %dg", due-gs.hold.Gold), colorDanger
	}

	return overlayScreen{icon: anchorIcon, title: "Crew", subtitle: "Life aboard", rows: []overlayRow{
		{kind: rowKPI, kpis: []kpiCell{
			{label: "DECKHANDS", value: fmt.Sprintf("%d / %d", c.Hands, c.berths())},
			{label: "HEROES", value: fmt.Sprint(1 + len(c.Companions))},
			morale,
		}},
		{kind: rowMorale, height: 12},
		{text: risk},
		c.sickbayRow(),
		gs.trainingRow(),
		{kind: rowSection, text: "Stores and pay"},
		food, pay,
		{kind: rowSection, text: "Morale changes"},
		{kind: rowKPI, kpis: []kpiCell{
			{label: "CREW PAID", value: fmt.Sprintf("+%d", c.paydayMorale()), color: colorGood},
			{label: "MISSED PAYDAY", value: fmt.Sprintf("−%d", c.hardship()), color: colorDanger},
			{label: "MISSED MEAL", value: fmt.Sprintf("−%d", c.hardship()), color: colorDanger},
		}},
	}}
}

func (gs *GameState) shipScreen() overlayScreen {
	s := gs.newShipStatus()
	cfg := gs.playerSailing()
	speed := cfg.EffectiveSpeed(s.Heading, s.Sail, s.Wind) * float64(gs.clock.TicksPerDay()) / 24
	helm := "You have the helm"
	order := gs.courseLabel() + "   ·   " + gs.course.orderLabel() + " orders"
	if gs.course.Active || gs.pursuit.Mode != 0 {
		helm = gs.company.helmName() + " at the helm"
		if hero := gs.company.helmsman(); hero != nil {
			helm += fmt.Sprintf("   ·   %+d%% speed", gs.company.helmBonus(hero))
		} else {
			order = "Holding heading and sail only. Assign a helmsman with A, E."
		}
	}
	if ship := gs.quarry(); ship != nil {
		action := "Tracking"
		switch gs.pursuit.Mode {
		case shadow:
			action = "Shadowing"
		case intercept:
			action = "Intercepting"
		}
		order = action + " " + ship.GetName()
	}
	sails := "Standard sails"
	if gs.hold.FineSailsPurchased {
		sails = "Fine sails"
	}
	if gs.sailingCfg.PointOfSailClose > 0 {
		sails += fmt.Sprintf("   ·   %+.0f%% close-hauled speed", 100*(cfg.PointOfSailClose/gs.sailingCfg.PointOfSailClose-1))
	}
	if gs.stores.Morale < lowMorale {
		sails += "   ·   Low morale −25%"
	}
	rigging := fmt.Sprintf("Rigging · Full watch %d", gs.company.fullWatch())
	if gs.company.Capstan {
		rigging = fmt.Sprintf("Geared capstan · Full watch %d", gs.company.fullWatch())
	}
	if penalty := gs.company.watchPenalty(gs.company.readyHands()); penalty > 0 {
		rigging += fmt.Sprintf(" · %d ready · −%d%% speed", gs.company.readyHands(), penalty)
	}
	repair := "Use half sail in shoals to protect the hull."
	if gs.damage > 0 {
		repair = fmt.Sprintf("Shipwright repairs cost %dg. Use half sail in shoals.", gs.repairCost())
	}
	cargo := overlayRow{kind: rowKPI}
	for _, good := range economy.AllGoods {
		cargo.kpis = append(cargo.kpis, kpiCell{label: good.Label(), value: fmt.Sprint(gs.hold.Cargo.Amount(good))})
	}
	return overlayScreen{icon: shipIcon, title: "Ship", subtitle: "Galleon", rows: []overlayRow{
		{kind: rowKPI, kpis: []kpiCell{
			{label: "HEADING", value: common.FacingLabel(s.Heading)},
			{label: "SAIL", value: s.Sail.Label()},
			{label: "SPEED", value: fmt.Sprintf("%.1f tiles/h", speed)},
		}},
		{kind: rowCallout, icon: wheelIcon, text: helm, subtext: order},
		{kind: rowSection, text: "Seaworthiness"},
		{kind: rowCallout, icon: hammerIcon, text: gs.hullLabel(), subtext: repair},
		gs.seaRepairRow(),
		{kind: rowCallout, icon: sailIcon, text: rigging, subtext: sails},
		{kind: rowSection, text: fmt.Sprintf("Cargo   ·   %d / %d   ·   %d free", s.CargoTotal, s.CargoCapacity, gs.hold.Cargo.FreeSpace())},
		cargo,
	}}
}
