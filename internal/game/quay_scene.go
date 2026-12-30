package game

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The Fleet page is a place. Your ship and the sloop lie at anchor, your
// officers stand on the quay, and trips are planned over the chart. Anything
// you can touch is a button, so keys, focus and tests see it too.
var (
	quayStrip   = image.Rect(0, 660, 1280, 724)
	quayDo      = image.Rect(736, 673, 1116, 711)
	quayBack    = image.Rect(1128, 673, 1248, 711)
	quayOwnNote = image.Rect(32, 14, 446, 15) // Grows down to fit its words.
	quayNewNote = image.Rect(834, 14, 1248, 15)
	quayTrip    = image.Rect(28, 52, 628, 652) // The chart, while planning.
	quayOrders  = image.Rect(652, 14, 1252, 652)
)

const (
	quayFace   = 196
	quayRowTop = 344
	quayRowGap = 104
	sloopX     = 850
	sloopY     = 176
	quayGuard  = 30 // Frames.
)

func (gs *GameState) atQuay() bool {
	return ViewType == world.ViewTypeDock && gs.dockPage == dockPageFleet && gs.dockTown != nil
}

func (gs *GameState) fleetScreen() overlayScreen {
	return overlayScreen{title: "Fleet", subtitle: gs.dockTown.GetName()}
}

// quaySlot is where officer i stands. You always stand first, on the left.
func (gs *GameState) quaySlot(i int) image.Rectangle {
	n := len(gs.company.Officers) + 1
	if gs.company.Away.Name != "" {
		n++
	}
	step := min(300, 1216/n)
	size := min(quayFace, step)
	x := 32 + (i+1)*step + (step-size)/2
	return image.Rect(x, quayStrip.Min.Y-size, x+size, quayStrip.Min.Y)
}

// captainChip is the same officer beside the chart, small enough to compare
// while the job changes.
func (gs *GameState) captainChip(i int) image.Rectangle {
	n := max(3, len(gs.company.Officers))
	w := (quayOrders.Dx() + 8) / n
	x := quayOrders.Min.X + i*w
	return image.Rect(x, 196, x+w-8, 270)
}

func (gs *GameState) quayFaces() []button {
	if !gs.choosing() {
		return nil
	}
	var out []button
	for i := range gs.company.Officers {
		r := gs.quaySlot(i)
		if gs.order.charting {
			r = gs.captainChip(i)
		}
		out = append(out, button{label: gs.company.Officers[i].Name, rect: r, enabled: true, action: func() { gs.pickCaptain(i) }})
	}
	return out
}

func (gs *GameState) quayButtons() []button {
	add := func(out []button, a overlayAction, r image.Rectangle) []button {
		return append(out, button{label: a.label, rect: r, enabled: !a.disabled, disabledReason: a.disabledReason, style: a.style, action: a.do})
	}
	out := gs.quayFaces()
	if gs.order.charting {
		for i, j := range sloopJobs {
			x, y := quayOrders.Min.X+i%3*203, 58+i/3*44
			style := btnGhost
			if j.mission == gs.order.mission {
				style = btnSuccess
			}
			out = add(out, overlayAction{label: j.label + " (" + j.key + ")", style: style, do: func() { gs.fleetKey(j.key) }}, image.Rect(x, y, x+194, y+38))
		}
		for i, r := range gs.quayRows() {
			y := quayRowTop + i*quayRowGap + 28
			out = add(out, r.buttons[0], image.Rect(quayOrders.Max.X-176, y, quayOrders.Max.X, y+38))
		}
	}
	command, _ := gs.quayCommand()
	// The next command takes the same place, so a double click could send her
	// and pay to call her back at once.
	command.do = gs.guardQuayOrder(command.do)
	out = add(out, command, quayDo)
	return add(out, overlayAction{label: "Back (Esc)", style: btnGhost, do: func() {
		if !gs.fleetKey("Escape") {
			gs.openDockPage(dockPageMenu)
		}
	}}, quayBack)
}

func (gs *GameState) guardQuayOrder(do func()) func() {
	return func() {
		if gs.order.age >= gs.order.guard {
			gs.order.guard = gs.order.age + quayGuard
			do()
		}
	}
}

func (gs *GameState) quayRows() []overlayRow {
	return []overlayRow{gs.sloopWatchRow(), gs.sloopPortRow(), gs.sloopTaskRow()}
}

