package npc

import (
	"pirate-wars/internal/common"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
)

// Pirates share the ship lookup and traffic grid, but never take a
// merchant order, buy a shipment or consume the traders' random draws.
func (ns *Npcs) SetPirates(list ...*Npc) { ns.pirates = list }
func NewPirate(id, name string, pos common.Coordinates) *Npc {
	flag := common.Flags[0]
	a := entities.CreateAvatarWithID(id, pos, flag.Ship, flag.Color)
	a.SetSail(sailing.SailFull)
	return &Npc{avatar: a, vessel: ship.Armed(ship.Sloop), eType: "Pirate", name: name, flag: flag.Name, ship: flag.Ship}
}

// SetPatrol adds the patrol you are fighting to the same lookup. Until
// a fight it sails by itself, outside the traffic.
func (ns *Npcs) SetPatrol(n *Npc) { ns.patrol = n }

func NewPatrol(id, name string, flag common.Flag, pos common.Coordinates, facing common.Facing, speed float64, vessel ship.Ship, crew int) *Npc {
	a := entities.CreateAvatarWithID(id, pos, flag.Ship, flag.Color)
	a.SetSail(sailing.SailFull)
	a.SetHeading(facing)
	a.SetLastSpeed(speed)
	return &Npc{avatar: a, vessel: vessel, eType: "Patrol", name: name, flag: flag.Name, ship: flag.Ship, crew: crew}
}

func (n *Npc) AccumulatePirate(speed float64) bool {
	n.avatar.SetLastSpeed(speed)
	return n.avatar.AccumulateSpeed(speed)
}
func (n *Npc) Navigation() entities.Navigation                { return n.avatar.Navigation() }
func (n *Npc) RestoreNavigation(nav entities.Navigation) bool { return n.avatar.RestoreNavigation(nav) }
