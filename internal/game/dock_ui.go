package game

import (
	"cmp"
	"fmt"
	"image/color"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/dock"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/hail"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/tavern"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"
)

type dockPage int

const (
	dockPageMenu dockPage = iota
	dockPageMerchant
	dockPageTavern
	dockPageShipwright
	dockPageRecruit
	dockPageStores
	dockPageFlags
	dockPageFleet
	dockPageShips // Opens a view of its own. Only the quay's cards use this name.
	dockPageInterview
	dockPageHome
	dockPageBrig
	dockPageWord // Only names a quay row. It opens a scene.
	dockPageSail
	dockPageBuyers
	dockPageLessons
	dockPagePirates
	dockPagePilots // Quay action opening the collector’s scene.
)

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
		qty = gs.hold.Cargo.Fits(good)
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

// Keep keyboard commands and their button previews on the same budget.
func (gs *GameState) purchaseReason(cost int) string {
	if gs.spendableGold() >= cost {
		return ""
	}
	if gs.hold.Gold >= cost {
		return fmt.Sprintf("Wages reserved. Buying leaves pay %dg short. U, R to release.", gs.payDue()-(gs.hold.Gold-cost))
	}
	if gs.stores.Reserve {
		return fmt.Sprintf("Need %dg free after reserving wages.", cost)
	}
	return fmt.Sprintf("Need %d more gold.", cost-gs.hold.Gold)
}

// previewBuyTrade simulates a per-unit repriced batch purchase without mutating
// the live market, returning the exact executable unit count, total gold cost,
// and an explanatory disabled reason when 0 units can be purchased.
func (gs *GameState) previewBuyTrade(market *economy.TownMarket, good economy.Good) (units, totalGold int, reason string) {
	if market == nil {
		return 0, 0, "No merchant available."
	}
	stock := market.Stock(good)
	free := gs.hold.Cargo.Fits(good)
	unitPrice := market.BuyPrice(good)
	switch {
	case stock <= 0:
		return 0, 0, fmt.Sprintf("This port has no %s in stock.", good)
	case free <= 0:
		return 0, 0, fmt.Sprintf("There is no room for more %s.", good)
	}
	if reason := gs.purchaseReason(unitPrice); reason != "" {
		return 0, 0, reason
	}
	want := gs.buyUnitsFor(market, good)
	if want <= 0 {
		return 0, 0, ""
	}
	// Simulate on value copies so live market and cargo remain untouched.
	simMarket := *market
	simCargo := gs.hold.Cargo
	budget := gs.spendableGold()
	simGold := budget
	n := economy.BuyFromTown(&simMarket, &simCargo, &simGold, gs.economyCfg, good, want)
	return n, budget - simGold, ""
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
	proceeds := 0
	n := economy.SellToTown(&simMarket, &simCargo, &proceeds, gs.economyCfg, good, want)
	if net, _ := gs.debt.split(proceeds); net > gs.goldRoom() {
		return 0, 0, "No room for the payment."
	}
	return n, proceeds, ""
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
		gs.siegeTrade(good, -bought)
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
	if gs.stolenInSale(good, n) > 0 && !gs.sneakPast() {
		return
	}
	proceeds, sold := 0, 0
	sell := func() { sold = economy.SellToTown(market, &gs.hold.Cargo, &proceeds, gs.economyCfg, good, n) }
	defer gs.recognizeAmbition(gs.careerProgress())
	if gs.atCustoms() {
		gs.ownFirst(good, sell)
	} else {
		sell()
	}
	if sold > 0 {
		gs.siegeTrade(good, sold)
		gs.checkContrabandLot()
		paid := gs.creditSale(proceeds)
		gs.record(logEntry{Event: soldCargo, Good: good, Quantity: sold, Gold: paid})
		if sold >= 3 {
			switch good {
			case economy.GoodRum:
				gs.achieve(supplyInn)
			case economy.GoodCloth:
				gs.achieve(supplyLoft)
			}
		}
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
	case dockPageBrig:
		return gs.brigScreen()
	case dockPageHome:
		return gs.homeScreen()
	case dockPageFleet:
		return gs.fleetScreen()
	case dockPageFlags:
		return gs.flagsScreen()
	case dockPageStores:
		return gs.storesScreen()
	case dockPageInterview:
		return gs.interviewScreen()

	case dockPageRecruit:
		return gs.recruitScreen()
	case dockPageMerchant:
		return gs.dockMerchantScreen(gs.dockTown)
	case dockPageBuyers:
		return gs.buyerScreen()
	case dockPageTavern:
		return gs.dockTavernScreen()
	case dockPageLessons:
		return gs.lessonsScreen()
	case dockPagePirates:
		return gs.piratesScreen()
	case dockPageShipwright:
		return gs.dockShipwrightScreen()
	default:
		return gs.dockMenuScreen()
	}
}

