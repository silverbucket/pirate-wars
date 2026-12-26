package main

import (
	"fmt"
	"math"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/npc"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"
)

const (
	fullResolve    = 10
	battleRange    = 5
	battleLimit    = 120
	surrenderTicks = 24
	reloadTicks    = 8
	warningTicks   = 6
	volleyTicks    = 3
	enemyPeriod    = 13
	fortPeriod     = 17
)

// Combat uses the sailing clock. All timers are in voyage ticks, including
// attacks already committed to a patch of water when the game is saved.
type battle struct {
	Resolve, Age, Reload, Rigging int
	Way                           bool
	Volley                        int
	Torn                          bool
	Taken                         int // Hull lost to gunfire in this battle.
	Enemy, Shore                  danger
}

type danger struct {
	From, At      common.Coordinates
	Ticks, Splash int
	Ally          bool
}

func (gs *GameState) fighting() bool { return gs.pursuit.Battle.Resolve > 0 }

func (gs *GameState) validBattle() bool {
	p := gs.pursuit
	b := p.Battle
	if b == (battle{}) && p.Waiting == 0 {
		return true
	}
	ship := gs.quarry()
	if ship == nil || gs.course.Active || p.Mode == shadow {
		return false
	}
	if p.Waiting != 0 {
		return b == (battle{}) && p.Waiting > 0 && p.Waiting <= surrenderTicks && ship.Response() == npc.Yielded
	}
	for _, d := range []danger{b.Enemy, b.Shore} {
		if d.Splash < 0 || d.Splash > volleyTicks || d.Ticks < 0 || d.Ticks > warningTicks || !common.Inbounds(d.At) || !common.Inbounds(d.From) {
			return false
		}
	}
	return p.Mode == 0 && ship.Response() == npc.Refused && gs.rangeTo(ship) <= battleRange && !b.Enemy.Ally &&
		b.Resolve > 0 && b.Resolve <= fullResolve && b.Age >= 0 && b.Age < battleLimit &&
		b.Reload >= 0 && b.Reload <= reloadTicks && b.Rigging >= 0 && b.Rigging <= 16 && b.Volley >= 0 && b.Volley <= volleyTicks
}

// Open a playable career in the middle of a refused demand. The
// opponent remains a real trader carrying its original shipment.
func (gs *GameState) beginBattleVoyage() {
	if gs.firstCareer() {
		gs.settings.Tried = true
		gs.saveSettings()
	}
	next := newVoyage(gs.logger, 8)
	port := next.adjacentDockTown()
	pos := common.AddDirection(next.player.GetPos(), common.FacingToDelta(common.FacingE))
	if port != nil && next.world.IsPassableByBoat(pos) && !next.buildOccupancy().IsOccupied(pos, "") {
		ships := next.npcs.GetList()
		for i := range ships {
			rival := &ships[i]
			if rival.GetFlag() != port.GetFlag() || rival.TraderHands() < next.company.readyHands() {
				continue
			}
			rival.SetPos(pos)
			gs.replaceVoyage(next)
			gs.paused = true
			gs.player.SetSail(sailing.SailHalf)
			gs.hailShip(rival)
			gs.demandCargo()
			gs.startBattle()
			return
		}
	}
	ViewType = world.ViewTypeTitle
	gs.setNotice("Battle start unavailable with these voyage settings")
}

func (gs *GameState) canBattle() bool {
	ship := gs.hailedTrader()
	return ship != nil && ship.Response() == npc.Refused && gs.prizeSize(ship) > 0 && !gs.fighting()
}

func (gs *GameState) startBattle() {
	if !gs.canBattle() {
		return
	}
	ship := gs.hailedTrader()
	gs.closeHail()
	gs.takeHelm()
	gs.pursuit = pursuit{ID: ship.GetID(), Battle: battle{Resolve: fullResolve}}
	gs.travelRate, gs.tickProgress = 1, 0
	gs.preview = nil
	gs.raiseNotoriety(2)
	gs.record(logEntry{Event: logEvent("Battle with " + ship.GetName() + " · +2 notoriety")})
	gs.notice = notice{}
	if !gs.paused {
		gs.setNotice("Take the helm · Sail out of red circles · Space pauses")
	}
}

func (gs *GameState) leaveBattle(reason string) {
	gs.surviveFight()
	gs.record(logEntry{Event: logEvent(reason)})
	gs.endPursuit(reason)
}

func (gs *GameState) engagement() npc.Engagement {
	p := gs.pursuit
	if p.Waiting > 0 {
		return npc.Engagement{ID: p.ID}
	}
	if !gs.fighting() {
		return npc.Engagement{}
	}
	b := p.Battle
	e := npc.Engagement{ID: p.ID, Opponent: gs.player.GetPos(), Pace: .63, Flee: b.Resolve <= 3}
	if e.Flee {
		e.Pace = .95
	}
	if b.Rigging > 0 {
		e.Pace = .23
	}
	if fort := gs.nearFort(gs.quarry()); fort.port != nil && fort.side != 0 {
		e.Fort = fort.port.GetPos()
		e.SeekFort = fort.side < 0
		e.AvoidFort = fort.side > 0
	}
	return e
}

