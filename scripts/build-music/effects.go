package main

import (
	"math"
	"math/rand"
)

// An effect is drawn on a song whose step is one second. Loops go on for ever
// under the music. Everything else is a single event in several takes, so the
// game never has to play the same one twice running.
type effect struct {
	name    string
	takes   int // zero for a loop
	seconds float64
	level   float64 // peak, or loudness for a loop
	press   float64 // squeezes the peaks so the rest carries over music, zero for none
	room    float64
	draw    func(s *song, take int)
}

var effects = []effect{
	{"bell", 1, 2.2, .39, 0, .08, shipBell},
	{"sea", 0, 52, 0.035, 0, 0, sea},
	{"harbour", 0, harbourSeconds, 0.03, 0, 0.08, harbour},
	{"cannon-round", 3, 4.2, 0.48, 0, 0.10, roundShot},
	{"cannon-chain", 3, 3.4, 0.44, 0, 0.08, chainShot},
	{"cannon-grape", 3, 2.8, 0.46, 0, 0.06, grapeShot},
	{"gull", 5, 3.6, 0.40, 1.5, 0.30, gull},
	{"swell", 5, 7.5, 0.28, 0, 0, swell},
	{"crash", 6, 6.5, 0.40, 1.5, 0.08, rocks},
	{"creak", 4, 3.2, 0.48, 5, 0.12, creak},
	{"blow", 4, 0.7, 0.48, 1.5, 0.04, scuffle(260, 0.14)},
	{"swing", 4, 0.6, 0.30, 0, 0, scuffle(900, 0.09)},
	{"fall", 3, 0.9, 0.48, 1.5, 0.05, scuffle(120, 0.4, 400, 0.25)},
	{"grab", 3, 0.8, 0.48, 1.5, 0.05, scuffle(300, 0.3)},
	{"break", 3, 0.9, 0.48, 1.5, 0.06, scuffle(300, 0.35, -2100, 0.12)},
	{"blade", 4, 0.7, 0.42, 0, 0.06, scuffle(-2700, 0.17)},
	{"parry", 3, 0.9, 0.46, 0, 0.10, scuffle(-4200, 0.4, -2600, 0.3)},
	{"chest", 2, 0.9, 0.46, 0, 0.06, scuffle(-500, 0.4)},
	{"join", 2, 0.9, 0.42, 0, 0.06, scuffle(-700, 0.35)},
}

func (e effect) render(take int) (l, r []float64) {
	s := newSong(e.seconds, 1)
	s.rng = rand.New(rand.NewSource(int64(100 + take)))
	e.draw(s, take)
	if e.takes == 0 {
		l, r = s.master(e.room)
		for i := range l {
			l[i] *= e.level / loudness
			r[i] *= e.level / loudness
		}
		return l, r
	}
	wetL := reverb(s.l, [4]int{1836, 1743, 2235, 2450})
	wetR := reverb(s.r, [4]int{1860, 1764, 2267, 2470})
	top := 0.0
	for i := range s.l {
		s.l[i] += e.room * wetL[i]
		s.r[i] += e.room * wetR[i]
		top = max(top, math.Abs(s.l[i]), math.Abs(s.r[i]))
	}
	last := float64(len(s.l) - 1)
	for i := range s.l {
		if e.press > 0 {
			s.l[i] = top * math.Tanh(e.press*s.l[i]/top) / math.Tanh(e.press)
			s.r[i] = top * math.Tanh(e.press*s.r[i]/top) / math.Tanh(e.press)
		}
		fade := e.level / top * math.Min(1, float64(i)/48) * math.Min(1, (last-float64(i))/(0.4*rate))
		s.l[i] *= fade
		s.r[i] *= fade
	}
	return s.l, s.r
}

func (s *song) between(lo, hi float64) float64 { return lo + (hi-lo)*s.rng.Float64() }

