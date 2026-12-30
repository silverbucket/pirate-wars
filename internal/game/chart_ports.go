package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/town"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// warshipReach is the radius of a port's edge on the chart, or 0 for none. The
// rules count tiles as a square, so each circle keeps a promise. Anywhere inside
// an open port's edge its warships answer pirates. Anywhere outside a closed
// port's edge nobody comes after you. See navyTick and petitionPort.
func (gs *GameState) warshipReach(p *town.Town) float64 {
	if !gs.portClosed(p) {
		if rivalFlag(p.GetFlag()) == "" {
			return 0
		}
		return stationLimit
	}
	far, c := 0., p.GetPos()
	for _, at := range p.GetPositions() {
		dx, dy := math.Abs(float64(at.X-c.X)), math.Abs(float64(at.Y-c.Y))
		far = max(far, math.Hypot(dx+patrolRange, dy+patrolRange))
	}
	return far
}

// drawPortRims dots the reach of open ports. A closed port gets a solid red
// line with teeth pointing in, so it reads without colour too. Both keep to
// charted water, which leaves an unseen coast hidden.
func (gs *GameState) drawPortRims(dst *ebiten.Image, chart image.Rectangle) {
	tile := float64(chart.Dx()) / float64(gs.world.Sea().Side)
	ports := gs.towns.GetTowns()
	for i := range ports {
		c, r := ports[i].GetPos(), gs.warshipReach(&ports[i])
		closed := gs.portClosed(&ports[i])
		mid := gs.chartPoint(chart, c)
		if gs.linePort() == &ports[i] && gs.survey.charted(c) {
			ink := colorGood
			if gs.onStation(&ports[i]) {
				ink = colorDanger
			}
			r := float32((lineRadius + .5) * tile)
			vector.StrokeRect(dst, float32(mid.X)-r, float32(mid.Y)-r, 2*r, 2*r, 2, ink, true)
		}
		n := int(2 * math.Pi * r * tile / 4.5) // One dot or tooth every 4.5 pixels.
		spot := func(turn, r float64) (x, y float32) {
			sin, cos := math.Sincos(2 * math.Pi * turn / float64(n))
			return float32(float64(mid.X) + r*tile*cos), float32(float64(mid.Y) + r*tile*sin)
		}
		for k := range n {
			sin, cos := math.Sincos(2 * math.Pi * float64(k) / float64(n))
			at := common.Coordinates{X: c.X + int(math.Round(r*cos)), Y: c.Y + int(math.Round(r*sin))}
			if !common.Inbounds(at) || !gs.survey.charted(at) || !gs.world.IsPassableByBoat(at) {
				continue
			}
			x, y := spot(float64(k), r)
			if !closed {
				vector.DrawFilledCircle(dst, x, y, .9, rimInk, true)
				continue
			}
			x0, y0 := spot(float64(k)-.5, r)
			x1, y1 := spot(float64(k)+.5, r)
			vector.StrokeLine(dst, x0, y0, x1, y1, 1.5, colorDanger, true)
			x1, y1 = spot(float64(k), r-4/tile)
			vector.StrokeLine(dst, x, y, x1, y1, 1, colorDanger, true)
		}
	}
}

var rimInk = nrgba(249, 217, 155, 170)

func portFlagRect(chart image.Rectangle, foot image.Point) image.Rectangle {
	r := image.Rect(foot.X+1, foot.Y-17, foot.X+16, foot.Y-6)
	if r.Max.X >= chart.Max.X {
		r = r.Sub(image.Pt(16, 0)) // Fly it the other way at the edge.
	}
	return r
}

// drawPortFlag plants a nation's colours at a port, with the badge its ships
// carry on their sails. See badge in internal/world/ship.go.
func drawPortFlag(dst *ebiten.Image, chart image.Rectangle, foot image.Point, flag string) {
	i := factionIndex(flag)
	if i < 0 {
		return
	}
	r := portFlagRect(chart, foot)
	fillRect(dst, r.Inset(-1), colorBgDeep)
	fillRect(dst, image.Rect(foot.X, r.Min.Y-1, foot.X+1, foot.Y), colorText)
	drawFlagCloth(dst, r.Min, i, 1)
}

// The quay flies the same colours and badge as the port on the chart.
func drawFlagCloth(dst *ebiten.Image, at image.Point, i, scale int) {
	if i < 0 {
		return
	}
	flag := common.Flags[i].Name
	r := image.Rectangle{Min: at, Max: at.Add(image.Pt(15, 11).Mul(scale))}
	cloth, ink := common.Flags[i].Color, color.Color(color.RGBA{255, 248, 222, 255})
	if flag == "Pirate" {
		cloth = color.RGBA{38, 40, 46, 255}
	}
	fillRect(dst, r, cloth)
	s := float32(scale)
	x, y := float32(r.Min.X)+7.5*s, float32(r.Min.Y)+5.5*s
	line := func(x1, y1, x2, y2 float32) { vector.StrokeLine(dst, x+x1*s, y+y1*s, x+x2*s, y+y2*s, 2*s, ink, true) }
	switch flag {
	case "Pirate":
		vector.DrawFilledCircle(dst, x, y-s, 3*s, ink, true)
		fillRect(dst, image.Rect(6*scale, 5*scale, 9*scale, 8*scale).Add(at), ink)
		for _, eye := range []int{5, 8} {
			fillRect(dst, image.Rect(eye*scale, 3*scale, (eye+1)*scale, 4*scale).Add(at), cloth)
		}
	case "English":
		line(-7.5, 0, 7.5, 0)
		line(0, -5.5, 0, 5.5)
	case "French":
		line(-4, 0, 0, -4)
		line(0, -4, 4, 0)
		line(4, 0, 0, 4)
		line(0, 4, -4, 0)
	case "Dutch":
		line(-6, -4.5, 6, 4.5)
		line(-6, 4.5, 6, -4.5)
	case "Spanish":
		ink = colorBgDeep
		line(-7.5, -2.5, 7.5, -2.5)
		line(-7.5, 2.5, 7.5, 2.5)
	}
}

