package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/window"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const lineSlowdown = 5

// Only the winning stop gets to give orders. A wreck or a fight can
// supersede the blockade without leaving a stale button on the map.
type lineEvent uint8

const (
	brigTurns lineEvent = iota + 1
	lineSearch
	runnerLanded
	runnerCaught
	lineArrival
	lineLoss
)

func (gs *GameState) visibleRunner() *npc.Npc {
	r := gs.lineRunner()
	if r == nil || gs.rangeTo(r) > loadRange || !gs.openWater(gs.player.GetPos(), r.GetPos()) {
		return nil
	}
	return r
}

func (gs *GameState) lineClose() bool {
	p := gs.linePort()
	if p == nil || gs.months.remaining > 0 || gs.resting() || gs.pursuit.Mode != 0 || gs.chaser() != nil {
		return false
	}
	l := gs.navy.Line
	if tilesApart(gs.player.GetPos(), p.GetPos()) > stationLimit {
		return false
	}
	return l.Inbound || gs.visibleRunner() != nil || (gs.onStation(p) && gs.navyRange() <= flagRange && gs.hold.Cargo.Amount(l.Good) > 0 && !p.Alongside(gs.player.GetPos()))
}

func (gs *GameState) showLineShips() bool {
	return ViewType == world.ViewTypeMainMap && gs.navy != nil && gs.navy.Line.Port != "" && (gs.lineClose() || gs.paused && gs.lineReport != 0 && gs.heldNotice != "")
}

func (gs *GameState) linePanelVisible() bool {
	if !gs.showLineShips() {
		return false
	}
	if gs.paused && gs.heldNotice != "" {
		return gs.lineReport != 0
	}
	return gs.activeNotice() == "" && gs.adjacentDockTown() == nil
}

type helmBrief struct {
	title, body string
	icon        menuIcon
	ink         color.Color
	order, key  string
}

func (gs *GameState) lineBrief() helmBrief {
	n := gs.navy
	l := n.Line
	p := gs.towns.GetByID(l.Port)
	report := strings.TrimSuffix(gs.heldNotice, " · Space to resume")
	if gs.paused && report != "" {
		switch gs.lineReport {
		case runnerLanded:
			return helmBrief{"Relief reached " + p.GetName(), report, shipIcon, colorGood, "", ""}
		case runnerCaught:
			return helmBrief{"The brig took the cargo", report, anchorIcon, colorDanger, "", ""}
		case lineLoss:
			return helmBrief{"Your cargo was seized", report, anchorIcon, colorDanger, "", ""}
		case lineArrival:
			b := helmBrief{"You ran the blockade", report, shipIcon, colorGood, "", ""}
			if !gs.portClosed(p) {
				b.order, b.key = "Dock", "Enter"
			}
			return b
		}
	}
	if l.Inspection > 0 {
		if gs.player.GetSail() == sailing.SailFurled {
			return helmBrief{"Sails furled", fmt.Sprintf("The %s will take your %s when you resume. Set full sail to try to escape.", n.flag, l.Good), anchorIcon, colorWarn, "Full sail", "1"}
		}
		left := gs.searchSeconds()
		b := helmBrief{"The brig is alongside", fmt.Sprintf("Break away in %.1f seconds or lose your %s. Furl your sails to surrender.", left, l.Good), anchorIcon, colorDanger, "Furl sails", "3"}
		if gs.breaksContact(0) {
			b.body = fmt.Sprintf("Hold this course to break away. You have %.1f seconds before the brig takes your %s.", left, l.Good)
			return b
		}
		if gs.breaksContact(-1) {
			b.order, b.key = "Turn left", "A"
		} else if gs.breaksContact(1) {
			b.order, b.key = "Turn right", "D"
		} else {
			return b
		}

		b.body = fmt.Sprintf("%s to escape. You have %.1f seconds before the brig takes your %s. Furl your sails to surrender.", b.order, left, l.Good)
		return b
	}
	if l.Cleared {
		return helmBrief{"Passage granted", "Your Harbour Protector papers cleared this crossing. You can sail into port.", scrollIcon, colorGood, "", ""}
	}
	if !gs.onStation(p) {
		body := "The brig is outside the buoys. The channel is open."
		if l.DrewOff {
			body = "You drew the brig past the buoys. The channel is open."
		}
		return helmBrief{"A gap in the blockade", body, sailIcon, colorGood, "", ""}
	}
	if r := gs.visibleRunner(); r != nil {
		name := firstName(r.GetName())
		if gs.hold.Cargo.Amount(l.Good) == 0 {
			return helmBrief{"A blockade runner", fmt.Sprintf("%s is carrying %s to %s. The brig is trying to intercept the shipment.", name, l.Good, p.GetName()), shipIcon, menuGold, "", ""}
		}
		if gs.player.GetSail() == sailing.SailFurled {
			return helmBrief{"The runner is exposed", fmt.Sprintf("Set sail and cross the red line to draw the brig away from %s.", name), sailIcon, colorWarn, "Full sail", "1"}
		}
		if l.Inbound {
			if gs.sailingOut() {
				return helmBrief{"Keep her chasing you", fmt.Sprintf("Hold this course beyond the buoys. %s needs the brig out of the channel.", name), wheelIcon, colorGood, "", ""}
			}
			body := fmt.Sprintf("Turn across the red buoys to give %s a way through. Watch the blue course line.", name)
			if gs.turnOut(-1) {
				return helmBrief{"The brig is after you", fmt.Sprintf("Turn left past the red buoys. Pull the brig out of %s’s path.", name), wheelIcon, colorWarn, "Turn left", "A"}
			}
			if gs.turnOut(1) {
				return helmBrief{"The brig is after you", fmt.Sprintf("Turn right past the red buoys. Pull the brig out of %s’s path.", name), wheelIcon, colorWarn, "Turn right", "D"}
			}
			return helmBrief{"The brig is after you", body, wheelIcon, colorWarn, "", ""}
		}
		return helmBrief{"Cover " + name, fmt.Sprintf("The brig will seize %s’s %s. Cross the red line to get the guard to chase you.", name, l.Good), shipIcon, menuGold, "Furl sails", "3"}
	}
	if l.Rewarded {
		return helmBrief{"The brig is on watch", fmt.Sprintf("You already relieved %s. The %s can still seize your %s.", p.GetName(), n.flag, l.Good), anchorIcon, colorWarn, "", ""}
	}
	return helmBrief{"Run the blockade", fmt.Sprintf("The %s want your %s. Slip past the brig and sell %d crates at %s.", n.flag, l.Good, reliefLot-l.Sold, p.GetName()), sailIcon, menuGold, "", ""}
}

