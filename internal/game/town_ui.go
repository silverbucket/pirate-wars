package game

import (
	"fmt"
	"image"
	"math"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/ship"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Sign centres at 1280 × 800, in backdrop order. The pin under each
// icon lands about 70 pixels left and 48 below the centre.
type landmarks struct{ office, post, market, inn, yard, stores, pier image.Point }

var harbours = [...]landmarks{
	// Fort, volcano, sunset and lighthouse.
	{image.Point{512, 157}, image.Point{604, 332}, image.Point{198, 390}, image.Point{177, 229}, image.Point{1121, 352}, image.Point{394, 481}, image.Point{741, 464}},
	{image.Point{989, 352}, image.Point{845, 441}, image.Point{1100, 480}, image.Point{1153, 249}, image.Point{440, 346}, image.Point{146, 446}, image.Point{696, 516}},
	{image.Point{488, 190}, image.Point{675, 357}, image.Point{501, 441}, image.Point{164, 260}, image.Point{1131, 367}, image.Point{169, 444}, image.Point{716, 501}},
	{image.Point{1087, 159}, image.Point{419, 326}, image.Point{311, 441}, image.Point{155, 218}, image.Point{722, 370}, image.Point{140, 517}, image.Point{489, 503}},
	// Mission, waterfalls, night fortress and beach.
	{image.Point{524, 225}, image.Point{635, 354}, image.Point{368, 431}, image.Point{155, 263}, image.Point{1108, 320}, image.Point{143, 489}, image.Point{700, 491}},
	{image.Point{861, 390}, image.Point{563, 369}, image.Point{216, 412}, image.Point{394, 315}, image.Point{1093, 446}, image.Point{356, 498}, image.Point{655, 470}},
	{image.Point{618, 203}, image.Point{761, 325}, image.Point{371, 383}, image.Point{154, 293}, image.Point{1131, 309}, image.Point{206, 467}, image.Point{943, 397}},
	{image.Point{724, 294}, image.Point{442, 338}, image.Point{175, 340}, image.Point{873, 382}, image.Point{1139, 325}, image.Point{339, 453}, image.Point{640, 464}},
	// Dutch canal, Spanish arcades, French customs house and English dockyard.
	{image.Point{884, 199}, image.Point{540, 242}, image.Point{186, 406}, image.Point{176, 236}, image.Point{1158, 309}, image.Point{1027, 411}, image.Point{659, 437}},
	{image.Point{762, 187}, image.Point{942, 311}, image.Point{525, 356}, image.Point{1151, 384}, image.Point{253, 232}, image.Point{762, 459}, image.Point{336, 503}},
	{image.Point{701, 195}, image.Point{436, 259}, image.Point{403, 407}, image.Point{158, 383}, image.Point{1151, 270}, image.Point{981, 404}, image.Point{628, 492}},
	{image.Point{774, 166}, image.Point{976, 286}, image.Point{605, 359}, image.Point{1157, 406}, image.Point{277, 266}, image.Point{882, 460}, image.Point{654, 507}},
}

func (gs *GameState) townLandmarks() landmarks {
	scene, i := gs.backdrop()
	if scene == "ports" {
		i += 8
	} else if scene == "island" {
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
			p.X = 620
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
		tool("Harbour works (I)", gs.openWorks)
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
	if gs.compareLoads {
		add(image.Rect(left, h-83, right, h-27), "Reconsider (Esc)", 0, btnGhost, func() {
			gs.compareLoads = false
			gs.order.guard = gs.order.age + quayGuard
		})
	} else if gs.shortQuay() {
		add(image.Rect(left, h-83, right, h-27), "Set sail (N)", wheelIcon, btnPrimary, gs.setSailFromQuay)
	} else {
		add(image.Rect(left, h-83, right, h-27), "Leave dock (Esc)", wheelIcon, btnPrimary, gs.guardQuayOrder(gs.closeDock))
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
		if len(s.orders) > 0 {
			top, bottom := btnSuccess, btnGhost
			if len(s.orders) > 1 {
				label, s.visit = s.orders[1].label, s.orders[1].do
				if s.orders[1].style == btnSuccess {
					top, bottom = bottom, top
				}
			}
			if s.orders[0].style == btnGhost {
				top = btnGhost
			}
			add(image.Rect(left, h-188, right, h-144), s.orders[0].label, 0, top, gs.guardQuayOrder(s.orders[0].do))
			add(image.Rect(left, h-139, right, h-95), label, 0, bottom, gs.guardQuayOrder(s.visit))
		} else if s.page == dockPageShipwright {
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
			gs.compareLoads = false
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
				if gs.coasting.First.Units > 0 {
					b.label = "Steer (Esc)"
				}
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
	flag := gs.dockTown.GetFlag()
	status := standingDescription(gs.portScore(gs.dockTown))
	nation := flag + " port"
	statusX := 104 + gfx.TextWidthFace(nation, menuHeadingSmall)
	r := image.Rect(28, 74, statusX+gfx.TextWidthFace(status, gfx.FaceHeading())+16, 119)
	fillRoundedRect(dst, r, 5, nrgba(4, 22, 27, 242))
	strokeRoundedRect(dst, r, 5, 1, colorBrass)
	drawOfficeFlag(dst, flag, image.Pt(35, 75), 43)
	drawTextFace(dst, nation, 88, 78, menuHeadingSmall, menuGold)
	drawTextFace(dst, status, statusX, 87, gfx.FaceHeading(), colorText)
	x := max(346, 50+gfx.TextWidthFace(name, title))
	drawTextFace(dst, gs.dateLine(), x, 21, gfx.FaceHeading(), colorText)
	gold := gs.goldLine()
	food := "Food for " + economy.CountMonths(gs.mealsLeft())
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
	if s.loads.First.Units > 0 {
		gs.drawCoastalLoads(dst, s.loads)
		if gs.coasting.First.Units == 0 {
			s.name = "Both loads"
		}
	} else if s.page == dockPageMerchant && gs.freightReceipt != "" && gs.freightResult.Forecast > 0 {
		gs.freightResult.draw(dst)
	}
	if s.kit {
		cell := gs.kitFace()
		face := image.Rect(6, h-257, 254, h-9)
		paintCell(dst, cutSheet(portraits[cell/25].file), cell, face.Min.X, face.Min.Y, face.Dx(), 1, 1)
		drawPlate(dst, face, "Kit", "Harbour pilot", "", menuGold, nil)
	} else {
		gs.drawPlayerCaptain(dst, 130, h-9, 248)
	}
	x, right := 266, w-274
	drawDivider(dst, x, right, h-201, colorBrass)
	drawDiamond(dst, float32(x), float32(h-201), 5, menuGold)
	drawTextFace(dst, s.name, x, h-189, gfx.FaceHeading(), menuGold)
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
