package game

import (
	"image"

	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/window"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Keep the helm live at a blockade decision, even as the voyage clock
// waits. Results and the choice to cut loose have no steering controls.
func (gs *GameState) lineSteering() bool {
	return gs.navy != nil && !gs.navy.Line.Hooked &&
		(gs.lineReport == 0 || gs.lineReport == brigTurns || gs.lineReport == lineSearch) && gs.linePanelVisible()
}

func (gs *GameState) aimedAtPatrol() bool {
	p := gs.linePort()
	if !gs.onStation(p) || tilesApart(gs.player.GetPos(), p.GetPos()) <= lineRadius {
		return false
	}
	for _, q := range gs.linePath() {
		if tilesApart(q, p.GetPos()) <= lineRadius {
			return true
		}
	}
	return false
}

// Offer a heading on the water only while choosing the diversion. Try
// broad turns to either side on a copy of the helm. The wheel sets that
// bearing, leaving the decision to sail with the captain.
func (gs *GameState) escortTarget() (image.Point, float64) {
	if !gs.paused || gs.lineReport != brigTurns || !gs.navy.Line.Inbound || !gs.manual() ||
		gs.player.GetSail() != sailing.SailFull || gs.visibleRunner() == nil || gs.sailingOut() {
		return image.Point{}, 0
	}
	cx, cy := gs.world.LastCamera()
	p := gs.linePort()
	for _, turn := range []float64{-3, 3, -5, 5, -7, 7} {
		v, player := *gs, *gs.player
		v.player = &player
		v.turnMarks(turn)
		path := v.linePath()
		if len(path) != 2 || tilesApart(path[1], p.GetPos()) <= lineRadius || v.hookRisk() {
			continue
		}
		q := path[0]
		if tilesApart(q, p.GetPos()) <= lineRadius {
			q = path[1]
		}
		at := image.Pt(int((float64(q.X)+.5)*float64(window.CellSize)-cx), int((float64(q.Y)+.5)*float64(window.CellSize)-cy))
		if at.In(overlayRegion().Inset(25)) && !at.In(gs.linePanel().Inset(-25)) {
			return at, turn
		}
	}
	return image.Point{}, 0
}

func (gs *GameState) drawEscortTarget(dst *ebiten.Image, taken []image.Rectangle) []image.Rectangle {
	at, turn := gs.escortTarget()
	if turn == 0 {
		return taken
	}
	x, y := float32(at.X), float32(at.Y)
	vector.DrawFilledCircle(dst, x, y, 24, menuInk, true)
	vector.StrokeCircle(dst, x, y, 22, 3, colorGood, true)
	wheelIcon.draw(dst, at.X-18, at.Y-18, 36)
	return append(taken, image.Rect(-25, -25, 25, 25).Add(at))
}

func (gs *GameState) escortOrders() bool {
	l := gs.navy.Line
	p := gs.linePort()
	if !gs.onStation(p) || l.Hooked || l.Inspection > 0 || l.Cleared || l.TurnedBack ||
		gs.lineReport != 0 && gs.lineReport != brigTurns {
		return false
	}
	inside := tilesApart(gs.player.GetPos(), p.GetPos()) <= lineRadius
	return inside == l.Inbound && gs.hold.Cargo.Amount(l.Good) > 0 && gs.visibleRunner() != nil
}

func (gs *GameState) escortTurnButtons() bool {
	return gs.player.GetSail() != sailing.SailFurled && (gs.navy.Line.Inbound || !gs.aimedAtPatrol())
}

func (gs *GameState) escortButtons(box image.Rectangle) []button {
	left, right, y := box.Min.X+17, box.Max.X-17, box.Max.Y-53
	var out []button
	add := func(x, y, end int, label, key string, style buttonStyle) {
		r := image.Rect(x, y, end, y+36)
		out = append(out, button{rect: r, enabled: true, style: style, label: label + " (" + key + ")", hovered: image.Pt(ebiten.CursorPosition()).In(r), action: func() { gs.handleKeyPress(key) }})
	}
	l := gs.navy.Line
	furled := gs.player.GetSail() == sailing.SailFurled
	order, key := "Hold back", "3"
	resume, style := "Sail ahead", btnPrimary
	if l.Inbound {
		order = "Offer " + counted(min(gs.hold.Cargo.Amount(l.Good), ship.Brig.Specs().Hold), "crate")
		resume, style = "Stay on course", btnDanger
		if gs.sailingOut() {
			resume, style = "Sail this course", btnPrimary
		}
	} else if !gs.aimedAtPatrol() {
		resume = "Sail this course"
	}
	if furled {
		order, key = "Set full sail", "1"
		resume, style = "Wait here", btnPrimary
		if l.Inbound {
			resume, style = "Confirm offer", btnDanger
		}
	}
	if !gs.paused {
		resume, style = "Pause", btnPrimary
	}
	if gs.escortTurnButtons() {
		add(left, y-44, left+165, "Turn left", "A", btnGhost)
		add(left+173, y-44, right, "Turn right", "D", btnGhost)
	}
	add(left, y, left+140, order, key, btnGhost)
	add(left+148, y, right, resume, "Space", style)
	return out
}