// A moving pass opens an opportunity on either side of the ship.
// Course and wind use the same compass as the helm.
func (gs *GameState) battleAngle(ship *npc.Npc) (side, weather bool) {
	from, to := gs.player.GetPos(), ship.GetPos()
	dx, dy := float64(to.X-from.X), float64(to.Y-from.Y)
	x, y := math.Sincos(gs.bearing())
	wx, wy := facingVector(gs.wind.Facing)
	return math.Abs(dx*x-dy*y) <= .72*math.Hypot(dx, dy), gs.wind.Strength > 0 && dx*wx+dy*wy > .5
}

func (gs *GameState) opening(ship *npc.Npc) string {
	b := gs.pursuit.Battle
	switch {
	case gs.paused:
		return "Space to resume"
	case gs.player.GetSail() == sailing.SailFurled:
		return "Raise sail · W"
	case b.Reload > 0:
		return fmt.Sprintf("Ready in %.1fs", float64(b.Reload)*gs.sailingCfg.TickDuration().Seconds())
	}
	if !b.Way {
		return "Make way under sail"
	}
	if side, _ := gs.battleAngle(ship); !side {
		return "Turn your side to the rival"
	}
	return ""
}

func (gs *GameState) volley(rigging bool) {
	b := &gs.pursuit.Battle
	ship := gs.quarry()
	if !gs.fighting() || ship == nil || gs.opening(ship) != "" {
		return
	}
	b.Volley, b.Torn, b.Way = volleyTicks, rigging, false
	b.Reload = reloadTicks
	if _, weather := gs.battleAngle(ship); weather {
		b.Reload -= 2
	}
}

func (gs *GameState) battleTick() {
	b := &gs.pursuit.Battle
	ship := gs.quarry()
	if ship == nil || gs.rangeTo(ship) > battleRange {
		gs.leaveBattle("Merchant broke away beyond five tiles")
		return
	}
	if ship.Response() != npc.Refused {
		gs.leaveBattle("Shipment no longer contested")
		return
	}
	b.Age++
	b.Reload = max(0, b.Reload-1)
	b.Rigging = max(0, b.Rigging-1)
	if gs.player.MovedThisTick() {
		b.Way = true
	}
	if b.Volley > 0 {
		b.Volley--
		if b.Volley == 0 {
			pressure := 3
			if b.Torn {
				pressure = 2
				b.Rigging = 16
			}
			if gs.escortInRange() {
				pressure++
			}
			b.Resolve -= pressure
		}
	}
	if b.Age%enemyPeriod == 4 {
		b.Enemy = danger{From: ship.GetPos(), At: gs.player.GetPos(), Ticks: warningTicks}
	}
	if b.Age%fortPeriod == 2 {
		f := gs.nearFort(ship)
		if f.active() {
			target := gs.player.GetPos()
			if f.side > 0 {
				target = ship.GetPos()
			}
			b.Shore = danger{From: f.port.GetPos(), At: target, Ticks: warningTicks, Ally: f.side > 0}
		}
	}
	fort := ""
	for _, d := range []*danger{&b.Enemy, &b.Shore} {
		if d.Ticks == 0 {
			d.Splash = max(0, d.Splash-1)
			continue
		}
		d.Ticks--
		if d.Ticks != 0 {
			continue
		}
		d.Splash = volleyTicks
		if d.Ally {
			// A friendly fort can help but the captain must finish the pass.
			if b.Resolve > 1 && closeTo(d.At, ship.GetPos(), 1) {
				b.Resolve = max(1, b.Resolve-2)
			}
		} else if closeTo(d.At, gs.player.GetPos(), 1) {
			loss := 5
			if d == &b.Enemy {
				_, cost := gs.clashCost(ship)
				loss = (cost + 1) / 2
			}
			if d == &b.Shore && gs.damage < maxDamage && gs.damage+loss >= maxDamage {
				fort = gs.portAt(d.From)
			}
			b.Taken += min(loss, maxDamage-gs.damage)
			gs.damage = min(maxDamage, gs.damage+loss)
			gs.record(logEntry{Event: logEvent(fmt.Sprintf("Battle · −%d hull", loss))})
		}
	}
	switch {
	case gs.damage >= maxDamage:
		gs.loseBattle(ship, fort)
	case b.Resolve <= 0:
		gs.winBattle(ship)
	case b.Age >= battleLimit:
		gs.leaveBattle("The merchant held out · Battle over")
	}
}

// The rival comes to you, so the prize is settled on the scene. Saves made
// before that scene existed may still hold a rival waiting to be hailed.
func (gs *GameState) winBattle(ship *npc.Npc) {
	report := gs.reportBattle(ship)
	ship.Concede()
	if hero := gs.company.holder(gunner); hero != nil {
		hero.XP++
	}
	gs.learnFrom(victoryLesson)
	gs.record(logEntry{Event: logEvent(ship.GetName() + " struck their colours")})
	gs.endPursuit("")
	gs.paused = true
	gs.startScene(gs.victoryScene(report))
}

func (gs *GameState) loseBattle(ship *npc.Npc, fort string) {
	report := gs.reportBattle(ship)
	report.Fort = fort
	event := "Sunk by " + ship.GetName() + " " + report.Place
	if fort != "" {
		event = "Sunk by the " + fort + " fort · Fighting " + ship.GetName()
	}
	gs.leaveBattle(event)
	gs.startScene(gs.defeatScene(report))
}
