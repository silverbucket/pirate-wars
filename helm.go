package main

import (
	"fmt"
	"image"
	"math"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/entities"
	"pirate-wars/cmd/gfx"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"

	"github.com/hajimehoshi/ebiten/v2"
)

var commandIcon = map[string]menuIcon{
	"Crew": hatIcon, "Dock": anchorIcon, "Hail": bellIcon, "More sail": sailIcon, "Less sail": sailIcon,
	"Tack port": wheelIcon, "Tack starboard": wheelIcon, "Examine": spyglassIcon,
	"Minimap": chartIcon, "Pause": glassIcon, "Speed": sunIcon, "Log": bookIcon, "Voyage": lanternIcon,
}

func drawBoards(dst *ebiten.Image, r image.Rectangle) {
	drawTile(dst, "sea.jpg", 2, 3, r)
	fillRect(dst, r, nrgba(4, 20, 23, 174))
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
		} else {
			fillRect(dst, image.Rect(r.Max.X, r.Min.Y+6, r.Max.X+1, r.Max.Y-6), colorBrassDim)
		}
		keyW := gfx.TextWidthFace(key, gfx.FaceHeading()) + 10
		size := min(39, r.Dx()-keyW-14)
		start := cx - (size+keyW+4)/2
		b.icon.draw(dst, start, r.Min.Y+21-size/2, size)
		drawMenuKey(dst, key, start+size+4, r.Min.Y+21, b.enabled)
		if !b.enabled {
			fillRect(dst, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+41), nrgba(4, 20, 23, 125))
		}
		switch key {
		case "A":
			name = "← Port"
		case "D":
			name = "Starboard →"
		case "W":
			name = "↑ Raise sail"
			if gs.player.GetSail() == sailing.SailFurled {
				name = "↑ Set sail"
			}
		case "S":
			name = "↓ Lower sail"
		}
		drawTextCentered(dst, name, cx, r.Min.Y+42, gfx.FaceMedium(), ink)
	}
}

func helmTurn(step int) image.Rectangle {
	cx := sidePanelRect.Min.X + sidePanelRect.Dx()/2 + step*92
	return image.Rect(cx-20, 115, cx+20, 169)
}

