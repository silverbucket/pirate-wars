package game

import (
	"image"
	"image/color"
	"time"

	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/storage"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// noticeDuration is how long a transient message stays on screen.
const noticeDuration = 2500 * time.Millisecond

// notice is a short-lived message shown across the top of the viewport.
type notice struct {
	routinePay    bool
	discovery     bool
	text          string
	atSea         string
	shownAt       time.Time
	watchSpecific bool // A departure or trial reminder names the current watch.
}

// setNotice replaces any message on screen with text.
func (gs *GameState) setNotice(text string) {
	gs.notice = notice{text: text, shownAt: time.Now()}
}

// The watch can furl on arrival, and the player can change sail while
// the banner is visible. Resolve the next action when drawing it.
func (gs *GameState) showDiscoveryNotice() {
	gs.notice = notice{shownAt: time.Now(), discovery: true}
}

func (gs *GameState) discoveryHint(action string) string {
	if gs.player.GetSail() == sailing.SailFurled {
		return "Press Enter to " + action + "."
	}
	return "Furl sails (3) and press Enter to " + action + "."
}

// Restore the sea alert unless a menu action replaced it.
func (gs *GameState) restoreSeaNotice() {
	if gs.notice.atSea != "" {
		gs.notice.text, gs.notice.atSea = gs.notice.atSea, ""
		gs.notice.shownAt = time.Now()
	}
}

// activeNotice returns the message still within its display window, or "".
func (gs *GameState) activeNotice() string {
	if time.Since(gs.notice.shownAt) <= noticeDuration {
		if gs.notice.discovery && gs.notice.atSea == "" {
			if w := gs.wreckHere(); w != nil {
				return w.label() + " · " + gs.discoveryHint("salvage")
			}
			if gs.nearbyChest() != nil {
				return "Treasure ashore · " + gs.discoveryHint("dig")
			}
			if gs.nearbyWreck() != nil {
				return "Wreck alongside · " + gs.discoveryHint("salvage")
			}
		} else if gs.notice.text != "" {
			return gs.notice.text
		}
	}

	if ViewType == world.ViewTypeMainMap && gs.player != nil {
		if gs.paused && gs.heldNotice != "" {
			return gs.heldNotice
		}
		if p := gs.petitionPort(); p != nil {
			return gs.buoyHint(p)
		}
		if hint, _ := gs.blockadeHint(); hint != "" {
			return hint
		}
		if !gs.paused && gs.retryDue != 0 {
			return "Checking traffic · " + gs.waitBill(gs.retryDue)
		}
		if gs.assaultUnderway() {
			if gs.paused && gs.siege.Assault.Side != "" {
				return "The siege continues. Press Space to resume sailing."
			}
			if gs.paused {
				return "English boats are closing on Coral Gate. Press Space to sail or N to approach the fort."
			}
			if gs.clock.CurrentTick() >= firstLanding {
				a := gs.siege.Assault
				p := gs.towns.GetByID(gs.siege.Port)
				boats := a.Side != "English"
				if gs.course.Active || a.Shots[1] == 2 || boats && a.holds(1, p.Market().Stock(economy.GoodPowder)) {
					return ""
				}
				if gs.assaultRange(boats) > 3 && gs.player.GetPos().X <= p.GetPos().X {
					if gs.atWestBerth() {
						return "Press M to plot southeast past the pier, then northeast. Press N to sail."
					}
					return "Press M to plot a course to the water east of the pier, then N to sail."
				}
				return ""
			}
			if gs.arrivalDockPort() != "" || gs.adjacentDockTown() != nil {
				return ""
			}
			if gs.siege.Assault.Side == "" && gs.markedPort() == gs.towns.GetByID(gs.siege.Port) && !gs.course.Active {
				return "Press N to sail to the French quay. Your first shot commits you to a side."
			}
			return ""
		}
		if gs.siegePending() && !gs.paused && gs.arrivalDockPort() == "" {
			return gs.siegeNotice()
		}
	}
	return ""
}

// pausedBannerRect computes the paused banner frame for both drawing and hit-testing.
func pausedBannerRect() image.Rectangle {
	mid := viewportRect.Min.X + viewportRect.Dx()/2
	y := viewportRect.Min.Y + 18
	fHead := gfx.FaceHeading()
	fBody := gfx.FaceSmall()
	pW := gfx.TextWidthFace("PAUSED", fHead)
	rW := gfx.TextWidthFace("Resume sailing", fBody)
	kW := gfx.TextWidthFace("Space", gfx.FaceKeycap()) + 10
	w := 18 + 14 + pW + 16 + kW + 8 + rW + 18
	return image.Rect(mid-w/2, y, mid+w/2, y+38)
}

// arrivalDockPort returns the marked destination port when the captain arrives
// alongside it under sail (used for the arrival docking prompt).
func (gs *GameState) arrivalDockPort() string {
	if gs.fighting() || ViewType != world.ViewTypeMainMap || gs.paused || gs.player == nil || gs.player.GetSail() == sailing.SailFurled {
		return ""
	}
	if port := gs.markedPort(); port != nil && port == gs.adjacentDockTown() && !gs.portClosed(port) && !gs.underInspection(port) {
		return port.GetName()
	}
	return ""
}

// arrivalBannerRect computes the floating arrival docking banner bounds.
func arrivalBannerRect(portName string) image.Rectangle {
	mid := viewportRect.Min.X + viewportRect.Dx()/2
	y := viewportRect.Min.Y + 18
	fHead := gfx.FaceHeading()
	fBody := gfx.FaceSmall()
	pW := gfx.TextWidthFace(portName, fHead)
	kW := gfx.TextWidthFace("Enter", gfx.FaceKeycap()) + 10
	dW := gfx.TextWidthFace("Dock", fBody)
	w := 18 + 14 + pW + 16 + kW + 8 + dW + 18
	return image.Rect(mid-w/2, y, mid+w/2, y+38)
}

// drawNotice renders the current message, paused state, or destination arrival
// docking prompt as a sleek floating banner.
func (gs *GameState) drawNotice(screen *ebiten.Image) {
	if gs.saves.failed && ViewType != world.ViewTypeTitle && ViewType != world.ViewTypeCareers {
		// Stays up until a save works. A passing message is easy to miss.
		text, f := storage.SaveFailed, gfx.FaceSmall()
		r := image.Rect(8, 8, 8+gfx.TextWidthFace(text, f)+20, 34)
		fillRoundedRect(screen, r, 6, colorNoticeBg)
		strokeRoundedRect(screen, r, 6, 1.2, colorDanger)
		drawTextFace(screen, text, r.Min.X+10, r.Min.Y+(r.Dy()-gfx.TextHeightFace(f))/2, f, colorDanger)
	}
	if gs.drawMerchantSight(screen) {
		return
	}
	if gs.siegeBriefing() {
		gs.drawSiegeBriefing(screen)
		return
	}
	if gs.siegeDispatch() {
		box := gs.dispatchPanel()
		gs.defenceReport().draw(screen, box)
		gs.drawMenuButton(screen, button{rect: gateContinue(box), label: "Resume sailing (Space)", enabled: true, style: btnPrimary})
		return
	}
	if gs.linePanelVisible() {
		gs.drawLinePanel(screen)
		return
	}
	msg := gs.activeNotice()
	isPausedBanner := false
	if msg == "" && gs.paused && ViewType == world.ViewTypeMainMap {
		isPausedBanner = true
	}
	arrivalPort := gs.arrivalDockPort()
	if msg == "" && !isPausedBanner && arrivalPort == "" {
		return
	}

	if isPausedBanner {
		rect := pausedBannerRect()
		h := rect.Dy()
		drawDropShadow(screen, rect, 8)
		fillRoundedRect(screen, rect, 8, colorNoticeBg)
		strokeRoundedRect(screen, rect, 8, 1.2, colorWarn)

		ix := float32(rect.Min.X + 16)
		iy := float32(rect.Min.Y + 12)
		vector.DrawFilledRect(screen, ix, iy, 3.5, 14, colorWarn, false)
		vector.DrawFilledRect(screen, ix+6, iy, 3.5, 14, colorWarn, false)

		fHead := gfx.FaceHeading()
		fBody := gfx.FaceSmall()
		pW := gfx.TextWidthFace("PAUSED", fHead)
		cx := rect.Min.X + 34
		drawTextFace(screen, "PAUSED", cx, rect.Min.Y+(h-gfx.TextHeightFace(fHead))/2, fHead, colorWarn)
		cx += pW + 14
		vector.DrawFilledCircle(screen, float32(cx-7), float32(rect.Min.Y+h/2), 1.5, colorPanelEdge, true)
		kw := drawKeycap(screen, "Space", cx, rect.Min.Y+(h-gfx.TextHeightFace(gfx.FaceKeycap())-4)/2, true)
		drawTextFace(screen, "Resume sailing", cx+kw+8, rect.Min.Y+(h-gfx.TextHeightFace(fBody))/2, fBody, colorText)
		return
	}

	if msg == "" && arrivalPort != "" {
		rect := arrivalBannerRect(arrivalPort)
		h := rect.Dy()
		drawDropShadow(screen, rect, 8)
		fillRoundedRect(screen, rect, 8, colorNoticeBg)
		strokeRoundedRect(screen, rect, 8, 1.3, colorGoodEdge)

		drawDiamond(screen, float32(rect.Min.X+18), float32(rect.Min.Y+h/2), 4, colorGood)
		fHead := gfx.FaceHeading()
		fBody := gfx.FaceSmall()
		pW := gfx.TextWidthFace(arrivalPort, fHead)
		cx := rect.Min.X + 32
		drawTextFace(screen, arrivalPort, cx, rect.Min.Y+(h-gfx.TextHeightFace(fHead))/2, fHead, colorBrassBright)
		cx += pW + 16
		vector.DrawFilledCircle(screen, float32(cx-8), float32(rect.Min.Y+h/2), 1.5, colorPanelEdge, true)
		kw := drawKeycap(screen, "Enter", cx, rect.Min.Y+(h-gfx.TextHeightFace(gfx.FaceKeycap())-4)/2, true)
		drawTextFace(screen, "Dock", cx+kw+8, rect.Min.Y+(h-gfx.TextHeightFace(fBody))/2, fBody, colorGood)
		return
	}

	if arrivalPort != "" {
		msg += "  ·  " + arrivalPort + " [Enter] Dock"
	}

	rect := noticeRect(msg)
	if gs.atTownPage(dockPageMenu) {
		rect = rect.Add(image.Pt(canvas.Width-26-rect.Max.X, 81-rect.Min.Y))
	}
	f := gfx.FaceMedium()
	h := rect.Dy()
	th := gfx.TextHeightFace(f)
	drawDropShadow(screen, rect, 8)
	fillRoundedRect(screen, rect, 8, colorNoticeBg)
	strokeRoundedRect(screen, rect, 8, 1.2, colorBrass)

	dx := float32(rect.Min.X + 15)
	dy := float32(rect.Min.Y + h/2)
	drawDiamond(screen, dx, dy, 4, colorBrassBright)
	drawTextFace(screen, msg, rect.Min.X+26, rect.Min.Y+(h-th)/2, f, colorHeading)
}

func noticeRect(msg string) image.Rectangle {
	mid := viewportRect.Min.X + viewportRect.Dx()/2
	y := viewportRect.Min.Y + 18
	if ViewType == world.ViewTypeMiniMap {
		y += 46
	}
	f := gfx.FaceMedium()
	tw := gfx.TextWidthFace(msg, f)
	th := gfx.TextHeightFace(f)
	w := tw + 40
	h := th + 18
	return image.Rect(mid-w/2, y, mid+w/2, y+h)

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

// harbourBannerLayout returns the placard bounds and clickable rects for Visit port / Set sail.
func harbourBannerLayout(name string) (panel, visitRect, sailRect image.Rectangle) {
	mid := viewportRect.Min.X + viewportRect.Dx()/2
	nameW := gfx.TextWidthFace(name, menuHeading)
	fPrompt := gfx.FaceSmall()
	fKey := gfx.FaceKeycap()
	k1W := gfx.TextWidthFace("Enter", fKey) + 10
	l1W := gfx.TextWidthFace("Visit port", fPrompt)
	k2W := gfx.TextWidthFace("W", fKey) + 10
	l2W := gfx.TextWidthFace("Set sail", fPrompt)
	sepW := 26
	promptW := k1W + 6 + l1W + sepW + k2W + 6 + l2W

	w := max(max(nameW+150, promptW+54), 328)
	h := 112
	y := viewportRect.Min.Y + 18
	panel = image.Rect(mid-w/2, y, mid+w/2, y+h)

	x := mid - promptW/2
	rowY := panel.Min.Y + 76
	rowH := 26
	visitRect = image.Rect(x-6, rowY, x+k1W+6+l1W+6, rowY+rowH)
	sailX := x + k1W + 6 + l1W + sepW
	sailRect = image.Rect(sailX-6, rowY, sailX+k2W+6+l2W+6, rowY+rowH)
	return panel, visitRect, sailRect
}

// drawHarbour stays visible until the captain docks or sets sail, framed as an
// inviting maritime arrival placard with clickable keycap prompts.
func drawHarbour(screen *ebiten.Image, name string) {
	mid := viewportRect.Min.X + viewportRect.Dx()/2
	panel, visitRect, sailRect := harbourBannerLayout(name)

	drawDropShadow(screen, panel, 10)
	fillRect(screen, panel, menuInk)
	strokeRect(screen, panel, colorBrass)
	strokeRect(screen, panel.Inset(4), colorBrassDim)
	anchorIcon.draw(screen, panel.Min.X+18, panel.Min.Y+14, 48)
	drawTextCentered(screen, "AT ANCHOR", mid, panel.Min.Y+10, gfx.FaceMicro(), colorBrass)
	drawTextCentered(screen, name, mid, panel.Min.Y+20, menuHeading, menuGold)
	ornament(screen, mid, panel.Min.Y+68, panel.Dx()/2-26)
	mx, my := ebiten.CursorPosition()
	if mx >= visitRect.Min.X && mx < visitRect.Max.X && my >= visitRect.Min.Y && my < visitRect.Max.Y {
		fillRoundedRect(screen, visitRect, 5, colorGoodBg)
	}
	if mx >= sailRect.Min.X && mx < sailRect.Max.X && my >= sailRect.Min.Y && my < sailRect.Max.Y {
		fillRoundedRect(screen, sailRect, 5, colorButtonHover)
	}

	fPrompt := gfx.FaceSmall()
	fKey := gfx.FaceKeycap()
	keyH := gfx.TextHeightFace(fKey) + 4
	rowY := visitRect.Min.Y + (visitRect.Dy()-keyH)/2
	txtY := visitRect.Min.Y + (visitRect.Dy()-gfx.TextHeightFace(fPrompt))/2

	vx := visitRect.Min.X + 6
	vx += drawKeycap(screen, "Enter", vx, rowY, true) + 6
	drawTextFace(screen, "Visit port", vx, txtY, fPrompt, colorGood)

	dotX := (visitRect.Max.X + sailRect.Min.X) / 2
	vector.DrawFilledCircle(screen, float32(dotX), float32(visitRect.Min.Y+visitRect.Dy()/2), 1.8, colorBrassDim, true)

	sx := sailRect.Min.X + 6
	sx += drawKeycap(screen, "W", sx, rowY, true) + 6
	drawTextFace(screen, "Set sail", sx, txtY, fPrompt, colorText)
}

// bannerAuxTargets registers clickable hit areas for active floating banners.
func (gs *GameState) bannerAuxTargets() []auxHitTarget {
	if gs.siegeBriefing() {
		r := siegePanel()
		return []auxHitTarget{
			{rect: image.Rect(r.Min.X+10, r.Max.Y-49, r.Min.X+200, r.Max.Y), action: func() { gs.handleKeyPress("H") }},
			{rect: image.Rect(r.Min.X+200, r.Max.Y-49, r.Max.X, r.Max.Y), action: gs.togglePause},
		}
	}
	var out []auxHitTarget
	if ViewType == world.ViewTypeMainMap && gs.assaultUnderway() {
		for _, boats := range []bool{true, false} {
			for _, r := range []image.Rectangle{assaultButton(boats), gs.shoreHitBox(boats)} {
				out = append(out, auxHitTarget{rect: r, action: func() { gs.fireOnShore(boats) }})
			}
		}
	} else if ViewType == world.ViewTypeMainMap && gs.offshorePort() != nil {
		out = append(out, auxHitTarget{rect: offshorePanel(), action: func() { gs.openOffshore() }})
	}
	if ViewType == world.ViewTypeMainMap && len(gs.prizes) > 0 {
		out = append(out, auxHitTarget{rect: shipsChipRect, action: gs.openFirstShip})
	}
	if ViewType == world.ViewTypeMainMap {
		if p := gs.petitionPort(); p != nil {
			msg := gs.activeNotice()
			if hint := gs.buoyHint(p); msg == hint || msg == hint+" · Space to resume" {
				out = append(out, auxHitTarget{rect: noticeRect(msg), action: gs.offerPetition})
			}
		}
	}
	if gs.linePanelVisible() {
		return append(out, gs.lineTargets()...)
	}
	if gs.siegeDispatch() {
		return append(out, auxHitTarget{rect: gs.dispatchPanel(), action: gs.togglePause})
	}
	if hint, action := gs.blockadeHint(); hint != "" && hint == gs.activeNotice() {
		return append(out, auxHitTarget{rect: noticeRect(hint), action: action})
	}
	if msg := gs.activeNotice(); gs.paused && ViewType == world.ViewTypeMainMap && msg != "" && msg == gs.heldNotice {
		out = append(out, auxHitTarget{rect: noticeRect(msg), action: gs.togglePause})
	}
	if gs.paused && ViewType == world.ViewTypeMainMap && gs.activeNotice() == "" {
		out = append(out, auxHitTarget{
			rect:   pausedBannerRect(),
			action: gs.togglePause,
		})
	}
	if !gs.fighting() && !gs.paused && ViewType == world.ViewTypeMainMap && gs.player != nil && gs.player.GetSail() == sailing.SailFurled && gs.activeNotice() == "" {
		if port := gs.adjacentDockTown(); port != nil {
			_, visitRect, sailRect := harbourBannerLayout(gs.harbourName(port))
			out = append(out,
				auxHitTarget{rect: visitRect, action: func() { gs.tryOpenDock() }},
				auxHitTarget{rect: sailRect, action: func() { trimPlayerSailMore(gs) }},
			)
		}
	}
	if portName := gs.arrivalDockPort(); portName != "" && gs.activeNotice() == "" {
		out = append(out, auxHitTarget{
			rect:   arrivalBannerRect(portName),
			action: func() { gs.tryOpenDock() },
		})
	}
	return out
}
