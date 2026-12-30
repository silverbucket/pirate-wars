package game

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	warehouseSite = iota
	cargoSite
	boatyardSite
	deepSite
	shipyardSite
)

func (gs *GameState) openWorks() {
	gs.worksBack = gs.dockPage
	gs.openDockPage(dockPageWorks)
	gs.visitSite(warehouseSite)
	h := gs.dockTown.Harbour
	switch {
	case h.Warehouse != town.Developed:
		return
	case h.Quay != town.Developed:
		gs.workSite = cargoSite
	default:
		gs.workSite = boatyardSite
	}
}

func (gs *GameState) worksKey(key string) bool {
	switch key {
	case "F":
		gs.fillRequest()
	case "Right", "Left":
		count := len(harbourSites(gs.dockTown))
		step := 1
		if key == "Left" {
			step = -1
		}
		gs.visitSite((gs.workSite + step + count) % count)
	case "1", "2", "3", "4":
		gs.selectHull(ship.HullID(key[0] - '1'))
	case "Enter":
		gs.confirmHull()
	case "Escape":
		if gs.hullOrder != nil {
			gs.hullOrder = nil
			return true
		}
		gs.openDockPage(gs.worksBack)
	default:
		return false
	}
	return true
}

// A new consort uses the same bare-hull valuation as a captured vessel.
// The separate officer-led trading sloop remains a fleet mission.
func consortCost(h ship.HullID) int {
	if h == ship.Sloop {
		return sloopValue
	}
	return h.Specs().Price
}

func (gs *GameState) buildReason(h ship.HullID) string {
	p := gs.dockTown
	if p == nil || gs.portClosed(p) {
		return "The harbour is closed."
	}
	if deepDraught(h) {
		if !p.Deep() || p.Harbour.DeepQuay != town.Developed {
			return "A large ship needs a working deepwater quay."
		}
		if p.Harbour.Shipyard != town.Developed {
			return "The shipyard must be open."
		}
	} else if p.Harbour.Boatyard != town.Developed {
		return "The boatyard must be open."
	}
	return gs.purchaseReason(consortCost(h))
}

func (gs *GameState) selectHull(h ship.HullID) {
	if gs.workSite == boatyardSite && !deepDraught(h) || gs.workSite == shipyardSite && deepDraught(h) {
		if gs.buildReason(h) == "" {
			gs.hullOrder = &h
		}
	}
}

// Confirm separately so a stray number or a double tap cannot spend gold.
func (gs *GameState) confirmHull() {
	if ViewType != world.ViewTypeDock || gs.dockPage != dockPageWorks || gs.hullOrder == nil {
		return
	}
	h := *gs.hullOrder
	gs.hullOrder = nil
	if gs.buildReason(h) != "" {
		return
	}
	cost := consortCost(h)
	p := &prizeShip{ID: gs.shipIDs.Next(), Vessel: ship.New(h), Order: berthed, Port: gs.dockTown.GetID(), Position: gs.player.GetPos(), Heading: gs.player.GetFacing()}
	p.Name = gs.newShipName(p.ID)
	gs.hold.Gold -= cost
	gs.prizes = append(gs.prizes, p)
	gs.record(logEntry{Event: logEvent(fmt.Sprintf("Bought the %s, a new %s.", p.Name, strings.ToLower(h.Specs().Name))), PortID: p.Port, Gold: -cost})
	gs.openShips(p)
}

func (gs *GameState) hullButton(h ship.HullID) overlayAction {
	reason := gs.buildReason(h)
	return overlayAction{label: fmt.Sprintf("%s for %d gold (%d)", h.Specs().Name, consortCost(h), h+1), do: func() { gs.selectHull(h) }, style: btnPrimary, disabled: reason != "", disabledReason: reason}
}

type harbourSite struct {
	name    string
	icon    menuIcon
	state   town.Facility
	benefit string
}

func harbourSites(p *town.Town) []harbourSite {
	h := p.Harbour
	sites := []harbourSite{
		{"Warehouse", purseIcon, h.Warehouse, fmt.Sprintf("We can store %d extra crates of %s. With more in stock, you can often buy a full load for less.", town.ExtraStorage, p.Industry().Product)},
		{"Cargo quay", anchorIcon, h.Quay, fmt.Sprintf("Traders can load %d more crates per trip. Your boats can turn straight around.", town.ExtraLoad)},
		{"Boatyard", hammerIcon, h.Boatyard, "We build sloops and brigs that can cross the shallows."},
	}
	if p.Deep() {
		sites = append(sites, harbourSite{"Deepwater quay", shipIcon, h.DeepQuay, "Merchantmen and frigates can come alongside here."}, harbourSite{"Shipyard", hammerIcon, h.Shipyard, "We build merchantmen and frigates here."})
	}
	return sites
}

