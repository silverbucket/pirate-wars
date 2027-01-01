package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

var commandIcon = map[string]menuIcon{
	"Crew": hatIcon, "Dock": anchorIcon, "Hail": bellIcon, "More sail": sailIcon, "Less sail": sailIcon,
	"Examine": spyglassIcon,
	"Minimap": chartIcon, "Pause": glassIcon, "Speed": sunIcon, "Log": bookIcon, "Voyage": lanternIcon,
}

func drawBoards(dst *ebiten.Image, r image.Rectangle) {
	wood := menuImage("board.jpg")
	drawPainting(dst, wood.SubImage(wood.Bounds().Inset(70)).(*ebiten.Image), r)
	fillRect(dst, r, nrgba(14, 7, 3, 118))
	strokeRect(dst, r, colorBrassDim)
}

func (gs *GameState) drawActionBar(dst *ebiten.Image) {
	drawBoards(dst, actionBarRect)
	if ViewType != world.ViewTypeMainMap {
		title, icon := "Plot a course", chartIcon
		if ViewType == world.ViewTypeExamine {
			title, icon = "Spyglass", spyglassIcon
		}
		icon.draw(dst, 20, actionBarRect.Min.Y+10, 54)
		drawTextFace(dst, title, 88, actionBarRect.Min.Y+21, menuLabel, menuGold)
	}
	for _, b := range gs.buttons {
		if b.displayLabel != "" {
			b.label = b.displayLabel
		}
		if b.icon == 0 {
			gs.drawMenuButton(dst, b)
			continue
		}
		r := b.rect
		name, key, _ := splitButtonLabel(b.label)
		cx := r.Min.X + r.Dx()/2
		ink := colorText
		if !b.enabled {
			ink = colorTextDim
		}
		if b.style != btnDefault || b.hovered {
			bg, edge, _ := buttonPalette(b)
			fillRect(dst, r, bg)
			strokeRect(dst, r, edge)
		} else if b.half >= 0 {
			fillRect(dst, image.Rect(r.Max.X, r.Min.Y+6, r.Max.X+1, r.Max.Y-6), colorBrassDim)
		}
		if b.half != 0 {
			gs.drawHalfTile(dst, b, name, key, ink)
			continue
		}
		keyW := gfx.TextWidthFace(key, gfx.FaceHeading()) + 10
		size := min(39, r.Dx()-keyW-14)
		start := cx - (size+keyW+4)/2
		b.icon.draw(dst, start, r.Min.Y+21-size/2, size)
		drawMenuKey(dst, key, start+size+4, r.Min.Y+21, b.enabled)
		if !b.enabled {
			fillRect(dst, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+41), nrgba(4, 20, 23, 125))
		}
		drawTextCentered(dst, name, cx, r.Min.Y+42, gfx.FaceMedium(), ink)
	}
	// A joined tile's one picture sits over the seam, above both halves.
	for _, b := range gs.buttons {
		if b.half < 0 {
			b.icon.draw(dst, b.rect.Max.X-tileIcon/2, b.rect.Min.Y+21-tileIcon/2, tileIcon)
		}
	}
}

// tileIcon is the size of the picture two commands share.
const tileIcon = 30

func halfTileKey(b button, key string) int {
	if b.half > 0 {
		return b.rect.Min.X + tileIcon/2 + 3
	}
	return b.rect.Max.X - tileIcon/2 - 3 - gfx.TextWidthFace(key, gfx.FaceHeading()) - 10
}

// drawHalfTile puts the key beside the shared picture and the word below it.
func (gs *GameState) drawHalfTile(dst *ebiten.Image, b button, name, key string, ink color.Color) {
	r := b.rect
	drawMenuKey(dst, key, halfTileKey(b, key), r.Min.Y+21, b.enabled)
	switch key {
	case "W":
		name = "↑ Raise"
		if gs.player.GetSail() == sailing.SailFurled {
			name = "↑ Set"
		}
	case "S":
		name = "↓ Lower"
	case "F":
		name = "Speed"
	}
	drawTextCentered(dst, name, r.Min.X+r.Dx()/2, r.Min.Y+42, gfx.FaceMedium(), ink)
}

