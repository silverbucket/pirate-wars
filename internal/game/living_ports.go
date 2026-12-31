package game

import (
	"fmt"
	"image"
	"image/color"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/window"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The government places its order at the opening bell. The treaty and the
// authority in office then decide it, even on the day of a surrender.
func (gs *GameState) campaignOrder(p *town.Town) bool {
	if p.Industry().Demand != economy.GoodPowder || gs.world == nil || gs.clock == nil {
		return false
	}
	return gs.WarState(p.GetFlag()).AtWar && gs.zoneAt(p.GetPos()) != homeWaters
}

func livelihood(p *town.Town) string {
	switch p.Industry().Product {
	case economy.GoodCloth:
		return "Weavers"
	case economy.GoodRum:
		return "Distillers"
	default:
		return "Powder mills"
	}
}

func (gs *GameState) portTrade(p *town.Town) string {
	if gs.campaignOrder(p) {
		return fmt.Sprintf("Weavers sell cloth. War calls for %d ammunition a month.", p.Demand(true))
	}
	i := p.Industry()
	return fmt.Sprintf("%s sell %s. The port needs %d %s a month.", livelihood(p), i.Product, p.Demand(false), i.Demand)
}

// Use only the facilities the witness saw, even when the town has since grown.
func (gs *GameState) tradeReport(p *town.Town, seen town.Facilities) string {
	line := gs.portTrade(p)
	if seen.Warehouse == seen.Quay && seen.Quay != town.Landing {
		if seen.Quay == town.Developed {
			return line + " The warehouse and quay were open."
		}
		return line + " The warehouse and quay were idle."
	}
	for _, f := range []struct {
		name  string
		state town.Facility
	}{{"warehouse", seen.Warehouse}, {"quay", seen.Quay}} {
		switch f.state {
		case town.Developed:
			line += " The " + f.name + " was open."
		case town.Idle:
			line += " The " + f.name + " was idle."
		}
	}
	return line
}

func (gs *GameState) quayRow(p *town.Town) overlayRow {
	if gs.siegeDelivery(p.Market(), economy.GoodPowder) {
		return gs.magazineRequest(p)
	}
	if gs.termsAt(p) {
		r := overlayRow{kind: rowSection, text: "Supplies for the fort", subtext: gs.countTerms(p)}
		missing := gs.navy.Line.fortNeed() - p.Market().Stock(gs.navy.Line.Good)
		if missing <= 0 {
			r.detail = "You can sail now. We’ll send word after the count."
		} else if a := gs.shipment(p, false, missing); a.disabled {
			r.detail = a.disabledReason
		} else {
			r.buttons = []overlayAction{a}
		}
		return r
	}
	h, i := p.Harbour, p.Industry()
	r := overlayRow{kind: rowSection, text: "The merchant"}
	next := monthStart(gs.month() + 1).DayMonth()
	review := monthStart(gs.month() + town.SeasonMonths - h.Months).DayMonth()
	need := p.StillNeeded()
	buy, units := false, need
	switch {
	case h.Warehouse == town.Developed && h.PreviousBad && h.Short+town.SeasonMonths-h.Months >= town.ShortMonths:
		r.text = "The warehouse is in danger"
		units = max(0, town.SupplyLot-p.Market().Stock(i.Demand))
		r.subtext = fmt.Sprintf("Keep at least %d crates of %s here until %s. Another lean season will close our warehouse.", town.SupplyLot, i.Demand, next)
		if h.Short >= town.ShortMonths {
			units = 0
			r.subtext = fmt.Sprintf("We’ll have to shut the warehouse on %s. Bring us %s next season so we can reopen.", review, i.Demand)
		}
	case h.Warehouse == town.Developed && gs.merchantDelivery:
		r.text = "A delivery for the warehouse"
		r.subtext = fmt.Sprintf("Can you spare %s before %s? Our warehouse keeps the %s dry until the next ship calls.", storesOf(i.Demand, need), next, i.Product)
		if need == 0 {
			r.subtext = fmt.Sprintf("That’s our %s for the month, Captain. We have %d crates of %s if you’re looking for a return cargo.", i.Demand, p.Market().Stock(i.Product), i.Product)
		}
	case h.Warehouse == town.Developed:
		r.text = "From the warehouse"
		buy, units = true, p.StillToLoad()
		if h.Quay == town.Developed {
			r.text = "Fresh cargo at the quay"
		}
		r.subtext = fmt.Sprintf("Our warehouse holds %d extra crates of %s.", town.ExtraStorage, i.Product)
		if n := units; n > 0 {
			r.subtext += fmt.Sprintf(" Can you take %d more before %s? Steady orders keep our dockhands busy.", n, next)
		} else {
			r.subtext += " We’ve shipped enough this month. Come back after " + next + " for the next lot."
		}
	default:
		verb := "open"
		r.text = "A warehouse for " + p.GetName()
		if h.Warehouse == town.Idle {
			verb = "reopen"
			r.text = "The warehouse stands empty"
		}
		switch {
		case h.Supplied+town.SeasonMonths-h.Months < town.SupplyMonths:
			units = 0
			r.subtext = fmt.Sprintf("Too few ships came this season. Bring us %s after %s so we can %s our warehouse.", i.Demand, review, verb)
		case h.Supplied >= town.SupplyMonths && !h.PreviousGood && h.Warehouse == town.Landing:
			units = 0
			r.subtext = fmt.Sprintf("We’re supplied for this season. Bring us %s again from %s. One more good season will pay for our warehouse.", i.Demand, review)
		case h.Supplied >= town.SupplyMonths:
			units = 0
			r.subtext = fmt.Sprintf("We have what we need. Our warehouse will %s on %s, with room for %d more crates of %s.", verb, review, town.ExtraStorage, i.Product)
		case need == 0:
			r.subtext = fmt.Sprintf("That’s our %s for the month. Leave it here until %s so it counts towards the warehouse.", i.Demand, next)
			if (h.PreviousGood || h.Warehouse == town.Idle) && h.Supplied+1 == town.SupplyMonths {
				r.subtext = fmt.Sprintf("That’s the last of it, Captain! Leave the %s here and we can %s the warehouse on %s.", i.Demand, verb, review)
			}
		default:
			r.subtext = fmt.Sprintf("We still need %s before %s to fill our warehouse order. Regular deliveries will help us %s a warehouse for our %s.", storesOf(i.Demand, need), next, verb, i.Product)
			if (h.PreviousGood || h.Warehouse == town.Idle) && h.Supplied+1 == town.SupplyMonths {
				r.subtext = fmt.Sprintf("If you sell us %s before %s, we can %s the warehouse on %s.", storesOf(i.Demand, need), next, verb, review)
				if next == review && gs.clock.Date().Day == economy.DaysPerMonth {
					r.subtext = fmt.Sprintf("If you sell us %s today, we can %s the warehouse on %s. We’ll have room for %d more crates of %s.", storesOf(i.Demand, need), verb, review, town.ExtraStorage, i.Product)
				}
			}
		}
	}
	if a := gs.shipment(p, buy, units); !a.disabled {
		r.buttons = []overlayAction{a}
	} else {
		r.detail = a.disabledReason
	}
	return r
}

// Group the storage sheds and the waterfront separately. Even the
// smallest settlement has enough frontage for both landmarks.
func (gs *GameState) drawDevelopedQuays(dst *ebiten.Image) {
	cx, cy := gs.world.LastCamera()
	for _, p := range gs.towns.GetTowns() {
		h := p.Harbour
		if h.Facilities == (town.Facilities{}) {
			continue
		}
		quay, tile := p.Waterfront()
		if h.Quay == town.Landing && h.DeepQuay == town.Landing {
			tile = p.GetPos()
		}
		x := int((float64(tile.X)+.5)*float64(window.CellSize) - cx)
		y := int((float64(tile.Y)+.5)*float64(window.CellSize) - cy)
		if !image.Pt(x, y).In(dst.Bounds().Inset(-95)) {
			continue
		}
		stone := nrgba(163, 151, 126, 255)
		dark := nrgba(39, 31, 25, 255)
		box := func(dx, dy, w, h int, c color.Color) {
			fillRect(dst, image.Rect(x+dx, y+dy, x+dx+w, y+dy+h), c)
		}
		if h.Warehouse != town.Landing {
			box(-22, -7, 44, 23, dark)
			box(-20, -6, 40, 19, nrgba(210, 160, 91, 255))
			for j := range 10 {
				box(-24+j*2, -8-j, 48-j*4, 2, nrgba(159, 64, 39, 255))
			}
			box(-7, -3, 14, 18, dark)
			if h.Warehouse == town.Developed {
				for _, dx := range []int{-16, 10} {
					box(dx, -2, 6, 7, colorBrassBright)
				}
				box(-6, 7, 9, 7, colorBrass)
			} else {
				box(-20, -3, 40, 12, dark)
				for j := range 3 {
					box(-18, 1+j*4, 36, 2, stone)
				}
			}
		}
		if h.Boatyard != town.Landing || h.Shipyard != town.Landing {
			// A hull on stocks. The larger yard adds a second slip.
			for i, state := range []town.Facility{h.Boatyard, h.Shipyard} {
				if state == town.Landing {
					continue
				}
				dx := -24 + i*24
				box(dx, -29, 22, 10, dark)
				if state == town.Developed {
					box(dx+2, -27, 18, 4, colorBrass)
					for j := range 4 {
						box(dx+3+j*5, -30, 2, 9, stone)
					}
				}
			}
		}
		if h.Quay == town.Landing && h.DeepQuay == town.Landing {
			continue
		}
		x += (quay.X - tile.X) * window.CellSize
		y += (quay.Y - tile.Y) * window.CellSize
		box(-28, 12, 56, 15, dark)
		for j := range 5 {
			box(-26+j*11, 15, 10, 9, stone)
		}
		box(-28, 12, 56, 3, colorText)
		for _, dx := range []int{-24, 19} {
			box(dx, 6, 6, 23, dark)
			box(dx, 6, 6, 3, colorBrassBright)
		}
		if h.Quay == town.Developed {
			for j := range 3 {
				box(-14+j*10, 8, 9, 9, dark)
				box(-13+j*10, 9, 7, 7, colorBrass)
			}
		}
		if h.DeepQuay != town.Developed {
			continue
		}
		if h.Warehouse != town.Landing && len(p.GetPositions()) == 1 {
			x += 21
			y -= 3
		}
		beam := func(ax, ay, bx, by int) {
			for _, width := range []float32{7, 3} {
				c := dark
				if width == 3 {
					c = nrgba(236, 172, 78, 255)
				}
				vector.StrokeLine(dst, float32(x+ax), float32(y+ay), float32(x+bx), float32(y+by), width, c, true)
			}
		}
		beam(-12, 10, -12, -25)
		beam(-12, 0, 9, -21)
		beam(-20, -21, 23, -21)
		box(15, -21, 2, 15, dark)
		box(9, -9, 14, 13, dark)
		box(11, -7, 10, 9, colorBrass)
		box(15, -7, 2, 9, colorBrassBright)
		vector.DrawFilledCircle(dst, float32(x-12), float32(y-26), 9, nrgba(255, 172, 43, 100), true)
		box(-15, -29, 6, 7, colorText)
	}
}
