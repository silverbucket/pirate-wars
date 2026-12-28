package beach

import "math"

// Pilot brings her in the way a careful captain would: round the rocks, and at
// half sail by the time she touches. Tests and scripted games use it. It sets
// the sails and returns the wheel.
func (l *Landing) Pilot() float64 {
	if l.State != Sailing {
		return 0
	}
	l.Sail = FullSail
	if l.Bow().Y < Shore(l.X)+215 {
		l.Sail = HalfSail
	}
	best, want := math.Inf(-1), 0.
	for i := -6; i <= 6; i++ {
		h, room := float64(i)*.17, 400.
		for d := 0.; d < 230; d += 10 {
			at := ahead(l.Bow(), h, d)
			at.X += l.Wind * d / max(20, l.Speed)
			if at.X < 175 || at.X > Width-175 {
				room = min(room, d)
			}
			for _, k := range l.Rocks {
				if Dist(at, k.Vec) < k.R+42 {
					room = min(room, d)
				}
			}
		}
		if score := room - 14*math.Abs(h) - 6*math.Abs(h-l.Heading); score > best {
			best, want = score, h
		}
	}
	return max(-1, min(1, (want-l.Heading)*6-l.Helm*.4))
}