func helmTurn(step int) image.Rectangle {
	cx := sidePanelRect.Min.X + sidePanelRect.Dx()/2 + step*92
	return image.Rect(cx-20, 115, cx+20, 169)
}

// drawYou keeps the captain in sight at sea.
func (gs *GameState) drawYou(dst *ebiten.Image, r image.Rectangle) {
	gs.drawPortrait(dst, gs.face(gs.company.Command.ID), r.Min.X, r.Min.Y, r.Dx())
	tag := image.Rect(r.Min.X, r.Max.Y-15, r.Max.X, r.Max.Y)
	fillRect(dst, tag, nrgba(6, 24, 29, 225))
	drawTextCentered(dst, "YOU", r.Min.X+r.Dx()/2, tag.Min.Y+1, gfx.FaceMicro(), menuGold)
	strokeRect(dst, r.Inset(-1), menuGold)
}

func (gs *GameState) drawSidePanel(dst *ebiten.Image, focus entities.ViewableEntity) {
	drawBoards(dst, sidePanelRect)
	drawBoard(dst, image.Rect(sidePanelRect.Min.X, 524, sidePanelRect.Max.X, 623))
	x, right := sidePanelRect.Min.X+12, sidePanelRect.Max.X-12
	cx := (x + right) / 2
	s := gs.newShipStatus()
	live := ViewType == world.ViewTypeMainMap
	gs.drawYou(dst, image.Rect(x, 7, x+48, 55))
	name := gs.flagship.Specs().Name
	rate := fmt.Sprintf("Time ×%d", gs.travelRate)
	if !live || gs.paused {
		rate = "Paused"
	} else if gs.lineClose() && gs.linePace() > 1 {
		rate = fmt.Sprintf("Time 1/%d", gs.linePace())
	}
	if gfx.TextWidthFace(name, menuLabel)+gfx.TextWidthFace(rate, gfx.FaceHeading())+64 > right-x {
		drawTextFace(dst, name, x+56, 13, gfx.FaceHeading(), menuGold)
	} else {
		drawTextFace(dst, name, x+56, 4, menuLabel, menuGold)
	}
	drawTextRight(dst, rate, right, 13, gfx.FaceHeading(), colorHeadingNeedle)
	drawTextFace(dst, gs.helmDate(), x+56, 35, gfx.FaceMedium(), colorText)
	wheelIcon.draw(dst, cx-94, 50, 188)
	drawCompass(dst, image.Rect(cx-64, 78, cx+64, 206), gs.bearing(), gs.windAngle(), gs.wind)
	cursor := image.Pt(ebiten.CursorPosition())
	if live {
		for i, key := range []string{"A", "D"} {
			step := i*2 - 1
			r := helmTurn(step)
			if cursor.In(r) {
				fillRect(dst, r, colorGoodBg)
				strokeRect(dst, r, colorBrass)
			}
			drawMenuKey(dst, key, r.Min.X+10, r.Min.Y+14, true)
			target := fmt.Sprintf("%.0f°", math.Mod((gs.bearing()+float64(step)*markAngle)*180/math.Pi+360, 360))
			drawTextCentered(dst, target, r.Min.X+20, r.Min.Y+30, gfx.FaceMedium(), colorHeadingNeedle)
		}
	}
	label := "Helm " + common.FacingLabel(s.Heading)
	if gs.manual() && gs.helm.Fine != 0 {
		label = fmt.Sprintf("%03.0f°", gs.bearing()*180/math.Pi)
	}
	drawTextFace(dst, label, x, 231, gfx.FaceHeading(), colorHeadingNeedle)
	wind := "Calm"
	if gs.wind.Strength > 0 {
		strength := []string{"", "Light", "Fresh", "Strong"}[min(gs.wind.Strength, 3)]
		wind = strength + " wind to " + gs.wind.Label()
	}
	if gs.shiftAge() < 4 {
		wind = "Wind " + common.FacingLabel(gs.oldWind) + " → " + gs.wind.Label()
	}
	drawTextRight(dst, wind, right, 232, gfx.FaceMedium(), colorWindNeedle)
	ornament(dst, cx, 259, 98)
	for _, b := range gs.sideCommands() {
		b.hovered = cursor.In(b.rect)
		gs.drawMenuButton(dst, b)
	}
	if !live {
		drawTextCentered(dst, s.Sail.Label()+" sail", cx, 273, menuLabel, menuGold)
	}
	blocked := ""
	if gs.manual() && s.Sail != sailing.SailFurled {
		blocked = gs.obstruction()
	}
	point := s.Point.Label()
	if blocked != "" {
		s.Speed = 0
	}
	if s.Sail == sailing.SailFurled {
		point = "Stopped"
		s.Speed = 0
	} else if s.Wind.Strength == 0 {
		point = "Becalmed"
	}
	drawTextFace(dst, point, x, 321, gfx.FaceMedium(), colorText)
	drawTextRight(dst, fmt.Sprintf("%.1f tiles/day", tilesPerDay(s.Speed)), right, 321, gfx.FaceHeading(), colorHeadingNeedle)
	drawProgressBar(dst, image.Rect(x, 344, right, 351), s.Speed/0.75, colorHeadingNeedle)
	if live {
		msg, ink := s.stallReason(), colorWarn
		if s.Sail == sailing.SailFurled && gs.course.Active {
			msg = "Crew will raise sail automatically"
		} else if s.Sail == sailing.SailFurled && gs.company.helmsman() != nil && (len(gs.course.Points) > 0 || gs.course.PortID != "" && gs.canPlotPort()) {
			msg = "Press N to resume your course"
		}
		if gs.course.Waiting > 0 {
			msg = "Traffic ahead · Waiting for space"
		}
		if gs.boatAway() {
			msg = "You are anchored offshore."
		}
		if blocked != "" {
			msg = blocked
		}
		if gs.needsHookOrder() {
			msg = "Choose an order first."
		} else if gs.paused {
			msg = "Space to resume"
		}
		if !gs.paused && gs.inSquall(gs.player.GetPos(), gs.squallWarningRange()) {
			msg, ink = "Squall nearby · Half sail [2]", colorWarn
			if gs.inSquall(gs.player.GetPos(), 0) {
				msg, ink = "Squall · Sails safe", colorGood
				if s.Sail == sailing.SailFull {
					msg, ink = "Squall tearing hull · Half sail [2]", colorDanger
					if gs.escortInRange() {
						msg = "Escort helps · Half sail [2] saves hull"
					}
				}
			}
		}
		if !gs.paused && gs.trip.Due != 0 {
			msg, ink = "Setting sail recalls the party", colorWarn
		}
		if msg == "" && gs.shoalAt(gs.player.GetPos()) {
			if s.Sail == sailing.SailFull {
				msg, ink = "Shoals! Half sail [2] saves hull", colorDanger
			} else {
				msg, ink = "Shoals · Safe at half sail", colorGood
			}
		}
		if msg == "" {
			msg, ink = "← / → Fine steering · Hold to turn", colorText
			if next, ok := gs.nextWind(); ok && gs.windShiftDays() <= weatherNotice {
				msg, ink = fmt.Sprintf("Wind turns %s in %s", next.Label(), economy.CountDays(gs.windShiftDays())), colorWindNeedle
			}
			if penalty := gs.company.watchPenalty(gs.company.readyHands()); penalty > 0 {
				msg, ink = fmt.Sprintf("%d ready · −%d%% speed", gs.company.readyHands(), penalty), colorWarn
			} else if penalty := gs.flagship.Slowed(); penalty > 0 {
				msg, ink = fmt.Sprintf("Damage · −%d%% speed", penalty), colorWarn
			}
			if gs.stores.Morale < lowMorale {
				msg, ink = "Low morale · −25% speed", colorDanger
			}
		}
		drawTextCentered(dst, msg, cx, 360, gfx.FaceSmall(), ink)
	}
	if gs.siegePending() {
		ink := color.Color(menuGold)
		if gs.siege.Deadline-gs.clock.CurrentTick() <= 3*economy.TicksPerDay {
			ink = colorWarn
		}
		label := gs.towns.GetByID(gs.siege.Port).GetName() + " · " + gs.siegeTimeLeft()
		if gs.assaultUnderway() {
			label = "Siege of Coral Gate"
			if side := gs.siege.Assault.Side; side != "" {
				label = "Fighting for the " + side
			}
		}
		drawTextCentered(dst, label, cx, 380, gfx.FaceSmall(), ink)
	} else {
		n, ink := gs.roundsAboard(), color.Color(menuGold)
		stock := counted(n, "round")
		if gs.flagship.OpenRounds > 0 {
			stock += " · 1 open crate"
		}
		if gs.flagship.G == 0 {
			stock, ink = "No working guns · "+counted(n, "round"), colorDanger
		} else if n == 0 {
			stock, ink = "Guns empty · Buy ammunition", colorDanger
		} else if n <= broadsideGuns(gs.flagship) {
			stock, ink = "Last volley · "+counted(n, "round"), colorWarn
		}
		drawTextCentered(dst, stock, cx, 380, gfx.FaceSmall(), ink)
	}
	coinIcon.draw(dst, x, 401, 30)
	drawTextFace(dst, fmt.Sprintf("%dg", s.Gold), x+35, 405, gfx.FaceTitle(), menuGold)
	shipIcon.draw(dst, cx-10, 398, 33)
	drawTextRight(dst, fmt.Sprintf("%d/%d hold", s.CargoTotal, s.CargoCapacity), right, 409, gfx.FaceMedium(), colorText)
	breadIcon.draw(dst, x, 437, 30)
	foodInk, moraleInk, payInk, hullInk := colorText, colorGood, colorText, colorGood
	meals := gs.mealsLeft()
	if meals <= 1 {
		foodInk = colorWarn
	}
	morale := fmt.Sprintf("Morale %d", gs.stores.Morale)
	if gs.stores.Morale < lowMorale {
		moraleInk = colorDanger
	}
	if _, due := gs.payday(); due > s.Gold || gs.stores.Arrears > 0 {
		payInk = colorWarn
	}
	if gs.flagship.H <= 30 {
		hullInk = colorDanger
	} else if gs.flagship.H < 100 {
		hullInk = colorWarn
	}
	food, pay := gs.helmStores()
	drawTextFace(dst, food, x+35, 445, gfx.FaceMedium(), foodInk)
	drawTextRight(dst, pay, right, 445, gfx.FaceMedium(), payInk)
	drawTextFace(dst, morale, x, 476, gfx.FaceMedium(), colorText)
	drawTextRight(dst, fmt.Sprintf("Hull %d%%", gs.flagship.H), right, 476, gfx.FaceMedium(), colorText)
	drawProgressBar(dst, image.Rect(x, 499, cx-7, 508), float64(gs.stores.Morale)/100, moraleInk)
	drawProgressBar(dst, image.Rect(cx+7, 499, right, 508), float64(gs.flagship.H)/100, hullInk)

	gs.drawLookout(dst, focus, image.Rect(x+5, 532, right-5, 618))
}

