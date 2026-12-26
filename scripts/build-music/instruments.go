package main

import (
	"slices"
	"strings"
)

// Each strain has eight bars. A slash changes harmony on the second big beat.
type strain struct {
	chords string
	line   []note
}

type part struct {
	play                    player
	octave, gate, gain, pan float64
}

var (
	pick     = part{guitar, 0, 1, .78, -.28}
	box      = part{concertina, 0, .86, .31, .28}
	bow      = part{fiddle, 0, .91, .44, -.26}
	pipe     = part{whistle, 12, .92, .36, -.2}
	mando    = part{mandolin, 0, 1, .7, -.28}
	lowBow   = part{cello, -12, .95, .38, .12}
	keys     = part{harpsichord, 0, 1, .52, -.22}
	leftHand = part{harpsichord, -12, 1, .46, .22}
)

// The two players trade pairs of bars. Give both calls to the same
// player for a solo. The other hand and the rhythm section follow the chords.
type section struct {
	music        strain
	call, answer part
	rhythm       string
	level        float64
}

func arrange(width int, step float64, score ...section) *song {
	s := newSong(float64(len(score)*8*width), step)
	for k, sec := range score {
		names := strings.Fields(sec.music.chords)
		if len(names) != 8 {
			panic("expected eight bars: " + sec.music.chords)
		}
		notes := sec.music.line
		for i, name := range names {
			at := float64((k*8 + i) * width)
			lead := sec.call
			if i%4 >= 2 {
				lead = sec.answer
			}
			pos := 0.
			for pos < float64(width) {
				n := notes[0]
				notes = notes[1:]
				if n.pitch != 0 {
					accent := .90 + .09*s.rng.Float64()
					if pos == 0 {
						accent = 1.05
					}
					s.note(at+pos, n.pitch+lead.octave, n.steps*lead.gate, lead.play, lead.gain*accent*sec.level, lead.pan)
				}
				pos += n.steps
			}
			a, b, split := strings.Cut(name, "/")
			if !split {
				b = a
			}
			s.backing(at, i, a, b, sec.rhythm, sec.level)
		}
		if len(notes) > 0 {
			panic("too many notes: " + sec.music.chords)
		}
	}
	return s
}

func (s *song) backing(at float64, i int, a, b, style string, g float64) {
	root, v := chord(a)
	next, w := chord(b)
	if a == b {
		next += 7
	}
	switch style {
	case "alone":
		return
	case "drone":
		if i%4 != 3 {
			s.note(at, root, 7.7, cello, .15*g, -.32)
		}
		return
	case "shadow", "stairs", "mirror":
		s.note(at, root+12, 5, harpsichord, .36*g, .32)
		order := []int{0, 1, 2, 1, 0}
		if style == "mirror" {
			order = []int{3, 2, 1, 0, 1}
		}
		if style == "shadow" {
			order = []int{-1, 2, -1, 1, -1}
		}
		for j, n := range order {
			if n >= 0 {
				s.note(at+float64(j+1), v[min(n, len(v)-1)], 2, harpsichord, .18*g, .4)
			}
		}
		if style == "mirror" && i%4 != 3 {
			s.note(at, root, 5.6, cello, .18*g, 0)
		}
		return
	case "feet", "skip", "clap":
		for j, name := range []string{a, b} {
			t := at + float64(j*3)
			s.note(t, []float64{root, next}[j], 3, bass, (.76-.15*float64(j))*g, 0)
			if style != "skip" || j == 1 {
				s.strum(t+2, name, 1, .19*g, .48)
			}
			if style != "skip" && !(i == 3 && j == 1) {
				s.note(t, 38, 1, stomp, (.42-.12*float64(j))*g, -.1)
			}
			if style == "clap" && j == 1 && i != 6 {
				s.note(t+.04, 39, 1, kit, .28*g, .25)
			}
		}
		if i == 7 && style != "skip" {
			s.drums(at, 1, "....35", "....24")
		}
		return
	case "charge", "gallop", "march":
		if root < 36 {
			root += 12
		}
		if a == b {
			next = root
		}
		offsets := []int{0, 2, 3, 4, 6}
		if style == "charge" {
			offsets = []int{0, 1, 2, 3, 4, 5, 6, 7}
		}
		if style == "march" {
			offsets = []int{0, 3, 4, 7}
		}
		for _, j := range offsets {
			p := root
			if j >= 4 {
				p = next
			}
			if j == 2 || j == 6 {
				p += 12
			} else if j == 5 || j == 7 {
				p += 7
			}
			s.note(at+float64(j), p, .79, cello, .29*g, .16)
		}
		s.strum(at, a, 2, .23*g, .46)
		if style != "march" {
			s.strum(at+3, a, 2, .17*g, .46)
			s.strum(at+6, b, 2, .18*g, .46)
		}
	default:
		s.note(at, root, 8, bass, .8*g, 0)
		if style == "bare" {
			return
		}
		if style == "roll" || style == "swell" {
			for j, n := range []int{0, 1, 2, 2, 1, 0} {
				if j >= 3 {
					v = w
				}
				if style == "swell" && (j == 1 || j == 4) {
					continue
				}
				s.note(at+1+float64(j), v[n], 4, guitar, .235*g, .4)
			}
			if style == "swell" {
				s.note(at, root, 7.5, cello, .16*g, -.4)
			}
			return
		}
		s.note(at+4, next, 4, bass, .55*g, 0)
		s.strum(at+2, a, 3, .23*g, .48)
		s.strum(at+6, b, 3, .2*g, .48)
		if style == "lift" && i%2 == 0 {
			s.strum(at+5, b, 2, .145*g, .48)
		}
	}
	// Turn the beat round at the ends of phrases, leaving space for pickups.
	switch style {
	case "offbeat":
		return
	case "lift", "step":
		if i == 7 {
			s.drums(at, 1, "6..4..34", "..3...45")
		} else if i%3 == 1 {
			s.drums(at, 1, "5....3..", "..2...3.")
		} else {
			s.drums(at, 1, "6...4..2", "..2...3.")
		}
	case "march":
		s.drums(at, 1, "8..46..3", "..3...5.")
	case "charge", "gallop", "stomp":
		switch {
		case i == 7:
			s.drums(at, 1, "9..56778", "..4.5678")
		case i == 3:
			s.drums(at, 1, "8..5..54", "..3...45")
		case style == "charge":
			s.drums(at, 1, "9.457.54", "3.4.7.34")
		default:
			s.drums(at, 1, "8..46.4.", "..3.5..3")
		}
	default:
		panic("unknown backing: " + style)
	}
}

// Substitute four bars without changing the harmony or the shared tune.
func midpoint(line []note) int {
	var steps float64
	for _, n := range line {
		steps += n.steps
	}
	for i, n := range line {
		steps -= 2 * n.steps
		if steps == 0 {
			return i + 1
		}
	}
	panic("phrase crosses the middle bar line")
}

func opening(base strain, phrase []note) strain {
	base.line = slices.Concat(phrase, base.line[midpoint(base.line):])
	return base
}

func ending(base strain, phrase []note) strain {
	base.line = slices.Concat(base.line[:midpoint(base.line)], phrase)
	return base
}
