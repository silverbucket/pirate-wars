package game

import (
	"fmt"
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/entities"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/town"
)

const (
	navyID       = "navy"
	stationLimit = 9
	coverRange   = 4
)

type navalPatrol struct {
	*entities.Avatar
	flag, Station, Escort string
	Drove                 string // The pirate this patrol last turned away.
	Until                 int
	Line                  lineOrders
}

func newNavalPatrol(port *town.Town, at common.Coordinates) *navalPatrol {
	f := common.Flags[factionIndex(port.GetFlag())]
	hull := entities.CreateAvatarWithID(navyID, at, f.Ship, f.Color)
	return &navalPatrol{Avatar: &hull, Station: port.GetID(), flag: f.Name}
}

func (gs *GameState) navyProtects(flag, id string) bool {
	if n := gs.navy; n != nil && n.Line.Port == "" && n.flag == flag {
		return gs.portProtects(gs.towns.GetByID(n.Station), id)
	}
	return false
}

func (gs *GameState) portProtects(post *town.Town, id string) bool {
	flag := post.GetFlag()
	if rivalFlag(flag) == "" || id == "" {
		return false
	}
	partner := gs.WarState(flag).Partner
	if id == gs.player.GetID() {
		for _, r := range gs.mail.Reports {
			if r.Guard == flag && gs.clock.CurrentTick()-r.Tick < 60 {
				return false
			}
		}
		score := gs.portScore(post)
		return score > hostileScore && (gs.truceCover(flag) || gs.envoyCover(flag) || score >= protectorStanding || gs.standing(partner).Score >= protectorStanding)
	}
	victim := gs.npcs.GetByID(id)
	return victim != nil && (victim.GetFlag() == flag || victim.GetFlag() == partner)
}

func (gs *GameState) wardPosition(id string) (common.Coordinates, bool) {
	if id == gs.player.GetID() {
		return gs.player.GetPos(), gs.months.remaining == 0
	}
	if n := gs.npcs.GetByID(id); n != nil {
		return n.GetPos(), true
	}
	return common.Coordinates{}, false
}

func (gs *GameState) underGuard(id string, at common.Coordinates) bool {
	n := gs.navy
	return n != nil && tilesApart(n.GetPos(), at) <= coverRange && gs.navyProtects(n.flag, id) && gs.openWater(n.GetPos(), at) && tilesApart(at, gs.towns.GetByID(n.Station).GetPos()) <= stationLimit
}

// One patrol sails at a time, for one pirate. Launch only from a
// free berth where the watch can see both the aggressor and the quarry.
func (gs *GameState) sendGuard(id string, at, hook common.Coordinates) {
	ports := gs.towns.GetTowns()
	best := stationLimit + 1
	var post *town.Town
	var berth common.Coordinates
	occupied := gs.buildOccupancy()
	for i := range ports {
		p := &ports[i]
		d := max(tilesApart(p.GetPos(), at), tilesApart(p.GetPos(), hook))
		if d >= best || !gs.portProtects(p, id) {
			continue
		}
		found := false
		for _, tile := range p.GetPositions() {
			for _, dir := range common.Directions {
				b := common.AddDirection(tile, dir)
				if !common.Inbounds(b) || !gs.world.InOcean(b) || occupied.IsOccupied(b, navyID) || b == gs.player.GetPos() || !gs.openWater(b, hook) || !gs.openWater(b, at) {
					continue
				}
				post, berth, best, found = p, b, d, true
				break
			}
			if found {
				break
			}
		}
	}
	if post != nil {
		gs.navy = newNavalPatrol(post, berth)
	}
}

