package main

import (
	"fmt"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"
)

const maxDamage = 100

func hullDrag(damage int) int          { return damage / 10 * 5 }
func (gs *GameState) hullPenalty() int { return hullDrag(gs.damage) }
func (gs *GameState) repairCost() int {
	cost := (gs.damage + 9) / 10
	if cost > 1 && gs.company.holder(bosun) != nil {
		cost--
	}
	return cost
}

func (gs *GameState) hullLabel() string {
	if gs.hullPenalty() == 0 {
		return fmt.Sprintf("Hull %d%% · No drag", maxDamage-gs.damage)
	}
	return fmt.Sprintf("Hull %d%% · Speed -%d%%", maxDamage-gs.damage, gs.hullPenalty())
}

// Only actual movement at full sail across a shallow cell wears the hull.
func (gs *GameState) checkHull() {
	if gs.inScene() { // The battle ended this tick, so the ship is stopped.
		return
	}
	if gs.damage >= maxDamage || !gs.player.MovedThisTick() || gs.player.GetSail() != sailing.SailFull || gs.world.GetPositionType(gs.player.GetPos()) != common.TerrainTypeShallowWater {
		return
	}
	gs.damage++
	if gs.damage == 1 || gs.damage%10 == 0 || gs.damage == 95 {
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("Shoals · Hull %d%%", maxDamage-gs.damage))})
		gs.travelRate = 1
		gs.tickProgress = 0
		gs.setNotice("Shoals damage the hull · Use half sail (2) in shallow water")
	}
}

func (gs *GameState) repairHull() {
	cost := gs.repairCost()
	if cost == 0 {
		return
	}
	if reason := gs.purchaseReason(cost); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.hold.Gold -= cost
	gs.damage = 0
	gs.record(logEntry{Event: "Hull repaired", Gold: -cost})
}

func (gs *GameState) repairRow() overlayRow {
	r := overlayRow{kind: rowCallout, icon: hammerIcon, text: gs.hullLabel(), subtext: "Full sail in shallow water damages the hull. Half sail (2) is safe.", accentColor: colorGood}
	if gs.damage > 0 {
		cost := gs.repairCost()
		reason := gs.purchaseReason(cost)
		r.accentColor = colorWarn
		r.subtext = "Restore hull to 100%. At zero, the ship sinks."
		r.buttons = []overlayAction{{label: fmt.Sprintf("Repair · %dg (R)", cost), style: btnPrimary, do: gs.repairHull, disabled: reason != "", disabledReason: reason}}
	}
	return r
}

func (gs *GameState) checkLoss() {
	if !gs.captainLost && gs.damage < maxDamage && gs.stores.Morale > 0 {
		return
	}
	gs.tickProgress = 0
	gs.travelRate = 1
	gs.notice = notice{}
	gs.scene = scene{}
	ViewType = world.ViewTypeLoss
}

// Losing a battle has its own scene. Every other loss uses the panel below.
func (gs *GameState) lossView() int {
	if gs.scene.Kind == defeatScene {
		return world.ViewTypeScene
	}
	return world.ViewTypeLoss
}

func lossKeyMap() KeyMap {
	return KeyMap{
		logItem(),
		{key: []string{"R"}, cat: KeyCatAction, label: "Load save", exec: (*GameState).reloadCareer},
		{key: []string{"H"}, cat: KeyCatAction, label: "Last harbour", exec: func(gs *GameState) { gs.returnToHarbour("H") }},
		{key: []string{"N"}, cat: KeyCatAction, label: "New voyage", exec: func(gs *GameState) {
			gs.replaceVoyage(initGameState(gs.logger))
			ViewType = world.ViewTypeMainMap
		}},
		careerItem(), quitItem(),
	}
}

func (gs *GameState) lossScreen() overlayScreen {
	cause, advice := "The crew abandoned ship", "Morale reached zero. Keep food and wages in reserve."
	if gs.captainLost {
		cause = "The captain died of an untreated wound"
		advice = "No fit first mate. Keep one above 30 health in Crew (K)."
	} else if gs.damage >= maxDamage {
		cause = "The ship broke up in the shoals"
		advice = "Hull integrity reached zero. Use half sail in shallows and repair at port."
		if gs.foundered {
			cause = "The ship foundered in a squall"
			advice = "Hull integrity reached zero. Use half sail in a squall and repair at port."
		}
	}
	var buttons []overlayAction
	styles := []buttonStyle{btnGhost, btnDefault, btnDefault, btnPrimary, btnInfo}
	for i, item := range lossKeyMap()[:len(styles)] {
		buttons = append(buttons, overlayAction{label: item.barLabel(), style: styles[i], do: func() { item.exec(gs) }})
	}
	return overlayScreen{icon: skullIcon, title: "Voyage lost", subtitle: "Captain " + gs.company.Captain, rows: []overlayRow{
		{kind: rowCallout, text: cause, subtext: advice, accentColor: colorDanger},
		{kind: rowKPI, kpis: []kpiCell{
			{label: "HULL", value: fmt.Sprintf("%d%%", maxDamage-gs.damage), color: colorText},
			{label: "MORALE", value: fmt.Sprint(gs.stores.Morale), color: colorText},
			{label: "WAGES OWED", value: fmt.Sprintf("%dg", gs.stores.Arrears), color: colorText},
		}},
		{kind: rowSection, text: gs.ambitionStatus()},
		{height: 50, text: "Review the captain's log or start again. Your last save is untouched."},
		{buttons: buttons},
	}}
}