// quayTargets are touchable parts of the picture that Tab doesn't need, since
// a button does the same.
func (gs *GameState) quayTargets() []auxHitTarget {
	if !gs.canPlan() {
		return nil
	}
	if !gs.order.charting {
		return []auxHitTarget{{rect: image.Rect(sloopX, sloopY, sloopX+330, sloopY+280), action: gs.planTrip}}
	}
	if gs.order.mission.convoy() {
		return nil
	}
	var out []auxHitTarget
	for i, p := range gs.order.ports {
		at := gs.chartPoint(quayTrip, p.Port.GetPos())
		out = append(out, auxHitTarget{rect: image.Rect(at.X-11, at.Y-11, at.X+11, at.Y+11), action: func() { gs.order.index = i }})
	}
	return out
}

func (gs *GameState) drawQuay(dst *ebiten.Image) {
	bob := func(period, phase float64) float64 {
		if gs.settings.ReducedMotion {
			return 0
		}
		return 3 * math.Sin(float64(gs.order.age)/period+phase)
	}
	dst.Fill(menuInk)
	sea := menuImage("quay.jpg")
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(0, -64)
	dst.DrawImage(sea, op)
	if gs.order.charting {
		fillRect(dst, dst.Bounds(), nrgba(4, 14, 18, 205))
		gs.drawTrip(dst)
		gs.drawOrders(dst)
	} else {
		gs.drawHarbour(dst, bob)
	}
	fillRect(dst, image.Rect(0, quayStrip.Min.Y, 1280, 800), nrgba(16, 9, 5, 255))
	drawDivider(dst, 0, 1280, quayStrip.Min.Y, colorBrass)
	drawDivider(dst, 0, 1280, quayStrip.Max.Y, colorBrassDim)
	_, note := gs.quayCommand()
	lines := wrapTextPixels(note, quayDo.Min.X-56, gfx.FaceTitle())
	for i, line := range lines {
		drawTextFace(dst, line, 32, quayStrip.Min.Y+32-len(lines)*11+i*22, gfx.FaceTitle(), colorText)
	}
	faces := len(gs.quayFaces())
	for i, b := range gs.buttons {
		if i >= faces {
			gs.drawMenuButton(dst, b)
		}
		if b.rect == gs.menuFocus {
			strokeRect(dst, b.rect.Inset(-2), colorHeadingNeedle)
		}
	}
}

