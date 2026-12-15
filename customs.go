package main

import (
	"fmt"
	"math"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/entities"
	"pirate-wars/cmd/sailing"
)

const (
	cutterID      = "customs"
	notorietyStep = 3
	cutterFine    = 8
	escapeRange   = 9
	chaseLimit    = 60
)

type customsCutter struct {
	entities.Avatar
	ticks int
	flag  string
}

func newCutter(pos common.Coordinates) *customsCutter {
	return &customsCutter{Avatar: entities.CreateAvatarWithID(cutterID, pos, common.ShipWhite, colorDanger)}
}

func (gs *GameState) raiseNotoriety(amount int) {
	previous := gs.notoriety
	gs.notoriety += amount
	if gs.cutter != nil || previous/notorietyStep == gs.notoriety/notorietyStep {
		return
	}

	// Approach across the wind where possible. Require a clear stretch of
	// water so the cutter never appears behind a headland or on another ship.
	occupied := gs.buildOccupancy()
	for _, offset := range []int{-2, 2, 4, 0, -1, 1, -3, 3} {
		heading := common.RotateFacing(gs.wind.Facing, offset)
		pos := gs.player.GetPos()
		steps := 6
		if heading%2 != 0 {
			steps = 4
		} // Diagonal steps cover √2 tiles.
		for distance := 1; distance <= steps; distance++ {
			next, ok := sailing.TryStep(pos, heading, cutterID, occupied, gs.world.IsPassableByBoat)
			if !ok {
				break
			}
			pos = next
			if distance == steps {
				gs.cutter = newCutter(pos)
				gs.cutter.SetHeading(common.RotateFacing(heading, 4))
				gs.travelRate, gs.tickProgress = 1, 0
				gs.record(logEntry{Event: logEvent(fmt.Sprintf("Notoriety %d · Customs cutter in pursuit", gs.notoriety))})
				gs.setNotice("Customs in pursuit · Sail across the wind to escape")
				return
			}
		}
	}
	gs.record(logEntry{Event: "Customs blocked by coast or traffic"})
}

func (gs *GameState) chaseTick(occupied sailing.Occupancy) {
	c := gs.cutter
	if c == nil {
		return
	}
	c.ClearMovedFlag()
	c.ticks++
	player := gs.player.GetPos()
	if !common.IsPositionAdjacent(c.GetPos(), player) {
		gs.moveCutter(occupied, player)
	}
	message := "Escaped the customs cutter"
	if c.flag != "" {
		message = "Escaped the " + c.name()
	}
	fine := 0
	if common.IsPositionAdjacent(c.GetPos(), player) {
		fine = min(cutterFine, gs.hold.Gold)
		gs.hold.Gold -= fine
		message = fmt.Sprintf("%s caught you · Paid %dg", c.name(), fine)
	} else if c.ticks < chaseLimit && cutterRange(c.GetPos(), player) < escapeRange {
		return
	}
	gs.cutter = nil
	gs.record(logEntry{Event: logEvent(message), Gold: -fine})
	gs.setNotice(message)
}

func cutterRange(from, to common.Coordinates) float64 {
	return math.Hypot(float64(from.X-to.X), float64(from.Y-to.Y))
}

func (gs *GameState) moveCutter(occupied sailing.Occupancy, player common.Coordinates) {
	c := gs.cutter
	// A cutter can be shaken off behind land. Only take steps that close
	// the distance, preferring a direct line when the water is clear.
	best := c.GetPos()
	for f := common.FacingN; f <= common.FacingNW; f++ {
		next, ok := sailing.TryStep(c.GetPos(), f, cutterID, occupied, gs.world.IsPassableByBoat)
		if ok && cutterRange(next, player) < cutterRange(best, player) {
			best = next
		}
	}
	c.SetLastSpeed(0)
	if best != c.GetPos() {
		heading, _ := common.FacingFromDelta(best.X-c.GetPos().X, best.Y-c.GetPos().Y)
		c.SetHeading(heading)
		cfg := gs.sailingCfg
		if gs.hold.FineSailsPurchased {
			cfg.HullSpeed -= gs.economyCfg.SailUpgradeHullBonus
		}
		// Fast running downwind, sluggish on a beam reach.
		cfg.HullSpeed *= 1.15
		cfg.PointOfSailBeam *= .55
		speed := cfg.EffectiveSpeed(heading, sailing.SailFull, gs.wind)
		c.SetLastSpeed(speed)
		if c.AccumulateSpeed(speed) {
			c.SetPos(best)
		}
	}
}
