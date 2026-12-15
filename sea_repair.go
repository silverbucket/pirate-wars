package main

import "fmt"

const (
	kitPrice = 2
	maxKits  = 3
)

type repairOrder uint8

const (
	repairDrag repairOrder = iota
	repairHeavy
	repairHold
)

func (order repairOrder) threshold() int {
	switch order {
	case repairDrag:
		return 90
	case repairHeavy:
		return 75
	default:
		return 0
	}
}

func (o *officer) patchSize() int {
	n := 10
	if o.XP > 0 {
		n += 5
	}
	// Seamanship and Knowledge also help with hull work.
	if o.Profile.bonus(sailingSkill) > 0 {
		n += 5
	}
	return n
}

func (gs *GameState) kitReason() string {
	if gs.stores.Kits >= maxKits {
		return "Repair locker full"
	}
	return gs.purchaseReason(kitPrice)
}

func (gs *GameState) buyKit() {
	if reason := gs.kitReason(); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.stores.Kits++
	gs.hold.Gold -= kitPrice
	gs.record(logEntry{Event: "Repair kit", Gold: -kitPrice})
}

func (gs *GameState) kitRow() overlayRow {
	reason := gs.kitReason()
	return overlayRow{kind: rowCallout, icon: hammerIcon,
		text:    fmt.Sprintf("Repair kits · %d / %d", gs.stores.Kits, maxKits),
		subtext: "A boatswain uses one kit per repair at sea.",
		buttons: []overlayAction{{label: fmt.Sprintf("Buy kit · %dg (K)", kitPrice), style: btnInfo, do: gs.buyKit, disabled: reason != "", disabledReason: reason}}}
}

func (gs *GameState) cycleRepairOrder() {
	if gs.companyPage == shipPage && !gs.sheetOpen {
		gs.stores.Repairs = (gs.stores.Repairs + 1) % (repairHold + 1)
	}
}

func (gs *GameState) seaRepairRow() overlayRow {
	u := gs.stores
	order := "Automatic repairs off"
	if threshold := u.Repairs.threshold(); threshold > 0 {
		order = fmt.Sprintf("Repair at %d%% hull or less", threshold)
	}
	detail := "Assign a boatswain (A, T) and buy kits at the shipwright."
	if hero := gs.company.specialist(boatswain); hero != nil {
		detail = fmt.Sprintf("%s · Up to +%d hull at midnight", hero.Name, hero.patchSize())
		if u.Kits == 0 {
			detail = "Out of kits · Buy at the shipwright (K)"
		}
	}
	if u.Repairs == repairHold {
		detail = "No kits will be used at midnight."
	}
	next := (u.Repairs + 1) % (repairHold + 1)
	label := "Turn repairs off (O)"
	if next.threshold() > 0 {
		label = fmt.Sprintf("Repair at %d%% (O)", next.threshold())
	}
	return overlayRow{kind: rowCallout, icon: hammerIcon, text: fmt.Sprintf("Kits %d/%d · %s", u.Kits, maxKits, order), subtext: detail,
		buttons: []overlayAction{{label: label, style: btnInfo, do: gs.cycleRepairOrder}}}
}

// Repairs use prepaid stores only. Midnight upkeep runs after hull loss
// has been checked and never while the dock menu is open.
func (gs *GameState) repairAtSea() {
	u := &gs.stores
	if u.Morale == 0 || u.Kits == 0 || gs.damage >= maxDamage || maxDamage-gs.damage > u.Repairs.threshold() {
		return
	}
	hero := gs.company.specialist(boatswain)
	if hero == nil {
		return
	}
	restored := min(hero.patchSize(), gs.damage)
	gs.damage -= restored
	u.Kits--
	report := fmt.Sprintf("%s restored %d hull · Kits left %d", hero.Name, restored, u.Kits)
	gs.record(logEntry{Event: logEvent(report)})
}
