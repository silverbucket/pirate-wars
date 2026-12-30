package game

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Keep the rows in the same place while a captain adjusts a split.
func transferRow(i, count int) image.Rectangle {
	h := min(86, 320/count)
	y := 506 - count*h/2 + i*h
	return image.Rect(112, y+2, 1168, y+h-2)
}

func (gs *GameState) transferFocus(rows []lootRow) int {
	for i := range rows {
		if gs.menuFocus == transferRow(i, len(rows)) {
			return i
		}
	}
	return 0
}

func (gs *GameState) selectTransfer(i, count int) {
	gs.menuFocus = transferRow(i, count)
	gs.focusPointer = image.Pt(ebiten.CursorPosition())
}

func (gs *GameState) moveLoot(rows []lootRow, i, step int) {
	row := rows[i]
	row.set(max(row.min, min(row.limit, row.taken+step)))
	gs.selectTransfer(i, len(rows))
}

func (gs *GameState) resetTransfer() {
	gs.scene.Order = npc.CargoOrder{}
	gs.scene.Orders = nil
	gs.scene.Crew = nil
	gs.scene.Moves = nil
	gs.scene.TakeHull = false
}

func (gs *GameState) transferKey(p scenePage, key string) bool {
	if gs.scene.rosterOpen() {
		return gs.rosterKey(p.holds, key)
	}
	rows := p.transfer
	at := gs.transferFocus(rows)
	switch key {
	case "F":
		if len(gs.prizes) > 0 {
			gs.scene.roster = 1
		}
	case "C":
		if gs.scene.Sorting {
			gs.selectTransfer(len(rows)-1, len(rows))
		}
	case "Q", "E":
		if len(p.holds) > 1 {
			gs.switchHold(false, map[string]int{"Q": -1, "E": 1}[key])
		}
	case "A", "D":
		if gs.scene.Sorting {
			gs.switchHold(true, map[string]int{"A": -1, "D": 1}[key])
		}
	case "M", "Escape":
		if gs.scene.Kind == cargoScene {
			gs.closeCargo()
		} else if gs.scene.Sorting || key == "M" && len(p.holds) > 1 {
			gs.sortCargo()
		}
	case "Up", "Shift+Tab":
		gs.selectTransfer((at+len(rows)-1)%len(rows), len(rows))
	case "Down", "Tab":
		gs.selectTransfer((at+1)%len(rows), len(rows))
	case "Left", "Right":
		step := 1
		if key == "Left" {
			step = -1
		}
		gs.moveLoot(rows, at, step)
	case "R":
		gs.resetTransfer()
	case "Enter":
		gs.chooseScene(0)
	default:
		i, err := strconv.Atoi(key)
		if err != nil || i < 1 || i > len(rows) {
			return false
		}
		gs.selectTransfer(i-1, len(rows))
	}
	return true
}

func (gs *GameState) transferButtons(p scenePage) []button {
	rows := p.transfer
	if gs.scene.rosterOpen() {
		return gs.rosterButtons(p.holds)
	}
	var out []button
	for i, row := range rows {
		r := transferRow(i, len(rows))
		y := (r.Min.Y + r.Max.Y) / 2
		for _, step := range []int{-1, 1} {
			x := 640 + step*204
			label, enabled := "Take ", row.taken < row.limit
			if step < 0 {
				label, enabled = "Leave ", row.taken > row.min
			}
			out = append(out, button{label: label + row.name, rect: image.Rect(x-42, y-min(26, r.Dy()/2), x+42, y+min(26, r.Dy()/2)), enabled: enabled,
				action: func() { gs.moveLoot(rows, i, step) }})
		}
	}
	s := &gs.scene
	if len(p.holds) > 1 {
		add := func(x int, left bool) {
			for _, step := range []int{-1, 1} {
				label := "→"
				if step < 0 {
					label = "←"
				}
				cx := x + step*146
				out = append(out, button{label: label, style: btnInfo, enabled: true, rect: image.Rect(cx-34, 207, cx+34, 253), action: func() { gs.switchHold(left, step) }})
			}
		}
		if s.Sorting && len(p.holds) > 2 {
			add(255, true)
		}
		if !s.Sorting || len(p.holds) > 2 {
			add(1025, false)
		}
		if !s.Sorting {
			out = append(out, button{label: "Crew & cargo", style: btnInfo, enabled: true, rect: image.Rect(449, 209, 635, 253), action: gs.sortCargo})
		}
	}
	if len(gs.prizes) > 0 {
		x := 640
		if !s.Sorting && len(p.holds) > 1 {
			x = 738
		}
		out = append(out, button{label: "All ships", style: btnInfo, enabled: true, rect: image.Rect(x-93, 209, x+93, 253), action: func() { s.roster = 1 }})
	}
	if s.Sorting {
		if from, to, n := spareMove(p.holds.get(s.Source), p.holds.get(s.Target)); n > 0 {
			out = append(out, gs.spareButton(from, to, n, len(rows)))
		}
	}
	if s.Kind == cargoScene {
		out = append(out, button{label: "Cancel (Esc)", style: btnGhost, enabled: true, rect: image.Rect(548, 694, 738, 742), action: func() { gs.transferKey(p, "Escape") }})
	}
	return append(out,
		button{label: "Reset all (R)", style: btnGhost, rect: image.Rect(755, 694, 905, 742), enabled: s.TakeHull || s.totalOrder().Size() > 0 || len(s.Moves) > 0 || len(s.Crew) > 0, action: gs.resetTransfer},
		button{label: p.choices[0].label + " (Enter)", style: btnPrimary, rect: image.Rect(922, 694, 1162, 742), enabled: true, action: func() { gs.chooseScene(0) }})
}

