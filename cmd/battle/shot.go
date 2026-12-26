package battle

import "math"

// Shot is what a side is loaded with.
type Shot int

const (
	Same  Shot = iota // in Orders: no change
	Round             // holes the hull, and the only shot that rakes
	Chain             // tears sails
	Grape             // clears the deck
)

type shotSpec struct {
	reach float64
	load  float64 // against the time round takes
	harm  Harm    // one hit on an unraked sloop
}

var shotSpecs = [...]shotSpec{
	Same:  {},
	Round: {6, 1, Harm{Hull: 5, Sails: .5, Guns: 2, Crew: 1}},
	Chain: {4, 7. / 6, Harm{Sails: 9}},
	Grape: {2, 5. / 6, Harm{Crew: 4}},
}

// Reach is how far the shot carries, in lengths.
func (s Shot) Reach() float64 { return shotSpecs[s].reach }

func (s Shot) known() bool { return s >= Round && s <= Grape }

// chance is how likely one gun is to hit at a distance.
func (s Shot) chance(distance float64) float64 {
	switch s {
	case Chain:
		return .72 - .16*max(0, min(distance, 4)-2)
	case Grape:
		return .85
	}
	return hitChance(distance)
}

// Harm is damage to each part of a ship, in points out of a hundred.
type Harm struct{ Hull, Sails, Guns, Crew float64 }

func (h Harm) add(o Harm) Harm {
	return Harm{h.Hull + o.Hull, h.Sails + o.Sails, h.Guns + o.Guns, h.Crew + o.Crew}
}

func (h Harm) snapped() Harm { return Harm{snap(h.Hull), snap(h.Sails), snap(h.Guns), snap(h.Crew)} }

// nerve is the resolve that damage costs a crew, before any sudden shock.
func (h Harm) nerve() float64 {
	return float64(hullResolve*h.Hull) + float64(.25*h.Guns) + float64(.5*h.Crew)
}

// harm is what some hits do to a hull.
func (s Shot) harm(hits float64, to Hull, r Rake, sitting bool) Harm {
	k := hits * r.factor() / hulls[to].toughness
	if sitting {
		k *= 1.25
	}
	h := shotSpecs[s].harm
	return Harm{h.Hull * k, h.Sails * k, h.Guns * k, h.Crew * k}.snapped()
}

// needs is the seconds of work it takes to load a side.
func (h Hull) needs(s Shot) float64 { return snap(hulls[h].load * shotSpecs[s].load) }

// gunners is how many hands work the guns. The sails are manned first, but two
// always stay at the guns, so a mauled ship fights slowly and never falls dumb.
func (s *ship) gunners() int {
	h := hulls[s.hull]
	return min(h.guns, max(s.ready-h.minimum, min(2, s.ready/2)))
}

// sailing and gunning are how well each is manned, up to 1.
func (s *ship) sailing() float64 {
	return min(1, float64(s.ready-s.gunners())/float64(hulls[s.hull].minimum))
}

func (s *ship) gunning() float64 { return float64(s.gunners()) / float64(hulls[s.hull].guns) }

// crew is the ready share of the ship's company, counting part wounds.
func (s *ship) crew() float64 { return max(0, 100*float64(s.ready)/float64(s.hands)-s.hurt) }

// pieces is how many guns still fire from one side.
func (h Hull) pieces(guns float64) int {
	return int(math.Ceil(float64(hulls[h].guns)*guns/200 - 1e-9))
}

// wound takes crew points off a ship, a hand for each full share.
func (f *Fight) wound(side Side, points float64) {
	s := &f.ships[side]
	s.hurt = snap(s.hurt + points)
	for s.ready > 0 && s.hurt*float64(s.hands) >= 99.9 { // a whole hand, but for rounding
		s.hurt = snap(s.hurt - 100/float64(s.hands))
		s.ready--
	}
	// An officer stands among the hands and shares their risk.
	s.toll = snap(s.toll + points)
	for ; s.toll >= 10; s.toll -= 10 {
		for _, id := range s.officers {
			if f.chances.Float64() < .03 {
				s.wounds = append(s.wounds, id)
				f.moment(Moment{Kind: OfficerHit, Actor: side, At: s.pos, Person: id})
			}
		}
	}
}