func drawShip(dst *ebiten.Image, name string, x, y, width float64) {
	img := menuImage(name)
	scale := width / float64(img.Bounds().Dx())
	h := float64(img.Bounds().Dy()) * scale
	// Her shadow on the water keeps the hull from floating above it.
	for i := range 5 {
		in := float32(width) * (.06 + .05*float32(i))
		vector.DrawFilledRect(dst, float32(x)+in, float32(y+h)-7+float32(i)*4, float32(width)*.86-in*1.5, 4, nrgba(3, 40, 48, uint8(120-i*22)), true)
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	dst.DrawImage(img, op)
}

func (gs *GameState) drawHarbour(dst *ebiten.Image, bob func(period, phase float64) float64) {
	c, f := &gs.company, &gs.fleet
	since := gs.order.age - gs.order.event
	if gs.settings.ReducedMotion {
		since = 1000
	}
	drawShip(dst, "quay-flagship.png", 40, 112+bob(47, 0), 400)

	// The sloop leaves her mooring empty while she is away.
	slide := 0.
	moored := f.Port == "" || f.Destination == "" && f.Port == gs.dockTown.GetID() || f.Destination != "" && gs.sloopHere()
	if gs.order.sent && since < 150 && !f.following() {
		u := float64(since) / 150
		moored, slide = true, 460*u*u
	}
	x, y := sloopX+slide, sloopY+bob(39, 2)
	owned := f.Port != "" && !gs.sloopClaimed()
	var aboard *officer
	if f.Destination != "" {
		aboard = &c.Away
	} else if h := gs.sloopCaptain(); h != nil && c.commandBlock(h) == "" {
		aboard = h
	}
	switch {
	case moored:
		if aboard != nil {
			// Until you pay, they are only trying her for size.
			solid := float32(1)
			if f.Port == "" {
				solid = .72
			}
			gs.drawCutout(dst, gs.face(aboard.Home+1), int(x)+34, int(y)+162, 92, 1, solid)
		}
		drawShip(dst, "quay-sloop.png", x, y, 330)
		if owned {
			up := float32(1)
			if gs.order.bought {
				up = min(1, float32(since)/50)
			}
			drawPennant(dst, float32(x)+165, float32(y)+4, 58*up)
		}
		if drop := since - 10; f.Port == "" || gs.order.bought && drop < 40 {
			fall := 0
			if f.Port != "" {
				fall = max(0, drop) * max(0, drop) / 6
			}
			r := image.Rect(0, 0, 126, 34).Add(image.Pt(int(x)+176, int(y)+180+fall))
			fillRect(dst, r.Add(image.Pt(2, 4)), nrgba(0, 0, 0, 110))
			fillRect(dst, r, nrgba(201, 154, 85, 255))
			strokeRect(dst, r, nrgba(87, 50, 15, 255))
			drawTextCentered(dst, "For sale 12g", r.Min.X+63, r.Min.Y+3, menuLabel, nrgba(42, 20, 5, 255))
		}
	case f.AtSea:
		drawShip(dst, "quay-sloop.png", 688, 258+bob(60, 1)/3, 46)
	}

	own, sloop := gs.quayNotes()
	drawNote(dst, own, quayOwnNote)
	drawNote(dst, sloop, quayNewNote)
	drawTextCentered(dst, gs.dockTown.GetName(), 642, 15, menuHeading, menuInk)
	drawTextCentered(dst, gs.dockTown.GetName(), 640, 12, menuHeading, colorText)
	purse := gs.goldLine() + "   ·   " + gs.dateLine()
	w := gfx.TextWidthFace(purse, gfx.FaceHeading())
	fillRoundedRect(dst, image.Rect(640-w/2-12, 60, 640+w/2+12, 84), 8, nrgba(5, 19, 21, 190))
	drawTextCentered(dst, purse, 640, 64, gfx.FaceHeading(), menuGold)

	if line := gs.quayTalk(); line != "" {
		lines := wrapTextPixels(line, 300, gfx.FaceStory())
		h := 24 + len(lines)*25
		r := image.Rect(470, 330-h/2, 816, 330+h/2)
		fillRoundedRect(dst, r.Add(image.Pt(0, 4)), 9, nrgba(0, 0, 0, 90))
		fillRoundedRect(dst, r, 9, nrgba(244, 228, 193, 246))
		for i, s := range lines {
			drawTextCentered(dst, s, 643, r.Min.Y+11+i*25, gfx.FaceStory(), nrgba(42, 26, 10, 255))
		}
	}

	picked := gs.sloopCaptain()
	you := gs.quaySlot(-1)
	gs.drawCutout(dst, gs.face(c.Command.ID), you.Min.X, you.Min.Y, you.Dx(), 1, 1)
	drawPlate(dst, you, "You", "Captain", "", colorBrassDim, nil)
	for i := range c.Officers {
		h, r := c.hero(i), gs.quaySlot(i)
		post := string(h.Post)
		if post == "" {
			post = "No post"
		}
		if !gs.choosing() {
			gs.drawCutout(dst, gs.face(h.Home+1), r.Min.X, r.Min.Y, r.Dx(), 1, 1)
			drawPlate(dst, r, firstName(h.Name), post, "", colorBrassDim, nil)
			continue
		}
		block := c.commandBlock(h)
		if owned && picked == h && block == "" {
			drawVacancy(dst, r, firstName(h.Name)+" is on the sloop")
			continue
		}
		shade, skill, ink := float32(1), h.trade().short(), color.Color(colorGood)
		if block != "" {
			shade, skill, ink = .5, "Not ready", colorWarn
			if h.Profile.TreatBy != 0 {
				skill = "Wounded"
			}
		} else if h.trade() == noTrade {
			ink = colorTextMuted
		}
		edge := color.Color(colorBrassDim)
		if i < len(gs.buttons) && (gs.buttons[i].hovered || gs.buttons[i].rect == gs.menuFocus) || picked == h {
			edge = menuGold
			shade = min(1, shade+.12)
		}
		gs.drawCutout(dst, gs.face(h.Home+1), r.Min.X, r.Min.Y, r.Dx(), shade, 1)
		drawPlate(dst, r, firstName(h.Name), post, skill, edge, ink)
	}
	if c.Away.Name != "" {
		drawVacancy(dst, gs.quaySlot(len(c.Officers)), firstName(c.Away.Name)+" is on the sloop")
	}
}

// drawPennant flies your colours once she is yours.
func drawPennant(dst *ebiten.Image, x, y, w float32) {
	var p vector.Path
	p.MoveTo(x, y)
	p.LineTo(x+w, y+5)
	p.LineTo(x+w*.74, y+12)
	p.LineTo(x+w*.95, y+21)
	p.LineTo(x, y+26)
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(nrgba(20, 19, 20, 255))
	vector.FillPath(dst, &p, nil, op)
}

func drawPlate(dst *ebiten.Image, face image.Rectangle, name, post, skill string, edge, ink color.Color) {
	h := 42
	if skill != "" {
		h = 60
	}
	w := gfx.TextWidthFace(name, gfx.FaceTitle())
	for _, s := range []string{post, skill} {
		w = max(w, gfx.TextWidthFace(s, gfx.FaceHeading()))
	}
	w = min(w+24, face.Dx())
	x := face.Min.X + face.Dx()/2
	r := image.Rect(x-w/2, face.Max.Y-h-6, x+w/2, face.Max.Y-6)
	fillRoundedRect(dst, r, 5, nrgba(6, 24, 29, 240))
	strokeRoundedRect(dst, r, 5, 1.4, edge)
	drawTextCentered(dst, truncateText(name, w-8, gfx.FaceTitle()), x, r.Min.Y+3, gfx.FaceTitle(), menuGold)
	drawTextCentered(dst, truncateText(post, w-8, gfx.FaceMedium()), x, r.Min.Y+23, gfx.FaceMedium(), colorText)
	if skill != "" {
		drawTextCentered(dst, truncateText(skill, w-8, gfx.FaceHeading()), x, r.Min.Y+39, gfx.FaceHeading(), ink)
	}
}

// drawVacancy keeps the gap they leave in plain sight.
func drawVacancy(dst *ebiten.Image, r image.Rectangle, text string) {
	r.Min.Y = r.Max.Y - 76
	r.Max.Y -= 6
	fillRoundedRect(dst, r, 8, nrgba(6, 24, 29, 170))
	strokeRoundedRect(dst, r, 8, 1.4, nrgba(255, 224, 160, 150))
	lines := wrapTextPixels(text, r.Dx()-16, gfx.FaceHeading())
	for i, s := range lines {
		drawTextCentered(dst, s, r.Min.X+r.Dx()/2, r.Min.Y+35-len(lines)*10+i*20, gfx.FaceHeading(), menuGold)
	}
}

const quayNoteLine = 21

// noteHeight measures a note with the same wrapping that draws it.
func noteHeight(n quayNote, width int) int {
	h := 50
	for _, l := range n.lines {
		h += len(wrapTextPixels(l.text, width-32, gfx.FaceTitle()))*quayNoteLine + 5
	}
	return h + 6
}

func drawNote(dst *ebiten.Image, n quayNote, r image.Rectangle) {
	r.Max.Y = r.Min.Y + noteHeight(n, r.Dx())
	fillRoundedRect(dst, r, 7, nrgba(6, 24, 29, 236))
	strokeRoundedRect(dst, r, 7, 1.4, colorBrass)
	drawTextFace(dst, n.title, r.Min.X+16, r.Min.Y+9, menuHeadingSmall, menuGold)
	y := r.Min.Y + 47
	for _, l := range n.lines {
		for _, s := range wrapTextPixels(l.text, r.Dx()-32, gfx.FaceTitle()) {
			drawTextFace(dst, s, r.Min.X+16, y, gfx.FaceTitle(), l.tone.ink())
			y += quayNoteLine
		}
		y += 5
	}
}

func (t noteTone) ink() color.Color {
	return [...]color.Color{colorText, colorGood, colorWarn}[t]
}

// tripRoute finds the sloop's way once for each port you point at.
func (gs *GameState) tripRoute() []common.Coordinates {
	id := gs.order.ports[gs.order.index].Port.GetID()
	if gs.order.routeFor != id {
		gs.order.route, gs.order.routeFor = gs.shortPortRoute(id, false), id
	}
	return gs.order.route
}

func (gs *GameState) drawTrip(dst *ebiten.Image) {
	if gs.minimapTex == nil {
		gs.minimapTex = ebiten.NewImageFromImage(gs.surveyedMap())
	}
	drawBoard(dst, image.Rect(quayTrip.Min.X-16, 4, quayTrip.Max.X+16, quayTrip.Max.Y+16))
	drawPainting(dst, gs.minimapTex, quayTrip)
	drawTextCentered(dst, "Dark striped areas are not charted yet.", (quayTrip.Min.X+quayTrip.Max.X)/2, 23, gfx.FaceHeading(), colorText)
	chart := dst.SubImage(quayTrip).(*ebiten.Image)
	o := &gs.order
	from := gs.chartPoint(quayTrip, gs.player.GetPos())
	if !o.mission.convoy() {
		var line vector.Path
		line.MoveTo(float32(from.X), float32(from.Y))
		for _, at := range gs.tripRoute() {
			p := gs.chartPoint(quayTrip, at)
			line.LineTo(float32(p.X), float32(p.Y))
		}
		stroke := func(width float32, c color.Color) {
			op := &vector.DrawPathOptions{AntiAlias: true}
			op.ColorScale.ScaleWithColor(c)
			vector.StrokePath(chart, &line, &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound, LineCap: vector.LineCapRound}, op)
		}
		// Shade the water she can see or hunt in on the way.
		if reach := gs.tripReach(); reach > 0 {
			stroke(2*float32(reach)*float32(quayTrip.Dx())/float32(gs.world.Sea().Side), nrgba(255, 215, 132, 60))
		}
		stroke(5, menuInk)
		stroke(2.5, menuGold)
	}
	var dots []image.Point
	var names []string
	for _, p := range o.ports {
		dots, names = append(dots, gs.chartPoint(quayTrip, p.Port.GetPos())), append(names, p.Port.GetName())
	}
	spots := placePortNames(quayTrip, dots, names, gfx.FaceHeading())
	for i, p := range o.ports {
		at, ink := dots[i], color.Color(colorText)
		if gs.portClosed(p.Port) {
			ink = colorDanger
		}
		if i == o.index && !o.mission.convoy() {
			ink = menuGold
			vector.StrokeCircle(chart, float32(at.X), float32(at.Y), 10, 2.5, menuGold, true)
		}
		drawPortFlag(chart, quayTrip, at, p.Port.GetFlag())
		vector.DrawFilledCircle(chart, float32(at.X), float32(at.Y), 5, colorBgDeep, true)
		vector.DrawFilledCircle(chart, float32(at.X), float32(at.Y), 3.5, ink, true)
		drawPortName(chart, spots[i].Min, names[i], gfx.FaceHeading(), ink)
	}
	h := gs.sloopCaptain()
	vector.DrawFilledCircle(chart, float32(from.X), float32(from.Y), 7, colorBgDeep, true)
	vector.DrawFilledCircle(chart, float32(from.X), float32(from.Y), 5, colorHeadingNeedle, true)
	if h != nil {
		gs.drawCutout(chart, gs.face(h.Home+1), from.X-22, from.Y-50, 44, 1, 1)
	}
	strokeRect(dst, quayTrip, colorBrass)
}