func (gs *GameState) drawSidePanel(dst *ebiten.Image, focus entities.ViewableEntity) {
	drawBoards(dst, sidePanelRect)
	x, right := sidePanelRect.Min.X+12, sidePanelRect.Max.X-12
	cx := (x + right) / 2
	s := gs.newShipStatus()
	live := ViewType == world.ViewTypeMainMap
	flagIcon.draw(dst, x, 6, 49)
	drawTextFace(dst, "Galleon", x+56, 4, menuLabel, menuGold)
	rate := fmt.Sprintf("Time ×%d", gs.travelRate)
	if !live || gs.paused {
		rate = "Paused"
	}
	drawTextRight(dst, rate, right, 13, gfx.FaceHeading(), colorHeadingNeedle)
	day := 1 + gs.clock.CurrentTick()/gs.clock.TicksPerDay()
	drawTextFace(dst, fmt.Sprintf("Day %d   ·   %s", day, s.TimeOfDay), x+56, 35, gfx.FaceMedium(), colorText)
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
	} else if s.Wind.Strength == 0 {
		point = "Becalmed"
	}
	drawTextFace(dst, point, x, 321, gfx.FaceMedium(), colorText)
	drawTextRight(dst, fmt.Sprintf("%.1f tiles/h", s.Speed*float64(gs.clock.TicksPerDay())/24), right, 321, gfx.FaceHeading(), colorHeadingNeedle)
	drawProgressBar(dst, image.Rect(x, 344, right, 351), s.Speed/0.75, colorHeadingNeedle)
	if live {
		msg, ink := s.stallReason(), colorWarn
		if gs.course.Waiting > 0 {
			msg = "Traffic ahead · Waiting for space"
		}
		if blocked != "" {
			msg = blocked
		}
		if gs.paused {
			msg = "Space to resume"
		}
		if !gs.paused && gs.inSquall(gs.player.GetPos(), gs.squallWarningRange()) {
			msg, ink = "Squall nearby · Half sail [2]", colorWarn
			if gs.inSquall(gs.player.GetPos(), 0) {
				msg, ink = "Squall · Sails safe", colorGood
				if s.Sail == sailing.SailFull {
					msg, ink = "Squall · −3 hull/h · Half sail [2]", colorDanger
					if gs.escortInRange() {
						msg = "Escort · −1 hull/h · Half sail [2]"
					}
				}
			}
		}
		if !gs.paused && gs.trip.Due != 0 {
			msg, ink = "Setting sail recalls the party", colorWarn
		}
		if msg == "" && gs.world.GetPositionType(gs.player.GetPos()) == common.TerrainTypeShallowWater {
			if s.Sail == sailing.SailFull {
				msg, ink = "Shoals! Half sail [2] saves hull", colorDanger
			} else {
				msg, ink = "Shoals · Safe at half sail", colorGood
			}
		}
		if msg == "" {
			msg, ink = "← / → Fine steering · Hold to turn", colorText
			if penalty := gs.company.watchPenalty(gs.company.readyHands()); penalty > 0 {
				msg, ink = fmt.Sprintf("%d ready · −%d%% speed", gs.company.readyHands(), penalty), colorWarn
			} else if penalty := gs.hullPenalty(); penalty > 0 {
				msg, ink = fmt.Sprintf("Hull damage · −%d%% speed", penalty), colorWarn
			}
			if gs.stores.Morale < lowMorale {
				msg, ink = "Low morale · −25% speed", colorDanger
			}
		}
		drawTextCentered(dst, msg, cx, 360, gfx.FaceSmall(), ink)
	} else {
		drawTextCentered(dst, "Time stands still", cx, 360, gfx.FaceBody(), colorBrassBright)
	}
	ornament(dst, cx, 389, 98)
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
	if gs.damage >= 70 {
		hullInk = colorDanger
	} else if gs.damage > 0 {
		hullInk = colorWarn
	}
	drawTextFace(dst, mealCount(meals), x+35, 445, gfx.FaceMedium(), foodInk)
	dayDue, due := gs.payday()
	drawTextRight(dst, fmt.Sprintf("Day %d pay · %dg", dayDue, due), right, 445, gfx.FaceMedium(), payInk)
	drawTextFace(dst, morale, x, 476, gfx.FaceMedium(), colorText)
	drawTextRight(dst, fmt.Sprintf("Hull %d%%", maxDamage-gs.damage), right, 476, gfx.FaceMedium(), colorText)
	drawProgressBar(dst, image.Rect(x, 499, cx-7, 508), float64(gs.stores.Morale)/100, moraleInk)
	drawProgressBar(dst, image.Rect(cx+7, 499, right, 508), float64(maxDamage-gs.damage)/100, hullInk)
	ornament(dst, cx, 529, 98)
	gs.drawLookout(dst, focus, image.Rect(x, 540, right, 634))
}

