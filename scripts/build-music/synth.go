package main

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
)

const (
	rate = 48000
	// peak is just under -6 dBFS, the limit in docs/plan/02-battle-drama.md.
	peak = 0.48
	// loudness is the RMS every track is levelled to before the limiter.
	loudness = 0.1
)

// song is a stereo loop under construction. It is a circle: whatever rings on
// past the end is heard over the start, so the repeat has no seam. Times are
// in steps, the shortest note the track uses.
type song struct {
	l, r []float64
	step float64
	rng  *rand.Rand
	// score is what the sampled instruments play. See sampler.go.
	score []event
}

func newSong(steps, step float64) *song {
	n := int(math.Round(steps * step * rate))
	return &song{l: make([]float64, n), r: make([]float64, n), step: step, rng: rand.New(rand.NewSource(7))}
}

func (s *song) add(at float64, samples []float64, gain, pan float64) {
	from := int(at*s.step*rate) % len(s.l)
	left, right := gain*math.Cos((pan+1)*math.Pi/4), gain*math.Sin((pan+1)*math.Pi/4)
	for i, v := range samples {
		j := (from + i) % len(s.l)
		s.l[j] += v * left
		s.r[j] += v * right
	}
}

func (s *song) note(at, pitch, steps float64, p player, gain, pan float64) {
	loose := s.rng.Float64() * 0.008 // nobody plays exactly on the beat
	s.score = append(s.score, event{at*s.step + loose, steps * s.step, pitch, gain, pan, p})
}

type note struct{ pitch, steps float64 }

// tune reads notes such as "D5.2 -.1 F#4.3 |". The number after the dot is the
// length in steps and "-" rests. Every bar must hold exactly bar steps.
func tune(bar float64, text string) []note {
	var notes []note
	for i, b := range strings.Split(text, "|") {
		total := 0.0
		for _, word := range strings.Fields(b) {
			name, length, _ := strings.Cut(word, ".")
			steps, err := strconv.ParseFloat(length, 64)
			if err != nil {
				panic(fmt.Sprintf("bar %d: bad note %q", i+1, word))
			}
			pitch := 0.0
			if name != "-" {
				last := len(name) - 1
				pitch = float64(pitchClass(name[:last]) + 12*int(name[last]-'0') + 12)
			}
			notes = append(notes, note{pitch, steps})
			total += steps
		}
		if total != bar {
			panic(fmt.Sprintf("bar %d holds %g steps, want %g: %s", i+1, total, bar, b))
		}
	}
	return notes
}

func pitchClass(name string) int {
	pc := strings.IndexByte("C.D.EF.G.A.B", name[0])
	switch name[1:] {
	case "#":
		pc++
	case "b":
		pc--
	}
	return pc
}

// play performs a tune. Shift is in semitones and legato is the share of each
// note that sounds.
func (s *song) play(at float64, notes []note, shift, legato float64, p player, gain, pan float64) {
	for _, n := range notes {
		if n.pitch > 0 {
			s.note(at, n.pitch+shift, n.steps*legato, p, gain, pan)
		}
		at += n.steps
	}
}

// chord returns the bass note and a guitar voicing for a name such as "F#m".
func chord(name string) (bass float64, voices []float64) {
	root, minor := strings.CutSuffix(name, "m")
	pc := pitchClass(root)
	third := 4
	if minor {
		third = 3
	}
	for p := 50; p <= 66; p++ {
		if d := (p - pc) % 12; d == 0 || d == third || d == 7 {
			voices = append(voices, float64(p))
		}
	}
	bass = float64(36 + pc)
	if pc > 7 {
		bass -= 12
	}
	return bass, voices
}

func (s *song) strum(at float64, name string, steps, gain, pan float64) {
	_, voices := chord(name)
	for i, p := range voices {
		s.note(at+float64(i)*0.011/s.step, p, steps, guitar, gain, pan)
	}
}

// bump is a resonance: 1 at the centre, falling away over a width in octaves.
func bump(f, centre, width float64) float64 {
	d := math.Log2(f/centre) / width
	return math.Exp(-d * d)
}

// hit is a drum head: a falling tone under a burst of noise.
func (s *song) hit(from, to, seconds, noise float64) []float64 {
	out := make([]float64, int(seconds*rate))
	phase, low := 0.0, 0.0
	for i := range out {
		t := float64(i) / rate
		phase += 2 * math.Pi * (to + (from-to)*math.Exp(-t*22)) / rate
		low += 0.18 * (s.rng.Float64()*2 - 1 - low)
		fade := math.Min(1, (seconds-t)/0.02)
		out[i] = fade * (math.Sin(phase)*math.Exp(-t*5/seconds) + noise*low*math.Exp(-t*40))
	}
	return out
}

// rattle is a bright burst of noise: a rim, a snare or a clap by its length.
func (s *song) rattle(seconds float64) []float64 {
	out := make([]float64, int(seconds*rate))
	low := 0.0
	for i := range out {
		x := s.rng.Float64()*2 - 1
		low += 0.25 * (x - low)
		t := float64(i) / rate
		out[i] = 0.6 * (x - low) * math.Exp(-t*5/seconds)
	}
	return out
}

// drums reads one bar per string. Digits are loudness from 1 to 9.
func (s *song) drums(at float64, bars int, deep, rim string) {
	for b := range bars {
		for i := range deep {
			t := at + float64(b*len(deep)+i)
			if v := float64(deep[i] - '0'); deep[i] != '.' {
				s.note(t, 45, 2, drum, 0.07*v, -0.15)
			}
			if v := float64(rim[i] - '0'); rim[i] != '.' {
				s.note(t, 37+math.Floor(v/5), 1, kit, 0.035*v, 0.25)
			}
		}
	}
}

// reverb runs round the loop twice and keeps the second lap, which already
// holds the echo of the first.
func reverb(loop []float64, delays [4]int) []float64 {
	in := append(append([]float64{}, loop...), loop...)
	out := make([]float64, len(in))
	for _, n := range delays {
		line, low := make([]float64, n), 0.0
		for i, x := range in {
			y := line[i%n]
			low += 0.6 * (y - low)
			line[i%n] = x + 0.8*low
			out[i] += y * 0.25
		}
	}
	for _, n := range [2]int{605, 245} {
		line := make([]float64, n)
		for i, x := range out {
			y := line[i%n]
			v := x + 0.5*y
			line[i%n] = v
			out[i] = y - 0.5*v
		}
	}
	return out[len(loop):]
}

// master adds the room and levels the loop. The sampler brings its own room.
func (s *song) master(room float64) (l, r []float64) {
	if len(s.score) > 0 {
		s.perform(room)
		room = 0
	}
	wetL := reverb(s.l, [4]int{1836, 1743, 2235, 2450})
	wetR := reverb(s.r, [4]int{1860, 1764, 2267, 2470})
	sum := 0.0
	for i := range s.l {
		s.l[i] += room * wetL[i]
		s.r[i] += room * wetR[i]
		sum += s.l[i]*s.l[i] + s.r[i]*s.r[i]
	}
	gain := loudness / math.Sqrt(sum/float64(2*len(s.l)))
	for i := range s.l {
		s.l[i] = peak * math.Tanh(gain*s.l[i]/peak)
		s.r[i] = peak * math.Tanh(gain*s.r[i]/peak)
	}
	return s.l, s.r
}
