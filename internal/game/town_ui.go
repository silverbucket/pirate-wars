package game

import (
	"fmt"
	"image"
	"math"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/ship"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Locations follow the eight harbour paintings in backdrop order, with
// room above the waterline for the signs and below it for the crew.
type landmarks struct{ office, post, market, inn, yard, stores, pier image.Point }

var harbours = [...]landmarks{
	{image.Point{400, 150}, image.Point{566, 300}, image.Point{155, 362}, image.Point{172, 218}, image.Point{1105, 346}, image.Point{354, 490}, image.Point{765, 451}},
	{image.Point{964, 263}, image.Point{750, 382}, image.Point{1114, 396}, image.Point{577, 254}, image.Point{359, 338}, image.Point{140, 439}, image.Point{531, 510}},
	{image.Point{488, 180}, image.Point{695, 320}, image.Point{517, 430}, image.Point{164, 231}, image.Point{1080, 356}, image.Point{150, 435}, image.Point{806, 515}},
	{image.Point{1050, 156}, image.Point{447, 290}, image.Point{315, 418}, image.Point{155, 201}, image.Point{652, 354}, image.Point{134, 510}, image.Point{871, 436}},
	{image.Point{482, 194}, image.Point{654, 330}, image.Point{361, 393}, image.Point{155, 272}, image.Point{1090, 276}, image.Point{139, 478}, image.Point{919, 451}},
	{image.Point{815, 223}, image.Point{586, 299}, image.Point{190, 315}, image.Point{354, 199}, image.Point{1112, 408}, image.Point{358, 443}, image.Point{665, 461}},
	{image.Point{522, 157}, image.Point{700, 299}, image.Point{374, 354}, image.Point{148, 230}, image.Point{1103, 337}, image.Point{160, 451}, image.Point{850, 449}},
	{image.Point{625, 239}, image.Point{394, 291}, image.Point{171, 327}, image.Point{772, 370}, image.Point{1094, 280}, image.Point{351, 455}, image.Point{568, 483}},
}

func (gs *GameState) townLandmarks() landmarks {
	scene, i := gs.backdrop()
	if scene == "island" {
		i += 4
	}
	return harbours[i]
}

func (l landmarks) position(page dockPage) image.Point {
	var p image.Point
	switch page {
	case dockPagePilots:
		p = image.Pt(1090, 182)
		if l.office.X >= 875 {
			p.X = 660
		}
	case dockPageFlags:
		p = l.office
	case dockPageMenu:
		p = l.post
	case dockPageMerchant:
		p = l.market
	case dockPageTavern:
		p = l.inn
	case dockPageShipwright, dockPageBrig:
		p = l.yard
	case dockPageStores:
		p = l.stores
	case dockPageRecruit:
		p = l.pier
	case dockPageWord:
		p = l.office
	}
	return image.Pt(p.X*canvas.Width/1280, p.Y*(canvas.Height-200)/600)
}

func (gs *GameState) townButtons() []button {
	w, h := canvas.Width, canvas.Height
	gs.waterfront = gs.townStops()
	gs.focusPointer = image.Pt(ebiten.CursorPosition())
	loc := gs.townLandmarks()
	var buttons []button
	add := func(r image.Rectangle, label string, icon menuIcon, style buttonStyle, action func()) {
		buttons = append(buttons, button{rect: r, label: label, enabled: true, icon: icon, style: style, action: action})
	}
	for i, s := range gs.waterfront.stops {
		if s.page == dockPageSail {
			continue
		}
		p := loc.position(s.page)
		half := (gfx.TextWidthFace(s.name, menuLabel) + 108) / 2
		style := btnGhost
		if i == gs.waterfront.selected {
			style = btnPrimary
		}
		add(image.Rect(-half, -27, half, 27).Add(p), s.name+" ("+s.key+")", s.icon, style, func() {
			gs.dockFocus = s.page
			if s.page != dockPageMenu {
				s.visit()
			}
		})
	}
	x := w - 26
	tool := func(label string, action func()) {
		width := menuButtonWidth(label) + 8
		add(image.Rect(x-width, 24, x, 65), label, 0, btnGhost, action)
		x -= width + 6
	}
	tool("Quit", func() { keyQuit(gs) })
	tool("Options (F2)", gs.openOptions)
	if !gs.shortQuay() {
		tool("Log (G)", gs.openLog)
		tool("Crew (K)", gs.openCrew)
	}
	if len(gs.prizes) > 0 {
		tool("Ships (Y)", gs.openFirstShip)
	}
	if gs.guided {
		label := "Explore town (E)"
		if !gs.shortQuay() {
			label = "First steps (E)"
		}
		tool(label, gs.toggleQuay)
	}
	gs.waterfront.toolsLeft = x
	// The gangplank always stays put, even when a new letter arrives.
	left, right := w-246, w-32
	if gs.shortQuay() {
		add(image.Rect(left, h-83, right, h-27), "Set sail (N)", wheelIcon, btnPrimary, gs.setSailFromQuay)
	} else {
		add(image.Rect(left, h-83, right, h-27), "Leave dock (Esc)", wheelIcon, btnPrimary, gs.closeDock)
	}
	s := gs.waterfront.stops[gs.waterfront.selected]
	if s.page == dockPageMenu {
		if s.visit != nil {
			label := "Take letter (J)"
			if gs.job.accepted {
				label = "Mark destination (J)"
			}
			add(image.Rect(left, h-188, right, h-144), label, 0, btnSuccess, s.visit)
		}
		if len(gs.otherLetters()) > 0 && (!gs.shortQuay() || gs.company.Deliveries > 0) {
			add(image.Rect(left, h-139, right, h-95), "Other letter (O)", 0, btnGhost, gs.switchLetter)
		}
	} else if s.page != dockPageSail {
		label := "Visit " + s.name + " (" + s.key + ")"
		if s.page == dockPageWord {
			label = "Listen (" + s.key + ")"
		}
		if s.page == dockPageStores {
			label = "Give orders (U)"
		}
		if s.page == dockPageBrig {
			label = "Look aboard (B)"
		}
		if s.page == dockPageShipwright {
			inspect := "Guard the mail (V)"
			if gs.flagship.Hull == ship.Sloop {
				inspect = "Inspect the brig (V)"
			}
			add(image.Rect(left, h-188, right, h-144), inspect, 0, btnSuccess, func() { gs.openDockPage(dockPageBrig) })
			add(image.Rect(left, h-139, right, h-95), label, 0, btnGhost, s.visit)
		} else {
			add(image.Rect(left, h-149, right, h-96), label, 0, btnSuccess, s.visit)
		}
	}
	return buttons
}

// A passing pointer should not move the captain's orders while the
// player reaches for them. Only inspect a sign after a short pause.
func (gs *GameState) pointAtTown(p image.Point) {
	if !p.Sub(gs.focusPointer).In(image.Rect(-4, -4, 5, 5)) {
		gs.focusPointer = p
		gs.waterfront.hoverFrames = 12
	}
	if gs.waterfront.hoverFrames == 0 {
		return
	}
	gs.waterfront.hoverFrames--
	if gs.waterfront.hoverFrames > 0 {
		return
	}
	for i, s := range gs.waterfront.stops {
		if s.page != dockPageSail && i != gs.waterfront.selected && p.In(gs.buttons[i].rect) {
			gs.dockFocus = s.page
			gs.refreshActionBar()
			return
		}
	}
}

func (gs *GameState) drawTown(dst *ebiten.Image) {
	gs.drawBackdrop(dst)
	w, h := canvas.Width, canvas.Height
	for i := range 80 {
		fillRect(dst, image.Rect(0, i*2, w, i*2+2), nrgba(3, 12, 17, uint8(max(0, 235-3*i))))
		fillRect(dst, image.Rect(0, h-4*i-4, w, h-4*i), nrgba(3, 13, 16, uint8(min(245, 4*(80-i)))))
	}
	gs.drawTownHeader(dst)
	gs.drawTownStory(dst)
	if note := gs.waterfront.receipts; note != "" && gs.activeNotice() == "" {
		lines := wrapTextPixels(note, w-410, gfx.FaceHeading())
		for i, line := range lines {
			tw := gfx.TextWidthFace(line, gfx.FaceHeading())
			y := 82 + i*22
			fillRect(dst, image.Rect(w-tw-52, y-2, w-26, y+20), nrgba(3, 13, 16, 226))
			drawTextRight(dst, line, w-39, y, gfx.FaceHeading(), menuGold)
		}
	}
	for _, b := range gs.buttons {
		if b.icon != 0 && b.icon != wheelIcon {
			gs.drawTownSign(dst, b)
		} else {
			if b.label == "Leave dock (Esc)" {
				b.label = "Set sail (Esc)"
			}
			gs.drawMenuButton(dst, b)
		}
	}
}

func (gs *GameState) drawTownHeader(dst *ebiten.Image) {
	name := gs.dockTown.GetName()
	title := menuTitle
	if gfx.TextWidthFace(name, title) > 320 {
		title = menuHeading
	}
	drawTextFace(dst, name, 31, 10, title, menuInk)
	drawTextFace(dst, name, 29, 7, title, colorText)
	drawTextFace(dst, gs.portStatus(gs.dockTown), 33, 80, gfx.FaceTitle(), menuGold)
	x := max(346, 50+gfx.TextWidthFace(name, title))
	drawTextFace(dst, gs.dateLine(), x, 21, gfx.FaceHeading(), colorText)
	gold := gs.goldLine()
	food := countRations(gs.rations())
	stats := []struct {
		icon  menuIcon
		label string
	}{
		{coinIcon, gold}, {shipIcon, fmt.Sprintf("%d/%d hold", gs.hold.Cargo.Used(), gs.hold.Cargo.Capacity())}, {breadIcon, food},
	}
	need := 0
	for _, stat := range stats {
		need += gfx.TextWidthFace(stat.label, gfx.FaceTitle()) + 52
	}
	if x+need > gs.waterfront.toolsLeft {
		drawTextFace(dst, gold+"   ·   "+stats[1].label+"   ·   "+food, x, 51, gfx.FaceHeading(), menuGold)
		return
	}
	for _, stat := range stats {
		stat.icon.draw(dst, x-3, 45, 33)
		drawTextFace(dst, stat.label, x+34, 52, gfx.FaceTitle(), menuGold)
		x += gfx.TextWidthFace(stat.label, gfx.FaceTitle()) + 52
	}
}

func (gs *GameState) drawTownSign(dst *ebiten.Image, b button) {
	r := b.rect
	x, y := r.Min.X+26, r.Min.Y+r.Dy()/2
	bg, edge, ink := nrgba(7, 24, 28, 232), colorBrass, nrgba(255, 244, 221, 255)
	if b.style == btnPrimary {
		bg, edge, ink = nrgba(105, 50, 14, 247), colorBrassBright, menuGold
	}
	if b.hovered {
		bg, edge, ink = menuGold, colorBrassBright, menuInk
	}
	fx, fy := float32(x), float32(y)
	vector.StrokeLine(dst, fx, fy, fx, fy+48, 3, menuInk, true)
	vector.StrokeLine(dst, fx, fy, fx, fy+48, 1.5, edge, true)
	if b.style == btnPrimary && !gs.settings.ReducedMotion {
		pulse := (1 + math.Sin(float64(gs.order.age)/18)) / 2
		vector.StrokeCircle(dst, fx, fy+48, 10+float32(4*pulse), 1.6, nrgba(255, 215, 132, uint8(195-120*pulse)), true)
	}
	drawDiamond(dst, fx, fy+48, 7, menuInk)
	drawDiamond(dst, fx, fy+48, 5, menuGold)
	r.Min.X += 23
	r.Min.Y += 6
	r.Max.Y -= 6
	fillRoundedRect(dst, r.Add(image.Pt(2, 4)), 5, nrgba(0, 0, 0, 141))
	fillRoundedRect(dst, r, 5, bg)
	strokeRoundedRect(dst, r, 5, 1.5, edge)
	vector.FillCircle(dst, fx, fy, 28, menuInk, true)
	vector.StrokeCircle(dst, fx, fy, 27, 2, edge, true)
	if b.icon >= portraitIcon {
		gs.drawCutout(dst, int(b.icon-portraitIcon), x-21, y-22, 42, 1, 1)
	} else {
		b.icon.draw(dst, x-22, y-22, 44)
	}
	name, key, _ := splitButtonLabel(b.label)
	drawTextFace(dst, name, x+36, y-gfx.TextHeightFace(menuLabel)/2, menuLabel, ink)
	drawMenuKey(dst, key, r.Max.X-33, y, true)
}

func (gs *GameState) drawTownStory(dst *ebiten.Image) {
	w, h := canvas.Width, canvas.Height
	s := gs.waterfront.stops[gs.waterfront.selected]
	id, name := gs.face(0), gs.company.Captain
	if len(gs.company.Officers) > 0 {
		officer := gs.company.Officers[0]
		id, name = gs.face(officer.Home+1), officer.Name
	}
	if s.kit {
		name = "Kit, harbour pilot"
		cell := gs.kitFace()
		paintCell(dst, cutSheet(portraits[cell/25].file), cell, -6, h-244, 257, 1, 1)
	} else {
		gs.drawCutout(dst, id, -6, h-244, 257, 1, 1)
	}
	x, right := 266, w-274
	drawDivider(dst, x, right, h-201, colorBrass)
	drawDiamond(dst, float32(x), float32(h-201), 5, menuGold)
	drawTextFace(dst, name, x, h-189, gfx.FaceHeading(), menuGold)
	hint := "←  →   Choose a place      Enter   Visit"
	if s.page == dockPageMenu {
		hint = "←  →   Choose a place"
		if s.visit != nil && !gs.job.accepted {
			hint += "      Enter   Take letter"
		}
	}
	drawTextRight(dst, hint, right, h-189, gfx.FaceHeading(), menuGold)
	title := menuHeading
	if gfx.TextWidthFace(s.title, title) > right-x {
		title = menuHeadingSmall
	}
	drawTextFace(dst, s.title, x, h-166, title, colorText)
	y := h - 112
	for _, line := range wrapTextPixels(s.story, right-x, gfx.FaceStory()) {
		drawTextFace(dst, line, x, y, gfx.FaceStory(), colorText)
		y += 25
	}
	for _, line := range wrapTextPixels(s.detail, right-x, gfx.FaceHeading()) {
		drawTextFace(dst, line, x, y+6, gfx.FaceHeading(), menuGold)
		y += 19
	}
}