// wash is noise between two cutoffs, shaped by a function of its own progress
// from 0 to 1 that gives the loudness and how far the top opens.
func (s *song) wash(seconds, low, high float64, shape func(p float64) (loud, open float64)) []float64 {
	out := make([]float64, int(seconds*rate))
	var a, b, floor float64
	bottom := 1 - math.Exp(-2*math.Pi*low/rate)
	for i := range out {
		loud, open := shape(float64(i) / float64(len(out)))
		k := 1 - math.Exp(-2*math.Pi*(low+(high-low)*open)/rate)
		a += k * (s.rng.Float64()*2 - 1 - a)
		b += k * (a - b)
		floor += bottom * (b - floor)
		out[i] = loud * (b - floor)
	}
	return out
}

// bed covers the whole loop in overlapping washes, so it never starts or ends.
func (s *song) bed(seconds, low, high, gain float64) {
	const grain = 4.0
	for at := 0.0; at < seconds; at += grain / 2 {
		for _, pan := range []float64{-0.8, 0.8} {
			s.add(at, s.wash(grain, low, high, func(p float64) (float64, float64) {
				return math.Sin(math.Pi * p), 1
			}), gain, pan)
		}
	}
}

// wave swells, breaks and drains away.
func (s *song) wave(seconds, high float64) []float64 {
	crest := s.between(0.3, 0.45)
	return s.wash(seconds, 90, high, func(p float64) (float64, float64) {
		if p < crest {
			q := p / crest
			return q * q, 0.15 + 0.5*q*q
		}
		q := (p - crest) / (1 - crest)
		return (1 - q) * (1 - q), 0.65 + 0.35*q
	})
}

func sea(s *song, _ int) {
	s.bed(52, 60, 400, 0.35)
	s.bed(52, 500, 2200, 0.05)                      // water along the hull
	for at := 0.0; at < 51; at += s.between(3, 6) { // small ones, further off
		s.add(at, s.wave(s.between(4, 7), s.between(600, 1200)), s.between(0.3, 0.7), s.between(-0.7, 0.7))
	}
}

// swell is one wave passing under the hull and breaking into foam.
func swell(s *song, _ int) {
	length := s.between(5, 7)
	s.add(0, s.wave(length, s.between(900, 2200)), 1, s.between(-0.6, 0.6))
	s.add(length*0.3, s.wash(length*0.6, 1500, 6000, func(p float64) (float64, float64) {
		return math.Sin(math.Pi*math.Sqrt(p)) * (1 - p), 1
	}), 0.25, s.between(-0.6, 0.6))
}

const harbourSeconds = 60

// harbour is small water lapping at the shore. The waves on the rocks outside
// come one at a time.
func harbour(s *song, _ int) {
	s.bed(harbourSeconds, 60, 400, 0.12)
	for at := 0.0; at < harbourSeconds-0.5; at += s.between(0.9, 3) {
		pan := s.between(-0.8, 0.8)
		s.add(at, s.wave(s.between(0.6, 1.6), s.between(500, 1300)), s.between(0.15, 0.4), pan)
		if s.rng.Float64() < 0.4 {
			s.add(at+0.2, s.plop(s.between(240, 520)), s.between(0.02, 0.05), pan)
		}
	}
}

func rocks(s *song, take int) { s.crash(0, 0.6+0.08*float64(take), s.between(-0.6, 0.6)) }

