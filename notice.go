package main

import (
	"image"
	"time"

	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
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

// drawNotice renders the current message as a banner near the top of the map.
func (gs *GameState) drawNotice(screen *ebiten.Image) {
	text := gs.activeNotice()
	if text == "" && gs.paused && ViewType == world.ViewTypeMainMap {
		text = "Paused    [Space] Resume sailing"
	}
	if ViewType == world.ViewTypeMainMap && !gs.paused && gs.player != nil && gs.player.GetSail() != sailing.SailFurled {
		if port := gs.markedPort(); port != nil && port == gs.adjacentDockTown() {
			if text != "" {
				text += "    /    "
			}
			text += port.GetName() + "    [Enter] Dock"
		}
	}
	if text == "" {
		return
	}

	w := gfx.TextWidth(text) + 24
	h := gfx.LineHeight + 14
	x := viewportRect.Min.X + (viewportRect.Dx()-w)/2
	y := viewportRect.Min.Y + 16

	rect := image.Rect(x, y, x+w, y+h)
	fillRect(screen, rect, colorNoticeBg)
	strokeRect(screen, rect, colorHeading)
	drawText(screen, text, x+12, y+7, colorHeading)
}

// drawHarbour stays visible until the captain docks or sets sail.
func drawHarbour(screen *ebiten.Image, name string) {
	mid := viewportRect.Min.X + viewportRect.Dx()/2
	half := max(146, gfx.TextWidth(name)+22)
	y := viewportRect.Min.Y + 20
	panel := image.Rect(mid-half, y, mid+half, y+70)
	fillRect(screen, panel, colorNoticeBg)
	strokeRect(screen, panel, colorHeading)
	op := &text.DrawOptions{}
	op.GeoM.Scale(2, 2)
	op.GeoM.Translate(float64(mid-gfx.TextWidth(name)), float64(y+8))
	op.ColorScale.ScaleWithColor(colorHeading)
	text.Draw(screen, name, gfx.Face(), op)
	drawText(screen, "[Enter]", mid-118, y+44, colorHeadingNeedle)
	drawText(screen, "Visit port", mid-68, y+44, colorText)
	drawText(screen, "[W]", mid+30, y+44, colorHeadingNeedle)
	drawText(screen, "Set sail", mid+56, y+44, colorText)
}