func (gs *GameState) navyTick() {
	if gs.navy != nil && gs.navy.Line.Port != "" {
		gs.lineTick()
		return
	}
	gs.facePirate()
	defer gs.facePirate()
	// Answer the attack nearest the station, or the first one a port can see.
	near := math.MaxInt
	attacker := gs.pirate
	for _, p := range gs.pirates {
		if p.Mode != "close" && p.Mode != "signal" {
			continue
		}
		at, ok := gs.wardPosition(p.Target)
		if !ok {
			continue
		}
		if gs.navy == nil {
			gs.sendGuard(p.Target, at, p.Ship.GetPos())
		}
		if gs.navy == nil || !gs.navyProtects(gs.navy.flag, p.Target) {
			continue
		}
		if d := tilesApart(gs.towns.GetByID(gs.navy.Station).GetPos(), p.Ship.GetPos()); d < near {
			attacker, near = p, d
		}
	}
	gs.pirate = attacker
	p := gs.pirate
	attack := p != nil && (p.Mode == "close" || p.Mode == "signal")
	var ward, hook common.Coordinates
	if attack {
		ward, attack = gs.wardPosition(p.Target)
		hook = p.Ship.GetPos()
	}
	n := gs.navy
	if n == nil {
		return
	}
	n.ClearMovedFlag()
	post := gs.towns.GetByID(n.Station)
	now := gs.clock.CurrentTick()
	if attack && gs.navyProtects(n.flag, p.Target) && tilesApart(post.GetPos(), hook) <= stationLimit && tilesApart(post.GetPos(), ward) <= stationLimit && gs.openWater(n.GetPos(), hook) && gs.openWater(n.GetPos(), ward) {
		n.Escort, n.Until = "", 0
		if !gs.underGuard(p.Target, ward) && tilesApart(n.GetPos(), hook) > coverRange {
			gs.sailGuard(post, hook, false)
			if !gs.underGuard(p.Target, ward) && tilesApart(n.GetPos(), hook) > coverRange {
				return
			}
		}
		n.Escort, n.Until, n.Drove = p.Target, now+60, p.Ship.GetID()
		if p.Target == gs.player.GetID() || gs.pirateRange() <= flagRange && gs.navyRange() <= flagRange && tilesApart(gs.player.GetPos(), ward) <= flagRange && gs.openWater(gs.player.GetPos(), ward) {
			who := "your ship"
			if p.Target != gs.player.GetID() {
				who = gs.npcs.GetByID(p.Target).GetName()
			}
			msg := fmt.Sprintf("%s navy drives off the pirate · Escorting %s", n.flag, who)
			gs.record(logEntry{Event: logEvent(msg)})
			if gs.pendingStop.Text == hookWarning {
				gs.pendingStop.Text = msg
			} else {
				gs.interrupt(Stop{Reason: stopNews, Text: msg, logged: true})
			}
		}
		p.Seen = ward
		// Leave the defended end of the route to the escort.
		if p.Ports[p.Leg] == n.Station {
			p.Leg ^= 1
		}
		gs.releasePirate()
		return
	}
	if n.Escort != "" {
		at, ok := gs.wardPosition(n.Escort)
		if ok && now < n.Until && tilesApart(post.GetPos(), at) <= stationLimit && gs.navyProtects(n.flag, n.Escort) {
			// Let the ward get clear after the patrol turns back.
			for _, o := range gs.pirates {
				o.spare(n.Escort, now+60)
			}
			if tilesApart(n.GetPos(), at) > 2 {
				gs.sailGuard(post, at, false)
			}
			return
		}
		n.Escort, n.Until = "", 0
	}
	if post.Alongside(n.GetPos()) {
		gs.exchangeMail([]npc.PortCall{{Ship: navyID, Port: n.Station}})
		gs.loseMail(navyID)
		gs.navy = nil
		return
	}
	gs.sailGuard(post, post.GetPos(), true)
}

// Search only the station's waters. Navigate round headlands and other
// traffic, returning to any free quay rather than the original tile.
func (gs *GameState) sailGuard(post *town.Town, goal common.Coordinates, home bool) {
	n := gs.navy
	from := n.GetPos()
	occupied := gs.buildOccupancy()
	type step struct {
		at    common.Coordinates
		first common.Facing
	}
	queue := []step{{at: from}}
	seen := map[common.Coordinates]bool{from: true}
	n.SetLastSpeed(0)
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for f := common.FacingN; f <= common.FacingNW; f++ {
			next, ok := sailing.TryStep(cur.at, f, navyID, occupied, gs.world.InOcean)
			if !ok || seen[next] || next == gs.player.GetPos() || tilesApart(next, post.GetPos()) > stationLimit {
				continue
			}
			seen[next] = true
			first := cur.first
			if cur.at == from {
				first = f
			}
			if home && post.Alongside(next) || !home && tilesApart(next, goal) <= 1 {
				n.SetHeading(first)
				speed := gs.sailingCfg.EffectiveSpeed(first, sailing.SailFull, gs.wind)
				n.SetLastSpeed(speed)
				if n.AccumulateSpeed(speed) {
					n.SetPos(common.AddDirection(from, common.FacingToDelta(first)))
				}
				return
			}
			queue = append(queue, step{next, first})
		}
	}
}

// Spend the first few ticks sailing away from the last known position
// of the protected ship before resuming the ordinary circuit.
func (gs *GameState) drivenOff() bool {
	n := gs.navy
	return n != nil && n.Escort != "" && n.Until-gs.clock.CurrentTick() > 60-castOffTicks && gs.pirate.Mode == "cruise" && (n.Drove == "" || n.Drove == gs.pirate.Ship.GetID())
}

func (gs *GameState) navyWitness(r *demandReport, victim *npc.Npc) {
	n := gs.navy
	if n == nil || !gs.navyProtects(n.flag, victim.GetID()) {
		return
	}
	for _, end := range []common.Coordinates{r.At, victim.GetPos()} {
		if tilesApart(n.GetPos(), end) > flagRange || !gs.openWater(n.GetPos(), end) {
			return
		}
	}
	r.Guard = n.flag
	r.Carriers[navyID] = n.flag + " navy"
	if n.Escort == gs.player.GetID() {
		n.Escort, n.Until = "", 0
		gs.record(logEntry{Event: logEvent(n.flag + " navy withdrew escort · Attack on protected shipping")})
	}
}
