package game

import (
	"image"

	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"

	"github.com/hajimehoshi/ebiten/v2"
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
		order = "Offer " + cargoUnits(l.Good, min(gs.hold.Cargo.Amount(l.Good), ship.Brig.Specs().Hold))
		resume = "Sail this course"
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
