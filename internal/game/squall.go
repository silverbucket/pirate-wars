package game

import (
	"fmt"
	"image"

	"pirate-wars/internal/common"
	"pirate-wars/internal/economy"
	"pirate-wars/internal/gfx"
	"pirate-wars/internal/sailing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Each squall crosses the chart from west to east over four months, or five on
// the wide sea to keep the same pace.
// The track depends only on the seed and clock, preserving wind and trade.
const (
	squallRadius      = 32
	squallDamageTicks = 10
)

func (gs *GameState) squallCenter() common.Coordinates {
	side := gs.world.Sea().Side
	period := 4 * economy.TicksPerMonth
	if side > common.SmallSea.Side {
		period = 5 * economy.TicksPerMonth
	}
	tick := gs.clock.CurrentTick()
	const margin = squallRadius + 16
	return common.Coordinates{
		X: (tick%period)*(side+2*margin)/period - margin,
		Y: margin + int((gs.seed*137+uint64(tick/period)*283)%uint64(side-2*margin)),
	}
}

func (gs *GameState) inSquall(pos common.Coordinates, extra int) bool {
	c := gs.squallCenter()
	dx, dy := pos.X-c.X, pos.Y-c.Y
	r := squallRadius + extra
	return dx*dx+dy*dy <= r*r
}

const lookoutRange = 12
const escortRange = 4

func (gs *GameState) escortInRange() bool {
	f := &gs.fleet
	return f.Mission == escortMission && f.following() && closeTo(f.Position, gs.player.GetPos(), escortRange)
}

func (gs *GameState) squallWarningRange() int {
	if gs.escortInRange() {
		return 2 * lookoutRange
	}
	return lookoutRange
}

// A storm can overtake a stationary ship. Reefing or furling is safe.
func (gs *GameState) squallTick(warned bool) {
	pos := gs.player.GetPos()
	if !gs.inSquall(pos, gs.squallWarningRange()) {
		return
	}
	if !warned {
		warning := "Squall approaching · Half sail (2) protects the hull"
		if gs.escortInRange() {
			warning = "Escort signals a squall · Half sail (2) protects the hull"
		}
		gs.interrupt(Stop{Reason: stopDanger, Text: warning})
	}
	if !gs.inSquall(pos, 0) || gs.player.GetSail() != sailing.SailFull || gs.flagship.H <= 0 || gs.inScene() {
		return
	}
	if gs.clock.CurrentTick()%squallDamageTicks != 0 {
		return
	}
	loss := 3
	source := "Squall"
	if gs.escortInRange() {
		loss = 1
		source = "Squall · Escort helped"
	}
	gs.flagship.H = max(0, gs.flagship.H-loss)
	gs.foundered = gs.flagship.H <= 0
	msg := fmt.Sprintf("%s · Hull %d%% · Reduce to half sail (2)", source, gs.flagship.H)
	gs.record(logEntry{Event: logEvent(msg)})
	gs.interrupt(Stop{Reason: stopDanger, Text: msg})
}

func (gs *GameState) drawSquall(dst *ebiten.Image, bounds image.Rectangle) {
	at := gs.chartPoint(bounds, gs.squallCenter())
	r := float32(squallRadius*bounds.Dx()) / float32(gs.world.Sea().Side)
	x, y := float32(at.X), float32(at.Y)
	if at.X+int(r) < bounds.Min.X || at.X-int(r) >= bounds.Max.X {
		return
	}
	clip := dst.SubImage(bounds).(*ebiten.Image)
	vector.DrawFilledCircle(clip, x, y, r, nrgba(77, 59, 103, 170), true)
	vector.StrokeCircle(clip, x, y, r, 1.5, colorWarn, true)
	vector.StrokeLine(clip, x+r, y, x+r+14, y, 1.5, colorWarn, true)
	drawTriangle(clip, x+r+18, y, x+r+11, y-4, x+r+11, y+4, colorWarn)
	drawTriangle(clip, x+2, y-10, x-6, y+1, x+1, y+1, colorBrassBright)
	drawTriangle(clip, x-2, y+10, x+6, y-1, x-1, y-1, colorBrassBright)
	if at.X > bounds.Min.X+36 && at.X < bounds.Max.X-36 {
		drawTextCentered(clip, "Squall", at.X, at.Y+int(r)+3, gfx.FaceSmall(), colorWarn)
	}
}

// Rain is cosmetic. Use the display cadence so travel speed never changes it.
func (gs *GameState) drawRain(dst *ebiten.Image) {
	if !gs.inSquall(gs.player.GetPos(), 0) {
		return
	}
	b := dst.Bounds()
	fillRect(dst, b, nrgba(12, 21, 48, 88))
	if gs.settings.ReducedMotion {
		return
	}
	var streaks vector.Path
	for i := range 220 {
		f := gs.rainFrame * (6 + i%4)
		x := float32(b.Min.X + (i*137+i*i*7+f/3)%b.Dx())
		y := float32(b.Min.Y + (i*97+i*i*11+f)%b.Dy())
		length := float32(9 + i%9)
		streaks.MoveTo(x, y)
		streaks.LineTo(x+length/3, y+length)
	}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(nrgba(193, 219, 249, 110))
	vector.StrokePath(dst, &streaks, &vector.StrokeOptions{Width: 1}, op)
}
