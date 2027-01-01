package sailing

import (
	"math/rand/v2"
	"pirate-wars/internal/common"
)

// Wind is map-wide wind state: direction the wind blows (downwind) and strength 0–3.
type Wind struct {
	rng      *rand.Rand
	Facing   common.Facing
	Strength int
	ticks    int
	cfg      Config
}

func NewWind(cfg Config) *Wind {
	return NewWindWithRNG(cfg, rand.New(rand.NewPCG(rand.Uint64(), 0)))
}
func NewWindWithRNG(cfg Config, rng *rand.Rand) *Wind {
	w := &Wind{cfg: cfg, rng: rng}
	w.randomize()
	return w
}

// NewFixedWind returns wind locked to a facing and strength (deterministic sims/tests).
func NewFixedWind(cfg Config, facing common.Facing, strength int) *Wind {
	return &Wind{cfg: cfg, Facing: facing, Strength: strength}
}

func (w *Wind) randomize() {
	w.Facing = common.Facing(w.rng.IntN(8))
	min := w.cfg.WindStrengthMin
	max := w.cfg.WindStrengthMax
	if max < min {
		max = min
	}
	if max == min {
		w.Strength = min
	} else {
		w.Strength = min + w.rng.IntN(max-min+1)
	}
}

// Tick advances wind drift; call once per sailing tick.
func (w *Wind) Tick() {
	if w.rng == nil {
		return
	}
	w.ticks++
	if w.ticks >= w.cfg.WindDriftTicks {
		w.ticks = 0
		w.drift()
	}
}

// Shifted is the wind after its next change, drawn from rng. The wind itself
// stays as it is.
func (w *Wind) Shifted(rng *rand.Rand) Wind {
	next := *w
	next.rng = rng
	next.drift()
	return next
}

func (w *Wind) drift() {
	// Slowly rotate facing by ±1 step around the compass.
	delta := 1
	if w.rng.IntN(2) == 0 {
		delta = -1
	}
	w.Facing = common.RotateFacing(w.Facing, delta)

	min := w.cfg.WindStrengthMin
	max := w.cfg.WindStrengthMax
	if max < min {
		max = min
	}
	if max > min {
		change := w.rng.IntN(3) - 1 // -1, 0, or +1
		w.Strength += change
		if w.Strength < min {
			w.Strength = min
		}
		if w.Strength > max {
			w.Strength = max
		}
	}
}

// StrengthFactor returns the configured movement multiplier for current wind strength.
func (w *Wind) StrengthFactor() float64 {
	return w.cfg.WindStrengthFactor(w.Strength)
}

// Label returns a short HUD/debug label for wind direction.
func (w *Wind) Label() string {
	return common.FacingLabel(w.Facing)
}

func (w *Wind) Restore(facing common.Facing, strength, elapsed int) bool {
	if facing < common.FacingN || facing > common.FacingNW || strength < w.cfg.WindStrengthMin || strength > max(w.cfg.WindStrengthMin, w.cfg.WindStrengthMax) || elapsed < 0 {
		return false
	}
	w.Facing, w.Strength = facing, strength
	w.ticks = elapsed % max(1, w.cfg.WindDriftTicks)
	return true
}
