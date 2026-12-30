package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// A shipment has its own quantity. It never changes the lot size at the
// counter, and cannot bypass a choice about customs or a tavern deal.
func (gs *GameState) shipment(p *town.Town, buy bool, units int) overlayAction {
	i := p.Industry()
	if units <= 0 {
		return overlayAction{disabled: true}
	}
	if buy {
		n, cost, why := gs.quoteBuy(p.Market(), i.Product, units)
		if n == 0 {
			return overlayAction{disabled: true, disabledReason: why}
		}
		return overlayAction{style: btnPrimary, label: fmt.Sprintf("Buy %s for %d gold (F)", storesOf(i.Product, n), cost), do: func() { gs.buyLot(i.Product, n) }}
	}
	n, gross, why := gs.quoteSell(p.Market(), i.Demand, units)
	if n == 0 {
		return overlayAction{disabled: true, disabledReason: why}
	}
	review := "Check the sale at the merchant’s counter."
	if gs.dockPage == dockPageMerchant {
		review = fmt.Sprintf("Check the sale of %s below.", i.Demand)
	}
	if gs.hold.Cargo.Stolen(i.Demand) > 0 {
		return overlayAction{disabled: true, disabledReason: "Some of that cargo is stolen. " + review}
	}
	if gs.losesBuyer(i.Demand, n) {
		return overlayAction{disabled: true, disabledReason: "That sale would end the tavern offer. " + review}
	}
	if gs.breaksDelivery(i.Demand, n) {
		return overlayAction{disabled: true, disabledReason: "This sale would cancel our delivery plan. Decide at the merchant’s counter."}
	}
	net, _ := gs.debt.split(gross)
	if net != gross {
		return overlayAction{disabled: true, disabledReason: "Part of your payment goes to rescue debt. " + review}
	}
	if i.Demand == economy.GoodAmmunition && !gs.siegePending() && gs.roundsAboard() == n*ship.RoundsPerCrate {
		if gs.dockPage == dockPageMerchant && gs.merchantSel == int(i.Demand) && gs.sellUnitsFor(i.Demand, gs.tradeBatchSize()) == n {
			return overlayAction{disabled: true, disabledReason: "That would empty our guns. Choose Sell below to go ahead."}
		}
		return gs.reviewPowder(n, "Review last rounds (F)")
	}
	return overlayAction{style: btnPrimary, label: fmt.Sprintf("Sell %s for %d gold (F)", storesOf(i.Demand, n), net), do: func() { gs.sellLot(i.Demand, n) }}
}

func (gs *GameState) reviewPowder(n int, label string) overlayAction {
	return overlayAction{style: btnPrimary, label: label, do: func() {
		gs.openDockPage(dockPageMerchant)
		gs.chooseGoods(int(economy.GoodPowder))
		gs.merchantQty = n
	}}
}

// Review a military shipment at the counter. Repeating the harbour
// shortcut must never accept an oath on the captain’s behalf.
func (gs *GameState) magazineRequest(p *town.Town) overlayRow {
	now := gs.clock.CurrentTick()
	wave := gs.siege.Assault.wave(now)
	wall := [2]string{"west", "east"}[wave]
	need := gs.siege.Assault.needed(wave) - p.Market().Stock(economy.GoodPowder)
	r := overlayRow{kind: rowSection, text: "The " + wall + " battery"}
	switch {
	case gs.siege.Assault.Side == "English":
		r.subtext = "You fight for the English. The French gunners refuse your ammunition."
	case need <= 0:
		r.subtext = "We have enough ammunition to hold this wall."
		if wave == 0 {
			r.subtext += " Keep the rest aboard for the east battery."
		}
	default:
		r.subtext = fmt.Sprintf("The boats land in %s. We need %s of ammunition to stop them.", gs.daysLeft(gs.siege.landingDue(now)), crates(need))
		n, _, why := gs.quoteSell(p.Market(), economy.GoodPowder, need)
		if n == 0 {
			r.detail = why
		} else if gs.dockPage == dockPageMerchant && gs.merchantSel == int(economy.GoodPowder) && gs.tradeBatchSize() == n {
			if gs.confirmDelivery == n {
				r.detail = "Confirm below to stand with the French, or press Esc to leave."
			} else {
				r.detail = "The merchant has priced your shipment below."
			}
		} else if gs.confirmDelivery != n {
			r.buttons = []overlayAction{gs.reviewPowder(n, "Review "+crates(n)+" (F)")}
		}
	}
	return r
}

