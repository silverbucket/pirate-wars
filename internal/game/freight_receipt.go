package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"pirate-wars/internal/gfx"

	"github.com/hajimehoshi/ebiten/v2"
)

// Only new runs carry a positive forecast. FoodStock follows a copy of
// the departure market as we open rations, never a second purchase.
type freightAccount struct {
	Forecast, FoodStock, Rations, Food, Wages, Withheld, News, OpeningArrears int
}

func (a freightAccount) valid(owed int) bool {
	return a == (freightAccount{}) || a.Forecast > 0 && a.OpeningArrears-a.Wages <= owed &&
		min(a.FoodStock, a.Rations, a.Food, a.Wages, a.Withheld, a.News, a.OpeningArrears) >= 0 &&
		max(a.Forecast, a.FoodStock, a.Rations, a.Food, a.Wages, a.Withheld, a.News, a.OpeningArrears) <= math.MaxInt/8
}

type freightResult struct {
	freightAccount
	net        int
	plan, cash string
}

func freightGain(amount int) string {
	if amount < 0 {
		return fmt.Sprintf("We lost %dg", -amount)
	}
	if amount == 0 {
		return "We broke even"
	}
	return fmt.Sprintf("We earned %dg", amount)
}

func (gs *GameState) settleFreight(r coastingRun, paid int) {
	a := r.Account
	margin := paid - r.cost()
	owed := gs.stores.Arrears
	wages := a.Wages + owed - a.OpeningArrears
	plan := fmt.Sprintf("We set out expecting %dg.", a.Forecast)
	if r.FirstSold && r.Last.Port != gs.dockTown.GetID() {
		plan = fmt.Sprintf("We expected %dg for both stops.", a.Forecast)
	}
	cash := fmt.Sprintf("Our purse went from %dg to %dg.", r.Purse, gs.hold.Gold)
	gs.freightResult = freightResult{a, margin - wages - a.Food, plan, cash}
	sale := fmt.Sprintf("Our %dg cargo fetched %dg.", r.cost(), paid+a.Withheld)
	if a.Withheld > 0 {
		sale += fmt.Sprintf(" We kept %dg after repaying %dg of rescue debt.", paid, a.Withheld)
		if gs.debt.Owed == 0 {
			sale += " That clears it."
		} else {
			sale += fmt.Sprintf(" We owe %dg more.", gs.debt.Owed)
		}
	}
	upkeep := ""
	if a.Withheld == 0 && wages+a.Food > 0 {
		upkeep = " " + freightGain(margin) + " before upkeep."
	}
	if a.Wages > 0 && a.OpeningArrears > 0 {
		upkeep += fmt.Sprintf(" We paid %dg in wages, including %dg in back pay.", a.Wages, a.OpeningArrears)
	} else if a.Wages > 0 {
		upkeep += fmt.Sprintf(" We paid the crew %dg.", a.Wages)
	}
	if owed > 0 {
		upkeep += fmt.Sprintf(" We still owe the crew %dg.", owed)
	}
	// Rations opened are valued at departure. Purchases and other cash
	// movements affect the purse independently of the cargo result.
	other := gs.hold.Gold - r.Purse - (margin - a.Wages + a.News)
	extra := ""
	if a.News > 0 {
		extra = fmt.Sprintf(" News earned %dg.", a.News)
	}
	if other < 0 {
		extra += fmt.Sprintf(" Other business took %dg from the purse.", -other)
	} else if other > 0 {
		extra += fmt.Sprintf(" Other business added %dg to the purse.", other)
	}
	gs.freightReceipt = sale + upkeep + extra
	gs.record(logEntry{Event: logEvent(sale)})
	gs.record(logEntry{Event: logEvent(cash + extra)})
	result := fmt.Sprintf("%s after %dg in wages and %dg in food.", freightGain(gs.freightResult.net), wages, a.Food)
	gs.record(logEntry{Event: logEvent(result + " " + plan)})
}

func (r freightResult) draw(dst *ebiten.Image) {
	var ink color.Color = colorGood
	if r.net <= 0 {
		ink = colorWarn
	}
	card := func(x int, icon menuIcon, title, detail string, accent color.Color) {
		y := canvas.Height - 255
		box := image.Rect(x, y, x+364, y+48)
		fillRoundedRect(dst, box, 6, nrgba(4, 22, 27, 240))
		strokeRoundedRect(dst, box, 6, 1, colorBrass)
		icon.draw(dst, x+5, y+3, 42)
		drawTextFace(dst, title, x+53, y+2, gfx.FaceTitle(), accent)
		drawTextFace(dst, detail, x+53, y+26, gfx.FaceHeading(), colorText)
	}
	card(266, coinIcon, freightGain(r.net)+" after upkeep.", r.plan, ink)
	if r.Rations == 0 {
		card(636, breadIcon, "We opened no rations.", "Food added nothing to our costs.", menuGold)
	} else {
		card(636, breadIcon, "We opened "+counted(r.Rations, "ration")+".", fmt.Sprintf("We counted %dg at departure prices.", r.Food), menuGold)
	}
}
