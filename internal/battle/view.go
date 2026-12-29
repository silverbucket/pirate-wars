package battle

import "math"

// ShipView is what a captain can see of a ship.
type ShipView struct {
	ID        string
	Hull      Hull
	Position  Vec
	Heading   float64
	Ordered   float64 // where the helm is bound, known only for your own ship
	Speed     float64
	Trim      Trim
	H, S, G   float64
	C, R      float64
	Hands     int        // aboard
	Crew      int        // fit to work
	Load      [2]float64 // port, starboard: 1 is ready
	Shot      [2]Shot    // known only for your own ship
	Next      [2]Shot
	Duty      Duty
	At        [stationCount]int // hands at each Station, a guess for the other ship
	Walking   [stationCount]int // hands on their way there
	Walk      float64           // seconds until they arrive
	Kits      int               // repairs left, known only for your own ship
	Ammo      Magazine          // remaining rounds, known only for your own ship
	Mended    float64           // how much of a repair is done, 0 to 1
	Boarding  bool              // a party is gathering at the rail, plain to see
	Led       bool              // someone is fit to lead it
	Alongside float64           // how much of the wait to hook on is done, 0 to 1
	Rebuff    float64           // seconds before the hooks can be thrown again
	Turning   float64           // degrees in the last second
	Stuck     float64           // seconds she must still sit aground
	Ashore    bool              // touching land
	ground    bottom
	drill     float64
	arms      float64

	Sitting bool
	Outcome Outcome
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
	ClearIn  float64 // seconds until it is, if it has begun
	Sea      Sea
	Hidden   float64 // seconds since land hid her. Foe is as you last saw her.
	Shots    []ShotView
	NoRake   bool
	Grapple  GrappleView
}

func (s *ship) view() ShipView {
	return ShipView{ID: s.id, Hull: s.hull, Position: s.pos, Heading: s.heading, Ordered: s.ordered, Speed: s.speed, Trim: s.trim, H: s.h, S: s.s, G: s.g, C: s.crew(), R: s.r, Hands: s.hands, Crew: s.ready, Load: [2]float64{s.work[Port] / s.hull.needs(s.shot[Port]), s.work[Starboard] / s.hull.needs(s.shot[Starboard])}, Shot: s.shot, Next: s.next, Duty: s.duty, At: s.at, Walking: s.walking, Walk: float64(s.walk) * StepSeconds, Kits: s.kits, Mended: s.mended / mendSeconds, Boarding: s.duty == BoardHer, Led: s.leader != "", Alongside: min(1, float64(s.held)/boardHold), Rebuff: float64(s.rebuff) * StepSeconds, Turning: s.turning(), Sitting: s.sitting(), Stuck: float64(s.ground.stuck) * StepSeconds, Ashore: s.ground.shore > 0, ground: s.ground, drill: s.drill, arms: s.arms, Outcome: s.outcome}
}

// View is a read-only picture of the fight from one side.
func (f *Fight) View(side Side) View {
	v := View{Step: f.step, Wind: f.setup.Wind, You: f.ships[side].view(), Foe: f.ships[side.other()].view(), Sea: f.setup.Sea, Hidden: float64(f.hidden) * StepSeconds}
	v.You.Ammo = f.ammo(side)
	if v.You.Ammo.Empty() {
		v.You.Load = [2]float64{}
	}
	if f.hidden > 0 {
		v.Foe = f.seen[side.other()]
		v.Foe.Outcome = f.ships[side.other()].outcome
	}
	v.Foe.Ordered = v.Foe.Heading
	// Her loading can only be judged by the clock since her last broadside.
	for b, at := range f.ships[side.other()].fired {
		v.Foe.Load[b] = 1
		if at > 0 {
			v.Foe.Load[b] = min(1, float64(f.step-at)*StepSeconds/v.Foe.Hull.needs(Round))
		}
	}
	v.Foe.Shot, v.Foe.Next = [2]Shot{Round, Round}, [2]Shot{Round, Round}
	if g := f.grapple; g.on {
		by, at := f.ships[g.by].view(), f.ships[g.by.other()].view()
		v.Grapple = GrappleView{On: true, Mine: g.by == side, Next: float64(exchangeSteps-g.steps%exchangeSteps) * StepSeconds, Fought: g.fought, Attack: by.Attack(), Defence: at.Defence(), ExchangesLeft: exchanges - g.fought}
		v.Grapple.CanTake = v.Grapple.Attack >= overwhelm*v.Grapple.Defence || g.ahead == 1 && v.Grapple.Attack > v.Grapple.Defence
	}
	// You can count heads on her deck, and see a party gather at the rail.
	// What the rest are doing is a guess.
	v.Foe.Duty = SailFirst
	if v.Foe.Boarding {
		v.Foe.Duty = BoardHer
	}
	v.Foe.At = v.Foe.Hull.Stations(v.Foe.Duty, v.Foe.Crew)
	v.Foe.Walking, v.Foe.Walk, v.Foe.Kits, v.Foe.Mended = [stationCount]int{}, 0, 0, 0
	v.Range = v.You.Position.Distance(v.Foe.Position)
	v.Gauge = f.gauge
	if side == B {
		v.Gauge = -f.gauge
	}
	v.NoRake = f.setup.NoRake
	v.Clear = max(float64(f.apart)/escapeSteps, float64(f.lost)/lostSteps)
	if f.apart > 0 {
		v.ClearIn = float64(escapeSteps-f.apart) * StepSeconds
	}
	if left := float64(lostSteps-f.lost) * StepSeconds; f.lost > 0 && (f.apart == 0 || left < v.ClearIn) {
		v.ClearIn = left
	}
	for _, sh := range f.shots {
		v.Shots = append(v.Shots, ShotView{Mine: sh.by == side, Battery: sh.battery, Shot: sh.shot, Origin: sh.origin, Mark: sh.mark, Fired: sh.fired, Lands: sh.lands, Pieces: sh.pieces})
	}
	return v
}