// tripReach is how far from her track this job looks, in tiles.
func (gs *GameState) tripReach() int {
	switch gs.order.mission {
	case patrolMission:
		return gs.sloopCaptain().lookout()
	case raidMission:
		return raidRange
	case surveyMission:
		return sightRadius
	}
	return 0
}

func (gs *GameState) drawOrders(dst *ebiten.Image) {
	c := &gs.company
	x, right := quayOrders.Min.X, quayOrders.Max.X
	drawBoard(dst, image.Rect(x-14, 4, right+14, quayTrip.Max.Y+4))
	drawTextFace(dst, "Where shall she sail?", x, quayOrders.Min.Y, menuHeading, menuGold)
	drawTextRight(dst, gs.goldLine(), right, quayOrders.Min.Y+14, gfx.FaceHeading(), menuGold)
	drawTextFace(dst, gs.sloopJob().about, x, 154, gfx.FaceTitle(), colorText)

	picked := gs.sloopCaptain()
	for i := range c.Officers {
		h, r := c.hero(i), gs.captainChip(i)
		block := c.commandBlock(h)
		edge, bg, skill, ink := color.Color(colorBrassDim), nrgba(6, 24, 29, 235), h.trade().short(), color.Color(colorGood)
		shade := float32(1)
		if block != "" {
			skill, ink, shade = "Not ready", colorWarn, .5
		} else if !h.trade().suits(gs.order.mission, gs.order.hands) {
			ink = colorTextMuted
		}
		if picked == h {
			edge, bg = menuGold, nrgba(116, 62, 20, 245)
		} else if i < len(gs.buttons) && gs.buttons[i].hovered {
			edge = menuGold
		}
		fillRoundedRect(dst, r, 5, bg)
		size := min(r.Dy()-2, r.Dx()/3)
		gs.drawCutout(dst, gs.face(h.Home+1), r.Min.X+3, r.Max.Y-1-size, size, shade, 1)
		strokeRoundedRect(dst, r, 5, 1.4, edge)
		w := r.Dx() - size - 12
		drawTextFace(dst, truncateText(firstName(h.Name), w, gfx.FaceTitle()), r.Min.X+size+8, r.Min.Y+12, gfx.FaceTitle(), colorText)
		for j, s := range wrapTextLines(skill, w, 2, gfx.FaceHeading()) {
			drawTextFace(dst, s, r.Min.X+size+8, r.Min.Y+34+j*16, gfx.FaceHeading(), ink)
		}
	}
	gain, loss := gs.captainLines()
	drawTextFace(dst, gain.text, x, 280, gfx.FaceHeading(), gain.tone.ink())
	drawTextFace(dst, loss.text, x, 302, gfx.FaceHeading(), loss.tone.ink())

	for i, r := range gs.quayRows() {
		y := quayRowTop + i*quayRowGap
		drawDivider(dst, x, right, y-8, colorBrassDim)
		r.icon.draw(dst, x, y+18, 48)
		tx := x + 62
		width := right - 190 - tx
		drawTextFace(dst, r.text, tx, y, gfx.FaceTitle(), menuGold)
		for j, s := range wrapTextPixels(r.subtext, width, gfx.FaceBody()) {
			drawTextFace(dst, s, tx, y+25+j*18, gfx.FaceBody(), colorText)
		}
		drawTextFace(dst, r.detail, tx, y+71, gfx.FaceHeading(), colorHeading)
	}
}

