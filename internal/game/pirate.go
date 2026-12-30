package game

import (
	"cmp"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/ship"
	"pirate-wars/internal/world"
)

// Casting off after a parley gives the quarry two seconds to make way.
const castOffTicks = 8
const hookWarning = "Pirate turns toward your laden hull · Run or face the hook"

// The ship lives in the traffic grid. These are the captain's orders and
// observations, independent of any currently open screen.
type pirateState struct {
	Ship                   *npc.Npc `json:"-"`
	Ports                  [2]string
	Stretch, Since         int       `json:",omitempty"`
	Way                    pirateWay `json:",omitempty"`
	Leg                    int
	Home, Mode, Target     string
	Cargo                  economy.Manifest
	Seen                   common.Coordinates
	Heading                common.Facing
	Blind, Elapsed         int
	LastSight              common.Coordinates
	SightTick, ResolveTick int
	Ignore                 map[string]int
	Running                bool
}

func (gs *GameState) pirateRange() int { return gs.rangeToPirate(gs.pirate) }

func (gs *GameState) rangeToPirate(p *pirateState) int {
	if p == nil || gs.player == nil || gs.months.remaining > 0 {
		return 99
	}
	a, b := gs.player.GetPos(), p.Ship.GetPos()
	if d := tilesApart(a, b); d <= sailRange && gs.openWater(a, b) {
		return d
	}
	return 99
}

// Nobody hunts in home waters, nor within a home port's patrol beyond them.
func (gs *GameState) sheltered(at common.Coordinates) bool {
	if gs.zoneAt(at) == homeWaters {
		return true
	}
	ports := gs.towns.GetTowns()
	for i := range ports {
		if tilesApart(at, ports[i].GetPos()) <= patrolRange && gs.zoneAt(ports[i].GetPos()) == homeWaters {
			return true
		}
	}
	return false
}

func visibleStrength(s ship.Ship) int {
	v := s.Specs().Guns + s.Specs().FullHands/5
	if s.H <= 40 || s.S <= 40 {
		v /= 2
	}
	return v
}

func (p *pirateState) spare(id string, until int) {
	if p.Ignore == nil {
		p.Ignore = make(map[string]int)
	}
	p.Ignore[id] = until
}

func (gs *GameState) releasePirate() {
	p := gs.pirate
	if p.Target != "" {
		p.spare(p.Target, gs.clock.CurrentTick()+60)
		if p.Target == gs.player.GetID() { // Nobody else picks up the chase.
			for _, o := range gs.pirates {
				o.spare(p.Target, gs.clock.CurrentTick()+60)
			}
		}
	}
	p.Target, p.Elapsed, p.Blind, p.Running = "", 0, 0, false
	p.ResolveTick = 0
	p.Mode = "cruise"
	if p.Cargo != (economy.Manifest{}) || p.Ship.Condition().Repairs() > 0 {
		p.Mode = "return"
	}
}