// dockMenuScreen is the dock landing page.
func (gs *GameState) dockMenuScreen() overlayScreen {
	if gs.shortQuay() {
		return gs.quayScreen()
	}
	rows := gs.courierRows()
	if gs.siege.Port == gs.dockTown.GetID() {
		rows = append(rows, gs.pilotRow())
	}
	km := dockKeyMap()
	recruit := "Hire an officer or deckhands."
	if waiting := gs.waitingHere(); waiting != "" {
		recruit = waiting + " Open Crew (K)."
	}
	if penalty := gs.company.watchPenalty(gs.company.readyHands()); penalty > 0 {
		recruit = fmt.Sprintf("%d hands ready, so you’re %d%% slower. You need %d.", gs.company.readyHands(), penalty, gs.company.fullWatch())
	}
	tavernDetail := gs.tavernDetail("Hear rumours and mark a port on your chart")
	if gs.contrabandOpen {
		tavernDetail = "A smuggler is buying until you leave port"
	}
	if gs.pilotLanding() {
		tavernDetail = gs.pilotTavernDetail()
	}
	if row, ok := gs.newsRow(); ok {
		rows = append(rows, row)
	}
	rows = append(rows, overlayRow{kind: rowSection, text: "Ashore"})
	for _, stop := range []struct {
		icon         menuIcon
		name, detail string
		page         dockPage
	}{
		{anchorIcon, "Recruit", recruit, dockPageRecruit},
		{purseIcon, "Merchant", "Buy and sell cargo", dockPageMerchant},
		{mugIcon, "Tavern", tavernDetail, dockPageTavern},
		{hammerIcon, "Shipwright", gs.hullLabel() + cmp.Or(gs.yardDetail(), " · Repairs, sails and fleet"), dockPageShipwright},
		{breadIcon, "Supplies", fmt.Sprintf("Buy food. %s. Morale %d.", gs.payForecast(), gs.stores.Morale), dockPageStores},
	} {
		open := func() { gs.openDockPage(stop.page) }
		if stop.page == dockPageTavern {
			open = gs.openTavern
		}
		rows = append(rows, overlayRow{kind: rowCallout, height: 60, icon: stop.icon, text: stop.name, subtext: stop.detail, shop: stop.page, cardAction: open, buttons: []overlayAction{{label: barLabelFor(km, stop.name), do: open}}})
	}
	// Keep the selected shop when the letter action appears or disappears.
	selected := -1
	for i, row := range rows {
		if row.cardAction != nil && (selected < 0 || row.shop == gs.dockFocus) {
			selected = i
		}
	}
	rows[selected].selected = true
	return overlayScreen{title: gs.dockTown.GetName(), subtitle: gs.portStatus(gs.dockTown), icon: anchorIcon, rows: rows}
}

