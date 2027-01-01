package game

import (
	"math"
	"slices"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/town"
)

func (gs *GameState) movePirate(occupied sailing.Occupancy) {
	p := gs.pirate
	if p == nil {
		return
	}
	n := p.Ship
	from := n.GetPos()
	cfg := gs.sailingCfg
	cfg.HullSpeed = n.Condition().BaseSpeed(cfg.HullSpeed, gs.economyCfg.SailUpgradeHullBonus)
	var next common.Coordinates
	var ok bool
	switch p.Mode {
	case "close", "flee":
		next, ok = gs.huntStep(occupied, cfg)
	case "cruise", "return":
		if gs.drivenOff() {
			next, ok = gs.huntStep(occupied, cfg)
			break
		}
		dest := gs.towns.GetByID(p.Ports[p.Leg])
		if p.Mode == "return" {
			dest = gs.towns.GetByID(p.Home)
		}
		if dest.Alongside(from) {
			if len(gs.mail.Reports) > 0 || len(gs.hunt.Sightings) > 0 {
				gs.npcs.PirateCall(n.GetID(), dest.GetID())
			}
			if p.Mode == "return" {
				for _, good := range economy.AllGoods {
					dest.Market().AddStock(good, p.Cargo[good])
				}
				dest.Market().RecalcBuyPrices(gs.economyCfg)
				p.Cargo = economy.Manifest{}
				p.Mode = "cruise"
				n.SetCondition(100, 100, 100)
			}
			n.SetOpenRounds(ship.RoundsPerCrate)
			if gs.towns.GetByID(p.Ports[p.Leg]).Alongside(from) {
				p.Leg ^= 1
			}
			dest = gs.towns.GetByID(p.Ports[p.Leg])
		}
		next, ok = gs.portStep(n.GetID(), from, dest, occupied, cfg)
	}
	if !ok {
		n.AccumulatePirate(0)
		return
	}
	heading, _ := common.FacingFromDelta(next.X-from.X, next.Y-from.Y)
	n.SetHeading(heading)
	if !n.AccumulatePirate(cfg.EffectiveSpeed(heading, n.GetSail(), gs.wind)) {
		return
	}
	if at, moved := sailing.TryStep(from, heading, n.GetID(), occupied, gs.world.IsPassableByBoat); moved {
		n.SetPos(at)
		delete(occupied, common.CoordToKey(from))
		occupied[common.CoordToKey(at)] = n.GetID()
	}
}

// Project the last observed course, never the quarry's hidden position.
// Shorten the lead near contact so a stopped ship can be caught.
func (gs *GameState) huntStep(occupied sailing.Occupancy, cfg sailing.Config) (common.Coordinates, bool) {
	p := gs.pirate
	n := p.Ship
	from, goal := n.GetPos(), p.Seen
	if p.Mode == "close" {
		if tilesApart(from, goal) <= 1 && p.Blind == 0 {
			return from, false
		}
		for range min(2, tilesApart(from, goal)-2) {
			ahead := common.AddDirection(goal, common.FacingToDelta(p.Heading))
			if !gs.world.InOcean(ahead) {
				break
			}
			goal = ahead
		}
	}
	best := math.Inf(-1)
	var next common.Coordinates
	for _, d := range common.Directions {
		at := common.AddDirection(from, d)
		if !gs.world.InOcean(at) || occupied.IsOccupied(at, n.GetID()) {
			continue
		}
		h, _ := common.FacingFromDirection(d)
		dist := math.Hypot(float64(at.X-goal.X), float64(at.Y-goal.Y))
		if p.Mode == "close" {
			dist = -dist
		}
		score := dist + cfg.EffectiveSpeed(h, n.GetSail(), gs.wind) - .12*float64(common.FacingSeparation(h, n.GetFacing()))
		if score > best {
			best, next = score, at
		}
	}
	return next, !math.IsInf(best, -1)
}

// The patrol may cross its own wake after a chase. Every water tile
// needs a downhill step to a berth, even on the far side of a cape.
// Distances depend only on the coast and can be rebuilt after a reload.
type pirateRoute struct {
	distance [common.WorldRows * common.WorldCols]int32
}

func (gs *GameState) portStep(id string, from common.Coordinates, port *town.Town, occupied sailing.Occupancy, cfg sailing.Config) (common.Coordinates, bool) {
	r := gs.pirateRoutes[port.GetID()]
	if r == nil {
		r = new(pirateRoute)
		if gs.pirateRoutes == nil {
			gs.pirateRoutes = make(map[string]*pirateRoute)
		}
		gs.pirateRoutes[port.GetID()] = r
		r.flood(slices.Clone(port.GetPositions()), gs.world.InOcean)
	}
	return gs.downhill(id, from, r, occupied, cfg)
}

// flood measures the steps to the frontier from every tile a ship can cross.
func (r *pirateRoute) flood(frontier []common.Coordinates, open func(common.Coordinates) bool) {
	var next []common.Coordinates
	for dist := int32(1); len(frontier) > 0; dist++ {
		for _, at := range frontier {
			for _, d := range common.Directions {
				n := common.AddDirection(at, d)
				if !open(n) || r.distance[common.CoordToKey(n)] != 0 {
					continue
				}
				r.distance[common.CoordToKey(n)] = dist
				next = append(next, n)
			}
		}
		frontier, next = next, frontier[:0]
	}
}

func (gs *GameState) downhill(id string, from common.Coordinates, r *pirateRoute, occupied sailing.Occupancy, cfg sailing.Config) (common.Coordinates, bool) {
	// Prefer the fastest point of sail among equally short approaches.
	best := r.distance[common.CoordToKey(from)]
	speed := -1.0
	var next common.Coordinates
	for _, d := range common.Directions {
		at := common.AddDirection(from, d)
		if !gs.world.InOcean(at) || occupied.IsOccupied(at, id) {
			continue
		}
		dist := r.distance[common.CoordToKey(at)]
		if dist == 0 || dist > best {
			continue
		}
		h, _ := common.FacingFromDirection(d)
		v := cfg.EffectiveSpeed(h, sailing.SailFull, gs.wind)
		if dist < best || v > speed {
			best, speed, next = dist, v, at
		}
	}
	return next, speed >= 0
}
