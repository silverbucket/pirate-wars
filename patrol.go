package main

import (
	"fmt"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/entities"
	"pirate-wars/cmd/sailing"
)

const patrolRange = 7

func newPatrol(pos common.Coordinates, flag common.Flag) *customsCutter {
	return &customsCutter{Avatar: entities.CreateAvatarWithID(cutterID, pos, flag.Ship, flag.Color), flag: flag.Name}
}

func (c *customsCutter) name() string {
	if c.flag != "" {
		return c.flag + " patrol"
	}
	return "Customs"
}

// Each hostile flag can send one patrol during its closure. Launch from
// a free berth with room for a reaction, using the live ship positions.
func (gs *GameState) checkPatrol(occupied sailing.Occupancy) {
	if gs.cutter != nil || !gs.player.MovedThisTick() {
		return
	}
	at := gs.player.GetPos()
	ports := gs.towns.GetTowns()
	for i := range ports {
		p := &ports[i]
		if cutterRange(at, p.GetPos()) > patrolRange {
			continue
		}
		flag := p.GetFlag()
		r := gs.standing(flag)
		if r.Reopens == 0 || r.Patrolled {
			continue
		}
		best := float64(escapeRange)
		var launch common.Coordinates
		for _, d := range common.Directions {
			pos := common.AddDirection(p.GetPos(), d)
			dist := cutterRange(pos, at)
			if dist < 4 || dist >= best || !common.Inbounds(pos) || !gs.world.IsPassableByBoat(pos) || occupied.IsOccupied(pos, cutterID) {
				continue
			}
			launch, best = pos, dist
		}
		if best == escapeRange {
			continue
		}
		idx := factionIndex(flag)
		gs.relations[idx].Patrolled = true
		gs.cutter = newPatrol(launch, common.Flags[idx])
		gs.travelRate, gs.tickProgress = 1, 0
		msg := fmt.Sprintf("%s from %s · Escape or pay up to %dg", gs.cutter.name(), p.GetName(), cutterFine)
		gs.setNotice(msg)
		gs.record(logEntry{Event: logEvent(msg)})
		return
	}
}

func (gs *GameState) approachNote(flag, normal string) string {
	r := gs.standing(flag)
	if r.Reopens == 0 {
		return normal
	}
	warning := gs.portStanding(flag)
	if !r.Patrolled {
		warning += fmt.Sprintf("\nPatrol within %d tiles", patrolRange)
	}
	return warning
}
