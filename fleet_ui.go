package main

import (
	"fmt"

	"pirate-wars/cmd/economy"
)

func (gs *GameState) fleetKey(key string) bool {
	switch key {
	case "B":
		gs.buySloop()
	case "D":
		gs.dispatch()
	case "C":
		gs.recallSloop()
	case "R":
		gs.collectSloop()
	case "Left", "Right":
		if n := len(gs.order.ports); n > 1 {
			step := 1
			if key == "Left" {
				step = -1
			}
			gs.order.index = (gs.order.index + step + n) % n
		}
	case "Up", "Down":
		step := 1
		if key == "Up" {
			step = -1
		}
		n := len(economy.AllGoods)
		gs.order.good = economy.AllGoods[(int(gs.order.good)+n+step)%n]
	default:
		return false
	}
	return true
}

func (gs *GameState) fleetScreen() overlayScreen {
	f := gs.fleet
	c := &gs.company
	rows := []overlayRow{{kind: rowSection, text: "INDEPENDENT COMMAND   ·   TRADING SLOOP"}}
	switch {
	case f.Destination != "":
		rows = append(rows, gs.sloopReport(true)...)
	case f.Port != "" && f.Port != gs.dockTown.GetID():
		rows = append(rows, overlayRow{kind: rowCallout, icon: anchorIcon, text: "Berthed at " + gs.towns.GetByID(f.Port).GetName(), subtext: "Visit that shipwright to dispatch your sloop."})
	default:
		if f.Port == "" {
			reason := gs.purchaseReason(sloopCost)
			detail := "Five cargo spaces · Crew and provisions cost 3g per trip."
			if reason != "" {
				detail = reason
			}
			rows = append(rows, overlayRow{kind: rowCallout, icon: shipIcon, text: "Buy a sloop", subtext: detail, buttons: []overlayAction{{label: fmt.Sprintf("Buy %dg (B)", sloopCost), style: btnSuccess, disabled: reason != "", disabledReason: reason, do: gs.buySloop}}})
		}
		hero := "No helmsman"
		if h := c.helmsman(); h != nil {
			hero = fmt.Sprintf("%s · Trust %+d · +%d%% watch speed", h.Name, h.trust(c.Command.ID), c.helmBonus(h))
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: hatIcon, text: hero, subtext: "Send a companion with +3 trust. The flagship loses its helmsman."})
		if len(gs.order.ports) > 0 {
			route := gs.order.ports[gs.order.index]
			dest := route.Port
			g, n := gs.order.good, gs.orderUnits()
			m := *dest.Market()
			quote := sloopSale(&m, gs.economyCfg, g, n)
			local := *gs.dockTown.Market()
			here := sloopSale(&local, gs.economyCfg, g, n)
			detail := fmt.Sprintf("Here %dg · There %dg less %dg · Difference %+dg", here, quote, passageCost, quote-passageCost-here)
			if n == 0 {
				detail = "No cargo of this kind aboard."
			}
			rows = append(rows, overlayRow{kind: rowCallout, icon: compassIcon, text: fmt.Sprintf("%s · %d tiles", dest.GetName(), route.Steps), subtext: "Price may change · Collect your officer there.", buttons: []overlayAction{{label: "Port (→)", disabled: len(gs.order.ports) < 2, do: func() { gs.fleetKey("Right") }}}},
				overlayRow{kind: rowCallout, icon: rumIcon + menuIcon(g), text: fmt.Sprintf("Load %d %s · %d aboard", n, g, gs.hold.Cargo.Amount(g)), subtext: detail, buttons: []overlayAction{{label: "Cargo (↓)", do: func() { gs.fleetKey("Down") }}}})
		}
		if f.Port != "" {
			reason := gs.dispatchReason()
			msg := reason
			if msg == "" {
				msg = "Crew and provisions included. The sloop stays at the destination."
			}
			rows = append(rows, overlayRow{text: msg}, overlayRow{buttons: []overlayAction{{label: fmt.Sprintf("Dispatch %dg (D)", passageCost), style: btnPrimary, disabled: reason != "", disabledReason: reason, do: gs.dispatch}}})
		}
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }}}})
	return overlayScreen{title: "Fleet", subtitle: gs.dockTown.GetName(), rows: rows}
}