// captainLines are the good and bad of the chosen captain, beside the chart.
func (gs *GameState) captainLines() (gain, loss noteLine) {
	h := gs.sloopCaptain()
	if h == nil {
		return noteLine{"Choose who will captain her.", badTone}, noteLine{}
	}
	if block := gs.company.commandBlock(h); block != "" {
		return noteLine{block, badTone}, noteLine{}
	}
	gain, loss = noteLine{h.gain(), goodTone}, noteLine{"Your ship: " + gs.vacancyCost(h), badTone}
	if t := h.trade(); !t.suits(gs.order.mission, gs.order.hands) {
		gain = noteLine{h.idleSkill(), plainTone}
	}
	if h.Post == "" {
		loss.tone = goodTone
	}
	return gain, loss
}

// cutSheet lifts the people off a portrait sheet, using the mask that
// scripts/cut-portraits made for it.
func cutSheet(name string) *ebiten.Image {
	key := "cut-" + name
	if sheet := menuSheets[key]; sheet != nil {
		return sheet
	}
	painting, _, err := image.Decode(bytes.NewReader(menuFile(name)))
	if err != nil {
		panic(err)
	}
	mask, _, err := image.Decode(bytes.NewReader(menuFile(maskName(name))))
	if err != nil {
		panic(err)
	}
	b := painting.Bounds()
	cell := b.Dx() / 5
	out := image.NewRGBA(b)
	for y := range b.Dy() {
		for x := range b.Dx() {
			alpha, _, _, _ := mask.At(x, y).RGBA()
			// Soften shoulders and hats that run off the painting. Portraits are
			// cropped by two pixels, so start inside that.
			side := min(x%cell, cell-1-x%cell, y%cell)
			alpha = alpha * uint32(max(0, min(9, side-1))) / 9
			r, g, bl, _ := painting.At(x, y).RGBA()
			out.SetRGBA(x, y, color.RGBA{uint8(r * alpha / 0xffff >> 8), uint8(g * alpha / 0xffff >> 8), uint8(bl * alpha / 0xffff >> 8), uint8(alpha >> 8)})
		}
	}
	menuSheets[key] = ebiten.NewImageFromImage(out)
	return menuSheets[key]
}

func maskName(sheet string) string { return "cut-" + sheet[:len(sheet)-len(".jpg")] + ".png" }

func (gs *GameState) goldLine() string {
	if gs.stores.Reserve {
		return fmt.Sprintf("%dg free", gs.spendableGold())
	}
	return fmt.Sprintf("%d gold", gs.hold.Gold)
}