// placePortNames finds room for each port's name beside its dot, clear of the
// other names, dots and flags and anything else blocked.
func placePortNames(chart image.Rectangle, ports []image.Point, names []string, f text.Face, blocked ...image.Rectangle) []image.Rectangle {
	for _, p := range ports {
		blocked = append(blocked, portFlagRect(chart, p).Inset(-1), image.Rect(p.X-5, p.Y-5, p.X+5, p.Y+5))
	}
	h := gfx.TextHeightFace(f)
	out := make([]image.Rectangle, len(ports))
	overlap := func(r image.Rectangle, i int) (n int) {
		for _, b := range blocked {
			hit := r.Intersect(b)
			n += hit.Dx() * hit.Dy()
		}
		for j, b := range out {
			if j != i { // Two names on top of each other are the worst to read.
				hit := r.Intersect(b)
				n += 50 * hit.Dx() * hit.Dy()
			}
		}
		return n
	}
	// Later passes let early names make way for the ones placed after them.
	for range 3 {
		for i, p := range ports {
			w, least := gfx.TextWidthFace(names[i], f), math.MaxInt
			for _, at := range []image.Point{
				{X: p.X + 10, Y: p.Y - 4}, {X: p.X - w - 10, Y: p.Y - h/2},
				{X: p.X - w/2, Y: p.Y + 6}, {X: p.X + 4, Y: p.Y + 6}, {X: p.X - w - 4, Y: p.Y + 6},
				{X: p.X - w - 4, Y: p.Y - h - 4}, {X: p.X - w/2, Y: p.Y - h - 18},
				{X: p.X + 22, Y: p.Y - h/2}, {X: p.X - w - 22, Y: p.Y - h/2},
			} {
				r := image.Rect(0, 0, w, h).Add(at)
				if n := overlap(r, i); r.In(chart) && n < least {
					out[i], least = r, n
				}
			}
		}
	}
	return out
}

func drawPortName(dst *ebiten.Image, at image.Point, name string, f text.Face, ink color.Color) {
	for _, d := range []image.Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		drawTextFace(dst, name, at.X+d.X, at.Y+d.Y, f, menuInk)
	}
	drawTextFace(dst, name, at.X, at.Y, f, ink)
}

// watersNote says what pirates can do in a stretch of sea, and portWaters what
// a port's warships do for you. The chart no longer shows either as a colour.
func (gs *GameState) watersNote(at common.Coordinates) string {
	if gs.sheltered(at) {
		return "Pirates never attack here."
	}
	return "Pirates can rob you here."
}

func (gs *GameState) portWaters(p *town.Town) string {
	flag := p.GetFlag()
	switch {
	case gs.portClosed(p) && gs.standing(flag).Patrolled:
		return "Closed to you. They won’t send another warship after you."
	case gs.portClosed(p):
		return "Closed to you. Stay outside the red edge or a warship chases you."
	case p == gs.linePort():
		return gs.lineWarning(p)
	case rivalFlag(flag) == "":
		return "No warship comes from this port if pirates attack you."
	case gs.portProtects(p, gs.player.GetID()):
		return "A warship comes if pirates attack you inside the dotted edge."
	}
	return fmt.Sprintf("At %s +%d a warship comes if pirates attack you inside the dotted edge.", flag, protectorStanding)
}

// drawWaters tells you about the water under the cursor, marked port or ship.
func (gs *GameState) drawWaters(dst *ebiten.Image, cx int) {
	label, at := "Your ship is in", gs.player.GetPos()
	var port *town.Town
	if gs.chartCursor != nil {
		label, at = "The cursor is in", *gs.chartCursor
		if !gs.survey.charted(at) {
			at = surveySample(at)
		}
	} else if port = gs.markedPort(); port != nil {
		label, at = port.GetName()+" is in", port.GetPos()
	}
	zone := gs.zoneAt(at)
	if zone == unzoned {
		return
	}
	drawTextCentered(dst, label, cx, 16, gfx.FaceMedium(), menuGold)
	drawTextCentered(dst, zoneNames[zone], cx, 36, gfx.FaceHeading(), colorText)
	drawTextCentered(dst, gs.watersNote(at), cx, 60, gfx.FaceMedium(), colorText)
	// Warships have no pirates to chase near a sheltered port.
	if port != nil && (gs.portClosed(port) || port == gs.linePort() || !gs.sheltered(at)) {
		for i, line := range wrapTextPixels(gs.portWaters(port), 172, gfx.FaceMedium()) {
			drawTextCentered(dst, line, cx, 84+i*18, gfx.FaceMedium(), colorText)
		}
	}
}

var zoneNames = [...]string{homeWaters: "home waters", tradeLanes: "the trade lanes", pirateWaters: "pirate waters"}