func (gs *GameState) fleetOverview() overlayScreen {
	f := gs.fleet
	screen := overlayScreen{title: "Fleet", subtitle: "Trading sloop"}
	switch {
	case f.Destination != "":
		screen.rows = gs.sloopReport(false)
		if f.ReturnPort == "" {
			screen.rows = append(screen.rows, overlayRow{text: fmt.Sprintf("Recall at a shipwright (S, L) for %dg.", passageCost)})
		}
	case f.Port != "":
		port := gs.towns.GetByID(f.Port)
		screen.rows = []overlayRow{
			{kind: rowCallout, icon: anchorIcon, text: "Berthed at " + port.GetName(), subtext: bearingTo(gs.player.GetPos(), port)},
			{text: "Visit the shipwright there (S, L) to dispatch your sloop."},
		}
	default:
		screen.rows = []overlayRow{
			{kind: rowCallout, icon: shipIcon, text: fmt.Sprintf("Buy a sloop for %dg at a shipwright (S, L)", sloopCost), subtext: fmt.Sprintf("Carry up to %d goods · Crew and provisions cost %dg per trip.", sloopCapacity, passageCost)},
			{kind: rowCallout, icon: hatIcon, text: "Give the helm to a companion with +3 trust", subtext: "Relieve them of other posts and stow their spyglass first."},
		}
	}
	return screen
}

func (gs *GameState) sloopReport(atYard bool) []overlayRow {
	f := gs.fleet
	port := gs.towns.GetByID(f.target())
	status := gs.towns.GetByID(f.Port).GetName() + " → " + port.GetName()
	expenses := passageCost
	if f.ReturnPort != "" {
		status = "Recalled to " + port.GetName()
		expenses += passageCost
	}
	rows := []overlayRow{{kind: rowCallout, icon: hatIcon, text: "Captain " + gs.company.Away.Name, subtext: status}}
	if f.Delivered {
		rows = append(rows, overlayRow{kind: rowCallout, icon: purseIcon, text: fmt.Sprintf("Sold %d %s for %dg", f.Units, f.Good, f.Proceeds), subtext: fmt.Sprintf("Paid to purse · %dg expenses · %+dg before cargo cost", expenses, f.Proceeds-expenses)})
	} else {
		detail := "Sale at arrival prices"
		if f.ReturnPort != "" {
			detail = "Sale cancelled · Unload when the officer rejoins"
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: shipIcon, text: fmt.Sprintf("%d %s · %dg expenses", f.Units, f.Good, expenses), subtext: detail})
	}
	if f.waiting() && !atYard {
		rows = append(rows, overlayRow{kind: rowCallout, icon: anchorIcon, text: "Waiting at " + port.GetName(), subtext: bearingTo(gs.player.GetPos(), port) + " · Rejoin at the shipwright (S, L, R)."})
	} else if f.waiting() {
		reason := gs.rejoinReason()
		rows = append(rows, overlayRow{kind: rowCallout, icon: anchorIcon, text: "Waiting at " + port.GetName(), subtext: reason, buttons: []overlayAction{{label: "Rejoin (R)", style: btnSuccess, disabled: reason != "", disabledReason: reason, do: gs.collectSloop}}})
	} else {
		progress := fmt.Sprintf("%d tiles left · Gold ring on the chart", len(f.Route))
		if f.Blocked > 0 {
			progress = fmt.Sprintf("Waiting for traffic · %d tiles left", len(f.Route))
		}
		if len(f.Route) == 0 {
			progress = "Waiting for the port to reopen"
		}
		rows = append(rows, overlayRow{text: progress})
	}
	if atYard && f.ReturnPort == "" && (!f.Delivered || gs.dockTown != port) {
		reason := gs.purchaseReason(passageCost)
		detail := "Cancel the sale and bring the cargo back here."
		if f.Delivered {
			detail = "Return empty. Keep the sale proceeds."
		}
		if reason != "" {
			detail = reason
		}
		rows = append(rows, overlayRow{kind: rowCallout, icon: compassIcon, text: "Recall to " + gs.dockTown.GetName(), subtext: detail, buttons: []overlayAction{{label: fmt.Sprintf("Recall %dg (C)", passageCost), disabled: reason != "", disabledReason: reason, do: gs.recallSloop}}})
	}
	return rows
}
