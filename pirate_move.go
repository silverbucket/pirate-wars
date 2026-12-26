package main

import (
	"math"
	"slices"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/economy"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/town"
)

// Count both directions of each actual trading route. Prefer the busiest
// crossing beyond home waters, then the one nearest the starting berth.
func (gs *GameState) launchPirate() {
	routes := make(map[[2]string]int)
	for _, n := range gs.npcs.GetList() {
		p := n.Passage()
		a, b := p.Origin, p.Destination
		if a > b {
			a, b = b, a
		}
		routes[[2]string{a, b}]++
	}
	ports := gs.towns.GetTowns()
	var from, to *town.Town
	best, nearest := 0, math.MaxInt
	for i := range ports {
		a := &ports[i]
		if gs.zoneAt(a.GetPos()) == homeWaters {
			continue
		}
		for j := range ports {
			b := &ports[j]
			if a.GetID() >= b.GetID() || gs.zoneAt(b.GetPos()) == homeWaters {
				continue
			}
			n := routes[[2]string{a.GetID(), b.GetID()}]
			d := min(tilesApart(a.GetPos(), gs.startingBerth), tilesApart(b.GetPos(), gs.startingBerth))
			if n > best || n == best && d < nearest {
				from, to, best, nearest = a, b, n, d
			}
		}
	}
	if from == nil {
		return
	}
	// A chart without a Pirate flag still has fences in pirate waters.
	home := from
	for i := range ports {
		p := &ports[i]
		if p.GetFlag() == "Pirate" {
			if home.GetFlag() != "Pirate" || tilesApart(p.GetPos(), from.GetPos()) < tilesApart(home.GetPos(), from.GetPos()) {
				home = p
			}
		} else if home.GetFlag() != "Pirate" && gs.zoneAt(p.GetPos()) == pirateWaters {
			home = p
		}
	}
	occupied := gs.buildOccupancy()
	for _, tile := range from.GetPositions() {
		for _, d := range common.Directions {
			at := common.AddDirection(tile, d)
			if !gs.world.InOcean(at) || occupied.IsOccupied(at, "") {
				continue
			}
			n := npc.NewPirate(gs.shipIDs.Next(), at)
			gs.pirate = &pirateState{Ship: n, Ports: [2]string{to.GetID(), from.GetID()}, Home: home.GetID(), Mode: "cruise", SightTick: -1}
			gs.npcs.SetPirate(n)
			return
		}
	}
}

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
			if len(gs.mail.Reports) > 0 {
				gs.npcs.PirateCall(dest.GetID())
			}
			if p.Mode == "return" {
				for _, good := range economy.AllGoods {
					dest.Market().AddStock(good, p.Cargo[good])
				}
				dest.Market().RecalcBuyPrices(gs.economyCfg)
				p.Cargo = [3]int{}
				p.Mode = "cruise"
				n.SetCondition(100, 100, 100)
			}
			if gs.towns.GetByID(p.Ports[p.Leg]).Alongside(from) {
				p.Leg ^= 1
			}
			dest = gs.towns.GetByID(p.Ports[p.Leg])
		}
		next, ok = gs.piratePortStep(from, dest, occupied, cfg)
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
	port     *town.Town
	distance [common.WorldRows * common.WorldCols]int32
}

func (gs *GameState) piratePortStep(from common.Coordinates, port *town.Town, occupied sailing.Occupancy, cfg sailing.Config) (common.Coordinates, bool) {
	r := gs.pirateRoute
	if r == nil || r.port != port {
		r = &pirateRoute{port: port}
		gs.pirateRoute = r
		frontier := slices.Clone(port.GetPositions())
		var next []common.Coordinates
		for dist := int32(1); len(frontier) > 0; dist++ {
			for _, at := range frontier {
				for _, d := range common.Directions {
					n := common.AddDirection(at, d)
					if !gs.world.InOcean(n) || r.distance[common.CoordToKey(n)] != 0 {
						continue
					}
					r.distance[common.CoordToKey(n)] = dist
					next = append(next, n)
				}
			}
			frontier, next = next, frontier[:0]
		}
	}
	// Prefer the fastest point of sail among equally short approaches.
	best := r.distance[common.CoordToKey(from)]
	speed := -1.0
	var next common.Coordinates
	for _, d := range common.Directions {
		at := common.AddDirection(from, d)
		if !gs.world.InOcean(at) || occupied.IsOccupied(at, gs.pirate.Ship.GetID()) {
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