func drawTransferArrow(dst *ebiten.Image, b button, dir float32) {
	bg, edge, ink := buttonPalette(b)
	if b.enabled {
		bg, edge, ink = menuInk, colorBrassDim, menuGold
		if dir > 0 {
			bg, edge, ink = colorGoodBg, colorGoodEdge, colorGood
		}
		if b.hovered {
			bg, edge, ink = menuGold, colorBrassBright, menuInk
		}
	}
	drawCard(dst, b.rect, 6, bg, edge)
	x, y := float32(b.rect.Min.X+b.rect.Dx()/2), float32(b.rect.Min.Y+b.rect.Dy()/2)
	vector.StrokeLine(dst, x-dir*15, y, x+dir*14, y, 4, ink, true)
	for _, s := range []float32{-1, 1} {
		vector.StrokeLine(dst, x+dir*4, y+s*10, x+dir*15, y, 4, ink, true)
	}
}

func (gs *GameState) drawTransfer(dst *ebiten.Image, p scenePage) {
	s := &gs.scene
	n := gs.hailedTrader()
	selected := s.totalOrder().Size()
	right := p.holds.get(s.Target)
	left := p.holds.get(s.Source)
	// Use the same sea, weather and hulls as the fleet screen.
	t := float64(gs.sceneAge) / 60
	if gs.settings.ReducedMotion {
		t = 0
	}
	wx, wy := facingVector(gs.wind.Facing)
	look := world.DuelLook{Time: t, WindX: wx, WindY: wy, Breeze: float64(gs.wind.Strength) / 3, Reduced: gs.settings.ReducedMotion}
	sea := &gs.ships.scene
	sea.Sea(dst, t*3, 0, look, nil, 0, 0, 1)
	if s.rosterOpen() {
		gs.drawRoster(dst, p.holds)
		return
	}
	title := "Crew & cargo"
	leftName, leftClass, flag := left.name, left.vessel.Specs().Name, uint32(0x13798b)
	if !s.Sorting {
		leftName, leftClass = n.GetName(), n.Condition().Specs().Name
		title = "Merchant’s toll"
		if s.Kind == victoryScene {
			title = "Spoils of battle"
		}
		if !s.TakeHull {
			r, g, b, _ := n.GetColor().RGBA()
			flag = r>>8<<16 | g>>8<<8 | b>>8
		}
	}
	sea.Hull(dst, world.DuelHull{Class: strings.ToLower(leftClass), X: 255, Y: 119, Heading: .35, Flag: flag, Canvas: .25, Scale: 3.3}, look)
	sea.Hull(dst, world.DuelHull{Class: strings.ToLower(right.vessel.Specs().Name), X: 1025, Y: 119, Heading: -.35, Flag: 0x13798b, Canvas: .25, Scale: 3.3}, look)
	drawCard(dst, image.Rect(436, 30, 844, 205), 12, nrgba(4, 23, 29, 225), colorBrass)
	drawTextCentered(dst, title, 640, 45, menuHeading, menuGold)
	ornament(dst, 640, 105, 154)
	leftLabel, rightLabel := "Leave", "Take"
	if s.Sorting {
		leftLabel = fmt.Sprintf("Hold   %d / %d", left.hold.Capacity()-left.free(), left.hold.Capacity())
		rightLabel = fmt.Sprintf("Hold   %d / %d", right.hold.Capacity()-right.free(), right.hold.Capacity())
		drawTextCentered(dst, fmt.Sprintf("%d ships in reach", len(p.holds)), 640, 119, gfx.FaceTitle(), colorText)
		line := "Move fit hands or cargo between ships."
		if selected > 0 {
			line = fmt.Sprintf("You reserved space for %s.", crates(selected))
		}
		drawTextCentered(dst, line, 640, 160, gfx.FaceHeading(), menuGold)
	} else {
		used, capacity := right.before, right.hold.Capacity()
		after := capacity - right.free()
		drawTextCentered(dst, fmt.Sprintf("Hold   %d → %d / %d", used, after, capacity), 640, 113, gfx.FaceTitle(), colorText)
		bar := image.Rect(482, 145, 798, 157)
		drawProgressBar(dst, bar, float64(after)/float64(capacity), colorGood)
		if current := min(right.hold.Used(), capacity); current > 0 {
			r := bar.Inset(1)
			r.Max.X = r.Min.X + r.Dx()*current/capacity
			fillRoundedRect(dst, r, 5, menuGold)
		}
		line := fmt.Sprintf("%d of %d crates selected", selected, n.LoadSize())
		if s.Kind == tollScene {
			line = fmt.Sprintf("Toll   %d / %d crates", selected, n.LoadSize()/2)
		}
		if after >= capacity {
			line += "   ·   Hold full"
		}
		drawTextCentered(dst, line, 640, 167, gfx.FaceHeading(), menuGold)
	}
	for i, name := range []string{leftName, right.name} {
		x, w := 255+770*i, 156
		if s.Sorting && len(p.holds) > 2 || !s.Sorting && i == 1 && len(p.holds) > 1 {
			w = 110
		}
		drawCard(dst, image.Rect(x-w, 208, x+w, 252), 6, nrgba(4, 23, 29, 226), colorBrassDim)
		drawTextCentered(dst, truncateText(name, 2*w-12, gfx.FaceTitle()), x, 218, gfx.FaceTitle(), colorText)
	}
	drawBoard(dst, image.Rect(64, 259, 1216, 786))
	drawTextCentered(dst, leftLabel, 244, 280, menuHeading, menuGold)
	drawTextCentered(dst, rightLabel, 1036, 280, menuHeading, colorGood)
	instruction := "↑ ↓   Choose a row      ← →   Move one"
	if s.Sorting {
		instruction = "Each arrow moves one crate or one hand."
	}
	if !s.Sorting && gs.onRun(n) {
		instruction = gs.runForecast()
	}
	drawTextCentered(dst, instruction, 640, 299, gfx.FaceHeading(), colorText)
	drawDivider(dst, 112, 1168, 336, colorBrass)
	focus := gs.transferFocus(p.transfer)
	for i, row := range p.transfer {
		rect := transferRow(i, len(p.transfer))
		cy := (rect.Min.Y + rect.Max.Y) / 2
		if i == focus {
			drawCard(dst, rect, 5, nrgba(101, 58, 18, 176), colorBrass)
		} else {
			fillRect(dst, rect, nrgba(6, 18, 20, 110))
		}
		if rect.Dy() < 48 {
			gs.drawCompactTransfer(dst, row, left, right, cy)
			continue
		}
		if row.crew {
			drawCrewSide(dst, left, cy, -1)
			drawCrewSide(dst, right, cy, 1)
		} else {
			if !s.Sorting {
				drawMenuKey(dst, strconv.Itoa(i+1), rect.Min.X+14, cy, true)
			}
			drawLot(dst, row.icon, row.total-row.taken, cy, -1, menuGold)
			drawLot(dst, row.icon, row.taken, cy, 1, colorGood)
		}
		y := cy - 15
		if row.detail != "" {
			y -= 10
		}
		drawTextCentered(dst, row.name, 640, y, menuHeadingSmall, menuGold)
		if row.detail != "" {
			drawTextCentered(dst, row.detail, 640, cy+9, gfx.FaceSmall(), colorText)
		}
	}
	drawDivider(dst, 112, 1168, 676, colorBrass)
	if !s.Sorting && gs.onRun(n) {
		forecast, threat, food, fed := gs.runPreview(n, p.holds.get(""))
		drawTextFace(dst, forecast, 120, 686, gfx.FaceHeading(), menuGold)
		drawTextFace(dst, threat, 120, 710, gfx.FaceMedium(), colorText)
		ink := colorWarn
		if fed {
			ink = colorGood
		}
		drawTextFace(dst, food, 120, 733, gfx.FaceMedium(), ink)
		if (selected > 0 || s.TakeHull) && !gs.lawfulPrize(n) {
			drawTextFace(dst, "This cargo is stolen. Customs can seize it.", 120, 754, gfx.FaceSmall(), colorWarn)
		}
	} else if !s.Sorting {
		msg := "Leave everything to grant safe passage."
		if selected > 0 {
			msg = fmt.Sprintf("%s will keep %s.", n.GetName(), crates(n.LoadSize()-selected))
		}
		if gs.scene.TakeHull {
			msg = fmt.Sprintf("Your prize will carry %s.", crates(n.LoadSize()-selected))
		}
		if gs.bountyTarget(n.GetID()) {
			if gs.scene.TakeHull || selected > 0 {
				msg += fmt.Sprintf(" Earn %dg.", bountyPay)
			} else {
				msg += fmt.Sprintf(" Lose the %dg bounty.", bountyPay)
			}
		}
		drawTextFace(dst, msg, 120, 694, gfx.FaceHeading(), colorText)
		if r := gs.receiptFor(n); r == nil {
			drawTextFace(dst, stolenWarning, 120, 721, gfx.FaceMedium(), colorWarn)
		} else if gs.needsPowder(r) {
			hint := "Leave the powder and Pym can’t promise you naval protection."
			ink := colorWarn
			if s.TakeHull || s.totalOrder().Goods[economy.GoodPowder] > 0 {
				hint = "Dock under English colours before " + monthStart(gs.diplomacy.Channel.Next).Full() + " to win naval protection."
				ink = colorGood
			}
			drawTextFace(dst, hint, 120, 721, gfx.FaceHeading(), ink)
		}
	} else if _, _, spare := spareMove(left, right); spare == 0 {
		msg := "Confirm to move crew and cargo."
		if s.Kind != cargoScene {
			msg = "Confirm the loot to move everything."
		}
		drawTextFace(dst, msg, 120, 694, gfx.FaceHeading(), colorText)
		hint := "Open All ships to review the fleet."
		if p.transfer[focus].crew {
			hint = "Leave one fit hand on every ship at sea."
			if s.TakeHull {
				hint = "Keep two fit hands on the flagship to claim the prize."
			}
		}
		drawTextFace(dst, hint, 120, 721, gfx.FaceMedium(), colorWarn)
	}
	for i, btn := range gs.buttons {
		if i < 2*len(p.transfer) {
			drawTransferArrow(dst, btn, float32(i%2*2-1))
		} else {
			gs.drawMenuButton(dst, btn)
		}
	}
}

