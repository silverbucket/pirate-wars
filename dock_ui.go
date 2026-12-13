package main

import (
	"fmt"
	"image/color"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/dock"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/hail"
	"pirate-wars/cmd/tavern"
	"pirate-wars/cmd/town"
	"pirate-wars/cmd/world"
)

type dockPage int

const (
	dockPageMenu dockPage = iota
	dockPageMerchant
	dockPageTavern
	dockPageShipwright
)

// goodDotColor gives each trade commodity an instant visual cue in the market table.
func goodDotColor(g economy.Good) color.Color {
	switch g {
	case economy.GoodRum:
		return color.RGBA{R: 235, G: 168, B: 74, A: 255}
	case economy.GoodPowder:
		return color.RGBA{R: 224, G: 108, B: 104, A: 255}
	case economy.GoodCloth:
		return color.RGBA{R: 112, G: 186, B: 232, A: 255}
	default:
		return colorBrass
	}
}

// dockOverlayScreen routes to the current page of the dock.
func (gs *GameState) dockOverlayScreen() overlayScreen {
	if gs.dockTown == nil {
		return overlayScreen{
			title: "Dock",
			rows: []overlayRow{
				{text: "No town nearby.", dim: true},
				{buttons: []overlayAction{{label: barLabelFor(dockKeyMap(), "Leave dock"), style: btnGhost, do: gs.closeDock}}},
			},
		}
	}
	switch gs.dockPage {
	case dockPageMerchant:
		return gs.dockMerchantScreen(gs.dockTown)
	case dockPageTavern:
		return gs.dockTavernScreen()
	case dockPageShipwright:
		return gs.dockShipwrightScreen()
	default:
		return gs.dockMenuScreen()
	}
}

// dockHeaderBadge returns a compact live purse + hold badge for dock modals.
func (gs *GameState) dockHeaderBadge() string {
	return fmt.Sprintf("Gold %dg  ·  Hold %d/%d", gs.hold.Gold, gs.hold.Cargo.Total(), gs.hold.Cargo.Capacity())
}

// dockMenuScreen is the dock landing page.
func (gs *GameState) dockMenuScreen() overlayScreen {
	km := dockKeyMap()
	rows := gs.courierRows()
	rows = append(rows,
		overlayRow{kind: rowSection, text: "PORT SERVICES"},
		overlayRow{
			kind:        rowCallout,
			text:        "Merchant Exchange",
			subtext:     "Buy and sell rum, powder, and cloth at local port rates",
			accentColor: colorGood,
			buttons: []overlayAction{{
				label: barLabelFor(km, "Merchant"),
				style: btnPrimary,
				do:    func() { gs.openDockPage(dockPageMerchant) },
			}},
		},
		overlayRow{
			kind:        rowCallout,
			text:        "Harbour Tavern",
			subtext:     "Hear trader rumours and chart profitable shortage leads",
			accentColor: colorBrass,
			buttons: []overlayAction{{
				label: barLabelFor(km, "Tavern"),
				style: btnDefault,
				do:    gs.openTavern,
			}},
		},
		overlayRow{
			kind:        rowCallout,
			text:        "Shipwright Yard",
			subtext:     "Fit vessel upgrades and rigging improvements",
			accentColor: colorHeadingNeedle,
			buttons: []overlayAction{{
				label: barLabelFor(km, "Shipwright"),
				style: btnDefault,
				do:    func() { gs.openDockPage(dockPageShipwright) },
			}},
		},
		overlayRow{kind: rowSpacer},
		overlayRow{buttons: []overlayAction{{
			label: barLabelFor(km, "Leave dock"),
			style: btnGhost,
			do:    gs.closeDock,
		}}},
	)
	return overlayScreen{
		title:    gs.dockTown.GetName(),
		subtitle: "Harbour Dock",
		badge:    gs.dockHeaderBadge(),
		rows:     rows,
	}
}

