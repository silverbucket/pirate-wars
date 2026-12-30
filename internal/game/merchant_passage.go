package game

import (
	"fmt"
	"strings"

	"pirate-wars/internal/economy"
)

type merchantPassage struct {
	id, name string
	obstacle string
}

// Traffic stands still on the merchant page. Check on entry and when signing
// changes the mark, keeping route searches out of the draw loop.
func (gs *GameState) checkMerchantPassage() {
	gs.merchantPassage = merchantPassage{}
	port := gs.markedPort()
	if gs.dockTown == nil || port == nil || port.GetID() == gs.dockTown.GetID() {
		return
	}
	p := merchantPassage{id: port.GetID(), name: port.GetName()}
	switch {
	case gs.portClosed(port):
		p.obstacle = p.name + " is closed to you."
	case len(gs.plannedRoute(p.id)) == 0:
		p.obstacle = "The way to " + p.name + " is blocked."
	}
	if p.obstacle != "" {
		if alt := gs.diversionPort(p.id); alt != nil {
			p.obstacle += " Try " + alt.GetName() + " instead."
		}
	}
	gs.merchantPassage = p
}

func (gs *GameState) merchantPassageRow(summary string, buyStyle buttonStyle) overlayRow {
	row := overlayRow{text: summary, dim: true, height: 38}
	p := gs.merchantPassage
	if p.id == "" {
		return row
	}
	good := economy.AllGoods[gs.merchantSel]
	n, cost, _ := gs.previewBuyTrade(gs.dockTown.Market(), good)
	if n == 0 && gs.siegeDelivery(gs.dockTown.Market(), good) {
		return row
	}
	switch {
	case p.obstacle != "":
		row.text = p.obstacle + " Press B to buy without sailing."
		row.buttons = []overlayAction{{label: "Options (N)", style: btnInfo, do: gs.buyAndSail}}
	case gs.company.helmsman() == nil || !gs.canPlotPort():
		row.text = "Press B to buy. Steer to " + p.name + " by hand, or train a navigator."
	case n > 0:
		row.text = fmt.Sprintf("Buy %d %s for %dg and sail to %s. Press B to buy without sailing.", n, strings.ToLower(good.Label()), cost, p.name)
		row.buttons = []overlayAction{{label: "Buy and sail (N)", style: buyStyle, do: gs.buyAndSail}}
	}
	return row
}

func (gs *GameState) buyAndSail() {
	seen := gs.merchantPassage
	if gs.dockPage != dockPageMerchant || gs.dockTown == nil || seen.id == "" {
		return
	}
	gs.checkMerchantPassage()
	p := gs.merchantPassage
	if p.id != seen.id {
		return
	}
	if p.obstacle != "" {
		gs.offerDiversion(p.id)
		return
	}
	// Never turn an Options click into a purchase if the passage cleared.
	if seen.obstacle != "" || gs.company.helmsman() == nil || !gs.canPlotPort() {
		return
	}
	good := economy.AllGoods[gs.merchantSel]
	if n, _, _ := gs.previewBuyTrade(gs.dockTown.Market(), good); n == 0 || gs.askBeforeLeavingKit(gs.buyAndSail) {
		return
	}
	before := gs.hold.Cargo.Amount(good)
	gs.buyGoodAtDock(good)
	if gs.hold.Cargo.Amount(good) > before {
		gs.closeDock()
		gs.paused = false
		gs.sailTo(p.id)
	}
}
