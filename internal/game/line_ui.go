package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/common"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/town"
	"pirate-wars/internal/window"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (gs *GameState) lineWarning(p *town.Town) string {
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
	if r := gs.lineRunner(); r != nil && gs.rangeTo(r) <= loadRange && gs.openWater(gs.player.GetPos(), r.GetPos()) {
		at := gs.world.LastShipCenter(r)
		label := fmt.Sprintf("%s · %d %s", firstName(r.GetName()), r.TraderAmount(), r.TraderGood())
		f := gfx.FaceSmall()
		w := gfx.TextWidthFace(label, f)/2 + 9
		if !at.In(overlayRegion().Inset(-20)) {
			return
		}
		vector.StrokeCircle(dst, float32(at.X), float32(at.Y), 28, 1.7, colorBrassBright, true)
		at.X = max(w+5, min(at.X, overlayRegion().Dx()-w-5))
		at.Y = max(36, min(at.Y, overlayRegion().Dy()-62))
		box := image.Rect(at.X-w, at.Y+32, at.X+w, at.Y+56)
		fillRoundedRect(dst, box, 5, colorNoticeBg)
		drawTextCentered(dst, label, at.X, box.Min.Y+3, f, colorBrassBright)
	}
}

func (gs *GameState) lineHint() string {
	p := gs.linePort()
	if p == nil || tilesApart(gs.player.GetPos(), p.GetPos()) > stationLimit {
		return ""
	}
	l := gs.navy.Line
	runner := gs.lineRunner()
	switch {
	case l.Inspection > 0:
		return fmt.Sprintf("The %s demand your %s. Sail clear or furl (3) to yield.", gs.navy.flag, l.Good)
	case p.Alongside(gs.player.GetPos()):
		if l.Carried >= reliefLot-l.Sold && !l.Rewarded && !gs.portClosed(p) {
			return fmt.Sprintf("You got through. Dock and sell %d %s for relief.", reliefLot-l.Sold, l.Good)
		}
		return ""
	case l.Cleared:
		return "Your Harbour Protector papers cleared this passage."
	case !gs.onStation(p):
		return fmt.Sprintf("The channel into %s is open. The brig is off station.", p.GetName())
	case runner != nil && l.Inbound:
		return fmt.Sprintf("The brig is following you. Lead it past the buoys so %s can pass.", firstName(runner.GetName()))
	case runner != nil && gs.hold.Cargo.Amount(l.Good) > 0 && gs.rangeTo(runner) <= loadRange && gs.openWater(gs.player.GetPos(), runner.GetPos()):
		return fmt.Sprintf("%s needs a gap. Cross the line with your %s to draw the brig away.", firstName(runner.GetName()), l.Good)
	case gs.hold.Cargo.Amount(l.Good) > 0:
		return fmt.Sprintf("The %s are stopping %s at %s. Keep clear of the brig.", gs.navy.flag, l.Good, p.GetName())
	default:
		return fmt.Sprintf("The %s are stopping %s at %s. Your cargo can pass.", gs.navy.flag, l.Good, p.GetName())
	}
}