// crash is one wave on the rocks: it gathers, hits, throws up spray and runs
// back down between the stones.
func (s *song) crash(at, size, pan float64) {
	gather := s.between(1.4, 2.2)
	s.add(at, s.wash(gather+0.2, 50, 700, func(p float64) (float64, float64) {
		return p * p * math.Min(1, (1-p)/0.08), 0.2 + 0.8*p*p
	}), 1.3*size, pan)
	hit := at + gather
	s.add(hit, s.hit(85, 38, 0.6, 0.3), 0.2*size, pan) // the weight of it
	strikes := 2 + s.rng.Intn(3)
	for i := range strikes { // it meets the rocks a piece at a time
		s.add(hit, s.wash(s.between(1.3, 2), 150, 5500, func(p float64) (float64, float64) {
			return math.Min(1, p/0.06) * math.Pow(1-p, 3), 1 - 0.75*p
		}), size*s.between(0.7, 1.1)/math.Sqrt(float64(i+1)), pan+s.between(-0.3, 0.3))
		hit += s.between(0.06, 0.28)
	}
	s.add(hit, s.wash(2.4*size+0.6, 2200, 10000, func(p float64) (float64, float64) {
		return math.Min(1, p/0.12) * math.Pow(1-p, 2.2), 1 - 0.5*p
	}), 0.55*size, pan) // spray hangs and falls
	for range int(60 * size) {
		drop := 0.15 + 1.6*math.Sqrt(s.rng.Float64())
		s.add(hit+drop, s.rattle(s.between(0.004, 0.015)), 0.12*size*(2-drop), pan+s.between(-0.4, 0.4))
	}
	for t := 0.8; t < 0.8+2.2*size; t += s.between(0.03, 0.12) { // and drains away
		s.add(hit+t, s.plop(s.between(350, 1100)), size*s.between(0.01, 0.06)*(3.2-t), pan+s.between(-0.3, 0.3))
	}
	s.add(hit+0.5, s.wash(3, 300, 2200, func(p float64) (float64, float64) {
		return math.Sin(math.Pi*math.Sqrt(p)) * (1 - p), 1 - 0.6*p
	}), 0.6*size, pan)
}

// plop is a bubble closing: a short tone that rises as it dies.
func (s *song) plop(f float64) []float64 {
	out := make([]float64, rate/8)
	phase := 0.0
	for i := range out {
		t := float64(i) / rate
		phase += 2 * math.Pi * f * (1 + 4*t) / rate
		out[i] = math.Sin(phase) * math.Min(1, t/0.004) * math.Exp(-t*38)
	}
	return out
}

// gun is one piece firing. Weight stretches and deepens the boom, and crack is
// the sharp edge at the front.
func (s *song) gun(weight, crack float64) []float64 {
	out := make([]float64, int(2.4*weight*rate))
	var phase, low, edge float64
	for i := range out {
		t := float64(i) / rate
		noise := s.rng.Float64()*2 - 1
		low += (0.012 + 0.45*math.Exp(-t*10/weight)) * (noise - low)
		edge += 0.5 * (noise - edge)
		phase += 2 * math.Pi * (30/weight + 75*math.Exp(-t*13)) / rate
		boom := 2.4*low*math.Exp(-t*2.6/weight) + math.Sin(phase)*math.Exp(-t*4.5/weight)
		out[i] = math.Min(1, t/0.001) * (math.Tanh(2.4*boom) + crack*(noise-edge)*math.Exp(-t*55))
		out[i] *= math.Min(1, float64(len(out)-i)/(0.3*rate))
	}
	return out
}

// broadside lets three guns go in a ragged ripple.
func (s *song) broadside(weight, crack, ragged float64) {
	at := 0.0
	for i := range 3 {
		s.add(at, s.gun(weight*s.between(0.92, 1.08), crack), s.between(0.75, 1), 0.35*float64(i-1))
		at += s.between(0.4, 1) * ragged
	}
}

// roundShot is the heavy one: a long boom that rolls back off the water.
func roundShot(s *song, _ int) {
	s.broadside(1.15, 0.5, 0.17)
	s.add(s.between(0.55, 0.75), s.wash(2.4, 40, 500, func(p float64) (float64, float64) {
		return math.Sin(math.Pi*math.Sqrt(p)) * (1 - p), 1 - p
	}), 1.5, s.between(-0.5, 0.5))
}

// chainShot throws two balls on a chain. They whirl away, and the chain rings.
func chainShot(s *song, _ int) {
	s.broadside(0.8, 0.5, 0.12)
	for i := range 2 {
		spin, phase := s.between(10, 13), 0.0
		pan := []float64{-0.6, 0.6}[i]
		whirl := s.wash(1.9, 500, 2600, func(p float64) (float64, float64) {
			phase += 2 * math.Pi * spin * (1 - 0.4*p) / rate
			beat := math.Pow(0.5+0.5*math.Sin(phase), 3)
			return beat * math.Min(1, p/0.08) * math.Pow(1-p, 1.4), 1 - 0.8*p
		})
		s.add(0.10+0.07*float64(i), whirl, 2.2, pan)
	}
	for at := 0.06; at < 0.75; at += s.between(0.03, 0.10) {
		s.add(at, s.ring(s.between(1500, 2300), 0.12, []float64{1, 1.52, 2.31, 3.17}), 0.16*(1-at), s.between(-0.6, 0.6))
	}
}

