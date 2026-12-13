package main

import (
	"image"
	"image/color"
	"time"

	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// noticeDuration is how long a transient message stays on screen.
const noticeDuration = 2500 * time.Millisecond

// notice is a short-lived message shown across the top of the viewport.
//
// Several commands used to fail silently — examining with nothing in sight,
// docking away from a town — which leaves the player unable to tell a broken
// key from an unmet condition.
type notice struct {
	text    string
	shownAt time.Time
}

// setNotice replaces any message on screen with text.
func (gs *GameState) setNotice(text string) {
	gs.notice = notice{text: text, shownAt: time.Now()}
}

// activeNotice returns the message still within its display window, or "".
func (gs *GameState) activeNotice() string {
	if gs.notice.text == "" || time.Since(gs.notice.shownAt) > noticeDuration {
		return ""
	}
	return gs.notice.text
}

// drawNotice renders the current message or paused state as a sleek floating banner.
func (gs *GameState) drawNotice(screen *ebiten.Image) {
	msg := gs.activeNotice()
	isPausedBanner := false
	if msg == "" && gs.paused && ViewType == world.ViewTypeMainMap {
		isPausedBanner = true
	}
	if msg == "" && !isPausedBanner {
		return
	}

	mid := viewportRect.Min.X + viewportRect.Dx()/2
	y := viewportRect.Min.Y + 18

	if isPausedBanner {
		// Rich paused banner with pause icon + Space keycap.
		fHead := gfx.FaceHeading()
		fBody := gfx.FaceSmall()
		pW := gfx.TextWidthFace("PAUSED", fHead)
		rW := gfx.TextWidthFace("Resume sailing", fBody)
		kW := gfx.TextWidthFace("Space", gfx.FaceKeycap()) + 10
		w := 18 + 14 + pW + 16 + kW + 8 + rW + 18
		h := 36
		rect := image.Rect(mid-w/2, y, mid+w/2, y+h)
		drawDropShadow(screen, rect, 8)
		fillRoundedRect(screen, rect, 8, colorNoticeBg)
		strokeRoundedRect(screen, rect, 8, 1.2, colorWarn)

		// Pause double-bar icon.
		ix := float32(rect.Min.X + 16)
		iy := float32(rect.Min.Y + 11)
		vector.DrawFilledRect(screen, ix, iy, 3.5, 14, colorWarn, false)
		vector.DrawFilledRect(screen, ix+6, iy, 3.5, 14, colorWarn, false)

		cx := rect.Min.X + 34
		drawTextFace(screen, "PAUSED", cx, rect.Min.Y+(h-gfx.TextHeightFace(fHead))/2, fHead, colorWarn)
		cx += pW + 14
		// Vertical divider dot
		vector.DrawFilledCircle(screen, float32(cx-7), float32(rect.Min.Y+h/2), 1.5, colorPanelEdge, true)
		kw := drawKeycap(screen, "Space", cx, rect.Min.Y+(h-gfx.TextHeightFace(gfx.FaceKeycap())-5)/2, true)
		drawTextFace(screen, "Resume sailing", cx+kw+8, rect.Min.Y+(h-gfx.TextHeightFace(fBody))/2, fBody, colorText)
		return
	}

	f := gfx.FaceMedium()
	tw := gfx.TextWidthFace(msg, f)
	th := gfx.TextHeightFace(f)
	w := tw + 40
	h := th + 18
	rect := image.Rect(mid-w/2, y, mid+w/2, y+h)
	drawDropShadow(screen, rect, 8)
	fillRoundedRect(screen, rect, 8, colorNoticeBg)
	strokeRoundedRect(screen, rect, 8, 1.2, colorBrass)

	// Accent diamond indicator on left.
	dx := float32(rect.Min.X + 15)
	dy := float32(rect.Min.Y + h/2)
	drawDiamond(screen, dx, dy, 4, colorBrassBright)
	drawTextFace(screen, msg, rect.Min.X+26, rect.Min.Y+(h-th)/2, f, colorHeading)
}

func drawDiamond(dst *ebiten.Image, cx, cy, r float32, c color.Color) {
	var p vector.Path
	p.MoveTo(cx, cy-r)
	p.LineTo(cx+r, cy)
	p.LineTo(cx, cy+r)
	p.LineTo(cx-r, cy)
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(dst, &p, nil, op)
}

// drawHarbour stays visible until the captain docks or sets sail, framed as an
// inviting maritime arrival placard with crisp keycap prompts.
func drawHarbour(screen *ebiten.Image, name string) {
	mid := viewportRect.Min.X + viewportRect.Dx()/2
	nameW := gfx.TextWidthFace(name, gfx.FaceDisplay())
	promptW := 272
	w := max(max(nameW+68, promptW+48), 320)
	h := 94
	y := viewportRect.Min.Y + 18
	panel := image.Rect(mid-w/2, y, mid+w/2, y+h)

	drawDropShadow(screen, panel, 10)
	fillRoundedRect(screen, panel, 10, colorNoticeBg)
	strokeRoundedRect(screen, panel, 10, 1.5, colorBrass)
	strokeRoundedRect(screen, panel.Inset(3), 7, 1, nrgba(148, 122, 74, 110))

	// Micro-header above port name.
	drawTextCentered(screen, "HARBOUR ANCHORAGE", mid, panel.Min.Y+10, gfx.FaceMicro(), colorBrass)
	// Crisp display port name.
	drawTextCentered(screen, name, mid, panel.Min.Y+25, gfx.FaceDisplay(), colorBrassBright)

	// Subtle brass hairline separating title and prompts.
	drawDivider(screen, panel.Min.X+24, panel.Max.X-24, panel.Min.Y+55, colorSubtleEdge)

	// Keycap prompts centered cleanly on the bottom strip.
	fPrompt := gfx.FaceSmall()
	fKey := gfx.FaceKeycap()
	k1W := gfx.TextWidthFace("Enter", fKey) + 10
	l1W := gfx.TextWidthFace("Visit port", fPrompt)
	k2W := gfx.TextWidthFace("W", fKey) + 10
	l2W := gfx.TextWidthFace("Set sail", fPrompt)
	sepW := 26
	totalW := k1W + 6 + l1W + sepW + k2W + 6 + l2W

	x := mid - totalW/2
	rowY := panel.Min.Y + 64
	keyH := gfx.TextHeightFace(fKey) + 5
	txtY := rowY + (keyH-gfx.TextHeightFace(fPrompt))/2

	x += drawKeycap(screen, "Enter", x, rowY, true) + 6
	drawTextFace(screen, "Visit port", x, txtY, fPrompt, colorText)
	x += l1W + sepW/2
	vector.DrawFilledCircle(screen, float32(x), float32(rowY+keyH/2), 1.8, colorBrassDim, true)
	x += sepW/2
	x += drawKeycap(screen, "W", x, rowY, true) + 6
	drawTextFace(screen, "Set sail", x, txtY, fPrompt, colorText)
}