func (gs *GameState) drawLookout(dst *ebiten.Image, focus entities.ViewableEntity, r image.Rectangle) {
	x, y := r.Min.X, r.Min.Y
	title, detail, note, icon := "Open waters", "No port marked", "M opens the chart. Pick a port.", chartIcon
	if focus.GetType() == "Pirate" || focus.GetName() == "" && ViewType == world.ViewTypeMainMap && gs.pirateClosing() && gs.pirateRange() <= hullRange {
		title, detail, note = gs.lookoutOn(focus.GetID())
		icon = spyglassIcon
	} else if focus.GetName() != "" {
		icon = spyglassIcon
		title = fmt.Sprintf("In sight   %d / %d", ExamineData.CurrentIndex(), ExamineData.Count())
		detail = focus.GetName()
		from, to := gs.player.GetPos(), focus.GetPos()
		distance := int(math.Round(math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y))))
		rangeLabel := fmt.Sprintf("%d tiles", distance)
		if common.IsPositionAdjacent(from, to) {
			rangeLabel = "Alongside"
		}
		kind := "Harbour"
		if focus.GetType() == "NPC" {
			kind = focus.GetFlag() + " merchant"
		}
		note = kind + " · " + rangeLabel
		if ship := gs.npcs.GetByID(focus.GetID()); ship != nil {
			if gs.company.hasGlass() {
				title = fmt.Sprintf("%s   %d / %d", focus.GetFlag(), ExamineData.CurrentIndex(), ExamineData.Count())
				cargo := fmt.Sprintf("%d %s", ship.TraderAmount(), ship.TraderGood().Label())
				if ship.Mixed() {
					cargo = "Mixed cargo"
				}
				if c := ship.Parcel(); c.Space() > 0 {
					cargo = c.Kind
				}
				if ship.LoadSize() == 0 {
					cargo = "Empty hold"
				}
				note = fmt.Sprintf("%s · %d hands · %s", rangeLabel, ship.TraderHands(), cargo)
			}
			if gs.bountyTarget(ship.GetID()) {
				title = fmt.Sprintf("Bounty · %dg", bountyPay)
			}
			if dest, ok := ship.DestinationTown(); ok {
				status := "Bound for "
				if ship.Waiting() {
					status = "Waiting for passage to "
				} else if dest.Alongside(ship.GetPos()) && ship.LoadSize() > 0 {
					status = "Unloading at "
				} else if sailing.ClassifyPointOfSail(ship.GetFacing(), gs.wind.Facing) == sailing.PointIrons {
					status = "In irons toward "
				}
				if gs.company.hasGlass() {
					note += "\n" + status + dest.GetName()
				} else {
					note += " · " + status + dest.GetName()
				}
			}
		}
	} else if gs.chaser() != nil && ViewType == world.ViewTypeMainMap {
		title, detail, icon = gs.chaser().name(), tileBearing(gs.player.GetPos(), gs.chaser().GetPos()), spyglassIcon
		beam := func(offset int) string { return common.FacingLabel(common.RotateFacing(gs.wind.Facing, offset)) }
		if c := gs.chaser(); c == gs.cutter {
			note = fmt.Sprintf("Beam reach %s / %s · Escape at %d tiles or in %s", beam(2), beam(-2), escapeRange, economy.CountDays(economy.Days(chaseLimit-c.ticks)))
		} else {
			note = gs.hunterAdvice()
		}
	} else if gs.pursuit.Waiting > 0 {
		title, detail, icon = "Colours struck", "Waiting "+economy.CountDays(economy.Days(gs.pursuit.Waiting)), flagIcon
		note = "Come alongside and hail to claim the prize."
	} else if ship := gs.quarry(); ship != nil && ViewType == world.ViewTypeMainMap {
		gs.drawPursuit(dst, ship, r)
		return
	} else if w := gs.wreckHere(); w != nil {
		title, detail, icon = w.label(), fmt.Sprintf("Cargo left · %d", w.crates()), anchorIcon
		note = gs.discoveryHint("salvage")
	} else if gs.atHideout() {
		title, detail, icon = "Beach hideout", fmt.Sprintf("Food %d/%d", gs.hideoutFood(), hideoutStock), breadIcon
		note = gs.hideoutHint()
	} else if a, b, c, ok := gs.beachCard(); ok {
		title, detail, note, icon = a, b, c, anchorIcon
	} else if gs.landing() != nil {
		title, detail, icon = "Treasure Beach", "Inland trails", compassIcon
		note = "Enter to plan a shore expedition."
		if gs.trip.Due != 0 {
			title, detail = trails[gs.trip.Route].name, "Back in "+gs.timeLeft(gs.trip.Due)
			note = "Keep sails furled · F speeds up the wait."
		}
	} else if gs.nearbyChest() != nil {
		title, detail, icon = "Treasure ashore", fmt.Sprintf("Silver · %dg", chestGold), coinIcon
		note = gs.discoveryHint("dig")
	} else if gs.nearbyWreck() != nil {
		title, detail, icon = "Wreck alongside", fmt.Sprintf("Strongbox · %dg", wreckGold), anchorIcon
		note = gs.discoveryHint("salvage")
	} else if target := gs.bountyInSight(); target != nil {
		title, detail, icon = fmt.Sprintf("Bounty · %dg", bountyPay), target.GetName(), coinIcon
		note = tileBearing(gs.player.GetPos(), target.GetPos()) + " · X to examine"
		if common.IsPositionAdjacent(gs.player.GetPos(), target.GetPos()) {
			note = gs.hailHint(target.GetID(), "Alongside · H to hail")
		}
	} else if gs.course.Active {
		title, detail = gs.courseLabel(), "Helm · "+gs.company.helmName()
		note = "Turn or change sail to take over."
		if gs.job.due != 0 && gs.job.destination == gs.course.PortID {
			note = gs.contractLabel()
		}
		if port := gs.markedPort(); port != nil && port.GetID() == gs.course.PortID {
			note = gs.approachNote(port, note)
		}
		if gs.course.Waiting > 0 {
			note = "Waiting for traffic · Retrying passage"
		}
		if gs.company.helmsman() == nil {
			note = gs.course.orderLabel() + " (B) · Holding heading and sail only."
		}
	} else if port := gs.markedPort(); port != nil {
		title, detail, note = port.GetName(), tileBearing(gs.player.GetPos(), port.GetPos())+" direct", gs.markedLead.Summary
		if note == "" || gs.markedLead.Quote != "" {
			note = gs.markedLead.HelmNote(gs.clock)
		}
		alongside := port == gs.adjacentDockTown()
		if alongside {
			detail = "Alongside"
			if gs.markedLead.Quote == "" && gs.markedLead.Summary == "" {
				note = "Press Enter to dock."
				if ViewType == world.ViewTypeMiniMap {
					note = "Close the chart (M), then press Enter to dock."
				}
			}
		}
		if gs.job.accepted && gs.job.destination == port.GetID() {
			icon = letterIcon
			if gs.job.due != 0 {
				note = gs.contractLabel()
			} else if alongside || gs.markedLead.Summary != "" || gs.markedLead.Quote != "" {
				if !alongside {
					detail += fmt.Sprintf(" · %dg", gs.letterPayout(gs.job))
				} else {
					detail += fmt.Sprintf(" · Letter %dg", gs.letterPayout(gs.job))
				}
			} else {
				note = fmt.Sprintf("Letter delivery · %d gold", gs.letterPayout(gs.job))
			}
		}
		note = gs.approachNote(port, note)
	} else if ViewType == world.ViewTypeMiniMap {
		note = "Choose a port on the map or list."
	} else if port := gs.adjacentDockTown(); port != nil {
		title, detail, note, icon = port.GetName(), "Alongside", gs.approachNote(port, "Press Enter to dock."), anchorIcon
	}
	icon.draw(dst, x, y, 40)
	drawTextFace(dst, truncateText(title, r.Dx()-47, gfx.FaceHeading()), x+47, y+1, gfx.FaceHeading(), menuGold)
	drawTextFace(dst, truncateText(detail, r.Dx()-47, gfx.FaceMedium()), x+47, y+23, gfx.FaceMedium(), colorHeadingNeedle)
	for i, line := range wrapTextPixels(note, r.Dx()-16, gfx.FaceSmall()) {
		if i >= 2 {
			break
		}
		drawTextFace(dst, line, x+8, y+42+i*15, gfx.FaceSmall(), colorText)
	}
}