// dockMerchantScreen lists the town market with a buy and sell button per good.
// Row 0 is the table header; rows 1..3 are the commodities with Buy at buttons[0]
// and Sell at buttons[1].
func (gs *GameState) dockMerchantScreen(t *town.Town) overlayScreen {
	market := t.Market()
	rows := []overlayRow{
		{
			kind: rowTableHeader,
			cols: []tableCol{
				{x: 28, text: "COMMODITY"},
				{x: 192, text: "IN HOLD", right: true},
				{x: 282, text: "PORT STOCK", right: true},
				{x: 368, text: "BUY", right: true},
				{x: 444, text: "SELL", right: true},
			},
		},
	}
	for i, g := range economy.AllGoods {
		good := g
		inHold := gs.hold.Cargo.Amount(good)
		stock := market.Stock(good)
		buyPrice := market.BuyPrice(good)
		sellPrice := market.SellPrice(good, gs.economyCfg)

		canBuy := stock > 0 && gs.hold.Gold >= buyPrice && gs.hold.Cargo.FreeSpace() > 0
		canSell := inHold > 0

		buyReason := ""
		switch {
		case stock <= 0:
			buyReason = fmt.Sprintf("Port has no %s in stock.", good.Label())
		case gs.hold.Cargo.FreeSpace() <= 0:
			buyReason = "Cargo hold is full."
		case gs.hold.Gold < buyPrice:
			buyReason = fmt.Sprintf("Need %d gold to buy %s.", buyPrice, good.Label())
		}

		holdText := "—"
		holdColor := color.Color(colorTextDim)
		if inHold > 0 {
			holdText = fmt.Sprintf("%d", inHold)
			holdColor = colorHeading
		}

		stockColor := color.Color(colorText)
		if stock <= 4 {
			stockColor = colorWarn
		} else if stock >= 15 {
			stockColor = colorGood
		}

		rows = append(rows, overlayRow{
			kind:     rowTableRow,
			striped:  i%2 == 1,
			dotColor: goodDotColor(good),
			text: fmt.Sprintf("%-10s stock %3d  buy %4d  sell %4d",
				good.Label(), stock, buyPrice, sellPrice),
			cols: []tableCol{
				{x: 28, text: good.Label(), color: colorText, bold: true},
				{x: 192, text: holdText, color: holdColor, right: true, mono: true, bold: inHold > 0},
				{x: 282, text: fmt.Sprintf("%d", stock), color: stockColor, right: true, mono: true},
				{x: 368, text: fmt.Sprintf("%dg", buyPrice), color: colorHeading, right: true, mono: true, bold: true},
				{x: 444, text: fmt.Sprintf("%dg", sellPrice), color: colorGood, right: true, mono: true},
			},
			buttons: []overlayAction{
				{
					label:          "Buy",
					disabled:       !canBuy,
					disabledReason: buyReason,
					style:          btnSuccess,
					do: func() {
						before := gs.hold.Gold
						if n := economy.BuyFromTown(market, &gs.hold.Cargo, &gs.hold.Gold, gs.economyCfg, good, 1); n > 0 {
							gs.record(logEntry{Event: boughtCargo, Good: good, Quantity: n, Gold: gs.hold.Gold - before})
						}
					},
				},
				{
					label:          "Sell",
					disabled:       !canSell,
					disabledReason: fmt.Sprintf("No %s in your cargo hold to sell.", good.Label()),
					style:          btnPrimary,
					do: func() {
						before := gs.hold.Gold
						if n := economy.SellToTown(market, &gs.hold.Cargo, &gs.hold.Gold, gs.economyCfg, good, 1); n > 0 {
							gs.record(logEntry{Event: soldCargo, Good: good, Quantity: n, Gold: gs.hold.Gold - before})
						}
					},
				},
			},
		})
	}
	rows = append(rows,
		overlayRow{text: "Click Buy or Sell to trade 1 unit · Local prices shift with port stock.", dim: true, height: 18},
		overlayRow{buttons: []overlayAction{{
			label: "Back",
			style: btnGhost,
			do:    func() { gs.openDockPage(dockPageMenu) },
		}}},
	)
	return overlayScreen{
		title:    fmt.Sprintf("Merchant — %s", t.GetName()),
		subtitle: "Trade Goods",
		badge:    gs.dockHeaderBadge(),
		rows:     rows,
	}
}

