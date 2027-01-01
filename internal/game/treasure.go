package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/window"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type treasure struct {
	pos                      common.Coordinates
	opened, marked, explored bool
}

const chestGold = 18

func (gs *GameState) buryTreasure() {
	for _, w := range gs.wrecks {
		if w.light == nil {
			continue
		}
		p, ok := gs.findShore(w.light.pos, 13, 28, func(p common.Coordinates) bool {
			if gs.world.GetPositionType(p) != common.TerrainTypeBeach {
				return false
			}
			for _, port := range gs.towns.GetTowns() {
				if closeTo(p, port.GetPos(), 12) {
					return false
				}
			}
			for _, other := range gs.wrecks {
				if closeTo(p, other.pos, 6) {
					return false
				}
				if l := other.light; l != nil && (closeTo(p, l.pos, 10) || l.cache != nil && closeTo(p, l.cache.pos, 8)) {
					return false
				}
			}
			return true
		})
		if ok {
			w.light.cache = &treasure{pos: p}
		}
	}
}

func (gs *GameState) treasureClue() *lighthouse {
	var best *lighthouse
	distance := 0
	for _, w := range gs.wrecks {
		l := w.light
		if l == nil || !l.visited || l.cache == nil || l.cache.opened {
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

func (l *lighthouse) directions() string {
	dx, dy := l.cache.pos.X-l.pos.X, l.cache.pos.Y-l.pos.Y
	x, y := "east", "south"
	if dx < 0 {
		dx, x = -dx, "west"
	}
	if dy < 0 {
		dy, y = -dy, "north"
	}
	if dx == 0 {
		return fmt.Sprintf("%d %s", dy, y)
	}
	if dy == 0 {
		return fmt.Sprintf("%d %s", dx, x)
	}
	return fmt.Sprintf("%d %s · %d %s", dx, x, dy, y)
}

func (gs *GameState) checkDigSite(at common.Coordinates, pixel *image.Point) bool {
	if h := gs.hideout; h.established() && at == h.Site {
		gs.plotApproach(h.Site, "Hideout")
		return true
	}
	for _, w := range gs.wrecks {
		l := w.light
		if l == nil || !l.visited || l.cache == nil || l.cache.opened {
			continue
		}
		// Some chart pixels represent several tiles. Arrow keys select an exact tile.
		if at == l.cache.pos || pixel != nil && gs.chartPoint(gs.chartWaterBounds(), l.cache.pos) == *pixel {
			l.cache.marked = true
			gs.plotApproach(l.cache.pos, "Treasure")
			return true
		}
	}
	return false
}

func (gs *GameState) nearbyChest() *treasure {
	for _, w := range gs.wrecks {
		if l := w.light; l != nil && l.cache != nil && l.cache.marked && !l.cache.opened && common.IsPositionAdjacent(gs.player.GetPos(), l.cache.pos) {
			return l.cache
		}
	}
	return nil
}

func (gs *GameState) dig(c *treasure) {
	if gs.player.GetSail() != sailing.SailFurled {
		gs.showDiscoveryNotice()
		return
	}
	c.opened = true
	paid := gs.creditGold(chestGold)
	gs.record(logEntry{Event: "Buried treasure", Gold: paid})
	gs.dugUp(c)
	gs.setNotice(fmt.Sprintf("Silver chest · +%dg · Enter to explore inland", paid))
}

func (gs *GameState) drawChests(dst *ebiten.Image, chart image.Rectangle) {
	cx, cy := gs.world.LastCamera()
	for _, w := range gs.wrecks {
		if w.light == nil || w.light.cache == nil {
			continue
		}
		c := w.light.cache
		isHideout := gs.hideout.established() && gs.hideout.Site == c.pos
		if !c.marked || c.opened && !isHideout {
			continue
		}
		p := gs.chartPoint(chart, c.pos)
		if chart.Empty() {
			p = image.Pt(int((float64(c.pos.X)+.5)*float64(window.CellSize)-cx), int((float64(c.pos.Y)+.5)*float64(window.CellSize)-cy))
			if !p.In(dst.Bounds()) {
				continue
			}
			fillRoundedRect(dst, image.Rect(p.X-43, p.Y-41, p.X+43, p.Y-16), 5, colorBgDeep)
			label := "Treasure"
			if isHideout {
				label = "Hideout"
			}
			drawTextCentered(dst, label, p.X, p.Y-39, gfx.FaceSmall(), colorBrassBright)
		}
		x, y := float32(p.X), float32(p.Y)
		vector.DrawFilledCircle(dst, x, y, 10, colorBgDeep, true)
		if isHideout {
			vector.StrokeCircle(dst, x, y, 7, 2, colorGood, true)
			if gs.hideoutFood() > 0 {
				vector.DrawFilledCircle(dst, x, y, 3, colorGood, true)
			}
			continue
		}
		for _, d := range []float32{-6, 6} {
			vector.StrokeLine(dst, x-6, y-d, x+6, y+d, 3, colorDanger, true)
		}
	}
}
