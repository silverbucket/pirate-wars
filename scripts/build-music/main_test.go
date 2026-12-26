package main

import (
	"math"
	"testing"
)

// The plan caps every clip at -6 dBFS. A loop must also join up: the step from
// its last sample to its first can be no rougher than the music around it.
func TestTracksLoopAndStayInRange(t *testing.T) {
	limit := math.Pow(10, -6.0/20)
	for _, tr := range tracks {
		t.Run(tr.name, func(t *testing.T) {
			t.Parallel()
			l, r := tr.render()
			top, sum := 0.0, 0.0
			for i := range l {
				top = math.Max(top, math.Max(math.Abs(l[i]), math.Abs(r[i])))
				sum += l[i]*l[i] + r[i]*r[i]
			}
			db := 10 * math.Log10(sum/float64(2*len(l)))
			t.Logf("%.1fs, peak %.1f dB, loudness %.1f dB", float64(len(l))/rate, 20*math.Log10(top), db)
			if !(top <= limit) { // also catches NaN
				t.Errorf("peak %.3f is over %.3f", top, limit)
			}
			if db < -26 || db > -18 {
				t.Errorf("loudness %.1f dB is far from the other tracks", db)
			}
			for _, x := range [][]float64{l, r} {
				rough := 0.0
				for i := range 4800 {
					rough = max(rough, math.Abs(x[i+1]-x[i]), math.Abs(x[len(x)-1-i]-x[len(x)-2-i]))
				}
				if seam := math.Abs(x[0] - x[len(x)-1]); seam > rough {
					t.Errorf("the loop jumps by %.4f where it joins, the music by %.4f", seam, rough)
				}
			}
		})
	}
}

func TestInstrumentsAreInTune(t *testing.T) {
	for name, p := range map[string]player{
		"guitar": guitar, "harpsichord": harpsichord, "concertina": concertina,
		"fiddle": fiddle, "cello": cello, "whistle": whistle,
	} {
		for _, pitch := range []float64{50, 62, 74} {
			x := p(newSong(2, 1), pitch, 1)[4000:]
			match := func(lag int) (sum float64) {
				for i := range 24000 {
					sum += x[i] * x[i+lag]
				}
				return sum
			}
			want := rate / hz(pitch)
			best, at := 0.0, 0
			for lag := int(want * 0.94); lag <= int(want*1.06)+1; lag++ {
				if m := match(lag); m > best {
					best, at = m, lag
				}
			}
			a, b, c := match(at-1), match(at), match(at+1)
			got := float64(at) + 0.5*(a-c)/(a-2*b+c)
			if cents := 1200 * math.Log2(want/got); math.Abs(cents) > 8 {
				t.Errorf("%s at %g is %.1f cents out", name, pitch, cents)
			}
		}
	}
}

func TestChordSpelling(t *testing.T) {
	low, voices := chord("Bm")
	if low != 35 || len(voices) != 5 || voices[0] != 50 || voices[1] != 54 || voices[2] != 59 {
		t.Errorf("Bm = %g %v", low, voices)
	}
	if got := tune(4, "C4.1 A4.1 Bb4.1 F#5.1"); got[0].pitch != 60 || got[1].pitch != 69 || got[2].pitch != 70 || got[3].pitch != 78 {
		t.Errorf("tune = %v", got)
	}
}
