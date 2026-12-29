package battle

// Station is a place aboard where hands work.
type Station int

const (
	Sails Station = iota
	Guns
	Repairs
	Deck // hands to spare
	stationCount
)

// Duty is what the crew see to first. The captain sets it once and the hands
// find their own places, again after every loss.
type Duty int

const (
	Steady    Duty = iota // in Orders: no change
	SailFirst             // man the sails, then the guns
	GunsFirst             // man the guns, then the sails
	MendHull
	MendSails
	BoardHer  // hands from the guns to the rail, to cross when she's alongside
	PressSail // all hands on extra canvas, leaving both batteries idle
)

const (
	mendHands   = 4 // more only get in each other's way
	mendSeconds = 12
	hullMended  = 10 // points from one kit
	sailsMended = 15
	walkSteps   = 3 * stepsPerSecond
	mostKits    = 3
)

// Mends reports a duty that spends repair kits.
func (d Duty) Mends() bool { return d == MendHull || d == MendSails }

// Stations shares out the hands fit to work. A pair stays at both the sails
// and the guns while there are enough, so a mauled ship fights slowly and
// never falls dumb.
func (h Hull) Stations(d Duty, ready int) [stationCount]int {
	spec, pair := h.spec(), min(2, ready/2)
	var at [stationCount]int
	if d.Mends() {
		at[Repairs] = max(0, min(mendHands, ready-2*pair))
	}
	rest := ready - at[Repairs]
	switch d {
	case PressSail:
		at[Sails] = ready
		return at
	case BoardHer: // the sails must still bring them alongside
		at[Sails] = min(spec.minimum, rest)
		at[Deck] = rest - at[Sails]
		return at
	case GunsFirst:
		at[Guns] = min(spec.guns, rest-pair)
	default:
		at[Guns] = min(spec.guns, max(rest-spec.minimum, pair))
	}
	at[Sails] = min(spec.minimum, rest-at[Guns])
	at[Deck] = rest - at[Guns] - at[Sails]
	return at
}

// sailing and gunning are how well each is manned, up to 1.
func (s *ship) sailing() float64 {
	return min(1, float64(s.at[Sails])/float64(s.hull.spec().minimum))
}

func (s *ship) gunning() float64 {
	return min(1, float64(s.at[Guns])/float64(s.hull.spec().guns)) * orOne(s.drill)
}

// canMend reports that a duty would find something to do.
func (s *ship) canMend(d Duty) bool {
	return s.kits > 0 && (d == MendHull && s.h > 0 && s.h < 100 || d == MendSails && s.s < 100)
}

func (s *ship) assign(d Duty) {
	if d < SailFirst || d > PressSail || d.Mends() && !s.canMend(d) {
		return
	}
	if d != s.duty {
		s.mended = 0 // a repair left half done is work lost
	}
	if !d.Mends() {
		s.after = d
	}
	s.duty = d
}

// muster sends hands where the captain wants them. They leave at once and
// are no use to anyone until they arrive. One move finishes before the next.
func (s *ship) muster(locked bool) {
	if s.walk > 0 {
		if s.walk--; s.walk > 0 {
			return
		}
		for i := range s.at {
			s.at[i] += s.walking[i]
		}
		s.walking = [stationCount]int{}
	}
	if locked {
		return // nobody new leaves their post while the crews fight
	}
	for i, want := range s.hull.Stations(s.duty, s.ready) {
		if s.at[i] < want {
			s.walking[i], s.walk = want-s.at[i], walkSteps
		} else {
			s.at[i] = want
		}
	}
}

// lose takes a hand from the largest group, at work or on the move.
func (s *ship) lose() {
	s.ready--
	most := &s.at[0]
	for _, group := range []*[stationCount]int{&s.at, &s.walking} {
		for i := range group {
			if group[i] > *most {
				most = &group[i]
			}
		}
	}
	*most--
}

// mend works at the repairs, a kit for each full job.
func (f *Fight) mend(side Side) {
	s := &f.ships[side]
	if s.outcome != Afloat || !s.duty.Mends() {
		return
	}
	if s.canMend(s.duty) {
		s.mended = snap(s.mended + float64(StepSeconds*min(1, float64(s.at[Repairs])/mendHands)))
		if s.mended < mendSeconds {
			return
		}
		s.mended = 0
		s.kits--
		s.used++
		m := Moment{Kind: Mended, Actor: side, At: s.pos}
		if s.duty == MendHull {
			m.Harm.Hull = min(hullMended, 100-s.h)
		} else {
			m.Harm.Sails = min(sailsMended, 100-s.s)
		}
		s.h, s.s = snap(s.h+m.Harm.Hull), snap(s.s+m.Harm.Sails)
		f.moment(m)
	}
	if !s.canMend(s.duty) {
		s.duty = s.after // nothing left to do, so back to work
	}
}
