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
	dockPageCrew
	dockPageStores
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

// tradeBatchSize returns how many units a single Merchant Buy/Sell action attempts.
// Zero defaults to 1; -1 represents Max (fill hold / sell entire stack).
func (gs *GameState) tradeBatchSize() int {
	if gs.merchantQty == 0 {
		return 1
	}
	return gs.merchantQty
}

func (gs *GameState) buyUnitsFor(market *economy.TownMarket, good economy.Good) int {
	qty := gs.tradeBatchSize()
	if qty < 0 {
		qty = gs.hold.Cargo.FreeSpace()
	}
	if qty <= 0 {
		return 0
	}
	if stock := market.Stock(good); qty > stock {
		qty = stock
	}
	return qty
}

func (gs *GameState) sellUnitsFor(good economy.Good) int {
	have := gs.hold.Cargo.Amount(good)
	qty := gs.tradeBatchSize()
	if qty < 0 || qty > have {
		return have
	}
	return qty
}

// previewBuyTrade simulates a per-unit repriced batch purchase without mutating
// the live market, returning the exact executable unit count, total gold cost,
// and an explanatory disabled reason when 0 units can be purchased.
func (gs *GameState) previewBuyTrade(market *economy.TownMarket, good economy.Good) (units, totalGold int, reason string) {
	if market == nil {
		return 0, 0, "No merchant available."
	}
	stock := market.Stock(good)
	free := gs.hold.Cargo.FreeSpace()
	unitPrice := market.BuyPrice(good)
	switch {
	case stock <= 0:
		return 0, 0, fmt.Sprintf("Port has no %s in stock.", good.Label())
	case free <= 0:
		return 0, 0, "Cargo hold is full."
	case gs.hold.Gold < unitPrice:
		return 0, 0, fmt.Sprintf("Need %d gold to buy %s.", unitPrice, good.Label())
	}
	want := gs.buyUnitsFor(market, good)
	if want <= 0 {
		return 0, 0, ""
	}
	// Simulate on value copies so live market and cargo remain untouched.
	simMarket := *market
	simCargo := gs.hold.Cargo
	simGold := gs.hold.Gold
	n := economy.BuyFromTown(&simMarket, &simCargo, &simGold, gs.economyCfg, good, want)
	return n, gs.hold.Gold - simGold, ""
}

// previewSellTrade simulates a per-unit repriced batch sale without mutating
// the live market, returning exact executable unit count, total proceeds, and reason.
func (gs *GameState) previewSellTrade(market *economy.TownMarket, good economy.Good) (units, totalGold int, reason string) {
	if market == nil {
		return 0, 0, "No merchant available."
	}
	have := gs.hold.Cargo.Amount(good)
	if have <= 0 {
		return 0, 0, fmt.Sprintf("No %s in your cargo hold to sell.", good.Label())
	}
	want := gs.sellUnitsFor(good)
	if want <= 0 {
		return 0, 0, ""
	}
	simMarket := *market
	simCargo := gs.hold.Cargo
	simGold := gs.hold.Gold
	n := economy.SellToTown(&simMarket, &simCargo, &simGold, gs.economyCfg, good, want)
	return n, simGold - gs.hold.Gold, ""
}

func (gs *GameState) buyGoodAtDock(good economy.Good) {
	if gs.dockTown == nil {
		return
	}
	market := gs.dockTown.Market()
	n, _, reason := gs.previewBuyTrade(market, good)
	if n <= 0 {
		if reason != "" {
			gs.setNotice(reason)
		}
		return
	}
	before := gs.hold.Gold
	if bought := economy.BuyFromTown(market, &gs.hold.Cargo, &gs.hold.Gold, gs.economyCfg, good, n); bought > 0 {
		gs.record(logEntry{Event: boughtCargo, Good: good, Quantity: bought, Gold: gs.hold.Gold - before})
	}
}

