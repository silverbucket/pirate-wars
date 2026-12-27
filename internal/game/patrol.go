package game

import (
	"fmt"

	"pirate-wars/internal/common"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/town"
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
	p := gs.petitionPort()
	if p == nil {
		gs.buoyWarning = ""
		gs.checkCustomsPost()
		return
	}
	flag := p.GetFlag()
	// First contact is a chance to answer. The patrol can launch only
	// after the captain resumes sailing without accepting passage.
	if gs.buoyWarning != p.GetID() {
		gs.buoyWarning = p.GetID()
		gs.interrupt(Stop{Reason: stopHostile, Level: stopPause, Text: gs.buoyHint(p)})
		return
	}
	if !gs.portClosed(p) || gs.petition.Flag == flag || gs.petition.Destination == p.GetID() || gs.standing(flag).Patrolled {
		return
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
		return
	}
	idx := factionIndex(flag)
	gs.relations[idx].Patrolled = true
	gs.cutter = newPatrol(launch, common.Flags[idx])
	msg := fmt.Sprintf("%s from %s · Escape or pay up to %dg", gs.cutter.name(), p.GetName(), cutterFine)
	gs.interrupt(Stop{Reason: stopHostile, Text: msg})
	gs.record(logEntry{Event: logEvent(msg)})
}

func (gs *GameState) buoyHint(p *town.Town) string {
	if p.GetID() == gs.petition.Destination {
		return p.GetName() + " · P to deliver apology"
	}
	return fmt.Sprintf("%s · %s %+d · P to petition", p.GetName(), p.GetFlag(), gs.portScore(p))
}

func (gs *GameState) approachNote(port *town.Town, normal string) string {
	if gs.petition.Destination == port.GetID() {
		return "P to deliver apology within seven tiles"
	}
	if !gs.portClosed(port) {
		return normal
	}
	return gs.portStatus(port) + "\nP to petition within seven tiles"
}
