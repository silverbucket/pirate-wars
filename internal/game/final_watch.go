package game

import (
	"fmt"
	"image"
	"math"
	"strings"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/town"
	"pirate-wars/internal/window"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// The final wave shares the deadline of the original ultimatum.
func (gs *GameState) landingWatch(p *town.Town) bool {
	if !gs.harbourUnderAttack(p) {
		return false
	}
	left := gs.navy.Line.Deadline - gs.clock.CurrentTick()
	return left > 0 && left <= reliefWatch
}

func (gs *GameState) landingWarning(p *town.Town) string {
	need := gs.navy.Line.fortNeed() - p.Market().Stock(economy.GoodAmmunition)
	return fmt.Sprintf("The %s are rowing for %s. We have %s to get %s of ammunition ashore or the town will surrender.", gs.navy.flag, p.GetName(), gs.daysLeft(gs.navy.Line.Deadline), crates(need))
}

// A signed agreement returns to the quay. Keep its result in view
// when the captain casts off, even if the voyage was paused at entry.
func (gs *GameState) inspectionsSigned() bool {
	if gs.navy == nil || !gs.navy.Line.Recalled {
		return false
	}
	a := gs.latestAccord(gs.navy.Line.Port)
	return a.Kind == inspections && a.Tick == gs.clock.CurrentTick()
}

func (gs *GameState) fortPanelVisible() bool {
	if ViewType != world.ViewTypeMainMap || gs.navy == nil || gs.needsHookOrder() {
		return false
	}
	if gs.paused && gs.heldNotice != "" {
		switch gs.lineReport {
		case fortBattle, fortDemand, fortSaved, fortLost, fortReprieve:
			return true
		case lineArrival:
			return gs.atBattlements()
		}
		return false
	}
	if gs.inspectionsSigned() {
		return true
	}
	return gs.atBattlements() && (gs.activeNotice() == "" || gs.notice.watchSpecific)
}

func (gs *GameState) fortBrief() helmBrief {
	if gs.inspectionsSigned() {
		p := gs.towns.GetByID(gs.navy.Line.Port)
		until := gs.latestAccord(p.GetID()).until()
		return helmBrief{"The brig is leaving", fmt.Sprintf("Your agreement saved %s. The %s keep the port. Both nations will inspect cargo here until %s.", p.GetName(), p.GetFlag(), careerDate(until).Full()), scrollIcon, colorGood}
	}
	msg := strings.TrimSuffix(gs.heldNotice, " · Space to resume")
	switch gs.lineReport {
	case fortBattle:
		return helmBrief{"Back from the fight", msg, shipIcon, menuGold}
	case fortLost:
		return helmBrief{"The town surrendered", msg, anchorIcon, colorDanger}
	case fortSaved:
		return helmBrief{"The fort holds!", msg, bellIcon, colorGood}
	case fortReprieve:
		return helmBrief{"The brig broke away", msg, shipIcon, menuGold}
	}
	p := gs.linePort()
	if gs.harbourUnderAttack(p) && gs.navy.Line.fortNeed() == 0 {
		return helmBrief{"The landing is over", gs.countTerms(p), bellIcon, colorGood}
	}
	if gs.atBattlements() {
		if p.Market().Stock(economy.GoodAmmunition) < gs.navy.Line.fortNeed() {
			return gs.careerOrders(p)
		}
	} else if !gs.landingWatch(p) {
		return helmBrief{"A demand for surrender", msg, scrollIcon, colorWarn}
	}
	if p.Market().Stock(economy.GoodAmmunition) >= gs.navy.Line.fortNeed() {
		return helmBrief{"The guns are ready", "The boats are keeping their distance. Leave the ammunition ashore until " + gs.nextCount() + " and the brig will withdraw.", powderIcon, colorGood}
	}
	body := gs.landingWarning(p)
	if gs.adjacentDockTown() == p && !gs.portClosed(p) && !gs.underInspection(p) {
		body += " Dock and visit the Port Office for supplies or terms."
	} else if gs.hold.Cargo.Amount(gs.navy.Line.Good) == 0 {
		if gs.portClosed(p) {
			body += " The port bars us."
		} else {
			body += " We have no ammunition. We can pass the patrol and ask about terms at the Port Office."
		}
	} else {
		body += " Lure the brig past the buoys to stop the landing."
	}
	return helmBrief{"Boats off the quay", body, shipIcon, colorWarn}
}

// Choose an open stretch of water from a real waterfront tile toward
// the buoys. The approach must stay put as the brig pursues other ships.
func (gs *GameState) landingLane(p *town.Town) (wall, step common.Coordinates, length int) {
	for _, cell := range p.GetPositions() {
		for _, dir := range common.Directions {
			q := cell
			for n := 1; n <= lineRadius; n++ {
				q = common.AddDirection(q, dir)
				if !gs.world.InOcean(q) || tilesApart(q, p.GetPos()) > lineRadius {
					break
				}
				if n > length {
					wall, step, length = cell, dir, n
				}
			}
			if length == lineRadius {
				return
			}
		}
	}
	return
}

func (gs *GameState) drawFinalWatch(dst *ebiten.Image, t float64) {
	if gs.navy == nil || gs.navy.Line.Good != economy.GoodAmmunition || gs.navy.Line.Port == "" {
		return
	}
	p := gs.towns.GetByID(gs.navy.Line.Port)
	live := gs.harbourUnderAttack(p)
	result := gs.lineReport == fortSaved || gs.lineReport == fortLost || gs.lineReport == fortReprieve || gs.inspectionsSigned()
	if p == nil || (!live && !result) || tilesApart(gs.player.GetPos(), p.GetPos()) > sailRange {
		return
	}
	wall, d, length := gs.landingLane(p)
	if length == 0 {
		return
	}
	cx, cy := gs.world.LastCamera()
	tile := float64(window.CellSize)
	fort := image.Pt(int((float64(wall.X)+.5)*tile-cx), int((float64(wall.Y)+.5)*tile-cy))
	if !fort.In(dst.Bounds().Inset(-lineRadius * window.CellSize)) {
		return
	}
	if !live {
		stoneBattery(dst, fort, p.GetFlag(), gs.lineReport == fortLost, 0)
		return
	}
	armed := p.Market().Stock(economy.GoodAmmunition) >= gs.navy.Line.fortNeed()
	if gs.settings.ReducedMotion {
		t = 0
	}
	l := gs.navy.Line
	wave := l.waveAt(gs.clock.CurrentTick())
	stopped := l.Landings.Stopped[wave]
	guns := 2
	if l.Landings.Attack {
		guns -= stopped
	}
	stoneBattery(dst, fort, p.GetFlag(), guns == 0, guns)
	left := float64(l.countAt(gs.clock.CurrentTick())-gs.clock.CurrentTick()) / reliefWatch
	direction := math.Atan2(float64(-d.Y), float64(-d.X))
	if armed {
		direction += math.Pi
		left = 1
	} else {
		burningRoof(dst, fort.Add(image.Pt(-20, 0)), t)
	}
	distance := (1 + float64(length-1)*left) * tile
	for i := range 2 {
		side := float64(2*i-1) * 14
		boat := fort.Add(image.Pt(int(distance*float64(d.X)-side*float64(d.Y)), int(distance*float64(d.Y)+side*float64(d.X))))
		if boat.In(image.Rect(-31, -31, 32, 32).Add(gs.world.LastShipCenter(gs.player))) || boat.In(image.Rect(-31, -31, 32, 32).Add(gs.world.LastShipCenter(gs.navy))) {
			continue
		}
		if !l.Landings.Attack && i < stopped {
			launchWreck(dst, boat)
			continue
		}
		rowLaunch(dst, boat, t+float64(i), direction, gs.navy.flag)
		if armed && guns > 0 && i == 0 && !gs.settings.ReducedMotion {
			mortar(dst, fort, boat, t, 3.2)
		}
	}
}

// A port's ultimatum is public, even when a headland hides its guard.
// Preview the next stretch without advancing the helm or moving the brig.
func (gs *GameState) approachingFort(p *town.Town) bool {
	if !gs.termsAt(p) || gs.navy.Line.Inbound || gs.navy.Line.DrewOff {
		return false
	}
	at, helm := gs.player.GetPos(), gs.helm
	d := tilesApart(at, p.GetPos())
	if d > sailRange || d <= lineRadius {
		return false
	}
	c := gs.course
	for i := range sailRange {
		switch {
		case c.Active && len(c.Route) > 0:
			if i >= len(c.Route) {
				return false
			}
			at = c.Route[i]
		case c.Active && gs.company.helmsman() != nil:
			for len(c.Points) > 0 && at == c.Points[0] {
				c.LegStart, c.Points = at, c.Points[1:]
			}
			if len(c.Points) == 0 {
				return false
			}
			at = waypointStep(c.LegStart, at, c.Points[0])
		default:
			at = common.AddDirection(at, helm.step(gs.bearing()))
		}
		if !common.Inbounds(at) {
			return false
		}
		ahead := tilesApart(at, p.GetPos())
		if !gs.world.IsPassableByBoat(at) {
			// Keep the orders steady while steering around a harbour island.
			return gs.manual() && ahead <= stationLimit && ahead < d
		}
		if ahead <= lineRadius {
			return true
		}
	}
	return false
}

func (gs *GameState) approachBrief(p *town.Town) helmBrief {
	l := gs.navy.Line
	title := p.GetName() + " · " + tileBearing(gs.player.GetPos(), p.GetPos())
	need := gs.navy.Line.fortNeed() - p.Market().Stock(l.Good)
	aboard := gs.hold.Cargo.Amount(l.Good)
	if need <= 0 {
		body := "The fort has enough supplies for the count on " + gs.nextCount() + "."
		if aboard > 0 {
			body += " The patrol can still seize our " + l.Good.String() + " beyond the buoys."
		}
		return helmBrief{title, body, anchorIcon, menuGold}
	}
	body := fmt.Sprintf("The %s demand surrender. We have %s to land %s. ", gs.navy.flag, gs.daysLeft(l.Deadline), storesOf(l.Good, need))
	guard := gs.navyRange()
	if guard > sailRange {
		body += "Their brig is out of sight. "
	}
	switch {
	case gs.portClosed(p):
		body += "The port bars us. Steer clear of the buoys."
	case aboard == 0:
		body += "We carry none. We can sail through and ask about terms at the Port Office."
	case guard <= flagRange:
		if aboard < need {
			body += fmt.Sprintf("We only have %d. ", aboard)
		}
		body += "Keep clear of the red square. The brig can seize our " + l.Good.String() + "."
	case aboard < need:
		body += fmt.Sprintf("We only have %d. Beyond the buoys the brig can seize our %s. We can turn away or seek terms ashore.", aboard, l.Good)
	case tilesApart(gs.player.GetPos(), p.GetPos()) <= stationLimit:
		body += "We have enough. Beyond the red buoys the brig can seize our " + l.Good.String() + "."
	default:
		body += "We have enough aboard, Captain. We can run the blockade or turn away."
	}
	return helmBrief{title, body, anchorIcon, colorWarn}
}