func (gs *GameState) searchSeconds() float64 {
	remaining := float64(gs.navy.Line.Inspection)*gs.sailingCfg.TickDuration().Seconds() - float64(gs.tickProgress)/(1000*float64(ebiten.TPS()))
	return max(0, remaining*lineSlowdown)
}

// The guard holds position throughout a search. Crossing the first tile
// outside its reach cancels the search before it can take the cargo.
func (gs *GameState) breaksContact(turn float64) bool {
	for _, at := range gs.linePath(turn) {
		if at == gs.navy.GetPos() {
			return false
		}
		if tilesApart(at, gs.navy.GetPos()) > 1 {
			return true
		}
	}
	return false
}

// Test a helm order on a copy so the bearing guide and the actual
// steering both carry the distance already sailed into the new tack.
func (gs *GameState) linePath(turn float64) []common.Coordinates {
	if !gs.manual() || gs.player.GetSail() == sailing.SailFurled {
		return nil
	}
	h := gs.helm
	angle := gs.bearing()
	x, y := courseVector(angle)
	angle += turn * markAngle
	u, v := courseVector(angle)
	progress := gs.player.Navigation().Progress
	h.ErrorX += progress * (x - u)
	h.ErrorY += progress * (y - v)
	at := gs.player.GetPos()
	var route []common.Coordinates
	for range 4 {
		at = common.AddDirection(at, h.step(angle))
		if !gs.world.InOcean(at) {
			break
		}
		route = append(route, at)
	}
	return route
}

func (gs *GameState) turnOut(turn float64) bool {
	p := gs.linePort()
	for _, at := range gs.linePath(turn) {
		if tilesApart(at, p.GetPos()) > lineRadius {
			return true
		}
	}
	return false
}

func (gs *GameState) sailingOut() bool {
	return tilesApart(gs.player.GetPos(), gs.linePort().GetPos()) > lineRadius || gs.turnOut(0)
}

func (gs *GameState) linePanel() image.Rectangle {
	v := overlayRegion().Inset(16)
	w := min(373, v.Dx()-10)
	x := v.Min.X
	// Leave the captain and the waypoint visible on either tack.
	if gs.world.LastShipCenter(gs.player).X < w+58 {
		x = v.Max.X - w
	}
	return image.Rect(x, v.Max.Y-209, x+w, v.Max.Y)
}

func (gs *GameState) lineButtons(b helmBrief) []button {
	box := gs.linePanel()
	left := box.Min.X + 17
	y := box.Max.Y - 53
	pause := "Pause"
	if gs.paused {
		pause = "Resume"
	}
	var out []button
	add := func(label, key string, right int, style buttonStyle) {
		r := image.Rect(left, y, right, y+36)
		out = append(out, button{rect: r, enabled: true, style: style, label: label + " (" + key + ")", hovered: image.Pt(ebiten.CursorPosition()).In(r), action: func() { gs.handleKeyPress(key) }})
		left = right + 8
	}
	if b.order != "" {
		add(b.order, b.key, box.Min.X+box.Dx()/2, btnInfo)
	}
	add(pause, "Space", box.Max.X-17, btnPrimary)
	return out
}