func (gs *GameState) drawLookout(dst *ebiten.Image, focus entities.ViewableEntity, r image.Rectangle) {
	x, y := r.Min.X, r.Min.Y
	title, detail, note, icon := "Open waters", "No port marked", "Open the chart to pick a port.", chartIcon
	if focus.GetName() != "" {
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
			if gs.company.Spyglass == glassCaptain {
				title = fmt.Sprintf("%s   %d / %d", focus.GetFlag(), ExamineData.CurrentIndex(), ExamineData.Count())
				cargo := fmt.Sprintf("%d %s", ship.TraderAmount(), ship.TraderGood().Label())
				if ship.TraderAmount() == 0 {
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
				} else if dest.Alongside(ship.GetPos()) && ship.TraderAmount() > 0 {
					status = "Unloading at "
				} else if sailing.ClassifyPointOfSail(ship.GetFacing(), gs.wind.Facing) == sailing.PointIrons {
					status = "In irons toward "
				}
				if gs.company.Spyglass == glassCaptain {
					note += "\n" + status + dest.GetName()
				} else {
					note += " · " + status + dest.GetName()
				}
			}
		}
	} else if gs.cutter != nil && ViewType == world.ViewTypeMainMap {
		title, detail, icon = fmt.Sprintf("%s · %dg", gs.cutter.name(), cutterFine), tileBearing(gs.player.GetPos(), gs.cutter.GetPos()), spyglassIcon
		beam := func(offset int) string { return common.FacingLabel(common.RotateFacing(gs.wind.Facing, offset)) }
		note = fmt.Sprintf("Beam reach %s / %s · Escape at %d tiles or in %d ticks", beam(2), beam(-2), escapeRange, chaseLimit-gs.cutter.ticks)
	} else if ship := gs.quarry(); ship != nil && ViewType == world.ViewTypeMainMap {
		gs.drawPursuit(dst, ship, r)
		return
	} else if gs.atHideout() {
		title, detail, icon = "Beach hideout", fmt.Sprintf("Food %d/%d", gs.hideoutFood(), hideoutStock), breadIcon
		note = gs.hideoutHint()
	} else if gs.landing() != nil {
		title, detail, icon = "Treasure Beach", "Inland trails", compassIcon
		note = "Enter to plan a shore expedition."
		if gs.trip.Due != 0 {
			title, detail = trails[gs.trip.Route].name, "Return "+gs.returnTime(gs.trip.Due)
			note = "Keep sails furled · F speeds up the wait."
		}
	} else if gs.nearbyChest() != nil {
		title, detail, icon = "Treasure ashore", fmt.Sprintf("Silver · %dg", chestGold), coinIcon
		note = "Furl sails (3) and press Enter to dig."
	} else if gs.nearbyWreck() != nil {
		title, detail, icon = "Wreck alongside", fmt.Sprintf("Strongbox · %dg", wreckGold), anchorIcon
		note = "Furl sails (3) and press Enter to salvage."
	} else if target := gs.bountyInSight(); target != nil {
		title, detail, icon = fmt.Sprintf("Bounty · %dg", bountyPay), target.GetName(), coinIcon
		note = tileBearing(gs.player.GetPos(), target.GetPos()) + " · X to examine"
		if common.IsPositionAdjacent(gs.player.GetPos(), target.GetPos()) {
			note = "Alongside · H to hail"
		}
	} else if gs.course.Active {
		title, detail = gs.courseLabel(), gs.company.helmName()
		note = gs.course.orderLabel() + " (B) · Steer or trim to take the helm."
		if gs.job.due != 0 && gs.job.destination == gs.course.PortID {
			note = gs.contractLabel()
		}
		if port := gs.markedPort(); port != nil && port.GetID() == gs.course.PortID {
			note = gs.approachNote(port.GetFlag(), note)
		}
		if gs.course.Waiting > 0 {
			note = "Waiting for traffic · Retrying passage"
		}
		if gs.company.helmsman() == nil {
			note = gs.course.orderLabel() + " (B) · Holding heading and sail only."
		}
	} else if port := gs.markedPort(); port != nil {
		title, detail, note = port.GetName(), bearingTo(gs.player.GetPos(), port), gs.markedLead.HelmNote(gs.clock)
		if gs.job.accepted && gs.job.destination == port.GetID() {
			if gs.job.due != 0 {
				note = gs.contractLabel()
			}
			icon = letterIcon
		}
		note = gs.approachNote(port.GetFlag(), note)
	} else if ViewType == world.ViewTypeMiniMap {
		note = "Tap a port to mark its bearing."
	} else if port := gs.adjacentDockTown(); port != nil {
		title, detail, note, icon = port.GetName(), "Alongside", "Trade, recruit or take a letter.", anchorIcon
	}
	icon.draw(dst, x, y, 40)
	drawTextFace(dst, truncateText(title, r.Dx()-47, gfx.FaceHeading()), x+47, y+1, gfx.FaceHeading(), menuGold)
	drawTextFace(dst, truncateText(detail, r.Dx()-47, gfx.FaceMedium()), x+47, y+23, gfx.FaceMedium(), colorHeadingNeedle)
	for i, line := range wrapTextPixels(note, r.Dx(), gfx.FaceSmall()) {
		if i >= 2 {
			break
		}
		drawTextFace(dst, line, x, y+45+i*16, gfx.FaceSmall(), colorText)
	}
}
