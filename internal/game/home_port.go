package game

import (
	"fmt"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/tavern"
)

const (
	homeCost             = 4
	storedCargo logEvent = "Stored"
	loadedCargo logEvent = "Loaded"
)

// Keep the original three pairs of keys. The remaining goods use two
// neighbouring strips on the keyboard, clear of the strongbox commands.
const storeKeys = "1237890Q"
const loadKeys = "456UIOPL"

// One shore warehouse holds a sloop load. It stays put across changes of command.
type homePort struct {
	Port   string
	Goods  economy.Manifest
	Stolen economy.Manifest `json:",omitzero"`
}

func (h homePort) total() int { return h.Goods.Total() }

func (gs *GameState) validHome() bool {
	h := gs.home
	if h.Port == "" {
		return h == (homePort{})
	}
	for _, n := range h.Goods {
		if n < 0 || n > sloopCapacity {
			return false
		}
	}
	return validStolen(h.Stolen, h.Goods) && h.total() <= sloopCapacity && gs.towns.GetByID(h.Port) != nil
}

func (gs *GameState) homeReason() string {
	if gs.home.total() > 0 {
		return "Empty the warehouse before moving home."
	}
	return gs.purchaseReason(homeCost)
}

func (h homePort) mark() tavern.Rumor {
	return tavern.Rumor{TownID: h.Port, Text: "Home port · Warehouse at the shipwright."}
}

func (gs *GameState) homeKey(key string) bool {
	h := &gs.home
	if gs.dockTown == nil || gs.dockPage != dockPageHome {
		return false
	}
	if key == "D" || key == "W" {
		gs.transferGold(key == "D")
		return true
	}
	if h.Port != gs.dockTown.GetID() {
		switch key {
		case "B":
			if gs.homeReason() == "" {
				if gs.markedLead == h.mark() {
					gs.markedLead = tavern.Rumor{}
				}
				h.Port = gs.dockTown.GetID()
				gs.hold.Gold -= homeCost
				gs.record(logEntry{Event: "Established home port", Gold: -homeCost})
			}
		case "P":
			if h.Port != "" && gs.markedLead.TownID != h.Port {
				gs.markedLead = h.mark()
			}
		default:
			return false
		}
		return true
	}
	for i, g := range economy.AllGoods {
		switch key {
		case string(storeKeys[i]):
			if h.total() >= sloopCapacity {
				return true
			}
			gs.dropLost()
			if n, hot := gs.hold.Cargo.Unload(g, 1); n == 1 {
				h.Goods[g]++
				gs.movedOut()
				h.Stolen[g] += hot
				gs.checkContrabandLot()
				gs.record(logEntry{Event: storedCargo, Good: g, Quantity: 1})
			}
		case string(loadKeys[i]):
			if h.Goods[g] == 0 {
				return true
			}
			gs.dropLost()
			// Your own goods come back first.
			if n, hot := gs.hold.Cargo.Load(g, 1, h.Stolen[g]+1-h.Goods[g]); n == 1 {
				h.Goods[g]--
				gs.tookAboard()
				h.Stolen[g] -= hot
				gs.record(logEntry{Event: loadedCargo, Good: g, Quantity: 1})
			}
		default:
			continue
		}
		return true
	}
	return false
}

func (gs *GameState) homeScreen() overlayScreen {
	h := gs.home
	screen := overlayScreen{title: "Strongbox & warehouse", subtitle: gs.dockTown.GetName(), rows: []overlayRow{gs.strongboxRow()}}
	if h.Port != gs.dockTown.GetID() {
		action := "Set home"
		if h.Port != "" {
			port := gs.towns.GetByID(h.Port)
			action = "Move home"
			screen.rows = append(screen.rows, overlayRow{kind: rowCallout, icon: anchorIcon, text: fmt.Sprintf("%s · %d/%d stored", port.GetName(), h.total(), sloopCapacity), subtext: bearingTo(gs.player.GetPos(), port), buttons: []overlayAction{{label: "Mark home (P)", disabled: gs.markedLead.TownID == h.Port, do: func() { gs.homeKey("P") }}}})
		}
		if h.Port != "" && gs.job.accepted && gs.markedLead.TownID == gs.job.destination && h.Port != gs.job.destination {
			screen.rows = append(screen.rows, overlayRow{text: "Marking home replaces your chart mark. You keep the letter. Press J at the quay to mark it again."})
		}
		reason := gs.homeReason()
		detail := reason
		if detail == "" {
			detail = "One warehouse per company. Move it only when empty."
		}
		screen.rows = append(screen.rows, overlayRow{kind: rowCallout, icon: shipIcon, text: "Open a warehouse here", subtext: fmt.Sprintf("Store up to %d goods from your hold. Return here to collect them.", sloopCapacity)},
			overlayRow{text: detail},
			overlayRow{buttons: []overlayAction{{label: fmt.Sprintf("%s %dg (B)", action, homeCost), style: btnPrimary, disabled: reason != "", disabledReason: reason, do: func() { gs.homeKey("B") }}}})
	} else {
		screen.rows = append(screen.rows, overlayRow{kind: rowCallout, icon: anchorIcon, text: fmt.Sprintf("Warehouse · %d/%d stored", h.total(), sloopCapacity), subtext: "Move one unit at a time. Goods stay here when you sail."})
		for i, g := range economy.AllGoods {
			aboard := gs.hold.Cargo.Amount(g)
			store, load := string(storeKeys[i]), string(loadKeys[i])
			if aboard > 0 && h.total() < sloopCapacity && gs.losesBuyer(g, 1) {
				screen.rows = append(screen.rows, overlayRow{text: "Storing " + g.String() + " ends the tavern offer. Loading it again won’t restore the offer."})
			}
			screen.rows = append(screen.rows, overlayRow{height: 44, kind: rowTableRow, icon: cargoIcon(g), cols: []tableCol{
				{x: 60, text: g.Label(), bold: true},
				{x: 200, text: aboardAndAshore(aboard, gs.hold.Cargo.Stolen(g), h.Goods[g], h.Stolen[g])},
				{x: 590, right: true, text: fmt.Sprintf("Fits %d", gs.hold.Cargo.Fits(g))},
			}, buttons: []overlayAction{
				{label: "Store (" + store + ")", minWidth: 112, disabled: aboard == 0 || h.total() == sloopCapacity, do: func() { gs.homeKey(store) }},
				{label: "Load (" + load + ")", minWidth: 112, disabled: h.Goods[g] == 0 || gs.hold.Cargo.Fits(g) == 0, do: func() { gs.homeKey(load) }},
			}})
		}
	}
	screen.rows = append(screen.rows, overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return screen
}

func aboardAndAshore(aboard, hot, ashore, hotAshore int) string {
	count := func(n, stolen int, where string) string {
		if stolen == 0 {
			return fmt.Sprintf("%d %s", n, where)
		}
		return fmt.Sprintf("%d %s, %d stolen", n, where, stolen)
	}
	return count(aboard, hot, "aboard") + " · " + count(ashore, hotAshore, "ashore")
}