func (gs *GameState) lineTargets() []auxHitTarget {
	var hits []auxHitTarget
	for _, b := range gs.lineButtons(gs.lineBrief()) {
		hits = append(hits, auxHitTarget{rect: b.rect, action: b.action})
	}
	return hits
}

func (gs *GameState) drawLinePanel(dst *ebiten.Image) {
	b := gs.lineBrief()
	box := gs.linePanel()
	x, y := box.Min.X, box.Min.Y
	drawDropShadow(dst, box, 8)
	drawBoard(dst, box)
	fillRect(dst, box.Inset(8), nrgba(5, 24, 28, 241))
	strokeRect(dst, box.Inset(8), colorBrass)
	b.icon.draw(dst, x+17, y+14, 44)
	f := menuHeadingSmall
	if gfx.TextWidthFace(b.title, f) > box.Dx()-90 {
		f = menuLabel
	}
	drawTextFace(dst, b.title, x+68, y+17, f, b.ink)
	drawDivider(dst, x+19, box.Max.X-19, y+60, colorBrassDim)
	for i, line := range wrapTextPixels(b.body, box.Dx()-42, gfx.FaceHeading()) {
		drawTextFace(dst, line, x+21, y+69+i*20, gfx.FaceHeading(), colorText)
	}
	if gs.navy.Line.Inspection > 0 {
		bar := image.Rect(x+19, box.Max.Y-63, box.Max.X-19, box.Max.Y-59)
		fillRect(dst, bar, colorBrassDim)
		bar.Max.X = bar.Min.X + int(float64(bar.Dx())*gs.searchSeconds()/(inspectionTicks*lineSlowdown*gs.sailingCfg.TickDuration().Seconds()))
		fillRect(dst, bar, colorDanger)
	}
	for _, btn := range gs.lineButtons(b) {
		gs.drawMenuButton(dst, btn)
	}
}

func (gs *GameState) drawLineShips(dst *ebiten.Image) {
	if !gs.showLineShips() {
		return
	}
	n := gs.navy
	l := n.Line
	you := gs.world.LastShipCenter(gs.player)
	guard := gs.world.LastShipCenter(n)
	r := gs.visibleRunner()
	if gs.paused && (gs.lineReport == runnerLanded || gs.lineReport == runnerCaught) {
		r = gs.npcs.GetByID(l.Runner)
	}
	if gs.lineReport == 0 || gs.lineReport == brigTurns || gs.lineReport == lineSearch {
		cx, cy := gs.world.LastCamera()
		last := you
		for _, q := range gs.linePath(0) {
			here := image.Pt(int((float64(q.X)+.5)*float64(window.CellSize)-cx), int((float64(q.Y)+.5)*float64(window.CellSize)-cy))
			lineArrow(dst, last, here, colorHeadingNeedle, 9)
			last = here
		}
		if gs.onStation(gs.linePort()) && gs.navyRange() <= flagRange {
			if l.Inbound && !l.Cleared {
				lineArrow(dst, guard, you, colorDanger, 32)
			} else if r != nil {
				lineArrow(dst, guard, gs.world.LastShipCenter(r), colorDanger, 32)
			}
		}
	}
	taken := gs.sailBoards()
	if gs.linePanelVisible() {
		taken = append(taken, gs.linePanel())
	}
	marks := []image.Point{you, guard}
	if r != nil {
		marks = append(marks, gs.world.LastShipCenter(r))
	}
	for _, at := range marks {
		taken = append(taken, image.Rect(at.X-30, at.Y-30, at.X+30, at.Y+30))
	}

	taken = drawLineLabel(dst, taken, you, "You · "+gs.flagship.Specs().Name, wheelIcon, colorHeadingNeedle, 1)
	if r != nil {
		title := fmt.Sprintf("%s · %d %s", firstName(r.GetName()), r.TraderAmount(), l.Good)
		if gs.lineReport == runnerLanded {
			title = firstName(r.GetName()) + " · Delivered"
		}
		if gs.lineReport == runnerCaught {
			title = firstName(r.GetName()) + " · Seized"
		}
		taken = drawLineLabel(dst, taken, gs.world.LastShipCenter(r), title, shipIcon, menuGold, 1)
	}
	if gs.navyRange() <= flagRange {
		role := "Blockading"
		if l.Inbound && !l.Cleared {
			role = "Chasing you"
		}
		if l.Inspection > 0 {
			role = "Searching you"
		}
		if !gs.onStation(gs.linePort()) {
			role = "Off station"
		}
		if l.Seized > 0 {
			role = "Returning home"
		}
		side := -1
		if r == nil {
			side = 1
		}
		drawLineLabel(dst, taken, guard, n.flag+" brig · "+role, anchorIcon, colorDanger, side)
	}
}