func (gs *GameState) exporting() bool {
	return gs.workSite == cargoSite || gs.workSite == deepSite
}

func (gs *GameState) visitSite(i int) {
	gs.hullOrder = nil
	gs.workSite = i
	gs.tradeReceipt = ""
}

func (gs *GameState) workRequest(p *town.Town) overlayRow {
	site := harbourSites(p)[gs.workSite]
	r := overlayRow{kind: rowSection, text: site.name, subtext: site.benefit}
	h, i := p.Harbour, p.Industry()
	if site.state == town.Developed && (gs.workSite == boatyardSite || gs.workSite == shipyardSite) {
		first := ship.Sloop
		if gs.workSite == shipyardSite {
			first = ship.Merchantman
		}
		r.subtext += " Each ship comes without a crew or ammunition. Send hands aboard before you sail."
		r.buttons = []overlayAction{gs.hullButton(first), gs.hullButton(first + 1)}
		if gs.hullOrder != nil {
			h := *gs.hullOrder
			r.subtext = fmt.Sprintf("Buy a %s for %d gold? You’ll have %d gold left. She’ll need a crew and ammunition.", strings.ToLower(h.Specs().Name), consortCost(h), gs.hold.Gold-consortCost(h))
		}
		return r
	}
	buy := gs.exporting()
	count, prev, need, good, verb := h.Supplied, h.PreviousGood, p.StillNeeded(), i.Demand, "Sell"
	if buy {
		count, prev, need, good, verb = h.Loaded, h.PreviousBusy, p.StillToLoad(), i.Product, "Buy"
	}
	if site.state != town.Developed {
		r.subtext = "Once we open, " + strings.ToLower(site.benefit[:1]) + site.benefit[1:]
		switch {
		case site.state == town.Idle:
			r.subtext = "A good season can bring the crew back. Then " + strings.ToLower(site.benefit[:1]) + site.benefit[1:]
		case gs.workSite == boatyardSite && h.Warehouse != town.Developed:
			r.subtext = "First we need a working warehouse. Then regular deliveries can pay for a boatyard."
		case gs.workSite == deepSite && h.Quay != town.Developed:
			r.subtext = "First we need a cargo quay. Keep shipping our goods and we can build a berth for large ships."
		case gs.workSite == shipyardSite:
			r.subtext = "We need a working boatyard and deepwater quay, with regular trade both ways this season."
		}
	}
	if gs.workSite == shipyardSite && site.state == town.Idle {
		r.subtext = "A season of trade both ways will reopen the shipyard."
	}
	if !buy && gs.siegeDelivery(p.Market(), i.Demand) {
		request := gs.magazineRequest(p)
		r.detail, r.buttons = request.subtext, request.buttons
		r.badge = "Only ammunition left after the fighting counts on market day."
		return r
	}
	review := monthStart(gs.month() + town.SeasonMonths - h.Months).DayMonth()
	monthEnd := monthStart(gs.month() + 1).DayMonth()
	switch {
	case need > 0:
		r.detail = fmt.Sprintf("%s %d more %s before %s to count this month.", verb, need, good, monthEnd)
	case buy:
		r.detail = fmt.Sprintf("Enough %s has gone to sea. We’ll count it on %s.", good, monthEnd)
	default:
		r.detail = fmt.Sprintf("Leave the %s here until %s for this month to count.", good, monthEnd)
	}
	r.badge = fmt.Sprintf("We’ve counted %d of %d months of trade needed by %s.", count, town.SupplyMonths, review)
	switch {
	case site.state == town.Developed && buy:
		r.badge = fmt.Sprintf("We need to ship at least %d crates in one month. Two seasons without a load that size shut the quay.", town.SupplyLot)
		if count > 0 {
			r.badge = "We’ve shipped enough to keep the quay open this season."
		}
	case site.state == town.Developed:
		r.badge = fmt.Sprintf("We need %d crates of %s on hand each market day. Two seasons with %d shortages each shut the warehouse.", town.SupplyLot, i.Demand, town.ShortMonths)
		if h.PreviousBad {
			r.badge = fmt.Sprintf("We ran short last season. Another %d lean months this season will shut the warehouse.", town.ShortMonths)
			if h.Short >= town.ShortMonths {
				r.badge = "Too many shelves stood empty this season. The warehouse will close on " + review + "."
			}
		}
	case count+town.SeasonMonths-h.Months < town.SupplyMonths:
		r.badge = "Too few ships came this season. We start again on " + review + "."
	case gs.workSite == shipyardSite:
		r.badge = fmt.Sprintf("By %s we need %d months each way. We’ve counted %d supplying us and %d shipping out.", review, town.SupplyMonths, h.Supplied, h.Loaded)
	case site.state == town.Landing && !prev:
		r.badge = fmt.Sprintf("We need %d months of trade by %s and another %d next season. So far we’ve counted %d.", town.SupplyMonths, review, town.SupplyMonths, count)
	case site.state == town.Landing:
		r.badge = fmt.Sprintf("Last season was good. We’ve counted %d of %d months needed by %s.", count, town.SupplyMonths, review)
	}
	if gs.workSite == shipyardSite && need == 0 && p.StillToLoad() > 0 {
		r.detail = fmt.Sprintf("Visit the cargo quay to buy %d more %s before %s.", p.StillToLoad(), i.Product, monthEnd)
	}
	// Only announce a change when the actual settlement rules would give
	// this site the building slot, including any higher-priority projects.
	if h.Months == town.SeasonMonths-1 && site.state != town.Developed && (need == 0 || count >= town.SupplyMonths) {
		preview := *p
		preview.SettleMonth(gs.economyCfg, false)
		after := harbourSites(&preview)
		if after[gs.workSite].state == town.Developed {
			if need > 0 {
				r.detail = fmt.Sprintf("We’ve traded enough this season. The %s will open on %s.", strings.ToLower(site.name), review)
				return r
			}
			r.detail = fmt.Sprintf("Leave the %s ashore and we’ll open the %s on %s.", good, strings.ToLower(site.name), review)
			if buy {
				r.detail = fmt.Sprintf("Keep the %s aboard and we’ll open the %s on %s.", good, strings.ToLower(site.name), review)
			}
		} else if site.state == town.Landing && prev && count+1 >= town.SupplyMonths {
			for j, before := range harbourSites(p) {
				if before.state == town.Landing && after[j].state == town.Developed {
					r.detail = fmt.Sprintf("We can build one project per season. The %s comes first on %s.", strings.ToLower(before.name), review)
					return r
				}
			}
		}
	}
	if a := gs.shipment(p, buy, need); !a.disabled {
		r.buttons = []overlayAction{a}
	} else if need > 0 {
		r.detail += " " + a.disabledReason
	}
	return r
}

