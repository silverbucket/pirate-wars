package game

import (
	"fmt"
	"image"
	"image/color"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/town"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// A scene places orders on the painting. Keep the same buttons, hit testing,
// footer and keyboard shortcuts that the rest of the port uses.
type tradeScene struct {
	paint   func(*ebiten.Image, overlayScreen)
	buttons []button
	targets []auxHitTarget
}

func (gs *GameState) trading() bool {
	return ViewType == world.ViewTypeOffshore || ViewType == world.ViewTypeDock && gs.dockTown != nil && (gs.dockPage == dockPageWorks || gs.dockPage == dockPageMerchant)
}

func (s *overlayScreen) place(r overlayRow, zones ...image.Rectangle) {
	s.rows = append(s.rows, r)
	for i, a := range r.buttons {
		s.trade.buttons = append(s.trade.buttons, button{label: a.label, rect: zones[i], action: a.do, enabled: !a.disabled, disabledReason: a.disabledReason, style: a.style})
	}
}

func (gs *GameState) drawTrade(dst *ebiten.Image, s overlayScreen) {
	s.trade.paint(dst, s)
	fillRect(dst, image.Rect(0, 724, 1280, 800), menuInk)
	drawDivider(dst, 0, 1280, 724, colorBrassDim)
	if ViewType == world.ViewTypeDock {
		note := gs.tradeReceipt
		if note == "" {
			note = gs.fleetStores()
		}
		if gs.dockPage == dockPageMerchant && gs.job.due != 0 {
			c := s.rows[len(s.rows)-5]
			if gs.tradeReceipt == "" {
				note = ""
			}
			note += "  " + c.text + "   " + c.subtext
		}
		drawTextFace(dst, note, 43, 732, gfx.FaceTitle(), menuGold)
		if gs.dockPage == dockPageMerchant {
			tradeLines(dst, s.rows[len(s.rows)-2].text, 43, 760, 970, 18, gfx.FaceHeading(), colorText)
		} else {
			drawTextFace(dst, gs.portTrade(gs.dockTown), 43, 762, gfx.FaceHeading(), colorText)
		}
	} else if gs.orderBoat.Boat != "" {
		if note := gs.shoreNews(); note != "" {
			lanternIcon.draw(dst, 34, 740, 42)
			tradeLines(dst, note, 92, 731, 775, 18, gfx.FaceHeading(), menuGold)
			drawTextFace(dst, gs.boatStores(), 92, 771, gfx.FaceHeading(), colorText)
		}
	}
	for _, b := range gs.buttons {
		gs.drawMenuButton(dst, b)
	}
}

func tradeShade(dst *ebiten.Image, r image.Rectangle) {
	fillRoundedRect(dst, r.Add(image.Pt(1, 4)), 8, nrgba(4, 8, 7, 130))
	fillRoundedRect(dst, r, 8, nrgba(4, 25, 29, 235))
	strokeRoundedRect(dst, r, 8, 1, colorBrass)
}

func tradeLines(dst *ebiten.Image, message string, x, y, w, step int, face text.Face, ink color.Color) {
	for i, line := range wrapTextPixels(message, w, face) {
		drawTextFace(dst, line, x, y+step*i, face, ink)
	}
}

func (gs *GameState) tradeHeading(dst *ebiten.Image, s overlayScreen) {
	for i := range 120 {
		fillRect(dst, image.Rect(0, i, 1280, i+1), nrgba(5, 15, 20, uint8(238-i*2)))
	}
	drawTextFace(dst, s.title, 33, 12, menuHeading, menuGold)
	drawTextFace(dst, s.subtitle, 36, 61, gfx.FaceTitle(), menuInk)
	drawTextFace(dst, s.subtitle, 35, 59, gfx.FaceTitle(), colorText)
	drawTextRight(dst, gs.clock.Date().Full(), 1246, 12, gfx.FaceTitle(), colorText)
	drawTextRight(dst, fmt.Sprintf("%s     Hold   %d of %d spaces", gs.goldLine(), gs.hold.Cargo.Used(), gs.hold.Cargo.Capacity()), 1246, 38, gfx.FaceTitle(), menuGold)
}

// Give each port two familiar faces. Their portraits do not consume crew
// slots, random rolls or save fields.
func (gs *GameState) drawLocal(dst *ebiten.Image, p *town.Town, master bool, x, y, size int) {
	at := p.GetPos()
	// Each row is the same person at five ages. Choose adult sitters
	// in repose and keep the two roles distinct within a town.
	faces := [...]int{1, 12, 16, 24, 28, 40, 48}
	n := int((uint64(at.X*41+at.Y*73) + gs.seed) % uint64(len(faces)))
	if master {
		n = (n + 3) % len(faces)
	}
	cell := faces[n]
	sheet := [...]string{"traders-f.jpg", "traders-m.jpg"}[cell/25]
	paintCell(dst, cutSheet(sheet), cell%25, x, y, size, 1, 1)
}

func (gs *GameState) fleetStores() string {
	if gs.mealsLeft() == 0 {
		return fmt.Sprintf("We need %s more to feed %s on %s.", countRations(gs.rationsFor(1)-gs.rations()), countHands(gs.galleyHands()), gs.nextStores())
	}
	return fmt.Sprintf("We can feed %s for %s.", countHands(gs.galleyHands()), economy.CountMonths(gs.mealsLeft()))
}