func (gs *GameState) sellGoodAtDock(good economy.Good) {
	if gs.dockTown == nil {
		return
	}
	market := gs.dockTown.Market()
	n, _, reason := gs.previewSellTrade(market, good)
	if n <= 0 {
		if reason != "" {
			gs.setNotice(reason)
		}
		return
	}
	before := gs.hold.Gold
	if sold := economy.SellToTown(market, &gs.hold.Cargo, &gs.hold.Gold, gs.economyCfg, good, n); sold > 0 {
		gs.record(logEntry{Event: soldCargo, Good: good, Quantity: sold, Gold: gs.hold.Gold - before})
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
	case dockPageStores:
		return gs.storesScreen()
	case dockPageCrew:
		return gs.crewScreen()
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

// dockMenuScreen is the dock landing page.
func (gs *GameState) dockMenuScreen() overlayScreen {
	km := dockKeyMap()
	openCrew := func() { gs.openDockPage(dockPageCrew) }
	openMerchant := func() { gs.openDockPage(dockPageMerchant) }
	openShipwright := func() { gs.openDockPage(dockPageShipwright) }

	rows := gs.courierRows()
	rows = append(rows,
		overlayRow{kind: rowSection, text: "PORT SERVICES"},
		overlayRow{kind: rowCallout, text: fmt.Sprintf("First officer %s · %s", gs.company.Officer.Name, gs.company.Duty), subtext: fmt.Sprintf("%d hands aboard · Review duties and letter offers", gs.company.Hands), accentColor: colorHeadingNeedle, cardAction: openCrew, buttons: []overlayAction{{label: barLabelFor(km, "Crew"), style: btnInfo, do: openCrew}}},
		overlayRow{
			kind:        rowCallout,
			text:        "Merchant Exchange",
			subtext:     "Buy and sell rum, powder, and cloth at local port rates",
			accentColor: colorBrass,
			cardAction:  openMerchant,
			buttons: []overlayAction{{
				label: barLabelFor(km, "Merchant"),
				style: btnPrimary,
				do:    openMerchant,
			}},
		},
		overlayRow{
			kind:        rowCallout,
			text:        "Harbour Tavern",
			subtext:     "Hear trader rumours and chart profitable shortage leads",
			accentColor: colorGood,
			cardAction:  gs.openTavern,
			buttons: []overlayAction{{
				label: barLabelFor(km, "Tavern"),
				style: btnDefault,
				do:    gs.openTavern,
			}},
		},
		overlayRow{
			kind:        rowCallout,
			text:        "Shipwright Yard",
			subtext:     "Repair hull damage or fit fine sails",
			accentColor: colorHeadingNeedle,
			cardAction:  openShipwright,
			buttons: []overlayAction{{
				label: barLabelFor(km, "Shipwright"),
				style: btnDefault,
				do:    openShipwright,
			}},
		},
		overlayRow{kind: rowSpacer},
		overlayRow{buttons: []overlayAction{{
			label: "Supplies (U)", style: btnInfo, do: func() { gs.openDockPage(dockPageStores) }}, {label: barLabelFor(km, "Leave dock"),
			style: btnGhost,
			do:    gs.closeDock,
		}}},
	)
	return overlayScreen{
		title:    gs.dockTown.GetName(),
		subtitle: "Harbour Dock",
		rows:     rows,
	}
}

// dockMerchantScreen lists the town market with aligned columns, keyboard row
// selection, batch quantity toggles, and per-good Buy/Sell buttons.
// Row 0 is the table header; rows 1..3 are the commodities with Buy at buttons[0]
// and Sell at buttons[1].
func (gs *GameState) dockMerchantScreen(t *town.Town) overlayScreen {
	market := t.Market()
	batch := gs.tradeBatchSize()

	rows := []overlayRow{
		{
			kind: rowTableHeader,
			cols: []tableCol{
				{x: 30, text: "COMMODITY"},
				{x: 170, text: "IN HOLD", right: true},
				{x: 248, text: "STOCK", right: true},
				{x: 318, text: "BUY", right: true},
				{x: 382, text: "SELL", right: true},
			},
		},
	}
	var selectedSummary string
	for i, g := range economy.AllGoods {
		good := g
		inHold := gs.hold.Cargo.Amount(good)
		stock := market.Stock(good)
		buyPrice := market.BuyPrice(good)
		sellPrice := market.SellPrice(good, gs.economyCfg)

		buyN, buyTotal, buyReason := gs.previewBuyTrade(market, good)
		sellN, sellTotal, sellReason := gs.previewSellTrade(market, good)
		canBuy := buyN > 0
		canSell := sellN > 0

		buyBtnLabel := "Buy"
		sellBtnLabel := "Sell"
		if batch != 1 {
			if canBuy {
				buyBtnLabel = fmt.Sprintf("Buy ×%d · %dg", buyN, buyTotal)
			} else if batch == 5 {
				buyBtnLabel = "Buy ×5"
			} else {
				buyBtnLabel = "Buy Max"
			}
			if canSell {
				sellBtnLabel = fmt.Sprintf("Sell ×%d · +%dg", sellN, sellTotal)
			} else if batch == 5 {
				sellBtnLabel = "Sell ×5"
			} else {
				sellBtnLabel = "Sell All"
			}
		}

		if i == gs.merchantSel {
			if batch != 1 {
				bPart := "Buy unavailable"
				if canBuy {
					bPart = fmt.Sprintf("Buy ×%d for %dg", buyN, buyTotal)
				}
				sPart := "Sell unavailable"
				if canSell {
					sPart = fmt.Sprintf("Sell ×%d for +%dg", sellN, sellTotal)
				}
				selectedSummary = fmt.Sprintf("%s batch: %s · %s  (↑/↓ Select · B Buy · V Sell)", good.Label(), bPart, sPart)
			} else {
				selectedSummary = "↑/↓ Select  ·  B Buy  ·  V Sell  ·  1/2/3 Batch  ·  Prices shift per unit"
			}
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

		// Reserve fixed column widths across transaction states so buying or
		// selling the last unit never shifts adjacent Buy/Sell targets under the pointer.
		btnMinW := 76
		if batch != 1 {
			btnMinW = 112
		}

		// Buy = warm brass (gold spent); Sell = emerald (gold earned).
		rows = append(rows, overlayRow{
			kind:     rowTableRow,
			striped:  i%2 == 1,
			selected: i == gs.merchantSel,
			dotColor: goodDotColor(good),
			text: fmt.Sprintf("%-10s stock %3d  buy %4d  sell %4d",
				good.Label(), stock, buyPrice, sellPrice),
			cols: []tableCol{
				{x: 30, text: good.Label(), color: colorText, bold: true},
				{x: 170, text: holdText, color: holdColor, right: true, mono: true, bold: inHold > 0},
				{x: 248, text: fmt.Sprintf("%d", stock), color: stockColor, right: true, mono: true},
				{x: 318, text: fmt.Sprintf("%dg", buyPrice), color: colorHeading, right: true, mono: true, bold: true},
				{x: 382, text: fmt.Sprintf("%dg", sellPrice), color: colorGood, right: true, mono: true, bold: true},
			},
			buttons: []overlayAction{
				{
					label:          buyBtnLabel,
					disabled:       !canBuy,
					disabledReason: buyReason,
					style:          btnPrimary,
					minWidth:       btnMinW,
					do: func() {
						gs.merchantSel = i
						gs.buyGoodAtDock(good)
					},
				},
				{
					label:          sellBtnLabel,
					disabled:       !canSell,
					disabledReason: sellReason,
					style:          btnSuccess,
					minWidth:       btnMinW,
					do: func() {
						gs.merchantSel = i
						gs.sellGoodAtDock(good)
					},
				},
			},
		})
	}

	qtyStyle := func(v int) buttonStyle {
		if batch == v {
			return btnInfo
		}
		return btnDefault
	}
	rows = append(rows,
		overlayRow{
			text:   selectedSummary,
			dim:    true,
			height: 18,
		},
		overlayRow{buttons: []overlayAction{
			{label: "×1 (1)", style: qtyStyle(1), do: func() { gs.merchantQty = 1 }},
			{label: "×5 (2)", style: qtyStyle(5), do: func() { gs.merchantQty = 5 }},
			{label: "Max (3)", style: qtyStyle(-1), do: func() { gs.merchantQty = -1 }},
			{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }},
		}},
	)
	return overlayScreen{
		title:    fmt.Sprintf("Merchant — %s", t.GetName()),
		subtitle: "Trade Goods",
		rows:     rows,
	}
}

// dockTavernScreen shows the rumour picked up on entering the tavern.
func (gs *GameState) dockTavernScreen() overlayScreen {
	rumor := gs.tavernRumor.Text
	if rumor == "" {
		rumor = "The tavern has no fresh leads today."
	}
	quoted := fmt.Sprintf("“%s”", rumor)
	lines := wrapText(quoted, 66)

	rows := []overlayRow{
		{kind: rowSection, text: "OVERHEARD AT THE BAR"},
		{
			kind:        rowCallout,
			quoteLines:  lines,
			text:        rumor,
			italic:      true,
			accentColor: colorBrass,
		},
	}

	var actions []overlayAction
	if gs.tavernRumor.TownID != "" {
		if gs.tavernRumor == gs.markedLead {
			rows = append(rows, overlayRow{
				kind:        rowCallout,
				text:        "Marked on your chart",
				subtext:     "Leave port and press M to view the bearing on your World Chart.",
				badge:       "CHARTED",
				badgeColor:  colorGood,
				badgeBg:     colorGoodBg,
				badgeEdge:   colorGoodEdge,
				accentColor: colorGood,
			})
		} else {
			actions = append(actions, overlayAction{
				label: barLabelFor(dockKeyMap(), "Mark on chart"),
				style: btnSuccess,
				do:    gs.markRumor,
			})
		}
	}
	actions = append(actions, overlayAction{
		label: "Back (Esc)",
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
		rows:     rows,
	}
}

// dockShipwrightScreen offers the one-time hull speed refit.
func (gs *GameState) dockShipwrightScreen() overlayScreen {
	cost := gs.economyCfg.SailUpgradeCost
	bonus := gs.economyCfg.SailUpgradeHullBonus

	rows := []overlayRow{
		gs.repairRow(),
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
			badgeColor:  colorBrassBright,
			badgeBg:     colorPrimaryBg,
			badgeEdge:   colorBrass,
			accentColor: colorHeadingNeedle,
		})
		actions = append(actions, overlayAction{
			label: "Buy fine sails (Enter)",
			style: btnSuccess,
			do:    gs.buyFineSails,
		})
	}
	actions = append(actions, overlayAction{
		label: "Back (Esc)",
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
		rows:     rows,
	}
}

// buyFineSails applies the shipwright refit if it is affordable and unfitted,
// or reports why it cannot be fitted.
func (gs *GameState) buyFineSails() {
	if gs.hold.FineSailsPurchased {
		gs.setNotice("Fine sails are already fitted to your galleon.")
		return
	}
	if gs.hold.Gold < gs.economyCfg.SailUpgradeCost {
		gs.setNotice(fmt.Sprintf("Need %d gold for fine sails (%d more).",
			gs.economyCfg.SailUpgradeCost, gs.economyCfg.SailUpgradeCost-gs.hold.Gold))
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

// openTavern picks a fresh rumour once per port visit and shows the tavern page.
func (gs *GameState) openTavern() {
	if !gs.tavernVisited {
		gs.tavernRumor = tavern.PickRumor(gs.economyCfg, gs.npcs, gs.towns, int(gs.clock.CurrentTick()))
		gs.tavernVisited = true
	}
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
	gs.merchantSel = 0
	gs.merchantQty = 1
	gs.tavernVisited = false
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
	gs.tavernVisited = false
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