// dockMerchantScreen lists the town market with aligned columns, keyboard row
// selection, batch quantity toggles, and per-good Buy/Sell buttons.
// Row 0 is the table header; the next rows are commodities with Buy at buttons[0]
// and Sell at buttons[1].
func (gs *GameState) dockMerchantScreen(t *town.Town) overlayScreen {
	market := t.Market()
	batch := gs.tradeBatchSize()

	rows := []overlayRow{
		{
			kind: rowTableHeader, height: 28,
			cols: []tableCol{
				{x: 60, text: "Goods"},
				{x: 216, text: "Aboard", right: true},
				{x: 290, text: "Stock", right: true},
				{x: 352, text: "Fits", right: true},
				{x: 426, text: "Buy 1", right: true}, {x: 498, text: "Sell 1", right: true},
				{x: 550, text: "Buy lot"}, {x: 732, text: "Sell lot"},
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
		net, _ := gs.debt.split(sellTotal)

		buyBtnLabel, sellBtnLabel := "Cannot buy", "None aboard"
		if canBuy {
			buyBtnLabel = fmt.Sprintf("Buy ×%d · %dg", buyN, buyTotal)
		}
		if canSell {
			sellBtnLabel = fmt.Sprintf("Sell ×%d · +%dg", sellN, net)
		} else if inHold > 0 {
			sellBtnLabel = "Cannot sell"
		}
		if i == gs.merchantSel {
			selectedSummary = "Use ↑ and ↓ to select goods. The green bar shows how much room your purchase will take."
			switch good {
			case economy.GoodTimber:
				selectedSummary = "Timber takes extra room. You can pack heavy medicine cases alongside it."
			case economy.GoodMedicine:
				selectedSummary = "These cases are heavy. You can pack long bundles of timber alongside them."
			case economy.GoodProvisions:
				selectedSummary = "These barrels are for trade. Buy crew rations at Supplies (U)."
			case economy.GoodAmmunition:
				selectedSummary = "These crates carry powder. Your guns still have their own supply."
			}
			if !canBuy && canSell {
				hold := gs.hold.Cargo
				hold.Remove(good, sellN)
				selectedSummary = fmt.Sprintf("Selling %d brings your hold to %d/%d.", sellN, hold.Used(), hold.Capacity())
			} else if !canBuy && gs.hold.Cargo.Fits(good) == 0 {
				selectedSummary = "Sell some cargo to make room for this purchase."
			}
			if good == economy.GoodAmmunition && gs.siege.Port == t.GetID() && gs.siegePending() {
				selectedSummary = "Sell ammunition here to supply the fort with powder."
			}
			if canBuy {
				buyBtnLabel += " (B)"
			}
			if canSell {
				sellBtnLabel += " (V)"
			}
		}
		holdText := "—"
		holdColor := color.Color(colorTextDim)
		if inHold > 0 {
			holdText = fmt.Sprintf("%d", inHold)
			holdColor = colorHeading
		}

		ask := fmt.Sprintf("%dg", buyPrice)
		if stock == 0 {
			ask = "—"
		}
		stockColor := color.Color(colorText)
		if stock <= 4 {
			stockColor = colorWarn
		} else if stock >= 15 {
			stockColor = colorGood
		}

		// Reserve fixed column widths across transaction states so buying or
		// selling the last unit never shifts adjacent Buy/Sell targets under the pointer.
		const btnMinW = 173
		var details []string
		if canBuy && i == gs.merchantSel {
			details = append(details, purchaseSpace(gs.hold.Cargo, good, buyN))
		} else if i == gs.merchantSel || stock == 0 {
			details = append(details, buyReason)
		}
		if note := gs.stolenNote(good, sellN); note != "" {
			details = []string{note}
		}
		if gs.losesBuyer(good, sellN) {
			offer := "Selling this much ends the tavern offer, even if you buy it back."
			if details = []string{offer}; gs.stolenInSale(good, sellN) > 0 {
				details = []string{gs.stolenNote(good, sellN), "Ends the tavern offer"}
			}
		}
		if cut := sellTotal - net; cut > 0 {
			details = append(details, fmt.Sprintf("%dg to rescue debt", cut))
		}
		// Keep the line below each good even when it is blank. Otherwise a trade
		// or another lot size moves the buttons under the pointer.
		detail := strings.Join(details, "    ·    ")
		if detail == "" {
			detail = " "
		}
		buyStyle, sellStyle := btnGhost, btnGhost
		if i == gs.merchantSel {
			buyStyle, sellStyle = btnPrimary, btnSuccess
		}
		rows = append(rows, overlayRow{
			kind:     rowTableRow,
			striped:  i%2 == 1,
			selected: i == gs.merchantSel,
			height:   52, detail: detail, icon: cargoIcon(good), cardAction: func() { gs.merchantSel = i },
			text: fmt.Sprintf("%-10s stock %3d  buy %4d  sell %4d",
				good.Label(), stock, buyPrice, sellPrice),
			cols: []tableCol{
				{x: 60, text: good.Label(), color: colorText, bold: true},
				{x: 216, text: holdText, color: holdColor, right: true, mono: true, bold: inHold > 0},
				{x: 290, text: fmt.Sprintf("%d", stock), color: stockColor, right: true, mono: true},
				{x: 352, text: fmt.Sprint(gs.hold.Cargo.Fits(good)), color: colorHeading, right: true, mono: true},
				{x: 426, text: ask, right: true, mono: true},
				{x: 498, text: fmt.Sprintf("%dg", sellPrice), right: true, mono: true},
			},
			buttons: []overlayAction{
				{
					label:          buyBtnLabel,
					disabled:       !canBuy,
					disabledReason: buyReason,
					style:          buyStyle,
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
					style:          sellStyle,
					minWidth:       btnMinW,
					do: func() {
						gs.merchantSel = i
						gs.sellGoodAtDock(good)
					},
				},
			},
		})
	}

	industry, freight := t.Industry(), t.Freight()
	portLine := fmt.Sprintf("This port produces %s and %s. It needs %s and %s.", industry.Product, freight.Product, industry.Demand, freight.Demand)
	if row, ok := gs.contractRow(); ok {
		portLine = row.text + " · " + row.subtext
	}
	qtyStyle := func(v int) buttonStyle {
		if batch == v {
			return btnInfo
		}
		return btnDefault
	}
	rows = append(rows,
		overlayRow{kind: rowSection, text: portLine},
		gs.merchantPassageRow(selectedSummary),
		overlayRow{buttons: []overlayAction{
			{label: "×1 (1)", style: qtyStyle(1), do: func() { gs.merchantQty = 1 }},
			{label: "Up to 5 (2)", style: qtyStyle(5), do: func() { gs.merchantQty = 5 }},
			{label: "Max (3)", style: qtyStyle(-1), do: func() { gs.merchantQty = -1 }},
			{label: "Other ports (D)", style: btnInfo, do: func() { gs.openDockPage(dockPageBuyers) }},
			{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }},
		}},
	)
	return overlayScreen{
		title: fmt.Sprintf("Merchant — %s", t.GetName()),
		rows:  rows,
	}
}

// dockShipwrightScreen offers repairs, refits and fleet management.
func (gs *GameState) dockShipwrightScreen() overlayScreen {
	cost := gs.economyCfg.SailUpgradeCost
	bonus := gs.economyCfg.SailUpgradeHullBonus
	reason := gs.purchaseReason(cost)

	rows := []overlayRow{
		gs.repairRow(), gs.kitRow(),
		{kind: rowSection, text: "Available refits"},
	}

	switch {
	case gs.flagship.Fittings.FineSails:
		reason = "Fine sails are already fitted to your ship."
		rows = append(rows, overlayRow{
			kind:        rowCallout,
			text:        "Fine Sails",
			subtext:     fmt.Sprintf("+%.2f base hull speed permanently fitted to your ship.", bonus),
			badge:       "FITTED",
			badgeColor:  colorGood,
			badgeBg:     colorGoodBg,
			badgeEdge:   colorGoodEdge,
			accentColor: colorGood,
		})
	case reason != "":
		rows = append(rows, overlayRow{
			kind: rowCallout,
			icon: sailIcon, text: fmt.Sprintf("Fine Sails raise base speed from %.1f to %.1f tiles a day", tilesPerDay(gs.sailingCfg.HullSpeed), tilesPerDay(gs.sailingCfg.HullSpeed+bonus)),
			subtext:     reason,
			badge:       fmt.Sprintf("%dg", cost),
			badgeColor:  colorDanger,
			badgeBg:     colorDangerBg,
			badgeEdge:   colorDangerEdge,
			accentColor: colorWarn,
		})
	default:
		rows = append(rows, overlayRow{
			kind: rowCallout,
			icon: sailIcon, text: fmt.Sprintf("Fine Sails raise base speed from %.1f to %.1f tiles a day", tilesPerDay(gs.sailingCfg.HullSpeed), tilesPerDay(gs.sailingCfg.HullSpeed+bonus)),
			subtext:     fmt.Sprintf("Sail faster on every trip. You’ll have %d gold left after paying %d.", gs.hold.Gold-cost, cost),
			badge:       fmt.Sprintf("%dg", cost),
			badgeColor:  colorBrassBright,
			badgeBg:     colorPrimaryBg,
			badgeEdge:   colorBrass,
			accentColor: colorHeadingNeedle,
		})
	}
	if row, ok := gs.specialRow(); ok {
		rows = append(rows, row)
	}
	rows = append(rows, gs.capstanRow())
	actions := []overlayAction{
		{label: "Buy fine sails (B)", style: btnSuccess, disabled: reason != "", disabledReason: reason, do: gs.buyFineSails},
		{label: "Strongbox & home (O)", style: btnInfo, do: func() { gs.openDockPage(dockPageHome) }},
		{label: "Fleet (L)", style: btnInfo, do: gs.openFleet},
		{label: "Back (Esc)", style: btnGhost, do: func() { gs.openDockPage(dockPageMenu) }},
	}
	rows = append(rows,
		overlayRow{kind: rowSpacer},
		overlayRow{buttons: actions},
	)
	return overlayScreen{
		title: fmt.Sprintf("Shipwright — %s", gs.dockTown.GetName()),
		rows:  rows,
	}
}

// buyFineSails applies the shipwright refit if it is affordable and unfitted,
// or reports why it cannot be fitted.
func (gs *GameState) buyFineSails() {
	if gs.flagship.Fittings.FineSails {
		gs.setNotice("Fine sails are already fitted to your ship.")
		return
	}
	if reason := gs.purchaseReason(gs.economyCfg.SailUpgradeCost); reason != "" {
		gs.setNotice(reason)
		return
	}
	gs.hold.Gold -= gs.economyCfg.SailUpgradeCost
	gs.flagship.Fittings.FineSails = true
	gs.record(logEntry{Event: fittedSails, Gold: -gs.economyCfg.SailUpgradeCost})
}

// openDockPage switches which dock page is showing.
func (gs *GameState) openDockPage(p dockPage) {
	gs.audience = 0
	if p == dockPageFlags {
		gs.dockFocus = p
	}
	gs.dockPage, gs.soldFitting = p, ship.NoFitting
	if p == dockPageMerchant {
		gs.checkMerchantPassage()
	}
	if p == dockPageMenu {
		gs.estimateLetter()
	}
	if p == dockPageStores {
		gs.estimateStores()
	}
	if p == dockPageRecruit {
		gs.heroIndex = 0
	}
}

// openTavern picks a fresh rumour once per port visit and shows the tavern page.
func (gs *GameState) openTavern() {
	if !gs.tavernVisited {
		gs.tavernRumor = tavern.PickRumor(gs.economyCfg, gs.npcs, gs.towns, gs.dockTown, gs.news[gs.dockTown.GetID()], gs.clock.CurrentTick())
		gs.tavernVisited = true
		gs.room = tavernRoom{}
		gs.talkTo(barkeepSeat)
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
	gs.clearCourse()
	gs.notice = notice{}
	gs.dockTown = t
	gs.bringNews()
	gs.postBuyers()
	gs.hearSpecials()
	gs.updateCourier()
	gs.meetOnArrival()
	gs.returnProof()
	gs.collectBounty()
	gs.readPost()
	gs.cashPilotBill()
	gs.contrabandOpen, gs.pastCustoms = gs.smugglerIn(), false
	gs.dockFocus = gs.arrivalFocus()
	gs.openDockPage(dockPageMenu)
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
	if gs.portClosed(t) {
		gs.offerDiversion(t.GetID())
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
	if t == nil || gs.portClosed(t) {
		return false
	}
	gs.enterDock(t)
	return true
}

// openDock enters the dock for an already-resolved town.
func (gs *GameState) openDock(t *town.Town) {
	gs.waitPort, gs.retryDue = "", 0
	gs.enterDock(t)
}

// closeDock leaves the dock and clears its per-visit state.
func (gs *GameState) closeDock() {
	gs.contrabandOpen = false
	gs.provisionOnDeparture()
	gs.rememberPort()
	gs.dockTown = nil
	gs.buyers = nil
	gs.dockPage = dockPageMenu
	gs.tavernRumor = tavern.Rumor{}
	gs.tavernVisited = false
	gs.saves.left = true
	ViewType = world.ViewTypeMainMap
}

// openHail shows a hail payload over the map.
func (gs *GameState) openHail(payload hail.Payload) {
	gs.hailData = payload
	gs.meetTrader(gs.npcs.GetByID(payload.NpcID))
	gs.meetFormer(payload.NpcID)
	ViewType = world.ViewTypeHail
}

// closeHail dismisses the hail and returns to sailing.
func (gs *GameState) closeHail() {
	gs.hailData = hail.Payload{}
	ViewType = world.ViewTypeMainMap
}
