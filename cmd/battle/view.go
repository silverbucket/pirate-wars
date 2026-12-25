package battle

// ShipView is what a captain can see of a ship.
type ShipView struct {
	ID       string
	Hull     Hull
	Position Vec
	Heading  float64
	Ordered  float64 // where the helm is bound, known only for your own ship
	Speed    float64
	Trim     Trim
	H, S     float64
}

// View is one captain's sight of the fight. The screen and the enemy captain
// both work from a View, so neither can see what the other can't.
type View struct {
	Step     int
	Wind     Wind
	You, Foe ShipView
	Range    float64
	Gauge    int     // 1 when you are to windward, -1 when they are
	Clear    float64 // how much of the escape is done, 0 to 1
}

func (s *ship) view() ShipView {
	return ShipView{ID: s.id, Hull: s.hull, Position: s.pos, Heading: s.heading, Ordered: s.ordered, Speed: s.speed, Trim: s.trim, H: s.h, S: s.s}
}

// View is a read-only picture of the fight from one side.
func (f *Fight) View(side Side) View {
	v := View{Step: f.step, Wind: f.setup.Wind, You: f.ships[side].view(), Foe: f.ships[side.other()].view()}
	v.Foe.Ordered = v.Foe.Heading
	v.Range = v.You.Position.Distance(v.Foe.Position)
	v.Gauge = f.gauge
	if side == B {
		v.Gauge = -f.gauge
	}
	v.Clear = float64(f.apart) / escapeSteps
	return v
}

// Seconds is how long the fight has run.
func (v View) Seconds() float64 { return float64(v.Step) * StepSeconds }

// EscapeRange is how far apart two ships must be to lose touch.
const EscapeRange = escapeRange

// Track is where a ship will be at each of the next steps if she steers for
// a heading under the given sail.
func (s ShipView) Track(w Wind, heading float64, trim Trim, steps int) []Vec {
	hull := s.sailing()
	hull.ordered, hull.trim = snap(Compass(heading)), trim
	track := make([]Vec, steps)
	for i := range track {
		hull.sail(w)
		hull.pos = hull.pos.Add(Forward(hull.heading).Scale(hull.speed * StepSeconds))
		track[i] = hull.pos
	}
	return track
}

func (s ShipView) sailing() ship {
	return ship{hull: s.Hull, pos: s.Position, heading: s.Heading, ordered: s.Ordered, speed: s.Speed, trim: s.Trim, h: s.H, s: s.S}
}
