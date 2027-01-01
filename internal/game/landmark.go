package game

import (
	"image"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/window"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type lighthouse struct {
	pos     common.Coordinates
	name    string
	visited bool
	cache   *treasure
}

// Search outward through connected water. A lighthouse in the wreck's
// papers must have a reachable approach on the same side of the coast.
func (gs *GameState) findLight(w *wreck) *lighthouse {
	p, ok := gs.findShore(w.pos, 19, 36, gs.lightSite)
	if !ok {
		return nil
	}
	return &lighthouse{pos: p, name: gs.towns.GetByID(w.port).GetName() + " Light"}
}

func (gs *GameState) findShore(start common.Coordinates, minDistance, steps int, accept func(common.Coordinates) bool) (common.Coordinates, bool) {
	type step struct {
		at       common.Coordinates
		distance int
	}
	queue := []step{{start, 0}}
	seen := map[common.Coordinates]bool{start: true}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		for _, dir := range common.Directions {
			p := common.AddDirection(s.at, dir)
			if !common.Inbounds(p) || seen[p] {
				continue
			}
			seen[p] = true
			if gs.world.IsPassableByBoat(p) {
				if s.distance < steps {
					queue = append(queue, step{p, s.distance + 1})
				}
				continue
			}
			if !closeTo(p, start, minDistance) && accept(p) {
				return p, true
			}
		}
	}
	return common.Coordinates{}, false
}

func (gs *GameState) lightSite(p common.Coordinates) bool {
	if gs.world.GetPositionType(p) != common.TerrainTypeBeach {
		return false
	}
	for _, port := range gs.towns.GetTowns() {
		if closeTo(p, port.GetPos(), 15) {
			return false
		}
	}
	for _, w := range gs.wrecks {
		if closeTo(p, w.pos, 10) || w.light != nil && closeTo(p, w.light.pos, 18) {
			return false
		}
	}
	return true
}

func (gs *GameState) sightLights() {
	for _, w := range gs.wrecks {
		l := w.light
		if l == nil || l.visited || !common.IsPositionAdjacent(gs.player.GetPos(), l.pos) {
			continue
		}
		l.visited = true
		told := gs.oneEvent("light " + w.port)
		gs.chartedLight(&w)
		gs.achieve(chartLight)
		told()
		gs.surveyRadius(l.pos, 12)
		gs.record(logEntry{Event: logEvent(l.name + " · Coast surveyed")})
		msg := l.name + " · Coast surveyed · M for chart"
		if l.cache != nil {
			msg = l.name + " · Treasure clue · M then G"
		}
		gs.interrupt(Stop{Reason: stopNews, Text: msg})
	}
}

func (gs *GameState) nearestLight() *lighthouse {
	var best *lighthouse
	distance := 0
	for _, w := range gs.wrecks {
		l := w.light
		if l == nil || l.visited || !w.recovered {
			continue
		}
		pos := gs.player.GetPos()
		dx, dy := pos.X-l.pos.X, pos.Y-l.pos.Y
		if d := dx*dx + dy*dy; best == nil || d < distance {
			best, distance = l, d
		}
	}
	return best
}

func (gs *GameState) plotLight(l *lighthouse) {
	if l == nil {
		return
	}
	gs.plotApproach(l.pos, l.name)
}

func (gs *GameState) visibleLight(w wreck) bool {
	return w.light != nil && (w.recovered || gs.survey.charted(w.light.pos))
}

func (gs *GameState) lightAt(chart image.Rectangle, p image.Point) *lighthouse {
	for _, w := range gs.wrecks {
		if gs.visibleLight(w) {
			delta := p.Sub(gs.chartPoint(chart, w.light.pos))
			if delta.X*delta.X+delta.Y*delta.Y <= 7*7 {
				return w.light
			}
		}
	}
	return nil
}

func (gs *GameState) drawLights(dst *ebiten.Image, chart image.Rectangle) {
	for _, w := range gs.wrecks {
		l := w.light
		if !gs.visibleLight(w) {
			continue
		}
		p := gs.chartPoint(chart, l.pos)
		ink := colorBrassBright
		if l.visited {
			ink = colorGood
		}
		vector.DrawFilledCircle(dst, float32(p.X), float32(p.Y), 7, colorBgDeep, true)
		drawTriangle(dst, float32(p.X), float32(p.Y-6), float32(p.X-4), float32(p.Y+4), float32(p.X+4), float32(p.Y+4), ink)
	}
}

func (gs *GameState) drawLighthouses(dst *ebiten.Image) {
	cx, cy := gs.world.LastCamera()
	for _, w := range gs.wrecks {
		l := w.light
		if l == nil {
			continue
		}
		x := int((float64(l.pos.X)+.5)*float64(window.CellSize) - cx)
		y := int((float64(l.pos.Y)+.5)*float64(window.CellSize) - cy)
		if !image.Pt(x, y).In(dst.Bounds()) {
			continue
		}
		fillRoundedRect(dst, image.Rect(x-16, y+11, x+17, y+18), 3, colorBgDeep)
		fillRect(dst, image.Rect(x-10, y-19, x+11, y+12), colorText)
		fillRect(dst, image.Rect(x-10, y-9, x+11, y-1), colorDanger)
		fillRect(dst, image.Rect(x-4, y+4, x+4, y+12), colorBgDeep)
		fillRect(dst, image.Rect(x-13, y-22, x+14, y-18), colorBgDeep)
		fillRect(dst, image.Rect(x-7, y-33, x+8, y-22), colorBrassBright)
		drawTriangle(dst, float32(x), float32(y-43), float32(x-12), float32(y-32), float32(x+12), float32(y-32), colorDanger)
		width := gfx.TextWidthFace(l.name, gfx.FaceSmall())/2 + 8
		fillRoundedRect(dst, image.Rect(x-width, y-70, x+width, y-46), 5, colorBgDeep)
		drawTextCentered(dst, l.name, x, y-68, gfx.FaceSmall(), colorBrassBright)
	}
}
