package game

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"
)

func (gs *GameState) drawMerchantSight(dst *ebiten.Image) bool {
	if ViewType == world.ViewTypeExamine && gs.company.hasGlass() {
		n := gs.npcs.GetByID(ExamineData.GetFocusedEntity().GetID())
		if n != nil && n.GetType() == "NPC" && n.LoadSize() > 0 {
			gs.drawBill(dst, n)
		}
	}
	if ViewType != world.ViewTypeMainMap || gs.siege.Run.Ship == "" || !gs.siegePending() || gs.pirate == nil {
		return false
	}
	p := gs.pirate
	n := gs.npcs.GetByID(p.Target)
	if !gs.onRun(n) || gs.pirateRange() > flagRange || (p.Mode != "close" && p.Mode != "signal") {
		return false
	}
	if gs.activeNotice() != "" && gs.heldNotice != "" && p.Mode != "signal" {
		return false
	}
	r := siegePanel()
	r.Max.Y -= 27
	drawDropShadow(dst, r, 9)
	drawCard(dst, r, 9, colorNoticeBg, colorBrass)
	x, y := r.Min.X+235, r.Min.Y+13
	drawRun(dst, image.Rect(r.Min.X+14, y, x-17, r.Max.Y-14), 0, 0)
	title := p.surname() + " is closing on " + n.GetName()
	order := "Come alongside " + n.GetName() + " to hail her before Crane stops her."
	if n.Response() != npc.NoDemand {
		order = "Stay close. Hail Crane when he stops " + n.GetName() + "."
	} else if gs.hailTarget() == n {
		order = "Hail " + n.GetName() + " now, or wait for Crane to stop her."
	}
	if powder(n) < 2 {
		title = p.surname() + " is breaking off"
		order = "Sell your powder at Coral Gate before the garrison counts its stores."
	} else if p.Mode == "signal" {
		title = p.surname() + " has stopped " + n.GetName()
		order = "Get alongside " + p.surname() + " and hail him to draw him off."
		if gs.canDivertPirate() {
			order = "Draw Crane off now or risk losing " + crates(p.share(powder(n))) + "."
		}
		drawProgressBar(dst, image.Rect(x, y+128, r.Max.X-20, y+134), float64(p.ResolveTick-gs.clock.CurrentTick())/signalTicks, colorWarn)
	}
	drawTextFace(dst, title, x, y, gfx.FaceTitle(), menuGold)
	if gs.paused {
		drawTextRight(dst, "Paused", r.Max.X-20, y+3, gfx.FaceHeading(), colorWarn)
	}
	drawTextFace(dst, gs.runForecast(), x, y+34, gfx.FaceMedium(), colorText)
	line := "A fight takes two days. "
	if powder(n) < 2 {
		line = ""
	}
	ink := colorWarn
	if gs.mealsLeft() > 0 {
		ink = colorGood
	}
	drawTextFace(dst, line+gs.foodIssue(gs.rations()), x, y+57, gfx.FaceMedium(), ink)
	drawDivider(dst, x, r.Max.X-68, r.Max.X-20, colorBrassDim)
	if gs.paused {
		order += " Resume to sail."
	}
	drawTextFace(dst, order, x, y+94, gfx.FaceHeading(), menuGold)
	return true
}

func (gs *GameState) drawBill(dst *ebiten.Image, n *npc.Npc) {
	port, ok := n.DestinationTown()
	if !ok {
		return
	}
	report, known := gs.sightings[port.GetID()]
	known = known && gs.newsAge(report) < npc.StaleNews
	eta := "Passage uncertain"
	if n.Waiting() {
		eta = "Waiting for passage"
	} else if port.Alongside(n.GetPos()) {
		eta = "Unloading"
	} else if ticks, ok := n.PassageTicks(gs.sailingCfg, gs.economyCfg, gs.wind, gs.world.IsPassableByBoat); ok {
		eta = "About " + economy.CountDays(economy.Days(ticks)) + " in this wind"
	}
	m := report.Market(gs.economyCfg)
	r := image.Rect(80, viewportRect.Max.Y-235, viewportRect.Max.X-80, viewportRect.Max.Y-40)
	if gs.world.LastShipCenter(n).Y > r.Min.Y-42 {
		r = r.Add(image.Pt(0, 40-r.Min.Y))
	}
	drawDropShadow(dst, r, 10)
	drawCard(dst, r, 10, colorNoticeBg, colorBrass)
	x, y := r.Min.X+22, r.Min.Y+16
	drawTextFace(dst, truncateText(n.GetName()+"  →  "+port.GetName(), r.Dx()-315, gfx.FaceTitle()), x, y, gfx.FaceTitle(), menuGold)
	drawTextRight(dst, eta, r.Max.X-22, y+4, gfx.FaceHeading(), colorText)
	drawDivider(dst, x, r.Max.X-22, y+35, colorBrassDim)
	type lot struct {
		icon      menuIcon
		name, bid string
	}
	var lots []lot
	for i, count := range n.Manifest() {
		if count == 0 {
			continue
		}
		g := economy.Good(i)
		bid := "No recent offer"
		if known && slices.Contains(report.Goods(), g) {
			hold := economy.NewCargoHold(n.Manifest().Used())
			hold.Add(g, count)
			gold := 0
			economy.SellToTown(&m, &hold, &gold, gs.economyCfg, g, count)
			bid = fmt.Sprintf("About %dg on %s", gold, careerDate(report.Tick).DayMonth())
		}
		lots = append(lots, lot{cargoIcon(g), fmt.Sprintf("%d %s", count, g.Label()), bid})
	}
	if c := n.Parcel(); c.Space() > 0 {
		lots = append(lots, lot{purseIcon, sentence(c.Kind), fmt.Sprintf("%dg in %s", parcelBid(c, port.GetID()), port.GetName())})
	}
	width := (r.Dx() - 44) / max(1, len(lots))
	for i, l := range lots {
		at := x + i*width
		l.icon.draw(dst, at, y+52, 42)
		drawTextFace(dst, truncateText(l.name, width-52, gfx.FaceHeading()), at+51, y+49, gfx.FaceHeading(), menuGold)
		drawTextFace(dst, truncateText(l.bid, width-52, gfx.FaceMedium()), at+51, y+73, gfx.FaceMedium(), colorText)
	}
	drawDivider(dst, x, r.Max.X-22, y+112, colorBrassDim)
	line := fmt.Sprintf("%s sails under the %s flag with %d hands.", n.GetName(), n.GetFlag(), n.TraderHands())
	if gs.onRun(n) {
		line = gs.runForecast()
	}
	drawTextFace(dst, line, x, y+132, gfx.FaceHeading(), colorText)
}