func lineArrow(dst *ebiten.Image, start, end image.Point, ink color.Color, pad float64) {
	dx, dy := float64(end.X-start.X), float64(end.Y-start.Y)
	d := math.Hypot(dx, dy)
	if d < 2*pad+8 {
		return
	}
	x, y := float32(dx/d), float32(dy/d)
	a, b := float32(start.X)+x*float32(pad), float32(start.Y)+y*float32(pad)
	u, v := float32(end.X)-x*float32(pad), float32(end.Y)-y*float32(pad)
	drawDashedLine(dst, a, b, u, v, 10, 5, 5, menuInk)
	drawDashedLine(dst, a, b, u, v, 10, 5, 2.5, ink)
	drawTriangle(dst, u, v, u-x*11-y*6, v-y*11+x*6, u-x*11+y*6, v-y*11-x*6, ink)
}

func drawLineLabel(dst *ebiten.Image, taken []image.Rectangle, at image.Point, title string, icon menuIcon, ink color.Color, side int) []image.Rectangle {
	if !at.In(overlayRegion()) {
		return taken
	}
	for _, pen := range []struct {
		w   float32
		ink color.Color
	}{{5, menuInk}, {2.5, ink}} {
		vector.StrokeCircle(dst, float32(at.X), float32(at.Y), 30, pen.w, pen.ink, true)
	}
	f := gfx.FaceHeading()
	w := gfx.TextWidthFace(title, f) + 48
	v := overlayRegion().Inset(6)
	var box image.Rectangle
	for _, dir := range []int{side, -side, 0, 2} {
		x, y := at.X-w/2, at.Y-76
		switch dir {
		case 1:
			x, y = at.X+42, at.Y-18
		case -1:
			x, y = at.X-42-w, at.Y-18
		case 2:
			y = at.Y + 40
		}
		try := image.Rect(x, y, x+w, y+36)
		if !try.In(v) {
			continue
		}
		overlap := false
		for _, o := range taken {
			if o.Overlaps(try.Inset(-3)) {
				overlap = true
				break
			}
		}
		if !overlap {
			box = try
			break
		}
	}
	if box.Empty() {
		box = clearOf(image.Rect(at.X-w/2, at.Y+38, at.X+w/2, at.Y+74), taken)
		box = box.Add(image.Pt(max(v.Min.X-box.Min.X, min(0, v.Max.X-box.Max.X)), max(v.Min.Y-box.Min.Y, min(0, v.Max.Y-box.Max.Y))))
	}
	taken = append(taken, box)
	end := image.Pt(max(box.Min.X, min(at.X, box.Max.X)), max(box.Min.Y, min(at.Y, box.Max.Y)))
	dx, dy := float64(end.X-at.X), float64(end.Y-at.Y)
	if d := math.Hypot(dx, dy); d > 30 {
		vector.StrokeLine(dst, float32(float64(at.X)+30*dx/d), float32(float64(at.Y)+30*dy/d), float32(end.X), float32(end.Y), 2, ink, true)
	}
	fillRoundedRect(dst, box, 6, menuInk)
	strokeRoundedRect(dst, box, 6, 1.5, ink)
	icon.draw(dst, box.Min.X+4, box.Min.Y+3, 30)
	drawTextFace(dst, title, box.Min.X+37, box.Min.Y+(36-gfx.TextHeightFace(f))/2, f, ink)
	return taken
}

// At world scale the ships are only a few pixels apart. Give bearings
// from the flagship in the same colours as the local sailing view.
func (gs *GameState) drawLineKey(dst *ebiten.Image, cx int) {
	row := func(y int, icon menuIcon, title string, ink color.Color) {
		icon.draw(dst, cx-88, y, 27)
		drawTextFace(dst, truncateText(title, 150, gfx.FaceHeading()), cx-56, y+4, gfx.FaceHeading(), ink)
	}
	from := gs.player.GetPos()
	row(580, wheelIcon, "You · "+gs.flagship.Specs().Name, colorHeadingNeedle)
	if gs.navyRange() <= flagRange {
		row(609, anchorIcon, gs.navy.flag+" brig · "+compass(from, gs.navy.GetPos()), colorDanger)
	}
	if r := gs.visibleRunner(); r != nil {
		row(638, shipIcon, firstName(r.GetName())+" · "+compass(from, r.GetPos()), menuGold)
	}
}
