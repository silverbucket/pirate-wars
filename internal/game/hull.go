package game

import (
	"fmt"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

const maxDamage = 100

func (gs *GameState) repairCost() int {
	cost := (gs.flagship.Repairs() + 9) / 10
	if cost > 1 && gs.company.holder(bosun) != nil {
		cost--
	}
	return cost
}

func (gs *GameState) hullLabel() string {
	if gs.flagship.Slowed() == 0 {
		return fmt.Sprintf("Hull %d%% · No drag", gs.flagship.H)
	}
	return fmt.Sprintf("Hull %d%% · Speed -%d%%", gs.flagship.H, gs.flagship.Slowed())
}

// shoalAt is shallow water that would wear this hull at full sail.
func (gs *GameState) shoalAt(at common.Coordinates) bool {
	return gs.world.GetPositionType(at) == common.TerrainTypeShallowWater && (gs.flagship.Fittings.Special != ship.CopperSheathing || gs.brigInShoals(at))
}

// Only actual movement at full sail across a shallow cell wears the hull.
func (gs *GameState) checkHull() {
	if gs.inScene() { // The battle ended this tick, so the ship is stopped.
		return
	}
	if gs.flagship.H <= 0 || !gs.player.MovedThisTick() || gs.player.GetSail() != sailing.SailFull || !gs.shoalAt(gs.player.GetPos()) {
		return
	}
	gs.flagship.H--
	if gs.flagship.H == 99 || gs.flagship.H%10 == 0 || gs.flagship.H == 5 {
		gs.record(logEntry{Event: logEvent(fmt.Sprintf("Shoals · Hull %d%%", gs.flagship.H))})
		gs.interrupt(Stop{Reason: stopDanger, Text: "Shoals damage the hull · Use half sail (2) in shallow water"})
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
	gs.flagship.H, gs.flagship.S, gs.flagship.G = 100, 100, 100
	gs.record(logEntry{Event: "Ship repaired", Gold: -cost})
}

func (gs *GameState) repairRow() overlayRow {
	r := overlayRow{kind: rowCallout, icon: hammerIcon, text: gs.hullLabel(), subtext: "Full sail in shallow water damages the hull. Half sail (2) is safe.", accentColor: colorGood}
	if gs.flagship.Fittings.Special == ship.CopperSheathing {
		r.subtext = "Copper sheathing keeps the shoals from wearing it at sea."
	}
	if gs.needsChannel() {
		r.subtext = "Stay in open water. You need a deepwater quay to dock."
	} else if gs.flagship.Hull == ship.Brig {
		r.subtext = "The crew takes in sail to cross shallows at half speed."
	}
	if gs.flagship.Repairs() > 0 {
		cost := gs.repairCost()
		reason := gs.purchaseReason(cost)
		r.accentColor = colorWarn
		r.subtext = "Restore hull to 100%. At zero, the ship sinks."
		if gs.flagship.S < 100 || gs.flagship.G < 100 {
			r.subtext = fmt.Sprintf("Sails %d%% · Guns %d%% · Mends all three.", gs.flagship.S, gs.flagship.G)
		}
		r.buttons = []overlayAction{{label: fmt.Sprintf("Repair · %dg (R)", cost), style: btnPrimary, do: gs.repairHull, disabled: reason != "", disabledReason: reason}}
	}
	return r
}

func (gs *GameState) checkLoss() {
	if !gs.captainLost && gs.flagship.H > 0 && gs.stores.Morale > 0 {
		return
	}
	gs.interrupt(Stop{Level: stopScreen, Reason: stopLoss})
	if !gs.captainLost && gs.flagship.H > 0 {
		gs.beginBrawl() // the crew has to take the ship from you
		return
	}
	gs.loss = lossPlan{cause: "Wrecked on the shoals", months: 6, wreck: true}
	if gs.foundered {
		gs.loss = lossPlan{cause: "Sunk in a squall", months: 8, wreck: true}
	}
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
		{key: []string{"H"}, cat: KeyCatAction, label: "Last harbour", exec: func(gs *GameState) { gs.returnToHarbour() }},
		{key: []string{"N"}, cat: KeyCatAction, label: "New voyage", exec: func(gs *GameState) {
			gs.replaceVoyage(initGameState(gs.logger, gs.settings.Met...))
			gs.careerBegun()
			ViewType = world.ViewTypeMainMap
		}},
		careerItem(), quitItem(),
		{key: []string{"Enter"}, exec: func(gs *GameState) { gs.acceptRescue(false) }},
		{key: []string{"B"}, exec: func(gs *GameState) { gs.acceptRescue(true) }},
		{key: []string{"F"}, exec: (*GameState).toggleFine},
	}
}

func (gs *GameState) lossScreen() overlayScreen {
	cause, advice := "Your crew abandoned ship", "Morale reached zero. Keep food and wages in reserve."
	if gs.captainLost {
		cause = "You died of an untreated wound"
		advice = "No fit first mate. Keep one above 30 health in Crew (K)."
	} else if gs.flagship.H <= 0 {
		cause = "The ship broke up in the shoals"
		advice = "Hull integrity reached zero. Use half sail in shallows and repair at port."
		if gs.foundered {
			cause = "The ship foundered in a squall"
			advice = "Hull integrity reached zero. Use half sail in a squall and repair at port."
		}
	}
	if !gs.captainLost && gs.loss.months > 0 {
		return gs.rescueScreen()
	}
	return overlayScreen{icon: skullIcon, title: "Voyage lost", subtitle: "You · Captain " + gs.company.Captain, rows: []overlayRow{
		{kind: rowCallout, icon: gs.captainFace(), text: cause, subtext: advice},
		{kind: rowKPI, kpis: []kpiCell{
			{label: "HULL", value: fmt.Sprintf("%d%%", gs.flagship.H), color: colorText},
			{label: "MORALE", value: fmt.Sprint(gs.stores.Morale), color: colorText},
			{label: "WAGES OWED", value: fmt.Sprintf("%dg", gs.stores.Arrears), color: colorText},
		}},
		{kind: rowSection, text: gs.ambitionStatus()},
		{height: 50, text: "Review the captain's log or start again. Your last save is untouched."},
		{buttons: gs.lossActions()},
	}}
}

func (gs *GameState) lossActions() []overlayAction {
	var buttons []overlayAction
	styles := []buttonStyle{btnGhost, btnDefault, btnDefault, btnGhost, btnInfo}
	for i, item := range lossKeyMap()[:len(styles)] {
		buttons = append(buttons, overlayAction{label: item.barLabel(), style: styles[i], do: func() { item.exec(gs) }})
	}
	return buttons
}
