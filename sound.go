package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"math/rand/v2"

	"github.com/ebitengine/oto/v3"

	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"
)

const sampleRate = 44100

// The device belongs to the running game and survives voyage replacement.
type soundGame struct {
	*GameState
	device          *oto.Context
	ready           <-chan struct{}
	failed          bool
	pendingSnap     bool
	canvas, harbour *oto.Player
}

func (g *soundGame) Update() error {
	player := g.player
	sail := player.GetSail()
	if err := g.GameState.Update(); err != nil {
		return err
	}
	g.mix(player == g.player && g.player.GetSail() < sail)
	return nil
}

func (g *soundGame) mix(raised bool) {
	if g.failed {
		return
	}
	if g.settings.Muted || g.paused || (ViewType != world.ViewTypeMainMap && ViewType != world.ViewTypeDock) {
		g.pause()
		return
	}
	// Device startup is asynchronous. Keep the first sail change until ready.
	g.pendingSnap = (raised || g.pendingSnap) && g.player.GetSail() != sailing.SailFurled
	if g.device == nil {
		var err error
		g.device, g.ready, err = oto.NewContext(&oto.NewContextOptions{SampleRate: sampleRate, ChannelCount: 1, Format: oto.FormatSignedInt16LE, ApplicationName: "Pirate Wars"})
		if err != nil {
			g.disableSound(err)
			return
		}
	}
	select {
	case <-g.ready:
	default:
		return
	}
	if err := g.device.Err(); err != nil {
		g.disableSound(err)
		return
	}
	if g.canvas == nil {
		g.canvas = g.device.NewPlayer(bytes.NewReader(canvasSnap()))
		g.harbour = g.device.NewPlayer(bytes.NewReader(harbourBells()))
	}
	if g.pendingSnap {
		g.pendingSnap = false
		g.replay(g.canvas)
		if g.failed {
			return
		}
	}
	volume := g.harbourVolume()
	if volume == 0 {
		g.harbour.Pause()
		return
	}
	g.harbour.SetVolume(volume)
	if !g.harbour.IsPlaying() {
		g.replay(g.harbour)
	}
}

func (g *soundGame) replay(p *oto.Player) {
	if _, err := p.Seek(0, 0); err != nil {
		g.disableSound(err)
		return
	}
	p.Play()
}

func (g *soundGame) pause() {
	g.pendingSnap = false
	if g.canvas != nil {
		g.canvas.Pause()
		g.harbour.Pause()
	}
}

func (g *soundGame) disableSound(err error) {
	g.failed = true
	g.pause()
	g.logger.Warnw("Continuing without sound", "error", err)
}

func (gs *GameState) harbourVolume() float64 {
	pos := gs.player.GetPos()
	distance := 8
	for _, port := range gs.towns.GetTowns() {
		for _, p := range port.GetPositions() {
			distance = min(distance, max(pos.X-p.X, p.X-pos.X, pos.Y-p.Y, p.Y-pos.Y))
		}
	}
	return float64(8-max(1, distance)) / 7
}

// Mono signed PCM with short fades to prevent clicks when replaying a clip.
func soundClip(n int, sample func(float64) float64) []byte {
	data := make([]byte, n*2)
	for i := range n {
		t := float64(i) / sampleRate
		fade := min(1., t*250, float64(n-i-1)/sampleRate*8)
		v := fade * sample(t)
		binary.LittleEndian.PutUint16(data[2*i:], uint16(int16(32767*max(-1., min(1., v)))))
	}
	return data
}

func canvasSnap() []byte {
	// Filtered cloth rustle followed by a low thump as the sheet pulls tight.
	rng := rand.New(rand.NewPCG(17, 42))
	var cloth float64
	return soundClip(sampleRate/2, func(t float64) float64 {
		cloth += .24 * (rng.Float64()*2 - 1 - cloth)
		v := .42 * cloth * math.Exp(-6*t)
		if u := t - .085; u >= 0 {
			v += math.Exp(-28*u) * (.24*math.Sin(2*math.Pi*112*u) + .46*cloth)
		}
		return v
	})
}

func harbourBells() []byte {
	return soundClip(10*sampleRate, func(t float64) float64 {
		// Two distant mooring bells with slightly inharmonic overtones.
		if t >= 5.6 {
			return bell(t-5.6, 493)
		}
		if t >= .76 {
			return bell(t, 659) + .65*bell(t-.76, 659)
		}
		return bell(t, 659)
	})
}

func bell(t, hz float64) float64 {
	phase := 2 * math.Pi * hz * t
	return min(1., t*180) * math.Exp(-1.65*t) * (.12*math.Sin(phase) + .055*math.Sin(2.04*phase) + .03*math.Sin(3.83*phase))
}
