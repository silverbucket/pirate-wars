package main

import (
	"encoding/binary"
	"testing"

	"github.com/ebitengine/oto/v3"
	"go.uber.org/zap"

	"pirate-wars/cmd/common"
	"pirate-wars/cmd/sailing"
	"pirate-wars/cmd/world"
)

func TestSoundPreferencesAndSailStartup(t *testing.T) {
	old := ViewType
	defer func() { ViewType = old }()
	ViewType = world.ViewTypeTitle
	g := &soundGame{GameState: newVoyage(zap.NewNop().Sugar(), 42)}
	dir := t.TempDir()
	g.settings = readSettings(dir)
	for _, key := range []string{"F1", "S", "Escape", "F"} {
		g.handleKeyPress(key)
	}
	g.mix(false)
	if !readSettings(dir).Muted || !g.settings.Muted || g.device != nil {
		t.Fatal("muted start should skip audio initialization")
	}
	g.toggleSound()
	if readSettings(dir).Muted {
		t.Fatal("mute preference not cleared")
	}
	if g.harbourVolume() != 1 {
		t.Fatal("expected full harbour volume alongside Moon Key")
	}
	g.player.SetPos(common.Coordinates{X: -20, Y: -20})
	if g.harbourVolume() != 0 {
		t.Fatal("bells carried beyond the harbour")
	}
	// Keep the device unready to simulate slow device startup.
	g.device = &oto.Context{}
	g.ready = make(chan struct{})
	g.player.SetSail(sailing.SailHalf)
	g.mix(true)
	g.mix(false)
	if !g.pendingSnap {
		t.Fatal("lost canvas snap during startup")
	}
	g.player.SetSail(sailing.SailFurled)
	g.mix(false)
	if g.pendingSnap {
		t.Fatal("stale cue after furling")
	}
}

func TestSoundClips(t *testing.T) {
	for label, clip := range map[string][]byte{"canvas": canvasSnap(), "harbour": harbourBells()} {
		peak := 0
		for i := 0; i < len(clip); i += 2 {
			v := int(int16(binary.LittleEndian.Uint16(clip[i:])))
			if (i == 0 || i == len(clip)-2) && v != 0 {
				t.Errorf("%s cuts off at %d", label, v)
			}
			peak = max(peak, v, -v)
		}
		if peak < 1000 || peak > 16383 {
			t.Errorf("%s peak %d leaves too little signal or headroom for both clips", label, peak)
		}
	}
}