func workSign(index, count int) image.Rectangle {
	x := 640 + (2*index-count+1)*121
	if count == 3 {
		x = 640 + (index-1)*393
	}
	y := 145 + index%2*98
	return image.Rect(x-108, y, x+108, y+78)
}

func (gs *GameState) worksScreen() overlayScreen {
	p := gs.dockTown
	s := overlayScreen{trade: &tradeScene{paint: gs.drawWorks}, title: "Harbour works at " + p.GetName(), subtitle: "Only sloops and brigs can cross these shoals."}
	if p.Deep() {
		s.subtitle = "Large ships need a working deepwater quay to dock here."
		if p.Harbour.DeepQuay == town.Developed {
			s.subtitle = "Our deepwater quay can take merchantmen and frigates."
		}
	}
	sites := harbourSites(p)
	for j, site := range sites {
		status := []string{"Planned", "Open", "Closed"}[site.state]
		ink := [...]color.RGBA{colorText, colorGood, colorWarn}[site.state]
		s.place(overlayRow{kind: rowSection, text: site.name, subtext: status, icon: site.icon, accentColor: ink, selected: j == gs.workSite})
		s.trade.targets = append(s.trade.targets, auxHitTarget{rect: workSign(j, len(sites)), action: func() { gs.visitSite(j) }})
	}
	request := gs.workRequest(p)
	s.place(request, image.Rect(352, 630, 634, 682), image.Rect(650, 630, 932, 682))
	exit := image.Rect(1010, 630, 1226, 682)
	if gs.hullOrder != nil {
		// Keep both hulls in place. Signing has its own target above Cancel.
		s.place(overlayRow{buttons: []overlayAction{
			{label: "Cancel (Esc)", do: func() { gs.hullOrder = nil }},
			{label: "Confirm (Enter)", style: btnPrimary, do: gs.confirmHull},
		}}, exit, image.Rect(1010, 538, 1226, 594))
		return s
	}
	back := "Back to dock (Esc)"
	switch gs.worksBack {
	case dockPageMerchant:
		back = "Browse cargo (Esc)"
	case dockPageShipwright:
		back = "Back to shipwright (Esc)"
	}
	s.place(overlayRow{buttons: []overlayAction{{label: back, do: func() { gs.openDockPage(gs.worksBack) }}}}, image.Rect(1010, 630, 1226, 682))
	return s
}