func (gs *GameState) fillRequest() {
	if ViewType != world.ViewTypeDock || gs.dockTown == nil {
		return
	}
	var r overlayRow
	switch gs.dockPage {
	case dockPageMerchant:
		r = gs.quayRow(gs.dockTown)
	case dockPageWorks:
		r = gs.workRequest(gs.dockTown)
	default:
		return
	}
	if len(r.buttons) == 1 && !r.buttons[0].disabled {
		r.buttons[0].do()
	}
}

func marketCard(i int) image.Rectangle {
	x, y := 40+i%4*302, 310+i/4*98
	return image.Rect(x, y, x+292, y+91)
}

func (gs *GameState) drawMarket(dst *ebiten.Image, s overlayScreen) {
	gs.drawBackdrop(dst)
	gs.tradeHeading(dst, s)
	gs.drawLocal(dst, gs.dockTown, false, 36, 95, 198)
	tradeShade(dst, image.Rect(242, 96, 908, 287))
	request := s.rows[len(s.rows)-4]
	drawTextFace(dst, request.text, 270, 104, menuHeadingSmall, menuGold)
	tradeLines(dst, request.subtext, 272, 145, 608, 23, gfx.FaceStory(), colorText)
	if request.detail != "" {
		tradeLines(dst, request.detail, 272, 224, 605, 18, gfx.FaceHeading(), colorWarn)
	}
	// Treasure stays separate from the eight regular cargoes.
	if gs.hold.Cargo.Parcel.Space() > 0 {
		r := s.rows[3+economy.GoodCount]
		tradeShade(dst, image.Rect(920, 96, 1255, 287))
		tradeLines(dst, r.text, 942, 111, 295, 21, gfx.FaceTitle(), menuGold)
		tradeLines(dst, r.subtext, 942, 157, 295, 17, gfx.FaceBody(), colorText)
	}
	drawBoard(dst, image.Rect(10, 285, 1270, 721))
	for i, r := range s.rows[1 : 1+economy.GoodCount] {
		box := marketCard(i)
		x, y := box.Min.X, box.Min.Y
		fillRoundedRect(dst, box, 6, nrgba(4, 20, 20, 162))
		edge := colorBrassDim
		if r.selected {
			fillRoundedRect(dst, box, 6, nrgba(135, 72, 17, 200))
			edge = colorBrassBright
		} else if image.Pt(ebiten.CursorPosition()).In(box) {
			edge = colorBrass
		}
		strokeRoundedRect(dst, box, 6, 1.4, edge)
		r.icon.draw(dst, x+5, y+11, 64)
		drawTextFace(dst, r.text, x+72, y+6, gfx.FaceTitle(), menuGold)
		drawTextRight(dst, r.badge, x+282, y+9, gfx.FaceHeading(), r.accentColor)
		drawTextFace(dst, r.subtext, x+72, y+36, gfx.FaceBody(), colorText)
		drawTextFace(dst, r.detail, x+72, y+61, gfx.FaceHeading(), colorText)
	}
	order := s.rows[1+economy.GoodCount]
	if order.icon >= portraitIcon {
		gs.drawCutout(dst, int(order.icon-portraitIcon), 44, 518, 65, 1, 1)
	} else {
		order.icon.draw(dst, 44, 518, 65)
	}
	drawTextFace(dst, order.text, 124, 515, menuLabel, menuGold)
	tradeLines(dst, order.subtext, 124, 549, 690, 20, gfx.FaceTitle(), colorText)
	gs.drawHoldPreview(dst, image.Rect(832, 579, 1229, 593))
	tradeLines(dst, s.rows[2+economy.GoodCount].text, 48, 600, 1172, 18, gfx.FaceHeading(), colorText)
}
