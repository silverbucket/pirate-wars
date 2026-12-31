package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/npc"
	"pirate-wars/internal/town"
	"pirate-wars/internal/window"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (gs *GameState) lineWarning(p *town.Town) string {
	if gs.termsAt(p) {
		return gs.countTerms(p)
	}
	if !gs.onStation(p) {
		return fmt.Sprintf("The %s brig is off station. The channel is open.", gs.navy.flag)
	}
	return fmt.Sprintf("The %s are stopping %s. Bring %d through for relief.", gs.navy.flag, gs.navy.Line.Good, reliefLot)
}

// Trace the outside edges of the actual four-tile watch, skipping land.
// A hollow buoy marks a gap and a filled buoy marks a guarded approach.
func (gs *GameState) drawLine(dst *ebiten.Image) {
	p := gs.linePort()
	if p == nil || tilesApart(gs.player.GetPos(), p.GetPos()) > sailRange {
		return
	}
	guarded := gs.onStation(p)
	ink := colorGood
	if guarded {
		ink = colorDanger
	}
	cx, cy := gs.world.LastCamera()
	cell := float32(window.CellSize)
	if guarded && gs.showLineShips() && gs.navyRange() <= flagRange && !gs.navy.Line.Cleared && (gs.visibleRunner() == nil || gs.navy.Line.Inspection > 0) && gs.lineReport != lineArrival && gs.lineReport != runnerLanded {
		at := gs.navy.GetPos()
		x, y := (at.X-1)*window.CellSize-int(cx), (at.Y-1)*window.CellSize-int(cy)
		box := image.Rect(x, y, x+3*window.CellSize, y+3*window.CellSize)
		fillRect(dst, box, nrgba(210, 30, 30, 62))
		strokeRect(dst, box, colorDanger)
	}
	for _, d := range []common.Coordinates{{X: -1}, {X: 1}, {Y: -1}, {Y: 1}} {
		for i := -lineRadius; i <= lineRadius; i++ {
			q := p.GetPos()
			q.X += d.X*lineRadius + d.Y*i
			q.Y += d.Y*lineRadius + d.X*i
			if !gs.world.InOcean(q) {
				continue
			}
			x := (float32(q.X)+.5+float32(d.X)*.5)*cell - float32(cx)
			y := (float32(q.Y)+.5+float32(d.Y)*.5)*cell - float32(cy)
			u, v := float32(d.Y)*cell/2, float32(d.X)*cell/2
			drawDashedLine(dst, x-u, y-v, x+u, y+v, 9, 6, 4, colorNoticeBg)
			drawDashedLine(dst, x-u, y-v, x+u, y+v, 9, 6, 2, ink)
			vector.DrawFilledCircle(dst, x, y, 5, colorNoticeBg, true)
			vector.StrokeCircle(dst, x, y, 4, 1.5, ink, true)
			if guarded {
				vector.DrawFilledCircle(dst, x, y, 2, ink, true)
			}
		}
	}
}

func (gs *GameState) lineReceipt() string {
	if gs.navy != nil && gs.dockTown != nil && gs.navy.Line.Port == gs.dockTown.GetID() {
		if missed := gs.missedRelief(); missed != "" {
			return missed
		}
	}
	p := gs.linePort()
	if p == nil || p != gs.dockTown {
		return ""
	}
	l := gs.navy.Line
	if gs.termsAt(p) && l.fortNeed() != reliefLot {
		return "" // The battle changed the shortfall. Keep the captain’s actual target in view.
	}
	if l.Rewarded {
		if gs.termsAt(p) && p.Market().Stock(l.Good) < reliefLot {
			return "" // Show the current shortage instead of the earlier award.
		}
		f := gs.diplomacy.front(p.GetFlag())
		if f.Exhibit.Port == l.Port && !f.Exhibit.Seized && f.Exhibit.Tick/economy.TicksPerMonth == l.Month {
			return fmt.Sprintf("All three %ss reached the harbour. The %s will defend us from pirates when the truce begins on %s.", tradeUnit(l.Good), p.GetFlag(), monthStart(f.Next).DayMonth())
		}
		return fmt.Sprintf("You relieved %s. Your %s standing is now %+d.", p.GetName(), p.GetFlag(), gs.standing(p.GetFlag()).Score)
	}
	if l.Sold >= reliefLot {
		return "Leave your shipment here for the count on " + gs.nextCount() + " to earn relief credit."
	}
	if l.Carried > 0 && l.Sold+l.Carried > 0 {
		if l.Deadline > 0 {
			return fmt.Sprintf("Sell %d more from our crossing to earn relief credit.", reliefLot-l.Sold)
		}
		return fmt.Sprintf("We still need to sell %s from our crossing before %s to help the harbour.", storesOf(l.Good, reliefLot-l.Sold), monthStart(l.Month+1).DayMonth())
	}
	return ""
}

// A gold trail belongs to the merchant. The captain's own forecast is
// blue. Draw to the projected berth only while the runner is under way.
func (gs *GameState) drawRunnerRoute(dst *ebiten.Image, r *npc.Npc, taken []image.Rectangle) []image.Rectangle {
	p := gs.towns.GetByID(gs.navy.Line.Port)
	if p.Alongside(r.GetPos()) || r.GetID() == gs.pursuit.ID {
		return taken
	}
	var route []common.Coordinates
	preview := gs.onStation(p) && gs.navy.Line.Inbound
	if gs.onStation(p) && !preview {
		if gs.navyRange() > flagRange {
			return taken
		}
		route = gs.runnerFlank(p, r)
	} else {
		at := r.GetPos()
		occupied := gs.buildOccupancy()
		delete(occupied, common.CoordToKey(at))
		// Even a conditional route needs a free berth. Keep the brig's
		// current tile reserved until it actually moves.
		for range lineRadius + 2 {
			next, ok := gs.npcs.PortStep(at, p, occupied, gs.world.IsPassableByBoat)
			if !ok {
				break
			}
			route = append(route, next)
			at = next
			if p.Alongside(at) {
				break
			}
		}
	}
	if len(route) == 0 {
		return taken
	}
	cx, cy := gs.world.LastCamera()
	last := gs.world.LastShipCenter(r)
	for _, q := range route {
		here := image.Pt(int((float64(q.X)+.5)*float64(window.CellSize)-cx), int((float64(q.Y)+.5)*float64(window.CellSize)-cy))
		taken = append(taken, image.Rect(-14, -14, 14, 14).Add(here))
		x, y := float32(here.X), float32(here.Y)
		if preview {
			drawDashedLine(dst, float32(last.X), float32(last.Y), x, y, 3, 9, 3.5, menuInk)
			drawDashedLine(dst, float32(last.X), float32(last.Y), x, y, 3, 9, 2, menuGold)
			vector.StrokeCircle(dst, x, y, 5, 1.5, menuGold, true)
		} else {
			drawDashedLine(dst, float32(last.X), float32(last.Y), x, y, 5, 7, 5, menuInk)
			drawDashedLine(dst, float32(last.X), float32(last.Y), x, y, 5, 7, 2.5, menuGold)
			vector.DrawFilledCircle(dst, x, y, 5, menuInk, true)
			vector.DrawFilledCircle(dst, x, y, 3, menuGold, true)
		}
		if p.Alongside(q) {
			vector.StrokeCircle(dst, x, y, 12, 5, menuInk, true)
			vector.StrokeCircle(dst, x, y, 12, 2.5, menuGold, true)
		}
		last = here
	}
	return taken
}
