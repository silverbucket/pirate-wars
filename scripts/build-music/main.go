// Command build-music makes the game's music and most of its sound effects.
// tracks.go holds the tunes, which sampler.go plays on recorded instruments.
// effects.go computes its sounds from nothing. recordings.sh cuts the rest.
//
// Usage:
//
//	go run ./scripts/build-music [-out dir] [-only name] [-wav]
//
// It pipes each 48 kHz stereo clip through lame into an MP3 and notes how long
// each loop is in loops.json. With -wav it writes the uncompressed clips
// instead and needs no encoder.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// overrun is how much of a loop is played again at the end of its file. An MP3
// starts and stops badly, so the game repeats from inside the file instead.
const overrun = rate

type clip struct {
	name, folder, bits string
	loop               bool
	render             func() (l, r []float64)
}

func clips() (all []clip) {
	for _, t := range tracks {
		all = append(all, clip{t.name, "music", "80", true, t.render})
	}
	for _, e := range effects {
		if e.takes == 0 {
			all = append(all, clip{e.name, "effects", "64", true, func() ([]float64, []float64) { return e.render(0) }})
		}
		for take := range e.takes {
			all = append(all, clip{fmt.Sprintf("%s-%d", e.name, take+1), "effects", "80", false, func() ([]float64, []float64) { return e.render(take) }})
		}
	}
	return all
}

func main() {
	out := flag.String("out", ".", "directory for the files")
	only := flag.String("only", "", "render just this clip")
	raw := flag.Bool("wav", false, "write WAV instead of MP3")
	flag.Parse()

	index := filepath.Join(*out, "loops.json")
	loops := map[string]int{}
	if data, err := os.ReadFile(index); err == nil {
		if err := json.Unmarshal(data, &loops); err != nil {
			log.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, c := range clips() {
		if *only != "" && *only != c.name {
			continue
		}
		wg.Go(func() {
			l, r := c.render()
			frames := len(l)
			if c.loop && !*raw {
				l, r = append(l, l[:overrun]...), append(r, r[:overrun]...)
			}
			if err := save(filepath.Join(*out, c.folder), c, wav(l, r), *raw); err != nil {
				log.Fatalf("%s: %v", c.name, err)
			}
			mu.Lock()
			defer mu.Unlock()
			if c.loop {
				loops[c.name] = frames
			}
			fmt.Printf("%-16s %6.1fs\n", c.name, float64(frames)/rate)
		})
	}
	wg.Wait()
	if *raw {
		return
	}
	data, _ := json.MarshalIndent(loops, "", "  ") // a map of numbers always encodes
	if err := os.WriteFile(index, append(data, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
}

func save(dir string, c clip, data []byte, raw bool) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, c.name)
	if raw {
		return os.WriteFile(path+".wav", data, 0o644)
	}
	// Left alone, lame lowers the sample rate to suit so few bits.
	lame := exec.Command("lame", "--quiet", "--noreplaygain", "--resample", "48", "-h", "-b", c.bits, "-", path+".mp3")
	lame.Stdin, lame.Stderr = bytes.NewReader(data), os.Stderr
	return lame.Run()
}

func wav(l, r []float64) []byte {
	var b bytes.Buffer
	put := func(vs ...any) {
		for _, v := range vs {
			_ = binary.Write(&b, binary.LittleEndian, v) // a Buffer never fails
		}
	}
	size := uint32(len(l) * 4)
	put([]byte("RIFF"), 36+size, []byte("WAVEfmt "), uint32(16), uint16(1), uint16(2),
		uint32(rate), uint32(rate*4), uint16(4), uint16(16), []byte("data"), size)
	pcm := make([]int16, 0, 2*len(l))
	for i := range l {
		pcm = append(pcm, int16(l[i]*32767), int16(r[i]*32767))
	}
	put(pcm)
	return b.Bytes()
}
