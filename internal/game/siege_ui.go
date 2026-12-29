package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The same fort remains visible after surrender. Use the national pattern
// and name as well as the colour so a returning captain can identify it.
func (gs *GameState) drawFortLabel(dst *ebiten.Image, cx, top int, port, flag string) {
	name := port + " · " + flag
	if gs.siegePending() {
		name += " · Under siege"
	}
	f := gfx.FaceSmall()
	width := gfx.TextWidthFace(name, f) + 48
	height := gfx.TextHeightFace(f) + 10
	x := max(6, min(cx-width/2, viewportRect.Dx()-width-6))
	y := max(6, top-height-8)
	r := image.Rect(x, y, x+width, y+height)
	drawDropShadow(dst, r, 6)
	fillRoundedRect(dst, r, 6, colorNoticeBg)
	strokeRoundedRect(dst, r, 6, 1, colorBrass)
	drawTextFace(dst, name, x+37, y+5, f, colorBrassBright)
	x, y = x+10, y+height/2-6
	fillRect(dst, image.Rect(x, y, x+19, y+12), common.Flags[factionIndex(flag)].Color)
	switch flag {
	case "English":
		fillRect(dst, image.Rect(x+7, y, x+10, y+12), colorHeading)
		fillRect(dst, image.Rect(x, y+5, x+19, y+7), colorHeading)
	case "French":
		drawDiamond(dst, float32(x+9), float32(y+6), 4, colorHeading)
	}
}

func (gs *GameState) siegeBriefing() bool {
	return ViewType == world.ViewTypeMainMap && gs.siegePending() && gs.clock.CurrentTick() == 0 && gs.paused && gs.canDivertPirate()
}

func siegePanel() image.Rectangle {
	x, y := viewportRect.Min.X+viewportRect.Dx()/2, viewportRect.Min.Y+15
	return image.Rect(x-430, y, x+430, y+190)
}

func (gs *GameState) drawSiegeBriefing(dst *ebiten.Image) {
	p := gs.towns.GetByID(gs.siege.Port)
	r := siegePanel()
	drawDropShadow(dst, r, 9)
	drawCard(dst, r, 9, colorNoticeBg, colorBrass)
	x, y := r.Min.X+246, r.Min.Y+14
	drawRun(dst, image.Rect(r.Min.X+14, y, x-16, y+115), 0, 0)
	drawTextFace(dst, "The siege of "+p.GetName(), x, y, gfx.FaceTitle(), menuGold)
	drawTextRight(dst, gs.siegeTimeLeft(), r.Max.X-18, y, gfx.FaceTitle(), menuGold)
	lines := []string{
		"English guns are pounding the fort from the hills. The harbour is still open.",
		"At dawn on " + dueDate(gs.siege.Deadline) + ", the French will run out of powder and have to surrender.",
		"A merchant carries the six crates they need. The pirate " + gs.pirate.Ship.GetName() + " wants half.",
		"Drive him off now, or dock and sell your own three crates to make up the loss.",
	}
	for i, line := range lines {
		drawTextFace(dst, line, x, y+32+i*21, gfx.FaceMedium(), colorText)
	}
	drawDivider(dst, r.Min.X+16, r.Max.X-16, r.Max.Y-49, colorBrassDim)
	x, y = r.Min.X+18, r.Max.Y-35
	x += drawKeycap(dst, "H", x, y, true) + 7
	drawTextFace(dst, "Fight the pirate ("+economy.CountDays(economy.Days(battleTicks))+")", x, y+1, gfx.FaceMedium(), colorText)
	x = r.Min.X + 204
	x += drawKeycap(dst, "Space", x, y, true) + 7
	drawTextFace(dst, "Let him take half. Press N after the raid to sail to "+p.GetName()+" with your powder.", x, y+1, gfx.FaceMedium(), colorText)
}

