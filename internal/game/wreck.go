package game

import (
	"fmt"
	"image"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/town"
	"pirate-wars/internal/window"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const wreckGold = 12

type wreck struct {
	light            *lighthouse
	port             string
	pos              common.Coordinates
	known, recovered bool
}

// Follow an open run of water from a berth. Keep wrecks away from
// docking prompts and each other, even where neighbouring bays overlap.
func (gs *GameState) placeWrecks() {
	ports := gs.towns.GetTowns()
	for i := range ports {
		port := &ports[i]
		if pos, ok := gs.wreckSite(port); ok {
			gs.wrecks = append(gs.wrecks, wreck{port: port.GetID(), pos: pos})
		}
	}
}

func (gs *GameState) wreckSite(port *town.Town) (common.Coordinates, bool) {
	var berths []common.Coordinates
	for _, tile := range port.GetPositions() {
		for _, dir := range common.Directions {
			p := common.AddDirection(tile, dir)
			if common.Inbounds(p) && gs.towns.AdjacentTown(p, gs.world) == port {
				berths = append(berths, p)
			}
		}
	}
	for _, distance := range []int{26, 20, 14} {
		for _, start := range berths {
			for _, dir := range common.Directions {
				if p, ok := gs.wreckRun(start, dir, distance); ok {
					return p, true
				}
			}
		}
	}
	return common.Coordinates{}, false
}

func (gs *GameState) wreckRun(p, dir common.Coordinates, distance int) (common.Coordinates, bool) {
	for range distance {
		p = common.AddDirection(p, dir)
		if !common.Inbounds(p) || !gs.world.IsPassableByBoat(p) {
			return p, false
		}
	}
	for _, port := range gs.towns.GetTowns() {
		if closeTo(p, port.GetPos(), 6) {
			return p, false
		}
	}
	for _, w := range gs.wrecks {
		if closeTo(p, w.pos, 8) {
			return p, false
		}
	}
	return p, true
}

func closeTo(a, b common.Coordinates, r int) bool {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx+dy*dy <= r*r
}

func (gs *GameState) localWreck() *wreck {
	if gs.dockTown != nil {
		for i := range gs.wrecks {
			w := &gs.wrecks[i]
			if w.port == gs.dockTown.GetID() && !w.recovered {
				return w
			}
		}
	}
	return nil
}

func (gs *GameState) plotWreck() {
	w := gs.localWreck()
	if w == nil || gs.dockPage != dockPageTavern {
		return
	}
	w.known = true
	gs.plotApproach(w.pos, "Wreck")
}

func (gs *GameState) plotApproach(p common.Coordinates, name string) {
	start := gs.player.GetPos()
	if common.IsPositionAdjacent(start, p) {
		gs.setNotice("Already alongside")
		return
	}
	if !closeTo(start, p, 55) {
		gs.setNotice(name + " · Approach within 55 tiles to plot")
		return
	}
	area := image.Rect(p.X-64, p.Y-64, p.X+65, p.Y+65).Intersect(image.Rect(0, 0, common.WorldCols, common.WorldRows))
	targets := make(map[common.Coordinates]bool)
	for _, dir := range common.Directions {
		at := common.AddDirection(p, dir)
		if common.Inbounds(at) && gs.world.IsPassableByBoat(at) {
			targets[at] = true
		}
	}
	route := gs.findPassage(gs.player.GetPos(), p, 1, targets, gs.course.Order == "Avoid", area, waterSteps)
	if len(route) == 0 {
		gs.setNotice(name + " · No clear approach")
		return
	}
	points := bends(start, route)
	if len(points) > maxWaypoints {
		gs.setNotice(name + " · Plot a shorter course")
		return
	}
	gs.clearCourse()
	for _, at := range points {
		gs.addWaypoint(at)
	}
	if gs.dockTown != nil {
		gs.setNotice("Wreck plotted · Leave port and press N to sail")
	} else {
		gs.setNotice(name + " plotted · N to sail")
	}
}

func (gs *GameState) nearbyWreck() *wreck {
	for i := range gs.wrecks {
		w := &gs.wrecks[i]
		if !w.recovered && (w.pos == gs.player.GetPos() || common.IsPositionAdjacent(w.pos, gs.player.GetPos())) {
			return w
		}
	}
	return nil
}

func (gs *GameState) salvage(w *wreck) {
	if gs.player.GetSail() != sailing.SailFurled {
		gs.showDiscoveryNotice()
		return
	}
	if gs.askBeforeBox(w) {
		return
	}
	first, _ := gs.shipmate()
	told := first != nil && !first.AmbitionDone && w == gs.firstWreck()
	w.recovered = true
	paid := gs.creditGold(wreckGold)
	gs.record(logEntry{Event: logEvent("Wreck off " + gs.towns.GetByID(w.port).GetName()), Gold: paid})
	defer gs.checkAim()
	defer gs.oneEvent("wreck")()
	gs.raised(w)
	gs.achieve(findWreck)
	msg := fmt.Sprintf("Strongbox · +%dg", paid)
	if l := w.light; l != nil && !l.visited {
		msg += " · " + l.name + " · M then L to plot"
	}
	gs.setNotice(msg)
	if told {
		gs.startScene(scene{Kind: wreckOpened})
	}
}

func (gs *GameState) drawWrecks(dst *ebiten.Image, chart image.Rectangle) {
	for _, w := range gs.wrecks {
		if w.recovered || (!w.known && !gs.survey.charted(w.pos)) {
			continue
		}
		p := gs.chartPoint(chart, w.pos)
		x, y := float32(p.X), float32(p.Y)
		vector.DrawFilledCircle(dst, x, y, 7, colorBgDeep, true)
		for _, d := range []float32{-4, 4} {
			vector.StrokeLine(dst, x-4, y-d, x+4, y+d, 2, colorBrassBright, true)
		}
	}
	for _, w := range append(slices.Clone(gs.sunk), gs.wreckage) {
		if w.Present {
			drawChartMark(dst, chart, gs.chartPoint(chart, w.Pos), gs.chartPoint(chart, gs.player.GetPos()), w.label(), false)
		}
	}
}

func (gs *GameState) drawWreckSites(dst *ebiten.Image) {
	cx, cy := gs.world.LastCamera()
	drawSite := func(pos common.Coordinates, label string, adrift bool) {
		x := int((float64(pos.X)+.5)*float64(window.CellSize) - cx)
		y := int((float64(pos.Y)+.5)*float64(window.CellSize) - cy)
		if !image.Pt(x, y).In(dst.Bounds()) {
			return
		}
		width := gfx.TextWidthFace(label, gfx.FaceSmall())/2 + 10
		fillRoundedRect(dst, image.Rect(x-width, y-42, x+width, y-18), 5, colorBgDeep)
		drawTextCentered(dst, label, x, y-40, gfx.FaceSmall(), colorBrassBright)
		if adrift {
			for _, at := range []image.Point{{-15, -8}, {2, -11}, {-5, 3}} {
				box := image.Rect(x+at.X, y+at.Y, x+at.X+12, y+at.Y+10)
				vector.DrawFilledRect(dst, float32(box.Min.X), float32(box.Min.Y), 12, 10, colorBrass, true)
				vector.StrokeRect(dst, float32(box.Min.X), float32(box.Min.Y), 12, 10, 2, colorBgDeep, true)
				vector.StrokeLine(dst, float32(box.Min.X), float32(box.Min.Y), float32(box.Max.X), float32(box.Max.Y), 1.5, colorBgDeep, true)
			}
			return
		}
		vector.StrokeLine(dst, float32(x-17), float32(y-5), float32(x+14), float32(y+7), 9, colorBgDeep, true)
		vector.StrokeLine(dst, float32(x), float32(y), float32(x+10), float32(y-17), 4, colorBrass, true)
		vector.StrokeLine(dst, float32(x-17), float32(y-7), float32(x+14), float32(y+5), 3, colorBrass, true)
	}
	for _, w := range gs.wrecks {
		if !w.recovered {
			drawSite(w.pos, "Wreck", false)
		}
	}
	for _, w := range append(slices.Clone(gs.sunk), gs.wreckage) {
		if w.Present {
			drawSite(w.Pos, w.label(), w.Adrift)
		}
	}
}
