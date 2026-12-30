package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/common"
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
	if guarded && gs.showLineShips() && gs.navyRange() <= flagRange && !gs.navy.Line.Cleared && (gs.visibleRunner() == nil || gs.navy.Line.Inspection > 0) && gs.lineReport != lineArrival {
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
	p := gs.linePort()
	if p == nil || p != gs.dockTown {
		return ""
	}
	l := gs.navy.Line
	if l.Rewarded {
		if gs.termsAt(p) && p.Market().Stock(l.Good) < reliefLot {
			return "" // Show the current shortage instead of the earlier award.
		}
		return fmt.Sprintf("You relieved %s. Your %s standing is now %+d.", p.GetName(), p.GetFlag(), gs.standing(p.GetFlag()).Score)
	}
	if l.Sold >= reliefLot {
		return "Leave your shipment here for the count on " + gs.nextCount() + " to earn relief credit."
	}
	if l.Carried > 0 && l.Sold+l.Carried > 0 {
		return fmt.Sprintf("Sell %d more from our crossing to earn relief credit.", reliefLot-l.Sold)
	}
	return ""
}
