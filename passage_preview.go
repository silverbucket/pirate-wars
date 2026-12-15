package main

import (
	"fmt"
	"image"
	"image/color"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/gfx"

	"github.com/hajimehoshi/ebiten/v2"
)

// The chart pauses the voyage. Plan only on request, never from Draw.
// Selecting an option is tentative until the captain gives the order.
type passagePreview struct {
	choices  []passageChoice
	selected int
}

type passageChoice struct {
	name     string
	path     []common.Coordinates
	estimate passageEstimate
}

func (gs *GameState) comparePassages() {
	if gs.company.helmsman() == nil {
		gs.setNotice("Assign a helmsman first · K, A, E at sea")
		return
	}
	shortSelected := gs.course.Short
	if gs.preview != nil {
		shortSelected = gs.preview.selected == 1
	}
	gs.preview = nil
	var choices []passageChoice
	if len(gs.course.Points) > 0 {
		path := gs.waypointPath()
		if len(path) == 0 {
			gs.setNotice("Waypoint leg blocked · Check land and traffic")
			return
		}
		choices = []passageChoice{{name: "Your waypoints", path: path}}
	} else {
		port := gs.markedPort()
		if port == nil || port == gs.adjacentDockTown() {
			gs.setNotice("Mark another port or plot waypoints")
			return
		}
		if !gs.canPlotPort() {
			gs.setNotice(gs.plotHint())
			return
		}
		avoid := gs.course.Order == "Avoid"
		wind := gs.portRoute(port.GetID(), avoid)
		if len(wind) == 0 {
			gs.setNotice("No clear passage · Check traffic and orders")
			return
		}
		short := gs.shortPortRoute(port.GetID(), avoid)
		choices = []passageChoice{{name: "1 · Follow wind", path: wind}, {name: "2 · Fewest tiles", path: short}}
	}
	for i := range choices {
		choices[i].estimate = gs.estimatePassage(choices[i].path)
	}
	gs.preview = &passagePreview{choices: choices}
	if shortSelected && len(choices) > 1 {
		gs.preview.selected = 1
	}
	gs.chartCursor = nil
	gs.setNotice("")
}

func (gs *GameState) waypointPath() []common.Coordinates {
	var path []common.Coordinates
	start, at := gs.course.LegStart, gs.player.GetPos()
	for _, goal := range gs.course.Points {
		for at != goal {
			next := waypointStep(start, at, goal)
			if !common.Inbounds(next) || !common.IsPositionAdjacent(at, next) || !gs.world.IsPassableByBoat(next) || gs.trafficBlocks(next) {
				return nil
			}
			path = append(path, next)
			at = next
		}
		start = goal
	}
	return path
}

func (gs *GameState) passageCard(i int) image.Rectangle {
	y := 156 + i*166
	return image.Rect(gs.minimapBounds().Max.X+10, y, sidePanelRect.Min.X-10, y+152)
}

func (gs *GameState) drawPassages(dst *ebiten.Image, cx int) {
	p := gs.preview
	drawTextCentered(dst, "Passage", cx, 37, menuLabel, menuGold)
	drawTextCentered(dst, truncateText(gs.courseLabel(), gs.passageCard(0).Dx(), gfx.FaceHeading()), cx, 84, gfx.FaceHeading(), colorText)
	drawTextCentered(dst, gs.course.orderLabel()+" orders", cx, 112, gfx.FaceMedium(), colorHeadingNeedle)
	if len(p.choices) > 1 {
		drawTextCentered(dst, gs.plannerLabel(), cx, 132, gfx.FaceMedium(), menuGold)
	}
	cursor := image.Pt(ebiten.CursorPosition())
	for i, choice := range p.choices {
		r := gs.passageCard(i)
		var bg, edge color.Color = menuInk, colorBrassDim
		if i == p.selected {
			bg, edge = colorGoodBg, colorHeadingNeedle
		} else if cursor.In(r) {
			edge = colorBrass
		}
		fillRect(dst, r, bg)
		strokeRect(dst, r, edge)
		y := r.Min.Y + 10
		drawTextCentered(dst, choice.name, cx, y, gfx.FaceHeading(), menuGold)
		e := choice.estimate
		if !e.Valid {
			drawTextCentered(dst, "Time unknown", cx, y+50, gfx.FaceMedium(), colorWarn)
			continue
		}
		drawTextCentered(dst, fmt.Sprintf("~%d h · %d tiles", e.Hours, e.Steps), cx, y+30, gfx.FaceHeading(), colorText)
		drawTextCentered(dst, fmt.Sprintf("%d shallow tiles", e.Shoals), cx, y+56, gfx.FaceMedium(), colorText)
		food, gold := colorText, colorText
		need := gs.rationsFor(e.Meals)
		meals := fmt.Sprintf("Food  %d / %d", need, gs.stores.Food)
		pay := fmt.Sprintf("Pay  %dg / %dg", e.Wages, gs.hold.Gold)
		if need > gs.stores.Food {
			food = colorDanger
			meals = fmt.Sprintf("Food short by %d", need-gs.stores.Food)
		}
		if e.Wages > gs.hold.Gold {
			gold = colorDanger
			pay = fmt.Sprintf("Pay short by %dg", e.Wages-gs.hold.Gold)
		}
		drawTextCentered(dst, meals, cx, y+85, gfx.FaceMedium(), food)
		drawTextCentered(dst, pay, cx, y+108, gfx.FaceMedium(), gold)
	}
	period := max(1, gs.sailingCfg.WindDriftTicks)
	ticks := period - gs.clock.CurrentTick()%period
	day := gs.clock.TicksPerDay()
	shift := fmt.Sprintf("Wind shifts in ~%d h", (ticks*24+day-1)/day)
	comparison := "Current wind"
	if len(p.choices) == 2 {
		a, b := p.choices[0].estimate, p.choices[1].estimate
		if a.Valid && b.Valid {
			switch {
			case a.Hours == b.Hours:
				comparison = "Same travel time"
			case a.Hours < b.Hours:
				comparison = fmt.Sprintf("1 saves %d hours", b.Hours-a.Hours)
			default:
				comparison = fmt.Sprintf("2 saves %d hours", a.Hours-b.Hours)
			}
		}
	}
	lines := []string{"Needed / aboard", comparison, shift, "Each shallow tile costs", "1 hull at full sail.", "Half sail is safe.", "Choose 1 or 2.", "N sails. V goes back."}
	if len(p.choices) == 1 {
		lines[6] = "Follow plotted points."
	}
	for i, s := range lines {
		drawTextCentered(dst, s, cx, 495+i*22, gfx.FaceMedium(), colorText)
	}
}