// dockTavernScreen shows the rumour picked up on entering the tavern.
func (gs *GameState) dockTavernScreen() overlayScreen {
	rumor := gs.tavernRumor.Text
	if rumor == "" {
		rumor = "The tavern has no fresh leads today."
	}
	rows := []overlayRow{
		{kind: rowSection, text: "OVERHEARD AT THE BAR"},
	}
	wrapped := wrapText(rumor, 64)
	if len(wrapped) == 1 {
		rows = append(rows, overlayRow{
			kind:        rowCallout,
			text:        fmt.Sprintf("%q", wrapped[0]),
			italic:      true,
			accentColor: colorBrass,
		})
	} else {
		rows = append(rows, overlayRow{
			kind:        rowCallout,
			text:        wrapped[0],
			subtext:     wrapped[1],
			italic:      true,
			accentColor: colorBrass,
		})
		for _, extra := range wrapped[2:] {
			rows = append(rows, overlayRow{text: extra, italic: true})
		}
	}

	var actions []overlayAction
	if gs.tavernRumor.TownID != "" {
		if gs.tavernRumor == gs.markedLead {
			rows = append(rows, overlayRow{
				kind:        rowCallout,
				text:        "Marked on your chart",
				subtext:     "Leave port and press M to view the bearing and route.",
				badge:       "CHARTED",
				badgeColor:  colorGood,
				badgeBg:     colorGoodBg,
				badgeEdge:   colorGoodEdge,
				accentColor: colorGood,
			})
		} else {
			actions = append(actions, overlayAction{
				label: barLabelFor(dockKeyMap(), "Mark on chart"),
				style: btnPrimary,
				do:    gs.markRumor,
			})
		}
	}
	actions = append(actions, overlayAction{
		label: "Back",
		style: btnGhost,
		do:    func() { gs.openDockPage(dockPageMenu) },
	})
	rows = append(rows,
		overlayRow{kind: rowSpacer},
		overlayRow{buttons: actions},
	)
	return overlayScreen{
		title:    fmt.Sprintf("Tavern — %s", gs.dockTown.GetName()),
		subtitle: "Rumours & Leads",
		badge:    gs.dockHeaderBadge(),
		rows:     rows,
	}
}

// dockShipwrightScreen offers the one-time hull speed refit.
func (gs *GameState) dockShipwrightScreen() overlayScreen {
	cost := gs.economyCfg.SailUpgradeCost
	bonus := gs.economyCfg.SailUpgradeHullBonus

	rows := []overlayRow{
		{kind: rowSection, text: "AVAILABLE REFITS"},
	}

	var actions []overlayAction
	switch {
	case gs.hold.FineSailsPurchased:
		rows = append(rows, overlayRow{
			kind:        rowCallout,
			text:        "Fine Sails",
			subtext:     fmt.Sprintf("+%.2f base hull speed permanently fitted to your galleon.", bonus),
			badge:       "FITTED",
			badgeColor:  colorGood,
			badgeBg:     colorGoodBg,
			badgeEdge:   colorGoodEdge,
			accentColor: colorGood,
		})
	case gs.hold.Gold < cost:
		rows = append(rows, overlayRow{
			kind:        rowCallout,
			text:        fmt.Sprintf("Fine Sails  (+%.2f hull speed)", bonus),
			subtext:     fmt.Sprintf("One-time rigging upgrade. You need %d more gold to afford this refit.", cost-gs.hold.Gold),
			badge:       fmt.Sprintf("%dg", cost),
			badgeColor:  colorDanger,
			badgeBg:     colorDangerBg,
			badgeEdge:   colorDangerEdge,
			accentColor: colorWarn,
		})
	default:
		rows = append(rows, overlayRow{
			kind:        rowCallout,
			text:        fmt.Sprintf("Fine Sails  (+%.2f hull speed)", bonus),
			subtext:     "Tighter linen canvas that catches lighter airs. One-time vessel refit.",
			badge:       fmt.Sprintf("%dg", cost),
			badgeColor:  colorGood,
			badgeBg:     colorGoodBg,
			badgeEdge:   colorGoodEdge,
			accentColor: colorHeadingNeedle,
		})
		actions = append(actions, overlayAction{
			label: "Buy fine sails",
			style: btnSuccess,
			do:    gs.buyFineSails,
		})
	}
	actions = append(actions, overlayAction{
		label: "Back",
		style: btnGhost,
		do:    func() { gs.openDockPage(dockPageMenu) },
	})
	rows = append(rows,
		overlayRow{kind: rowSpacer},
		overlayRow{buttons: actions},
	)
	return overlayScreen{
		title:    fmt.Sprintf("Shipwright — %s", gs.dockTown.GetName()),
		subtitle: "Vessel Upgrades",
		badge:    gs.dockHeaderBadge(),
		rows:     rows,
	}
}

