package main

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

// The tunes are played on recorded instruments. A song writes down its notes
// as a MIDI file and FluidSynth performs it with a SoundFont.

// player is one instrument of the SoundFont. Touch turns a part's gain into
// how hard the note is struck, which also changes its tone. Volume then sets
// the instrument beside the others.
type player struct {
	bank, program int
	touch, volume float64
}

const drumKit = 128 // the bank that means the MIDI drum channel

var (
	guitar      = player{0, 25, 0.8, 0.81}
	mandolin    = player{16, 25, 0.8, 0.42}
	bass        = player{0, 32, 0.7, 0.39}
	harpsichord = player{0, 6, 1, 0.68}
	concertina  = player{0, 23, 1.6, 1}
	fiddle      = player{0, 110, 1.2, 0.85}
	cello       = player{0, 42, 1.4, 0.37}
	whistle     = player{0, 78, 1.4, 0.2}
	drum        = player{0, 117, 1.2, 1}
	stomp       = player{8, 116, 1.5, 0.51}
	kit         = player{drumKit, 0, 2, 0.17}
)

// event is one note, in seconds. Pitch is a MIDI number, 60 is middle C.
type event struct {
	at, seconds, pitch, gain, pan float64
	player
}

// soundfont is where make music puts it. The tracks need it and the effects don't.
var soundfont = filepath.Join(os.Getenv("HOME"), ".cache/pirate-wars/MuseScore_General.sf2")

// perform plays the score into the loop. Whatever rings on past the end is
// heard over the start.
func (s *song) perform(room float64) {
	dir, err := os.MkdirTemp("", "build-music")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	tune, sound := filepath.Join(dir, "tune.mid"), filepath.Join(dir, "sound.raw")
	if err := os.WriteFile(tune, midi(s.score, room), 0o644); err != nil {
		log.Fatal(err)
	}
	play := exec.Command("fluidsynth", "-q", "-n", "-i", "-r", fmt.Sprint(rate), "-g", "0.4", "-R", "1", "-C", "0",
		"-o", "synth.dynamic-sample-loading=1", "-o", "synth.polyphony=256", "-o", "synth.reverb.room-size=0.65", "-o", "synth.reverb.damp=0.35",
		"-o", "synth.reverb.width=0.9", "-o", "synth.reverb.level=0.8",
		"-T", "raw", "-O", "float", "-F", sound, soundfont, tune)
	if out, err := play.CombinedOutput(); err != nil {
		log.Fatalf("fluidsynth: %v\n%s", err, out)
	}
	raw, err := os.ReadFile(sound)
	if err != nil {
		log.Fatal(err)
	}
	for i := range len(raw) / 8 {
		j := i % len(s.l)
		s.l[j] += float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[8*i:])))
		s.r[j] += float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[8*i+4:])))
	}
}

// midi writes a file with a tick of one millisecond. Each instrument gets a
// channel for every place it stands.
func midi(score []event, room float64) []byte {
	type seat struct {
		player
		pan float64
	}
	type message struct {
		tick, order int
		data        []byte
	}
	seats := map[seat]byte{}
	last := map[[2]byte]int{} // when each key of each channel was let go
	var all []message
	put := func(tick, order int, data ...byte) { all = append(all, message{tick, order, data}) }
	score = slices.Clone(score)
	slices.SortStableFunc(score, func(a, b event) int { return cmp.Compare(a.at, b.at) })
	end := 0
	for _, e := range score {
		where := seat{e.player, e.pan}
		if e.bank == drumKit {
			where.pan = 0
		}
		channel, seated := seats[where]
		if !seated {
			channel = byte(9)
			if e.bank != drumKit {
				channel = byte(len(seats))
				if channel >= 9 {
					channel++
				}
				if channel > 15 {
					log.Fatal("a song has room for fifteen instruments and places")
				}
			}
			seats[where] = channel
			bank := byte(e.bank)
			if e.bank == drumKit {
				bank = 0
			}
			put(0, 0, 0xB0|channel, 0, bank)
			put(0, 1, 0xC0|channel, byte(e.program))
			put(0, 2, 0xB0|channel, 7, byte(math.Round(127*math.Sqrt(e.volume))))
			put(0, 2, 0xB0|channel, 10, byte(math.Round(64+63*where.pan)))
			put(0, 2, 0xB0|channel, 91, byte(math.Round(127*math.Min(1, 2*room))))
		}
		// Loudness follows the square of the velocity.
		velocity := byte(math.Max(1, math.Min(127, math.Round(127*math.Sqrt(e.gain*e.touch)))))
		on := int(1000*e.at) + 1
		off := on + max(30, int(1000*e.seconds))
		key := [2]byte{channel, byte(e.pitch)}
		if was := last[key]; was >= on { // struck again before it was let go
			put(on, 3, 0x80|channel, key[1], 0)
			all = slices.DeleteFunc(all, func(m message) bool {
				return m.tick == was && m.order == 3 && m.data[0] == 0x80|channel && m.data[1] == key[1] && was != on
			})
		}
		last[key] = off
		put(on, 4, 0x90|channel, key[1], velocity)
		put(off, 3, 0x80|channel, key[1], 0)
		end = max(end, off)
	}
	slices.SortStableFunc(all, func(a, b message) int {
		if a.tick != b.tick {
			return a.tick - b.tick
		}
		return a.order - b.order
	})
	all = append(all, message{end + 5000, 9, []byte{0xFF, 0x2F, 0}}) // let the room fall quiet

	track := []byte{0, 0xFF, 0x51, 3, 0x0F, 0x42, 0x40} // a million microseconds to a beat
	now := 0
	for _, m := range all {
		track = append(track, ticks(m.tick-now)...)
		track = append(track, m.data...)
		now = m.tick
	}
	var b bytes.Buffer
	b.WriteString("MThd")
	_ = binary.Write(&b, binary.BigEndian, []uint16{0, 6, 0, 1, 1000}) // a Buffer never fails
	b.WriteString("MTrk")
	_ = binary.Write(&b, binary.BigEndian, uint32(len(track)))
	b.Write(track)
	return b.Bytes()
}

// ticks is a MIDI delta time, seven bits to a byte.
func ticks(n int) []byte {
	out := []byte{byte(n & 0x7F)}
	for n >>= 7; n > 0; n >>= 7 {
		out = append([]byte{byte(n&0x7F) | 0x80}, out...)
	}
	return out
}