// Even a prize with every type of freight and two guarded holds fits
// on one board. Keep the same arrow targets and show each side's count.
func (gs *GameState) drawCompactTransfer(dst *ebiten.Image, row lootRow, left, right *fleetHold, y int) {
	label := row.name
	if !row.crew && row.detail != "" {
		label += "   ·   " + row.detail
	}
	drawTextCentered(dst, truncateText(label, 312, gfx.FaceSmall()), 640, y-7, gfx.FaceSmall(), menuGold)
	for _, side := range []int{-1, 1} {
		h, count, ink := left, row.total-row.taken, color.Color(menuGold)
		if side > 0 {
			h, count, ink = right, row.taken, colorGood
		}
		x := 640 + side*277
		if row.crew {
			label := fmt.Sprintf("%d of %d hands", h.fit, h.watch)
			if old := h.originalFit(gs); old != h.fit {
				label = fmt.Sprintf("%d → %s", old, handCount(h.fit))
			}
			drawTextCentered(dst, label, x+side*95, y-8, gfx.FaceHeading(), ink)
			continue
		}
		drawTextCentered(dst, strconv.Itoa(count), x, y-9, gfx.FaceTitle(), ink)
		for i := range min(8, count) {
			row.icon.draw(dst, x+side*(42+22*i)-12, y-12, 24)
		}
	}
}