// CanPressSail reports whether calling the gun crews would put more hands
// on a working rig than an ordinary sailing watch.
func (s ShipView) CanPressSail() bool {
	return s.S > 0 && s.Crew > s.Hull.Stations(SailFirst, s.Crew)[Sails]
}

// BoardHands leaves enough hands at the sails to bring the party alongside.
func (h Hull) BoardHands() int { return h.spec().minimum + leastBoarders }

// BoardBar is what stops your party from crossing to her now.
func (v View) BoardBar() Bar {
	if v.Grapple.On {
		return Grappling
	}
	if v.Hidden > 0 && v.You.Boarding {
		return TooFar
	}
	return boards(v.You, v.Foe)
}

// Party is the strength you would board with once everyone is at the rail.
func (v View) Party() float64 {
	you := v.You
	you.At = you.Hull.Stations(BoardHer, you.Crew)
	return you.Attack()
}

// Behind reports that you are where a shot would run up her stern.
func (v View) Behind() bool {
	return v.Hidden == 0 && raked(v.Foe.Position, v.Foe.Heading, v.You.Position, v.Range) == SternRake
}

// Seconds is how long the fight has run.
func (v View) Seconds() float64 { return float64(v.Step) * StepSeconds }

// EscapeRange is how far apart two ships must be to lose touch.
const EscapeRange = escapeRange

// GunRange and RakeRange are the reach of round shot, and how close it must
// be fired to run the length of a ship.
const (
	GunRange  = roundRange
	RakeRange = rakeRange
	// Most captains hold fire beyond FightingRange unless both rigs are down.
	FightingRange = 3.5
	Splash        = splash // how near the mark a ship must be to be hit
	ArcWidth      = 25.    // degrees either side of the beam
	BoardRange    = boardRange
	BoardWidth    = boardBeam
	BoardSeconds  = boardHold * StepSeconds
	RakeWidth     = 18. // degrees either side of the keel
)

// Track is where a ship will be at each of the next steps in open water if she
// steers for a heading under the given sail.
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
	return ship{hull: s.Hull, pos: s.Position, heading: s.Heading, ordered: s.Ordered, speed: s.Speed, trim: s.Trim, h: s.H, s: s.S, g: s.G, hands: s.Hands, ready: s.Crew, at: s.At, ground: s.ground, drill: s.drill, arms: s.arms}
}

// WorkingGuns counts intact pieces per side, even while the crew are away.
func (s ShipView) WorkingGuns() int { return s.Hull.pieces(s.G) }

// Pieces is how many guns can fire from one side with this crew and stock.
func (s ShipView) Pieces() int {
	if s.At[Guns] == 0 || s.Duty == PressSail {
		return 0
	}
	if s.Ammo.Limited {
		return min(s.WorkingGuns(), s.Ammo.Rounds)
	}
	return s.WorkingGuns()
}

// LoadSeconds is how long one side takes to load with the hands she has.
func (s ShipView) LoadSeconds(k Shot) float64 {
	hull := s.sailing()
	if hull.gunning() == 0 {
		return math.Inf(1)
	}
	return s.Hull.needs(k) / hull.gunning()
}