// buyFineSails applies the shipwright refit if it is affordable and unfitted.
func (gs *GameState) buyFineSails() {
	if gs.hold.FineSailsPurchased || gs.hold.Gold < gs.economyCfg.SailUpgradeCost {
		return
	}
	gs.hold.Gold -= gs.economyCfg.SailUpgradeCost
	gs.hold.FineSailsPurchased = true
	gs.record(logEntry{Event: fittedSails, Gold: -gs.economyCfg.SailUpgradeCost})
	gs.sailingCfg.HullSpeed += gs.economyCfg.SailUpgradeHullBonus
}

// openDockPage switches which dock page is showing.
func (gs *GameState) openDockPage(p dockPage) {
	gs.dockPage = p
}

// openTavern picks a fresh rumour and shows the tavern page.
func (gs *GameState) openTavern() {
	gs.tavernRumor = tavern.PickRumor(gs.economyCfg, gs.npcs, gs.towns, int(gs.clock.CurrentTick()))
	gs.dockPage = dockPageTavern
}

// adjacentDockTown returns the dockable town next to the player, tolerating a
// partially built game state (no player or world yet).
func (gs *GameState) adjacentDockTown() *town.Town {
	if gs == nil || gs.player == nil {
		return nil
	}
	if gs.forceDockable {
		return &town.Town{}
	}
	if gs.world == nil {
		return nil
	}
	return dock.AdjacentTown(gs.player.GetPos(), gs.world, gs.towns)
}

// enterDock opens the dock overlay for a town.
func (gs *GameState) enterDock(t *town.Town) {
	gs.dockTown = t
	gs.updateCourier()
	gs.dockPage = dockPageMenu
	ViewType = world.ViewTypeDock
}

// tryOpenDock docks at the adjacent town, reporting whether it found one.
func (gs *GameState) tryOpenDock() bool {
	if ViewType != world.ViewTypeMainMap {
		return false
	}
	t := gs.adjacentDockTown()
	if t == nil {
		return false
	}
	gs.openDock(t)
	return true
}

// openDockIfAdjacent docks from an explicit position and world, for tests and for
// callers that are not the player's own state.
func openDockIfAdjacent(gs *GameState, pos common.Coordinates, bw interface {
	IsPassableByBoat(common.Coordinates) bool
}, towns *town.Towns) bool {
	if ViewType != world.ViewTypeMainMap {
		return false
	}
	t := dock.AdjacentTown(pos, bw, towns)
	if t == nil {
		return false
	}
	gs.enterDock(t)
	return true
}

// openDock enters the dock for an already-resolved town.
func (gs *GameState) openDock(t *town.Town) {
	gs.enterDock(t)
}

// closeDock leaves the dock and clears its per-visit state.
func (gs *GameState) closeDock() {
	gs.dockTown = nil
	gs.dockPage = dockPageMenu
	gs.tavernRumor = tavern.Rumor{}
	ViewType = world.ViewTypeMainMap
}

// openHail shows a hail payload over the map.
func (gs *GameState) openHail(payload hail.Payload) {
	gs.hailData = payload
	ViewType = world.ViewTypeHail
}

// closeHail dismisses the hail and returns to sailing.
func (gs *GameState) closeHail() {
	gs.hailData = hail.Payload{}
	ViewType = world.ViewTypeMainMap
}
