package main

import (
	"bytes"
	"math"
	"os"
	"os/exec"
	"testing"
)

// The plan caps every clip at -6 dBFS. A loop must also join up: the step from
// its last sample to its first can be no rougher than the music around it.
func TestTracksLoopAndStayInRange(t *testing.T) {
	if _, err := exec.LookPath("fluidsynth"); err != nil {
		t.Skip("needs fluidsynth")
	}
	if _, err := os.Stat(soundfont); err != nil {
		t.Skip("needs the SoundFont that make music fetches")
	}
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

func TestChordSpelling(t *testing.T) {
	low, voices := chord("Bm")
	if low != 35 || len(voices) != 5 || voices[0] != 50 || voices[1] != 54 || voices[2] != 59 {
		t.Errorf("Bm = %g %v", low, voices)
	}
	if got := tune(4, "C4.1 A4.1 Bb4.1 F#5.1"); got[0].pitch != 60 || got[1].pitch != 69 || got[2].pitch != 70 || got[3].pitch != 78 {
		t.Errorf("tune = %v", got)
	}
}

func TestMidi(t *testing.T) {
	for n, want := range map[int][]byte{0: {0}, 127: {0x7F}, 128: {0x81, 0}, 16384: {0x81, 0x80, 0}} {
		if got := ticks(n); !bytes.Equal(got, want) {
			t.Errorf("ticks(%d) = %x, want %x", n, got, want)
		}
	}
	// A key struck again before it is let go must be let go first, once.
	file := midi([]event{{0, 1, 60, 0.4, 0, fiddle}, {0.5, 1, 60, 0.4, 0, fiddle}}, 0)
	if on, off := bytes.Count(file, []byte{0x90, 60}), bytes.Count(file, []byte{0x80, 60}); on != 2 || off != 2 {
		t.Errorf("%d notes struck and %d let go, want 2 and 2", on, off)
	}
}
