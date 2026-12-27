package game

import (
	"image"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
)

type pursuitMode uint8

const (
	intercept pursuitMode = iota + 1
	shadow
)

func (gs *GameState) checkIntercept() {
	if gs.pursuit.Mode != intercept {
		return
	}
	if ship := gs.quarry(); ship != nil && common.IsPositionAdjacent(gs.player.GetPos(), ship.GetPos()) {
		gs.stopCourse(gs.hailHint(ship.GetID(), "Alongside · H to hail or Space to resume"))
		gs.paused = true
	}
}

// Replan within sight of a moving contact. Only the next helm order
// is used, so both ships still move on the ordinary sailing clock.
func (gs *GameState) steerPursuit() {
	ship := gs.quarry()
	if ship == nil {
		gs.player.SetSail(sailing.SailFurled)
		return
	}
	goal, from := ship.GetPos(), gs.player.GetPos()
	keepClear := gs.pursuit.Mode == shadow
	radius := 1
	targets := make(map[common.Coordinates]bool)
	if keepClear {
		distance := gs.rangeTo(ship)
		if distance >= 2 && distance <= 3 {
			gs.player.SetSail(sailing.SailFurled)
			return
		}
		radius = 3
		for dx := -radius; dx <= radius; dx++ {
			for dy := -radius; dy <= radius; dy++ {
				if d := dx*dx + dy*dy; d >= 4 && d <= 9 {
					targets[common.Coordinates{X: goal.X + dx, Y: goal.Y + dy}] = true
				}
			}
		}
	} else {
		for _, d := range common.Directions {
			targets[common.AddDirection(goal, d)] = true
		}
	}
	area := image.Rect(from.X, from.Y, goal.X, goal.Y).Inset(-5).Intersect(image.Rect(0, 0, common.WorldRows, common.WorldCols))
	route := gs.findPassage(gs.player.GetPos(), goal, radius, targets, keepClear, area, sailingTime)
	if len(route) == 0 {
		gs.stopCourse("No clear approach · You have the helm")
		return
	}
	gs.steerStep(route[0])
}
