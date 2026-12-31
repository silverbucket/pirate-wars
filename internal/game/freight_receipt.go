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
	Forecast, FoodStock, Rations, Food, Wages, Withheld, News int
}

func (a freightAccount) valid() bool {
	return a == (freightAccount{}) || a.Forecast > 0 &&
		min(a.FoodStock, a.Rations, a.Food, a.Wages, a.Withheld, a.News) >= 0 &&
		max(a.Forecast, a.FoodStock, a.Rations, a.Food, a.Wages, a.Withheld, a.News) <= math.MaxInt/8
}

type freightResult struct {
	freightAccount
	net  int
	plan string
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
	// Like the forecast, count all wages due, even if the purse ran dry.
	owed := gs.stores.Arrears
	plan := fmt.Sprintf("We set out expecting %dg.", a.Forecast)
	if r.FirstSold && r.Last.Port != gs.dockTown.GetID() {
		plan = fmt.Sprintf("We expected %dg for both stops.", a.Forecast)
	}
	gs.freightResult = freightResult{a, margin - a.Wages - owed - a.Food, plan}
	sale := fmt.Sprintf("Our %dg cargo fetched %dg.", r.cost(), paid+a.Withheld)
	if a.Withheld > 0 {
		sale += fmt.Sprintf(" The harbour took %dg for our rescue.", a.Withheld)
	}
	upkeep := ""
	if a.Wages+owed+a.Food > 0 {
		upkeep = " " + freightGain(margin) + " before upkeep."
	}
	if a.Wages > 0 {
		upkeep += fmt.Sprintf(" We paid the crew %dg.", a.Wages)
	}
	if owed > 0 {
		upkeep += fmt.Sprintf(" We still owe the crew %dg.", owed)
	}
	cash := fmt.Sprintf("Our purse went from %dg to %dg.", r.Purse, gs.hold.Gold)
	if a.News > 0 {
		cash = fmt.Sprintf("News brought in %dg. ", a.News) + cash
	}
	gs.freightReceipt = sale + upkeep + " " + cash
	gs.record(logEntry{Event: logEvent(sale)})
	gs.record(logEntry{Event: logEvent(cash)})
	result := fmt.Sprintf("%s after %dg in wages and %dg in food.", freightGain(gs.freightResult.net), a.Wages+owed, a.Food)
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
		card(636, breadIcon, "We opened "+counted(r.Rations, "ration")+".", fmt.Sprintf("That food was worth %dg at departure.", r.Food), menuGold)
	}
}