// The lookout's view shows how far the powder ship has got beyond the
// raider. The town market still decides when the cargo actually arrives.
func drawRun(dst *ebiten.Image, r image.Rectangle, progress, clock float64) {
	view := dst.SubImage(r).(*ebiten.Image)
	w, h := float64(r.Dx()), float64(r.Dy())
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(w/1150, h/545)
	op.GeoM.Translate(float64(r.Min.X)-130*w/1150, float64(r.Min.Y))
	view.DrawImage(menuImage("quay.jpg"), op)
	x, y := float32(r.Min.X), float32(r.Min.Y)
	// Smoke blows inland from the batteries. A fresh discharge rolls
	// across the parapet before dissolving into the older clouds.
	for i := range 18 {
		age := math.Mod(clock*.32+float64(i)/18, 1)
		cx := x + float32(w*(.79-.19*age+.03*math.Sin(float64(i)*8)))
		cy := y + float32(h*(.39-.45*age))
		vector.DrawFilledCircle(view, cx, cy, float32(4+age*12), nrgba(46, 34, 32, uint8(150*(1-age))), true)
	}
	drawPortFlag(view, r, image.Pt(r.Max.X-29, r.Min.Y+int(h*.32)), "French")
	bow := float64(r.Min.X) + w*(.04+progress*.56)
	deck := float64(r.Min.Y) + h*.83 + math.Sin(clock*2)*1.3
	size := h * .61
	// A bright wake grows with the head start. The lantern marks
	// the point beyond which the raider cannot catch the merchant.
	end := x + float32(w*.60+size*.5)
	for px := x + 8; px < end; px += 7 {
		ink := nrgba(255, 230, 167, 155)
		if px < float32(bow)+float32(size)*.5 {
			ink = nrgba(215, 255, 255, 225)
		}
		vector.DrawFilledCircle(view, px, float32(deck+4), 1.2, ink, true)
	}
	drawDiamond(view, end, float32(deck+4), 3.5, menuGold)
	// Fill the sloop's sails inside the rigging of the quay artwork.
	mast := float32(bow + .5*size)
	boom := float32(deck - .24*size)
	drawTriangle(view, mast, boom, mast, float32(deck-.76*size), float32(bow+.06*size), boom, colorHeading)
	drawTriangle(view, mast+2, boom, mast+2, float32(deck-.82*size), float32(bow+.84*size), boom, colorBrassBright)
	drawShip(view, "quay-sloop.png", bow, deck-.93*size, size)
	strokeRect(dst, r, colorBrass)
}

func (d *duel) drawRelief(dst *ebiten.Image, reduced bool) {
	r := d.relief
	// Keep both ships and their nameplates clear, including at the
	// closest zoom. The two hulls can be on opposite edges at once.
	box := image.Rect(184, 10, 694, 115)
	for _, corner := range []image.Point{{184, 10}, {12, 198}, {12, 451}, {756, 198}, {756, 451}} {
		box = box.Add(corner.Sub(box.Min))
		if !d.coversShip(box.Inset(-50)) {
			break
		}
	}
	drawCard(dst, box, 8, nrgba(7, 23, 30, 242), colorBrass)
	lead, t := r.lead/reliefSeconds, d.clock
	if r.clear {
		lead = 1
	}
	if reduced {
		t = 0
	}
	drawRun(dst, image.Rect(box.Min.X+8, box.Min.Y+8, box.Min.X+189, box.Max.Y-8), lead, t)
	x, y := box.Min.X+202, box.Min.Y+8
	ink := color.Color(menuGold)
	if r.clear {
		ink = colorGood
	}
	drawTextFace(dst, "Siege of "+r.port, x, y, gfx.FaceHeading(), ink)
	drawTextFace(dst, fmt.Sprintf("The fort needs all %d crates of powder.", r.crates), x, y+23, gfx.FaceMedium(), colorText)
	for i, line := range wrapTextPixels(r.report(d.now), box.Max.X-x-8, gfx.FaceMedium()) {
		drawTextFace(dst, line, x, y+49+i*17, gfx.FaceMedium(), ink)
	}
}

// Use the normal pause and log. A higher-priority stop keeps its own banner.
func (gs *GameState) siegeDispatch() bool {
	return ViewType == world.ViewTypeMainMap && gs.paused && gs.siege.Port != "" &&
		gs.clock.CurrentTick() == gs.siege.Deadline && gs.siege.helped() &&
		gs.heldNotice == gs.siegeResult()+" · Space to resume" && gs.activeNotice() == gs.heldNotice
}

func siegeDispatchRect() image.Rectangle {
	x := viewportRect.Min.X + viewportRect.Dx()/2
	return image.Rect(x-338, 22, x+338, 166)
}

func (gs *GameState) drawSiegeDispatch(dst *ebiten.Image) {
	p := gs.towns.GetByID(gs.siege.Port)
	r := siegeDispatchRect()
	drawDropShadow(dst, r, 9)
	drawCard(dst, r, 9, colorNoticeBg, colorBrass)
	art := image.Rect(r.Min.X+12, r.Min.Y+12, r.Min.X+197, r.Max.Y-12)
	drawPainting(dst, menuImage("quay.jpg"), art)
	strokeRect(dst, art, colorBrass)
	drawPortFlag(dst, art, image.Pt(art.Max.X-30, art.Min.Y+36), p.GetFlag())
	x, y := art.Max.X+16, r.Min.Y+10
	drawTextFace(dst, p.GetName()+" holds!", x, y, menuHeading, menuGold)
	line := "The powder you sold kept the fort’s guns firing."
	if gs.siege.Landed {
		line = "The ship you protected brought the powder through."
	}
	drawTextFace(dst, line, x, y+45, gfx.FaceMedium(), colorText)
	drawTextFace(dst, "The garrison fires a salute in your honour.", x, y+65, gfx.FaceMedium(), colorText)
	drawTextFace(dst, gs.siegeCredit(), x, y+99, gfx.FaceHeading(), colorGood)
	k := r.Max.X - 154
	k += drawKeycap(dst, "Space", k, y+97, true) + 7
	drawTextFace(dst, "Resume sailing", k, y+99, gfx.FaceMedium(), colorText)
}