// Compare only the contacts visible before anyone moves. Never peek at
// a manifest, a crew roster or the next destination.
func (gs *GameState) pirateOrder(player npc.Contact) bool {
	p := gs.pirate
	if p == nil {
		return false
	}
	p.Ship.ClearMovedFlag()
	now := gs.clock.CurrentTick()
	for id, end := range p.Ignore {
		if now >= end {
			delete(p.Ignore, id)
		}
	}
	if p.Mode == "signal" || p.Mode == "return" || p.Mode == "fight" || p.Mode == "hail" {
		return false
	}
	from := p.Ship.GetPos()
	own := visibleStrength(p.Ship.Condition())
	if p.Target != "" {
		var c npc.Contact
		var hull ship.Ship
		hands := 0
		if p.Target == player.ID {
			c, hull, hands = player, gs.flagship, gs.company.readyHands()
		} else if n := gs.npcs.GetByID(p.Target); n != nil {
			c, hull, hands = n.Contact(), n.Condition(), n.TraderHands()
		}
		p.Elapsed++
		visible := c.ID != "" && tilesApart(from, c.Position) <= sailRange && gs.openWater(from, c.Position)
		if visible {
			p.Seen, p.Heading, p.Blind = c.Position, c.Heading, 0
			if tilesApart(from, c.Position) <= hullRange && !p.tempted(visibleStrength(hull), own, hands) {
				p.Mode = "flee"
			}
		} else {
			p.Blind++
		}
		invalid := visible && (gs.sheltered(c.Position) || tilesApart(from, c.Position) <= loadRange && c.LoadBand < 2 && !gs.onRun(gs.npcs.GetByID(c.ID)))
		if p.Blind >= 8 || p.Elapsed >= 60 || c.ID == "" || invalid || gs.sheltered(from) {
			if p.Target == player.ID {
				gs.setNotice("The hook turns away · You’re clear")
			}
			gs.releasePirate()
		}
		return false
	}
	if p.Mode != "cruise" || gs.drivenOff() || gs.sheltered(from) {
		return false
	}
	var best npc.Contact
	distance := loadRange + 1
	consider := func(c npc.Contact, v ship.Ship, units, hands int) {
		d := tilesApart(from, c.Position)
		if d > loadRange || gs.underGuard(c.ID, c.Position) || c.LoadBand < 2 || units < 2 || p.Ignore[c.ID] > now || gs.hunted(c.ID) || !p.tempted(visibleStrength(v), own, hands) || !gs.openWater(from, c.Position) || gs.sheltered(c.Position) {
			return
		}
		if c.LoadBand > best.LoadBand || c.LoadBand == best.LoadBand && (d < distance || d == distance && c.ID < best.ID) {
			best, distance = c, d
		}
	}
	if player.ID != "" && !gs.resting() && gs.chaser() == nil && gs.trip.Due == 0 {
		consider(player, gs.flagship, gs.shownCargo(), gs.company.readyHands())
	}
	list := gs.npcs.GetList()
	for i := range list {
		n := &list[i]
		if tilesApart(from, n.GetPos()) <= loadRange && n.Response() == npc.NoDemand && (!gs.onRun(n) || gs.raidTarget(n)) {
			consider(n.Contact(), n.Condition(), n.TraderAmount(), n.TraderHands())
		}
	}
	if best.ID == "" {
		return false
	}
	p.Mode, p.Target, p.Seen, p.Heading = "close", best.ID, best.Position, best.Heading
	if p.Target != player.ID {
		return false
	}
	gs.takeHelm()
	if h, ok := common.FacingFromDelta(cmp.Compare(best.Position.X, from.X), cmp.Compare(best.Position.Y, from.Y)); ok {
		p.Ship.SetHeading(h)
	}
	gs.pursuit = pursuit{}
	msg := hookWarning
	gs.record(logEntry{Event: logEvent(msg)})
	gs.interrupt(Stop{Reason: stopHostile, Level: stopPause, Text: msg, logged: true})
	return true
}

func (gs *GameState) pirateContact() {
	p := gs.pirate
	if p == nil {
		return
	}
	d := gs.pirateRange()
	if d <= hullRange {
		p.LastSight, p.SightTick = p.Ship.GetPos(), gs.clock.CurrentTick()
	}
	if p.Mode != "close" || gs.pendingStop.Reason >= stopHostile {
		return
	}
	if p.Target != gs.player.GetID() {
		return
	}
	if d > 1 || ViewType != world.ViewTypeMainMap || gs.resting() {
		return
	}
	if gs.sheltered(gs.player.GetPos()) || gs.sheltered(p.Ship.GetPos()) || gs.hold.Cargo.Total() < 2 {
		gs.releasePirate()
		return
	}
	if p.Running || p.Way == boardsOnHail {
		if p.Running && p.Elapsed < castOffTicks {
			return
		}
		gs.fightPirate()
		return
	}
	gs.takeHelm()
	p.Mode = "hail"
	gs.interrupt(Stop{Reason: stopHostile, Level: stopScreen})
	ViewType = world.ViewTypeToll
}