func (gs *GameState) drawWorks(dst *ebiten.Image, s overlayScreen) {
	gs.drawBackdrop(dst)
	gs.tradeHeading(dst, s)
	signs := s.rows[:len(s.rows)-2]
	for j, sign := range signs {
		r := workSign(j, len(signs))
		mid, y := r.Min.X+r.Dx()/2, r.Max.Y
		fillRect(dst, image.Rect(mid-1, y, mid+1, y+43), menuGold)
		drawDiamond(dst, float32(mid), float32(y+43), 6, menuGold)
		tradeShade(dst, r)
		if sign.selected || image.Pt(ebiten.CursorPosition()).In(r) {
			fillRoundedRect(dst, r, 8, nrgba(129, 63, 18, 243))
			strokeRoundedRect(dst, r, 8, 2, menuGold)
		}
		sign.icon.draw(dst, r.Min.X+10, r.Min.Y+20, 42)
		drawTextFace(dst, sign.text, r.Min.X+56, r.Min.Y+10, menuLabel, menuGold)
		drawTextFace(dst, sign.subtext, r.Min.X+57, r.Min.Y+45, gfx.FaceTitle(), sign.accentColor)
	}
	gs.drawLocal(dst, gs.dockTown, true, 0, 350, 366)
	drawBoard(dst, image.Rect(310, 385, 1267, 718))
	request := s.rows[len(signs)]
	drawTextFace(dst, request.text, 350, 410, menuHeading, menuGold)
	drawTextRight(dst, "Choose a place with ← or →", 1226, 426, gfx.FaceHeading(), colorText)
	tradeLines(dst, request.subtext, 352, 468, 861, 24, gfx.FaceStory(), colorText)
	if len(request.buttons) == 2 {
		for i, b := range request.buttons {
			hull := ship.HullID(i)
			if gs.workSite == shipyardSite {
				hull += ship.Merchantman
			}
			x := 352 + i*298
			spec := hull.Specs()
			drawTextFace(dst, fmt.Sprintf("%d spaces   ·   %d berths", spec.Hold, hullBerths(hull, false)), x, 525, gfx.FaceTitle(), menuGold)
			drawTextFace(dst, fmt.Sprintf("She needs %d hands for full speed.", hullWatch(hull, false)), x, 554, gfx.FaceBody(), colorText)
			note := "She’ll wait here for her crew."
			if b.disabled {
				note = b.disabledReason
				if gs.hold.Gold < consortCost(hull) {
					note = fmt.Sprintf("You need %d more gold.", consortCost(hull)-gs.hold.Gold)
				}
			}
			tradeLines(dst, note, x, 578, 273, 18, gfx.FaceBody(), colorText)
		}
	} else {
		tradeLines(dst, request.detail, 352, 527, 860, 20, gfx.FaceTitle(), menuGold)
		// One seal for each month already settled. The ring marks cargo
		// still on the books, which can be bought back before market day.
		h := gs.dockTown.Harbour
		count, done := h.Supplied, gs.dockTown.StillNeeded() == 0
		if gs.exporting() {
			count, done = h.Loaded, gs.dockTown.StillToLoad() == 0
		}
		if harbourSites(gs.dockTown)[gs.workSite].state == town.Developed || gs.workSite == shipyardSite {
			tradeLines(dst, request.badge, 352, 582, 860, 19, gfx.FaceHeading(), colorText)
		} else {
			for j := range town.SupplyMonths {
				x := float32(363 + j*28)
				ink := colorBrassDim
				if j < count {
					ink = colorGood
				} else if j == count && done {
					ink = colorBrassBright
				}
				drawDiamond(dst, x, 592, 10, ink)
				if j >= count {
					drawDiamond(dst, x, 592, 6, menuInk)
				}
			}
			tradeLines(dst, request.badge, 449, 582, 775, 19, gfx.FaceHeading(), colorText)
		}
	}
	tradeShade(dst, image.Rect(15, 649, 316, 717))
	drawTextCentered(dst, "Harbourmaster", 165, 667, menuHeadingSmall, menuGold)
}
