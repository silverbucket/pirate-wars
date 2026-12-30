package game

import (
	"math"

	"pirate-wars/internal/common"
	"pirate-wars/internal/sailing"
	"pirate-wars/internal/world"

	"github.com/hajimehoshi/ebiten/v2"
)

// Keep saved bearings in 11.25° marks. Eighths are exact in binary,
// so holding the helm can visit all 256 bearings without rounding drift.
const (
	markAngle = math.Pi / 16
	fineTurn  = .25
	heldTurn  = .125
)

type manualHelm struct {
	Fine           float64
	Rudder         float64 // net helm change since the last sailing tick, in 11.25° marks
	ErrorX, ErrorY float64
}

func (gs *GameState) manual() bool { return !gs.course.Active && gs.pursuit.Mode == 0 }

func (gs *GameState) bearing() float64 {
	marks := float64(gs.player.GetFacing()) * 4
	if gs.manual() {
		marks += gs.helm.Fine
	}
	return math.Mod(marks+32, 32) * markAngle
}

func (gs *GameState) turnMarks(marks float64) {
	if !gs.manual() {
		gs.helm = manualHelm{}
	}
	gs.takeHelm()
	gs.slowDown()
	if gs.player.GetSail() != sailing.SailFurled {
		gs.helm.Rudder = max(-16, min(16, gs.helm.Rudder+marks))
	}
	oldX, oldY := courseVector(gs.bearing())
	fine := gs.helm.Fine + marks
	octants := math.Floor((fine + 2) / 4)
	gs.helm.Fine = fine - 4*octants
	gs.player.SetHeading(common.RotateFacing(gs.player.GetFacing(), int(octants)))
	// The scalar accumulator is measured along the current heading.
	// Keep the distance already sailed fixed in world coordinates.
	x, y := courseVector(gs.bearing())
	progress := gs.player.Navigation().Progress
	gs.helm.ErrorX += progress * (oldX - x)
	gs.helm.ErrorY += progress * (oldY - y)
}

// Interpolate the sailing polar between adjacent compass points. Carry
// headway through a wind shift or a tack, but obey a stop immediately.
func (gs *GameState) sailingSpeed() float64 {
	cfg := gs.playerSailing()
	heading, sail := gs.player.GetFacing(), gs.player.GetSail()
	speed := cfg.EffectiveSpeed(heading, sail, gs.wind)
	if sail == sailing.SailFurled {
		return speed
	}
	if fine := gs.helm.Fine; gs.manual() && fine != 0 {
		step := 1
		if fine < 0 {
			step = -1
		}
		other := cfg.EffectiveSpeed(common.RotateFacing(heading, step), sail, gs.wind)
		speed += (other - speed) * math.Abs(fine) / 4
	}
	if previous := gs.player.GetLastSpeed(); previous > 0 && (gs.manual() || gs.shiftTick > 0 && gs.clock.CurrentTick()-gs.shiftTick < 8) {
		speed = previous + .28*(speed-previous)
		// The rudder costs headway, especially when turning up into
		// the wind. A quick correction back cancels the rudder load.
		if gs.manual() && gs.helm.Rudder != 0 {
			load := min(1, math.Abs(gs.helm.Rudder)/8)
			headwind := max(0, -math.Cos(gs.bearing()-float64(gs.wind.Facing)*math.Pi/4))
			speed *= 1 - load*(.12+.14*headwind)
		}
	}
	return speed
}

func courseVector(angle float64) (float64, float64) {
	x, y := math.Sincos(angle)
	scale := max(math.Abs(x), math.Abs(y))
	return x / scale, -y / scale
}

// Round the end of each travelled interval, preserving both components
// of the remainder through turns. Doubling back can end in the same tile.
func (h *manualHelm) step(angle float64) common.Coordinates {
	x, y := courseVector(angle)
	h.ErrorX += x
	h.ErrorY += y
	dx := max(-1., min(1., math.Round(h.ErrorX)))
	dy := max(-1., min(1., math.Round(h.ErrorY)))
	h.ErrorX -= dx
	h.ErrorY -= dy
	return common.Coordinates{X: int(dx), Y: int(dy)}
}

// Input durations are fixed updates, independent of voyage time. Release
// leaves no pending turn. Holding both directions centres the rudder.
func (gs *GameState) holdHelm(left, right int) {
	if left > 0 && right > 0 {
		return
	}
	duration := max(left, right)
	// After the initial tap, steer every update at about 84° per second.
	if duration <= 8 || gs.paused && !gs.lineSteering() {
		return
	}
	if left > 0 {
		gs.turnMarks(-heldTurn)
	} else {
		gs.turnMarks(heldTurn)
	}
}

// A brief shift cue uses voyage time so pause and menus freeze it too.
func (gs *GameState) shiftAge() float64 {
	if gs.shiftTick == 0 {
		return math.Inf(1)
	}
	return float64(gs.clock.CurrentTick()-gs.shiftTick)*gs.sailingCfg.TickDuration().Seconds() + float64(gs.tickProgress)/(1000*float64(ebiten.TPS()))
}

func (gs *GameState) windAngle() float64 {
	angle := float64(gs.wind.Facing) * math.Pi / 4
	if gs.settings.ReducedMotion {
		return angle
	}
	u := min(1, gs.shiftAge()/1.2)
	return angle + math.Remainder(float64(gs.oldWind)*math.Pi/4-angle, 2*math.Pi)*(1-u*u*(3-2*u))
}

func (gs *GameState) obstruction() string {
	h := gs.helm
	next := common.AddDirection(gs.player.GetPos(), h.step(gs.bearing()))
	if !common.Inbounds(next) || !gs.world.IsPassableByBoat(next) {
		return "Land ahead · Turn with A/D"
	}
	ships := gs.npcs.GetList()
	for i := range ships {
		if ships[i].GetPos() == next {
			return gs.hailHint(ships[i].GetID(), "Ship ahead · H to hail")
		}
	}
	return ""
}

func (gs *GameState) helmMotion() *world.HelmMotion {
	n := gs.player.Navigation()
	fraction := float64(gs.tickProgress) / float64(max(1, gs.sailingCfg.TickMS)*ebiten.TPS())
	// Interpolate the interval just sailed. Projecting another tick
	// ahead makes the hull chase the outside of every bend.
	h := &world.HelmMotion{ID: n.ID, Bearing: gs.bearing(), Progress: n.Progress - (1-fraction)*n.Speed}
	if gs.manual() {
		h.ErrorX, h.ErrorY = gs.helm.ErrorX, gs.helm.ErrorY
		h.Blocked = n.Sail != sailing.SailFurled && gs.obstruction() != ""
	}
	return h
}
