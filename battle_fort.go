package main

import (
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/town"
)

const fortRange = 5

type harbourFort struct {
	port     *town.Town
	side     int // Positive supports the flagship, negative the merchant.
	distance float64
}

func (f harbourFort) active() bool { return f.port != nil && f.side != 0 && f.distance <= fortRange }

// Major ports have a garrison. A fort stays out when both captains
// have its favour. An embargo takes precedence over a friendly score.
func (gs *GameState) nearFort(ship *npc.Npc) harbourFort {
	var best harbourFort
	if ship == nil || gs.towns == nil {
		return best
	}
	ports := gs.towns.GetTowns()
	for i := range ports {
		port := &ports[i]
		if len(port.GetPositions()) < 3 {
			continue
		}
		f := harbourFort{port: port}
		flag := port.GetFlag()
		rep := gs.standing(flag)
		local := flag == ship.GetFlag()
		switch {
		case rep.Reopens != 0 || local && rep.Score <= 0:
			f.side = -1
		case rep.Score > 0 && !local:
			f.side = 1
		}
		f.distance = cutterRange(port.GetPos(), gs.player.GetPos())
		if f.side > 0 {
			f.distance = cutterRange(port.GetPos(), ship.GetPos())
		}
		if f.distance > fortRange+2 {
			continue
		}
		if best.port == nil || f.active() && !best.active() || f.active() == best.active() && f.distance < best.distance {
			best = f
		}
	}
	return best
}

func (f harbourFort) label() string {
	if f.port == nil {
		return "Open water"
	}
	name := f.port.GetName()
	if f.side == 0 {
		return name + " · Neutral fort"
	}
	if !f.active() {
		return name + " · Out of range"
	}
	if f.side > 0 {
		return name + " backs you"
	}
	return name + " backs them"
}