// grapeShot is a sharp crack and a spray of small balls hissing into water.
func grapeShot(s *song, _ int) {
	s.broadside(0.55, 1.3, 0.09)
	s.add(0.03, s.wash(0.9, 1800, 9000, func(p float64) (float64, float64) {
		return math.Min(1, p/0.05) * math.Pow(1-p, 2.5), 1 - 0.6*p
	}), 0.9, 0)
	for range 70 {
		at := 0.10 + 0.95*math.Pow(s.rng.Float64(), 1.7)
		s.add(at, s.rattle(s.between(0.008, 0.03)), s.between(0.25, 0.8)*(1.3-at), s.between(-0.9, 0.9))
	}
}

// ring strikes something hard. The overtones are not in tune with each other,
// which is what makes it glass or iron and not a note.
func (s *song) ring(f, seconds float64, overtones []float64) []float64 {
	out := make([]float64, int(seconds*4*rate))
	for n, o := range overtones {
		w, ph := 2*math.Pi*f*o*s.between(0.985, 1.015)/rate, s.between(0, 6.28)
		if f*o > 14000 {
			continue
		}
		fall := (1 + 0.8*float64(n)) / seconds
		for i := range out {
			t := float64(i) / rate
			out[i] += math.Sin(w*float64(i)+ph) * math.Exp(-t*fall*1.7) / float64(n+1)
		}
	}
	for i := range out {
		t := float64(i) / rate
		out[i] = out[i]*math.Min(1, t/0.0008) + 0.5*(s.rng.Float64()*2-1)*math.Exp(-t*900)
		out[i] *= math.Min(1, float64(len(out)-i)/500)
	}
	return out
}

// cry is one gull call. The pitch jumps up and slides down, and a fast
// flutter in the throat keeps it from sounding like a whistle.
func (s *song) cry(seconds, pitch float64) []float64 {
	out := make([]float64, int(seconds*rate))
	phase, rough := 0.0, s.between(45, 65)
	for i := range out {
		t := float64(i) / rate
		p := t / seconds
		bend := 0.62 + 0.38*math.Min(1, p/0.18) - 0.36*math.Pow(math.Max(0, p-0.3)/0.7, 1.3)
		phase += 2 * math.Pi * pitch * bend * (1 + 0.012*math.Sin(2*math.Pi*23*t)) / rate
		x := 0.0
		for h := 1.0; h <= 7; h++ {
			f := pitch * bend * h
			x += math.Sin(h*phase) * (0.25 + bump(f, 2600, 0.6)) / math.Sqrt(h)
		}
		throat := 0.72 + 0.28*math.Sin(2*math.Pi*rough*t)
		env := math.Min(1, p/0.10) * math.Pow(math.Min(1, (1-p)/0.45), 1.3)
		out[i] = env * throat * (x + 0.25*(s.rng.Float64()*2-1))
	}
	return out
}

func gull(s *song, take int) {
	pitch, pan := s.between(980, 1250), s.between(-0.8, 0.8)
	call := func(at, seconds, up, gain float64) {
		s.add(at, s.cry(seconds, pitch*up*s.between(0.97, 1.03)), gain, pan)
	}
	switch take {
	case 0:
		call(0, 0.62, 1, 1)
	case 1:
		call(0, 0.55, 1, 0.9)
		call(0.78, 0.7, 1.06, 1)
	case 2: // the long call: two slow cries, then a run that tumbles down
		call(0, 0.6, 0.95, 0.8)
		at := 0.75
		for i := range 5 {
			call(at, 0.26, 1.12-0.04*float64(i), 1-0.13*float64(i))
			at += s.between(0.26, 0.33)
		}
	case 3:
		for i := range 3 {
			call(float64(i)*0.31, 0.22, 0.9, 0.8)
		}
	default: // one bird answers another further off
		call(0, 0.5, 1, 1)
		pitch, pan = pitch*0.86, -pan
		call(0.95, 0.6, 1, 0.4)
	}
}