func drawCrewSide(dst *ebiten.Image, h *fleetHold, cy, side int) {
	x := 640 + side*277
	ink := colorGood
	if h.fit < h.watch {
		ink = colorWarn
	}
	drawTextCentered(dst, strconv.Itoa(h.fit), x, cy-21, menuHeading, ink)
	status := "Full watch"
	if h.fit < h.watch {
		status = fmt.Sprintf("%d short", h.watch-h.fit)
	}
	if h.fit > h.watch {
		status = fmt.Sprintf("%d spare", h.spare())
	}
	if h.fit == h.maxFit {
		status = "Berths full"
	}
	for i := range 3 {
		cx := x + side*(42+18*i)
		drawSailor(dst, image.Rect(cx-10, cy-15, cx+10, cy+15), ink, h.fit > i)
	}
	drawTextCentered(dst, status, x+side*131, cy-9, gfx.FaceMedium(), ink)
}

func drawLot(dst *ebiten.Image, icon menuIcon, count, cy, side int, ink color.Color) {
	if count == 0 {
		ink = colorTextOff
	}
	drawTextCentered(dst, strconv.Itoa(count), 640+side*277, cy-21, menuHeading, ink)
	// Fan out small stacks and keep large loads inside the column.
	n := min(count, 8)
	step := min(35, 120/max(1, n-1))
	for i := range n {
		icon.draw(dst, 640+side*(330+i*step)-25, cy-25, 50)
	}
}