// creak is timber sticking and slipping: slow, uneven ticks. Keep them well
// under twenty a second. Any faster and they join into a voice, and the ship
// grunts like a pig.
func creak(s *song, take int) {
	pan := s.between(-0.6, 0.6)
	s.add(0, s.strain(s.between(1.1, 1.7)), 1, pan)
	if take%2 == 1 { // she rolls back
		s.add(s.between(1.8, 2.1), s.strain(s.between(0.6, 0.9)), 0.7, pan)
	}
}

func (s *song) strain(seconds float64) []float64 {
	out := make([]float64, int((seconds+0.2)*rate))
	// One plank rings at many unrelated pitches at once, none of them long.
	var modes [9]float64
	for k := range modes {
		modes[k] = 380 * math.Pow(9, (float64(k)+s.rng.Float64())/float64(len(modes)))
	}
	for next := 0.0; next < seconds; {
		p := next / seconds
		strength := (0.3 + 0.7*math.Sin(math.Pi*p)) * s.between(0.35, 1)
		at := int(next * rate)
		for _, f := range modes {
			w, loud := 2*math.Pi*f/rate, strength*s.between(0.2, 1)
			fall := s.between(0.006, 0.016) * rate
			for i := 0; i < rate/14 && at+i < len(out); i++ {
				out[at+i] += loud * math.Sin(w*float64(i)) * math.Exp(-float64(i)/fall)
			}
		}
		for i := 0; i < rate/250 && at+i < len(out); i++ { // the slip itself
			out[at+i] += 2 * strength * (s.rng.Float64()*2 - 1) * math.Exp(-float64(i)/(0.001*rate))
		}
		next += s.between(0.5, 1.6) / (7 + 9*math.Sin(math.Pi*p))
	}
	return out
}

// scuffle is one sound of a fight on deck: bursts of noise that die away, given
// as pairs of pitch and length. A dull thud lets through everything below its
// pitch. A negative pitch rings instead, like steel.
func scuffle(bursts ...float64) func(*song, int) {
	return func(s *song, _ int) {
		for i := 0; i < len(bursts); i += 2 {
			pitch, seconds := bursts[i]*s.between(0.9, 1.1), bursts[i+1]*s.between(0.9, 1.15)
			var burst []float64
			if fades := func(p float64) (float64, float64) { return math.Pow(1-p, 3), 1 }; pitch > 0 {
				burst = s.wash(seconds, 30, pitch, fades)
			} else {
				burst = s.wash(seconds, 30, 16000, fades)
				resonate(burst, -pitch, 7)
			}
			top := 0.0
			for _, v := range burst {
				top = math.Max(top, math.Abs(v))
			}
			s.add(0, burst, 1/top/(1+0.6*float64(i/2)), s.between(-0.15, 0.15))
		}
	}
}

// resonate keeps a narrow band round one pitch, so that noise rings there.
func resonate(x []float64, pitch, q float64) {
	w := 2 * math.Pi * pitch / rate
	a := math.Sin(w) / (2 * q)
	var x1, x2, y1, y2 float64
	for i, in := range x {
		out := (a*(in-x2) + 2*math.Cos(w)*y1 - (1-a)*y2) / (1 + a)
		x1, x2, y1, y2 = in, x1, out, y1
		x[i] = out
	}
}

// Two quick strikes of the same bronze bell, with the higher partials
// fading before the body of the ring.
func shipBell(s *song, _ int) {
	hit := make([]float64, rate*17/10)
	for i := range hit {
		t := float64(i) / rate
		for j, hz := range []float64{536, 1077, 1372, 2163, 3017, 4470} {
			hit[i] += math.Sin(2*math.Pi*hz*t) * math.Exp(-(3+float64(j))*t) / (1 + .3*float64(j))
		}
	}
	s.add(0, hit, 1, 0)
	s.add(.32, hit, .85, 0)
}
